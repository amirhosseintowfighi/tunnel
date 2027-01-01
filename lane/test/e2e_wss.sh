#!/bin/bash
# web-wss on a path where only its TCP port gets through: IP protocols 47 and 41, UDP, ICMP
# and every other port are dropped. Also what a stranger sees there, a client with the wrong
# certificate, path or secret, and how it comes back.
#   lcli = Iran (entry), lmid = the path between, lsrv = exit
set -u
cd "$(dirname "$0")/.." || exit
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d); WPATH=/live/feed; NAME=live.example.com
cleanup(){ pkill -x fastlane 2>/dev/null; for n in lcli lmid lsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
cleanup; trap cleanup EXIT; set -f
for n in lcli lmid lsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns lcli; ip link set m0 netns lmid
ip link add m1 type veth peer name s0; ip link set m1 netns lmid; ip link set s0 netns lsrv
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli link set c0 up; ip -n lcli route add default via 10.0.1.1
ip -n lmid addr add 10.0.1.1/24 dev m0; ip -n lmid addr add 10.0.2.1/24 dev m1
ip -n lmid link set m0 up; ip -n lmid link set m1 up
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv link set s0 up; ip -n lsrv route add default via 10.0.2.1
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
pass=0; fail=0
ok(){ if [ "$1" = 0 ]; then echo "  ✔ $2"; pass=$((pass+1)); else echo "  ✘ $2"; fail=$((fail+1)); fi; }
yes(){ local m=$1; shift; "$@"; ok $? "$m"; }
is(){ [ "$1" = "$2" ]; ok $? "$3 ($1)"; }
cli(){ ip netns exec lcli "$@"; }
srv(){ ip netns exec lsrv "$@"; }
mid(){ ip netns exec lmid "$@"; }

mid nft -f - <<'N' || exit 1
table ip path {
  counter p47 { }
  counter p41 { }
  counter rest { }
  chain f {
    type filter hook forward priority 0; policy drop;
    tcp dport 8443 accept
    tcp sport 8443 accept
    ip protocol 47 counter name p47 drop
    ip protocol 41 counter name p41 drop
    counter name rest drop
  }
}
N
count(){ mid nft list counter ip path "$1" | grep -o 'packets [0-9]*' | cut -d' ' -f2; }

echo "### an exit with fastlane, web-tls and web-wss"
# carriers, ports and site of the first two, then port, site, path and Host of web-wss
printf '1\n10.0.2.2\n1\n1,8,26\n\n\n\n\n\nno path\n\n\n%s\n%s\ny\ns0\nentry\nn\n' $WPATH $NAME | srv "$BIN" setup -c $T/exit.json > $T/wiz 2>&1
INV=$(strip < $T/wiz | grep -o 'FL2:[A-Za-z0-9_-]*' | head -1); [ -n "$INV" ] || { strip < $T/wiz | tail -30; exit 1; }
strip < $T/wiz | grep -q 'web-wss *TCP 8443'; ok $? "setup says which port to open"
strip < $T/wiz | grep -q "the path has to look like"; ok $? "setup asks again after a wrong path"
xrun(){ ip netns exec lsrv "$BIN" run -c $T/exit.json >> $T/exit.log 2>&1 & XPID=$!; }
erun(){ ip netns exec lcli "$BIN" run -c $T/entry.json > $T/entry.log 2>&1 & EPID=$!; }
end(){ kill $1; wait $1 2>/dev/null; }
xrun
echo '{"role":"entry","approvals":1,"client":{"exits":[],"check_every":"2s","speed_test":false}}' > $T/entry.json
printf '0.0.0.0:2244\nsecret123\n' | "$BIN" panel-passwd -c $T/entry.json > /dev/null 2>&1
erun
U=https://10.0.1.2:2244/api; C="cli curl -sk --max-time 30 -b $T/jar -H X-FastLane:1"
for _ in $(seq 30); do $C $U/login -o /dev/null && break; sleep .5; done
$C -c $T/jar -d '{"user":"admin","pass":"secret123"}' $U/login > /dev/null
$C -d "{\"invite\":\"$INV\",\"name\":\"de\",\"sources\":\"10.8.0.0/24\"}" $U/exits > /dev/null
up(){ $C $U/overview | python3 -c "import json,sys;print(' '.join(sorted(c['name'] for c in json.load(sys.stdin)['exits'][0]['carriers'] if c['up'])))" 2>/dev/null; }
wait_up(){ for i in $(seq $(($1*2))); do [ "$(up)" = web-wss ] && { echo "  up after $((i/2))s"; return; }; sleep .5; done; return 1; }
wait_up 40; ok $? "web-wss is up"

echo "### nothing else gets through"
cat > $T/protos.py <<'P'
import socket
for p in 47,41:
    s=socket.socket(socket.AF_INET,socket.SOCK_RAW,p)
    for _ in range(5): s.sendto(b'\0'*40,('10.0.2.2',0))
P
cli python3 $T/protos.py; sleep 3
is "$(count p47)" 5 "GRE (47) dropped on the path"; is "$(count p41)" 5 "6to4 (41) dropped on the path"
n=$(count rest); yes "UDP and the other ports, too ($n packets)" test "$n" -gt 5
is "$(up)" web-wss "the only one that is up"

echo "### traffic"
A=$(ip -n lcli -4 -br addr show fl1wss | awk '{sub("/.*","",$3);print $3}'); R=${A%.*}.$((${A##*.}-1))
srv iperf3 -s -D >/dev/null 2>&1; sleep .5
for d in "" -R; do
  v=$(cli timeout 20 iperf3 -c $R -B $A -t 4 -P 4 $d -J 2>/dev/null | python3 -c "import json,sys;print(int(json.load(sys.stdin)['end']['sum_received']['bits_per_second']/1e6))" 2>/dev/null)
  yes "$([ -z "$d" ] && echo up || echo down): ${v:-0} Mbit/s" test "${v:-0}" -ge 20
done
cli ping -q -c20 -i.05 -s 1172 -M "do" -I $A $R | grep -q ' 0% packet loss'; ok $? "whole packets of 1200 bytes"
cat > $T/sniff.py <<'P'
import socket,time
s=socket.socket(socket.AF_PACKET,socket.SOCK_RAW,socket.htons(3)); s.bind(('m0',0)); s.settimeout(.2)
end=time.time()+3; n=seen=0
while time.time()<end:
    try: p=s.recv(65535)
    except TimeoutError: continue
    n+=1; seen+=any(w in p for w in (b'NOT-FOR-YOUR-EYE',b'/live/feed',b'live.example.com',b'ebSocket'))
print(n,seen)
P
mid python3 $T/sniff.py > $T/seen & s=$!
sleep .7; cli ping -q -c5 -i.2 -s 200 -p 4e4f542d464f522d594f55522d455945 -I $A $R > /dev/null
wait $s; read -r n seen < $T/seen
yes "$n packets on the path" test "$n" -gt 5; is "$seen" 0 "packets with readable text"

echo "### a stranger sees a web server"
G="cli curl -sk --noproxy * --http1.1 --max-time 10 --resolve www.example.com:8443:10.0.2.2"; W=https://www.example.com:8443
$G $W/ | grep -q 'Welcome to nginx!'; ok $? "its front page"
is "$($G -o /dev/null -w '%{http_code}' $W/admin)" 404 "another path"
KEY='Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ=='
is "$($G -o $T/b -w '%{http_code}' -H 'Connection: Upgrade' -H 'Upgrade: websocket' -H 'Sec-WebSocket-Version: 13' -H "$KEY" $W$WPATH)" 404 "the right path without the secret"
grep -q '<center>nginx</center>' $T/b; ok $? "with the page of nginx"
cli curl -sk --noproxy '*' --tls-max 1.2 --max-time 5 https://10.0.2.2:8443/ -o /dev/null; is $? 35 "TLS 1.2 is refused"
cli python3 - <<'P'; ok $? "garbage and 200 silent connections"
import socket,os
l=[socket.create_connection(('10.0.2.2',8443),5) for _ in range(200)]
for s in l[:50]: s.send(os.urandom(300))
P
is "$(up)" web-wss "the tunnel does not mind"

echo "### it comes back"
wait_down(){ for _ in $(seq 80); do [ -z "$(up)" ] && return; sleep .5; done; return 1; }
passes(){ cli ping -q -c3 -i.2 -W2 -I "$A" "$R" >/dev/null; }
end $XPID; wait_down; ok $? "the exit is stopped, and the entry says so"
xrun; wait_up 40; ok $? "after a restart of the exit"; yes "and packets pass" passes
mid nft insert rule ip path f tcp dport 8443 drop; wait_down; ok $? "the path is cut"
mid nft flush chain ip path f; mid nft add rule ip path f tcp dport 8443 accept; mid nft add rule ip path f tcp sport 8443 accept
wait_up 60; ok $? "after the path is open again"
yes "and packets pass" passes

echo "### the wrong client gets nothing"
end $EPID; cp $T/entry.json $T/good.json
for what in server_pin path secret; do
  python3 - $T $what <<'P'
import json,os,sys
T,k=sys.argv[1:]
hit=0
def walk(d):
    global hit
    if isinstance(d,dict):
        if k in d and isinstance(d[k],str) and d[k]: d[k]={'server_pin':'0'*64,'path':'/live/other','secret':'ab'*16}[k]; hit+=1
        for v in d.values(): walk(v)
    elif isinstance(d,list):
        for v in d: walk(v)
j=json.load(open(T+'/good.json')); walk(j); json.dump(j,open(T+'/entry.json','w')); os.chmod(T+'/entry.json',0o600)
print('  changed',k,'in',hit,'place(s)'); sys.exit(not hit)
P
  ok $? "a client with another $what"
  erun; sleep 8
  case $what in server_pin) say='certificate pin mismatch';; *) say='the server showed its site (404)';; esac
  strip < $T/entry.log | grep -a web-wss | grep -qF "$say"; ok $? "says: $say"
  ! cli ping -c1 -W1 -I $A $R >/dev/null 2>&1; ok $? "nothing passes"
  end $EPID
done
cp $T/good.json $T/entry.json; erun; sleep 1
$C -c $T/jar -d '{"user":"admin","pass":"secret123"}' $U/login > /dev/null
wait_up 30; ok $? "the right one is served again"
grep -iE 'panic|DATA RACE' $T/entry.log $T/exit.log; is $? 1 "no crash in the logs"
echo "$pass passed, $fail failed"
[ $fail = 0 ] || { strip < $T/entry.log | tail -20; strip < $T/exit.log | tail -20; exit 1; }
