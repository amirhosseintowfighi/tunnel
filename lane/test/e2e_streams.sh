#!/bin/bash
# Every TCP carrier at once, as a real exit would offer them: web-tls, ssh,
# xray, frp and backhaul between an exit ns and an entry ns. Checks that they
# come up side by side, carry traffic, survive a dead helper process and an
# exit restart. Needs xray, frpc, frps and backhaul in /usr/local/lib/fastlane/bin.
set -u
cd "$(dirname "$0")/.."
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d); rc=0
for b in xray frpc frps backhaul; do [ -x /usr/local/lib/fastlane/bin/$b ] || { echo "SKIP: $b is not installed (fastlane addon fetch)"; exit 77; }; done
cleanup(){ pkill -x fastlane 2>/dev/null; sleep 1; pkill -f openssl.s_server 2>/dev/null; for n in tcli tmid tsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane /etc/netns/tsrv; }
cleanup; trap cleanup EXIT
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
for n in tcli tmid tsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns tcli; ip link set m0 netns tmid
ip link add m1 type veth peer name s0; ip link set m1 netns tmid; ip link set s0 netns tsrv
ip -n tcli addr add 10.0.1.2/24 dev c0; ip -n tcli link set c0 up; ip -n tcli route add default via 10.0.1.1
ip -n tmid addr add 10.0.1.1/24 dev m0; ip -n tmid addr add 10.0.2.1/24 dev m1; ip -n tmid link set m0 up; ip -n tmid link set m1 up
ip -n tsrv addr add 10.0.2.2/24 dev s0; ip -n tsrv link set s0 up; ip -n tsrv route add default via 10.0.2.1
ip netns exec tmid sysctl -qw net.ipv4.ip_forward=1
# the site Reality borrows its handshake from
mkdir -p /etc/netns/tsrv; echo "10.0.2.1 site.test" > /etc/netns/tsrv/hosts
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout $T/k.pem -out $T/c.pem -days 2 -subj /CN=site.test -addext subjectAltName=DNS:site.test 2>/dev/null
ip netns exec tmid openssl s_server -accept 10.0.2.1:443 -cert $T/c.pem -key $T/k.pem -tls1_3 -alpn h2,http/1.1 -www -quiet >/dev/null 2>&1 &
echo "### 1. exit wizard: web-tls, ssh, xray, frp, backhaul"
printf '1\n10.0.2.2\n1\n8,11,12,13,14\n\n\n\n\n\nsite.test\n\n\ny\ns0\nentry\nn\n' | ip netns exec tsrv $BIN setup -c $T/exit.json > $T/we.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/we.out | head -1)
[ -n "$INV" ] || { strip < $T/we.out | tail -20; exit 1; }
python3 - $T/exit.json <<'P' || rc=1
import json,sys
c=json.load(open(sys.argv[1]))['server']['carriers']; ports=[x['port'] for x in c]
print('  ports',dict((x['name'],x['port']) for x in c)); sys.exit(len(set(ports))!=5)
P
run_exit(){ ip netns exec tsrv $BIN run -c $T/exit.json >> $T/exit.log 2>&1 & XPID=$!; }
run_exit; sleep 2
echo "### 2. entry"
printf '2\n%s\nde\n1\n10.8.0.0/24\n1\ny\n1m\n10\nn\n' "$INV" | ip netns exec tcli $BIN setup -c $T/entry.json > $T/wen.out 2>&1
python3 -c "import json;d=json.load(open('$T/entry.json'));d['client']['check_every']='3s';d['client']['speed_every']='30s';json.dump(d,open('$T/entry.json','w'),indent=2)"
ip netns exec tcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
up(){ python3 -c "import json;print(' '.join(sorted(c['name'] for c in json.load(open('/run/fastlane/de.json'))['carriers'] if c.get('up'))))" 2>/dev/null; }
ALL="backhaul frp ssh web-tls xray"
# not from the status file alone, which lags: a ping through every device
pings(){ local n=0 a; for c in web ssh xr frp bh; do a=$(ip -n tcli -4 -br addr show fl1$c 2>/dev/null | awk '{sub("/.*","",$3);print $3}'); [ -n "$a" ] && ip netns exec tcli ping -c1 -W1 -I $a ${a%.*}.$((${a##*.}-1)) >/dev/null 2>&1 && n=$((n+1)); done; echo $n; }
wait_all(){ for i in $(seq 1 $1); do [ "$(up)" = "$ALL" ] && [ "$(pings)" = 5 ] && { echo "  all 5 up after ${i}s"; return 0; }; sleep 1; done; echo "  up: $(up)"; return 1; }
wait_all 60 || { rc=1; strip < $T/entry.log | tail -30; strip < $T/exit.log | tail -20; }
echo "### 3. traffic through each carrier"
for c in web ssh xr frp bh; do
  ip -n tcli -4 -br addr show fl1$c 2>/dev/null | awk '{print $1,$3}'
done > $T/devs
ip netns exec tsrv iperf3 -s -D --pidfile $T/iperf.pid >/dev/null 2>&1; sleep .5
while read dev addr; do
  a=${addr%/*}; peer=${a%.*}.$((${a##*.}-1))
  ip netns exec tcli timeout 20 iperf3 -c $peer -B $a -t 2 -J 2>/dev/null | python3 -c "import json,sys
try: v=json.load(sys.stdin)['end']['sum_received']['bits_per_second']/1e6
except Exception: v=0
print('  %-8s %.0f Mbit/s'%('$dev',v)); sys.exit(v<5)" || rc=1
done < $T/devs
[ "$(wc -l < $T/devs)" = 5 ] || { echo "  devices: $(cat $T/devs)"; rc=1; }
echo "### 3b. what is sent inside cannot be read on the way"
cat > $T/sniff.py <<'P'
import socket,sys,time
s=socket.socket(socket.AF_PACKET,socket.SOCK_RAW,socket.htons(3)); s.bind((sys.argv[1],0)); s.settimeout(.2)
end=time.time()+float(sys.argv[2]); n=seen=0
while time.time()<end:
    try: p=s.recv(65535)
    except TimeoutError: continue
    n+=1; seen+=b'NOT-FOR-YOUR-EYE' in p
print(n,seen)
P
while read dev addr; do
  a=${addr%/*}
  ip netns exec tmid python3 $T/sniff.py m0 3 > $T/seen & s=$!
  sleep 1; ip netns exec tcli ping -q -c5 -i.2 -s 200 -p 4e4f542d464f522d594f55522d455945 -I $a ${a%.*}.$((${a##*.}-1)) >/dev/null 2>&1
  wait $s; read n seen < $T/seen
  echo "  $dev: $n packets seen, the text in $seen of them"
  [ "$n" -gt 5 ] && [ "$seen" = 0 ] || rc=1
done < $T/devs
echo "### 4. a helper process dies: its carrier comes back, the others stay"
pkill -x frpc; pkill -x xray; sleep 5
echo "  5s later: $(pings) answer"
wait_all 60 || rc=1
echo "### 5. the exit restarts: everything comes back"
kill $XPID; wait $XPID 2>/dev/null; sleep 3; echo "  while it is off: $(pings) answer"
left=$(ip netns exec tsrv ss -Hltn | grep -cE ':(443|7000|3080) '); [ "$left" = 0 ] || { echo "  $left listeners left behind"; rc=1; }
run_exit; wait_all 150 || { rc=1; strip < $T/entry.log | tail -30; }
echo "### 6. local programs have the same ports on 127.0.0.3: the carriers use the server's own address"
kill $XPID; wait $XPID 2>/dev/null; sleep 3
PORTS=$(python3 -c "import json;print(*{c['port'] for c in json.load(open('$T/exit.json'))['server']['carriers'] if c['name'] in ('xray','frp','backhaul')})")
ip netns exec tsrv python3 -c "
import socket,sys,time
l=[]
for p in sys.argv[1:]:
    s=socket.socket(); s.setsockopt(1,2,1); s.bind(('127.0.0.3',int(p))); s.listen(); l.append(s)
time.sleep(600)" $PORTS & LOCAL=$!
sleep 1; kill -0 $LOCAL || rc=1
run_exit; wait_all 150 || { rc=1; strip < $T/exit.log | tail -20; }
n=$(ip netns exec tsrv ss -Hltn | grep -c '10\.0\.2\.2:'); echo "  $n ports on 10.0.2.2 only (ports $PORTS)"; [ "$n" = 3 ] || rc=1
kill $LOCAL
[ $rc = 0 ] && echo PASS || echo FAIL
exit $rc
