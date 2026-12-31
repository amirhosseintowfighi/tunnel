#!/bin/bash
# The clients' own addresses on the exit, and the PROXY protocol v2 header.
#   lusr = two clients on the internet, lcli = Iran (entry), lmid = the internet, lsrv = exit "de", lsrv2 = exit "nl"
# The services are written in Python here and read the header on their own, not
# with FastLane's code.
set -u
cd "$(dirname "$0")/.." || exit
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
NS="lusr lcli lmid lsrv lsrv2"
cleanup(){ pkill -x fastlane 2>/dev/null; sleep 0.5; pkill -f fl-e2e-svc 2>/dev/null; pkill -f 'lightway-(server|client)' 2>/dev/null; pkill -x khaymali 2>/dev/null; for n in $NS; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
cleanup; trap cleanup EXIT
for n in $NS; do ip netns add $n; ip netns exec $n ip link set lo up; done
link(){ ip link add $1 type veth peer name $2; ip link set $1 netns $3; ip link set $2 netns lmid; ip -n $3 link set $1 up; ip -n lmid link set $2 up; }
link c0 m0 lcli; link s0 m1 lsrv; link s2 m2 lsrv2; link u0 m3 lusr
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli route add default via 10.0.1.1; ip -n lmid addr add 10.0.1.1/24 dev m0
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv route add default via 10.0.2.1; ip -n lmid addr add 10.0.2.1/24 dev m1
ip -n lsrv2 addr add 10.0.3.2/24 dev s2; ip -n lsrv2 route add default via 10.0.3.1; ip -n lmid addr add 10.0.3.1/24 dev m2
ip -n lusr addr add 203.0.113.7/24 dev u0; ip -n lusr addr add 203.0.113.8/24 dev u0; ip -n lusr route add default via 203.0.113.1; ip -n lmid addr add 203.0.113.1/24 dev m3
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
# as many servers have it: a strict check of source addresses
for n in lsrv lsrv2; do ip netns exec $n sysctl -qw net.ipv4.conf.all.rp_filter=1 net.ipv4.conf.default.rp_filter=1; done
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
pass=0; fail=0
ok(){ if [ $# -ge 2 ] && [ "$1" = 1 ]; then echo "  ✔ $2"; pass=$((pass+1)); else echo "  ✘ ${2:-$1}"; fail=$((fail+1)); fi; }
is(){ ok "$([ "$1" = "$2" ] && echo 1)" "$3 ($1)"; }

cat > $T/svc.py <<'P'
# svc.py NAME plain|pp|udp ADDR PORT: answers "NAME IP PORT", what it sees of the client
import socket,struct,sys,threading
name,mode,addr,port=sys.argv[2],sys.argv[3],sys.argv[4],int(sys.argv[5])
def full(c,n):
    b=b''
    while len(b)<n:
        x=c.recv(n-len(b))
        if not x: raise EOFError
        b+=x
    return b
def tcp(c,p):
    try:
        ip,pt=p
        if mode=='pp':
            c.settimeout(3); h=full(c,16)
            if h[:12]!=bytes.fromhex('0d0a0d0a000d0a515549540a'): c.sendall(b'no-header'); return
            n=struct.unpack('>H',h[14:])[0]; a=full(c,n)
            assert h[12:14]==b'\x21\x11',h[12:14]
            ip=socket.inet_ntoa(a[:4]); pt,dp=struct.unpack('>HH',a[8:12]); ip+=' to '+str(dp)
        q=c.recv(100); c.sendall(('%s %s %s'%(name,ip,pt)).encode()+(b' '+q if q!=b'big' else b' '+b'x'*3000000)); c.shutdown(1)
        while c.recv(1000): pass
    except Exception as e: print(e,flush=True)
    finally: c.close()
if mode=='udp':
    s=socket.socket(type=socket.SOCK_DGRAM); s.bind((addr,port))
    while 1:
        q,p=s.recvfrom(2000); s.sendto(('%s %s %s'%(name,*p)).encode(),p)
s=socket.socket(); s.setsockopt(1,2,1); s.bind((addr,port)); s.listen(200)
while 1:
    c,p=s.accept(); threading.Thread(target=tcp,args=(c,p),daemon=True).start()
P
cat > $T/ask.py <<'P'
# ask.py tcp|udp FROM PORT [WORD]: connects to the entry, prints the answer and whether it names our own port
import socket,sys
k,src,port=sys.argv[1],sys.argv[2],int(sys.argv[3]); w=(sys.argv[4] if len(sys.argv)>4 else 'hi').encode()
s=socket.socket(type=socket.SOCK_STREAM if k=='tcp' else socket.SOCK_DGRAM); s.settimeout(4); s.bind((src,0))
try:
    s.connect(('10.0.1.2',port)); me=s.getsockname()[1]; s.send(w); b=b''
    while 1:
        x=s.recv(65536); b+=x
        if k=='udp' or not x: break
except Exception as e: print('none',type(e).__name__); sys.exit()
f=b.decode().split(' ')
if len(f)>3 and f[-1].startswith('xxx'): f[-1]='x%d'%len(f[-1])
elif len(f)>3: f=f[:-1]
print(' '.join('own' if x==str(me) else x for x in f))
P
svc(){ ip netns exec $1 python3 $T/svc.py fl-e2e-svc "$2" $3 $4 $5 >> $T/svc.log 2>&1 & }
ask(){ ip netns exec lusr python3 $T/ask.py "$@"; }

pin(){ P exits/de/pin "{\"carrier\":\"$1\"}" >/dev/null; for _ in $(seq 1 25); do [ "$($C $U/api/overview | J "[e['active'] for e in d['exits'] if e['name']=='de'][0]")" = "$1" ] && return 0; sleep 1; done; return 1; }
echo "### setup"
WANT="fastlane fastlane-dns fastlane-icmp sayeh sayeh-dns noise-dns noise-icmp web-tls lightway khaymali vxlan"
names=$(grep -o '{Name: "[^"]*"' internal/config/catalog.go | cut -d'"' -f2)
SEL=$(for w in $WANT; do echo "$names" | grep -nx "$w" | cut -d: -f1; done | paste -sd,)
printf '1\n10.0.2.2\n1\n%s\ny\n\n\n\n\n\n\n\ny\ns0\nentry\n10.0.1.2\nn\n' "$SEL" | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz1.out 2>&1
printf '1\n10.0.3.2\n2\n1\n\ny\ns2\nentry\nn\n' | ip netns exec lsrv2 $BIN setup -c $T/exit2.json > $T/wiz2.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz1.out | head -1); INV2=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz2.out | head -1)
[ -n "$INV" ] && [ -n "$INV2" ] || { strip < $T/wiz1.out | tail; strip < $T/wiz2.out | tail; exit 1; }
ip netns exec lsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 & X1=$!
ip netns exec lsrv2 $BIN run -c $T/exit2.json > $T/exit2.log 2>&1 &
sleep 2
printf '2\n%s\nde\ny\n1\n10.8.0.0/24\n1\ny\n1m\n10\ny\n0.0.0.0:2244\nn\nn\n' "$INV" | ip netns exec lcli $BIN setup -c $T/entry.json > $T/wiz-entry.out 2>&1
PASS=$(strip < $T/wiz-entry.out | grep -o 'password [0-9a-f]\{16\}' | awk '{print $2}')
[ -n "$PASS" ] || { strip < $T/wiz-entry.out | tail -20; exit 1; }
ip netns exec lcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
U=https://10.0.1.2:2244
C="ip netns exec lcli curl -sk --max-time 12 -b $T/jar"
P(){ $C -H 'X-FastLane: 1' -H 'Content-Type: application/json' -d "$2" $U/api/$1; }
J(){ python3 -c "import json,sys;d=json.load(sys.stdin);print($1)"; }
for _ in $(seq 1 60); do grep -q 'ACTIVE carrier' $T/entry.log && break; sleep 1; done
$C -c $T/jar -o /dev/null -H 'X-FastLane: 1' -d "{\"user\":\"admin\",\"pass\":\"$PASS\"}" $U/api/login
P exits "{\"invite\":\"$INV2\",\"name\":\"nl\"}" > /dev/null
ups(){ $C $U/api/overview | J "sum(1 for e in d['exits'] if e.get('peer'))"; }
for _ in $(seq 1 60); do [ "$(ups)" = 2 ] && break; sleep 1; done
for x in "lsrv de" "lsrv2 nl"; do set -- $x; svc $1 $2 plain 0.0.0.0 8080; svc $1 $2 udp 0.0.0.0 5300; svc $1 $2 pp 127.0.0.1 9443; done
svc lsrv de udp 10.0.2.2 5999
sleep 1
fwd(){ P forwards "$1" | J "d.get('id') or d.get('error')"; }
hides(){ $C $U/api/forwards | J "[f for f in d if f['id']==$1][0].get('hides_ip','')"; }
seen(){ for _ in $(seq 1 20); do [ -z "$(hides $1)" ] && return; sleep 1; done; }

echo "### 1. as before: the exit sees the tunnel address"
A=$(fwd '{"ports":"8080","proto":"tcp","exit":"de"}'); D=$(fwd '{"ports":"5300","proto":"udp","exit":"de"}')
r=$(ask tcp 203.0.113.7 8080); ok "$([[ $r == "de 10.77.1."* ]] && echo 1)" "tunnel address ($r)"
r=$(fwd '{"ports":"8081","to":8080,"proto":"tcp","exit":"de","client_ip":"preserve"}')
ok "$([[ $r == *"real-ip on"* ]] && echo 1)" "refused while the exit does not allow it ($r)"
r=$(fwd '{"ports":"8081","to":8080,"proto":"both","exit":"de","client_ip":"proxy_v2"}'); ok "$([[ $r == *TCP* ]] && echo 1)" "PROXY needs TCP ($r)"

echo "### 2. a forged source without permission"
# (the same packet gets through in part 3, once it is allowed)
# the entry itself, by hand: a packet with any other source must not get through
ip -n lcli addr add 198.51.100.9/32 dev lo
dev=$(ip -n lcli -4 -br route get 10.77.1.1 2>/dev/null | grep -o 'dev [^ ]*' | cut -d' ' -f2)
forge(){ # forge SRC: is it seen by the exit's service?
  for t in fastlane_entry fastlane_steady; do ip netns exec lcli nft insert rule ip $t post ip saddr "$1" accept; done # not hidden
  ip netns exec lsrv timeout 9 python3 -c "
import socket;s=socket.socket(type=socket.SOCK_DGRAM);s.bind(('10.77.1.1',6000));s.settimeout(2.5)
try: print(s.recvfrom(99)[1][0])
except Exception: print('nothing')" > $T/forge & local p=$!; sleep 1
  ip netns exec lcli python3 -c "
import socket;s=socket.socket(type=socket.SOCK_DGRAM);s.setsockopt(0,15,1);s.bind(('$1',0));s.setsockopt(1,25,b'$dev');s.sendto(b'x',('10.77.1.1',6000))"
  wait $p; cat $T/forge; }
is "$(forge 198.51.100.9)" nothing "public source, not allowed: dropped"

echo "### 3. allowed on the exits: preserve"
for x in "lsrv exit" "lsrv2 exit2"; do set -- $x; ip netns exec $1 $BIN real-ip on -y -c $T/$2.json | strip | grep -c saved; done
pkill -HUP -f "run -c $T/exit"; sleep 3
for _ in $(seq 1 60); do [ "$(ups)" = 2 ] && break; sleep 1; done
pin sayeh # so that no switch falls into a check
for _ in $(seq 1 10); do r=$(P forwards/update "{\"id\":$A,\"ports\":\"8080\",\"proto\":\"tcp\",\"exit\":\"de\",\"client_ip\":\"preserve\"}"); [[ $r == *error* ]] || break; sleep 1; done; echo "  $r"
P forwards/update "{\"id\":$D,\"ports\":\"5300\",\"proto\":\"udp\",\"exit\":\"de\",\"client_ip\":\"preserve\"}" >/dev/null; seen $A; seen $D
is "$(ask tcp 203.0.113.7 8080)" "de 203.0.113.7 own" "TCP: the client's address and port"
is "$(ask tcp 203.0.113.8 8080)" "de 203.0.113.8 own" "another client"
is "$(ask tcp 203.0.113.7 8080 big)" "de 203.0.113.7 own x3000000" "3 MB come back"
is "$(ask udp 203.0.113.7 5300)" "de 203.0.113.7 own" "UDP, a service on every address"
# the carrier of 10.77.1.1 is not the one in use: wait until it is back too
for _ in $(seq 1 40); do ip netns exec lcli timeout 2 bash -c "echo > /dev/tcp/10.77.1.1/8080" 2>/dev/null && break; sleep 1; done
r=$(ip netns exec lcli python3 -c "
import socket;s=socket.create_connection(('10.77.1.1',8080),3);s.send(b'hi');print(s.recv(99).decode())"); ok "$([[ $r == "de 10.77.1."* ]] && echo 1)" "the entry's own connections as before ($r)"
for _ in 1 2 3 4 5; do r=$(forge 198.51.100.9); [ "$r" = nothing ] || break; done; is "$r" 198.51.100.9 "public source, allowed now"
ip -n lcli addr add 10.5.5.5/32 dev lo; is "$(forge 10.5.5.5)" nothing "private source: dropped"
ip -n lcli addr add 10.0.2.2/32 dev lo; is "$(forge 10.0.2.2)" nothing "the exit's own address as source: dropped"; ip -n lcli addr del 10.0.2.2/32 dev lo
# to somewhere behind the exit instead of the exit itself
ip netns exec lmid timeout 4 python3 -c "
import socket;s=socket.socket(type=socket.SOCK_DGRAM);s.bind(('10.0.2.1',6001));s.settimeout(3)
try: print(s.recvfrom(99)[1][0])
except Exception: print('nothing')" > $T/fw & w=$!; sleep 1
ip -n lcli route add 10.0.2.1/32 dev "$dev"
ip netns exec lcli python3 -c "
import socket;s=socket.socket(type=socket.SOCK_DGRAM);s.bind(('198.51.100.9',0));s.sendto(b'x',('10.0.2.1',6001))"
wait $w; ip -n lcli route del 10.0.2.1/32; is "$(cat $T/fw)" nothing "a public source cannot go on to the internet through the exit"

echo "### 4. limits and statistics with real addresses"
P forwards/plan "{\"id\":$A,\"plan\":{\"max_ips\":1}}" >/dev/null; sleep 1
is "$(ask tcp 203.0.113.7 8080)" "de 203.0.113.7 own" "one address allowed: the first gets in"
is "$(ask tcp 203.0.113.8 8080)" "none TimeoutError" "the second does not"
ok "$($C "$U/api/forwards/clients?id=$A" | grep -c 203.0.113.7)" "the client list has the address"
P forwards/plan "{\"id\":$A,\"plan\":null}" >/dev/null
P forwards/update "{\"id\":$A,\"ports\":\"8080\",\"proto\":\"tcp\",\"exit\":\"de\",\"client_ip\":\"preserve\",\"allow_from\":[\"203.0.113.8\"]}" >/dev/null; sleep 1
is "$(ask tcp 203.0.113.8 8080)" "de 203.0.113.8 own" "allowed network: gets in"
is "$(ask tcp 203.0.113.7 8080)" "none TimeoutError" "outside of it: does not"
P forwards/update "{\"id\":$A,\"ports\":\"8080\",\"proto\":\"tcp\",\"exit\":\"de\",\"client_ip\":\"preserve\"}" >/dev/null

echo "### 5. PROXY protocol v2"
B=$(fwd '{"ports":"9443","proto":"tcp","exit":"de","client_ip":"proxy_v2"}'); seen $B
is "$(ask tcp 203.0.113.7 9443)" "de 203.0.113.7 to 9443 own" "the header names the client; the service is on 127.0.0.1"
is "$(ask tcp 203.0.113.8 9443 big)" "de 203.0.113.8 to 9443 own x3000000" "3 MB come back"
r=$(fwd '{"ports":"9444","to":22,"proto":"tcp","exit":"de","client_ip":"proxy_v2"}'); ok "$([[ $r == *"port 22"* ]] && echo 1)" "SSH of the exit does not get a header ($r)"
port=$(ip netns exec lsrv nft list table ip fastlane_real | grep -o 'dnat to [0-9.]*:[0-9]*' | head -1 | cut -d: -f2)
r=$(ip netns exec lsrv ss -Hltn "src 10.77.1.1:$port" | grep -c LISTEN; ip netns exec lcli python3 -c "
import socket
try:
    s=socket.create_connection(('10.77.1.1',$port),3); s.send(b'hi'); print('got',s.recv(99))
except ConnectionError: print('reset')
except OSError as e: print(type(e).__name__)")
is "$(echo $r)" "1 reset" "the listener does not serve who comes to it directly"

echo "### 6. pool: failover and sticky with real addresses"
Q='"ports":"9445","to":9443,"proto":"tcp","check":"tcp","check_every":1,"client_ip":"proxy_v2","members":[{"exit":"de"},{"exit":"nl","priority":1}]'
L=$(fwd "{\"mode\":\"failover\",$Q}"); for _ in $(seq 1 15); do [[ $(ask tcp 203.0.113.7 9445) == de* ]] && break; sleep 1; done
is "$(ask tcp 203.0.113.7 9445)" "de 203.0.113.7 to 9443 own" "on de"
pkill -f 'fl-e2e-svc de pp'
for _ in $(seq 1 20); do [[ $(ask tcp 203.0.113.7 9445) == nl* ]] && break; sleep 1; done
is "$(ask tcp 203.0.113.7 9445)" "nl 203.0.113.7 to 9443 own" "service on de stopped: nl"
svc lsrv de pp 127.0.0.1 9443
P forwards/update "{\"id\":$L,\"mode\":\"sticky\",\"ports\":\"9445\",\"to\":8080,\"proto\":\"tcp\",\"client_ip\":\"preserve\",\"members\":[{\"exit\":\"de\"},{\"exit\":\"nl\"}]}" >/dev/null; sleep 3
r=$(for _ in 1 2 3 4 5 6; do ask tcp 203.0.113.7 9445; done | sort -u); ok "$([ "$(wc -l <<< "$r")" = 1 ] && [[ $r == *"203.0.113.7 own" ]] && echo 1)" "sticky: always the same exit ($r)"

echo "### 7. the exit restarts, and then takes it back"
kill -9 $X1; pkill -f "exit.json"; pkill -f lightway-server; pkill -x khaymali; sleep 1
ip netns exec lsrv $BIN run -c $T/exit.json >> $T/exit.log 2>&1 &
t0=$(date +%s); for _ in $(seq 1 60); do [ "$(ask tcp 203.0.113.7 9443)" = "de 203.0.113.7 to 9443 own" ] && break; sleep 1; done
is "$(ask tcp 203.0.113.7 8080)" "de 203.0.113.7 own" "after a crash and $(( $(date +%s)-t0 ))s"

echo "### 8. every carrier"
for c in $WANT; do
  pin $c || { ok 0 "$c: not active"; continue; }
  [ $c = lightway ] || seen $A; sleep 0.5; r=$(ask tcp 203.0.113.7 8080); u=$(ask udp 203.0.113.8 5300); p=$(ask tcp 203.0.113.7 9443)
  if [ $c = lightway ]; then ok "$([[ $r == "de 10.178."* && $p == none* ]] && [[ $(hides $A) == lightway* ]] && echo 1)" "$c: hides the address, says so, and closes the PROXY port ($r)"
  else is "$r|$u|$p" "de 203.0.113.7 own|de 203.0.113.8 own|de 203.0.113.7 to 9443 own" "$c"; fi
done
pin fastlane
ip netns exec lsrv $BIN real-ip off -c $T/exit.json >/dev/null; pkill -HUP -f "run -c $T/exit.json"; sleep 12
for _ in $(seq 1 30); do r=$(ask tcp 203.0.113.7 8080); [[ $r == "de 10.77"* ]] && [ "$(hides $A)" = off ] && break; sleep 1; done
ok "$([[ $r == "de 10.77"* ]] && [ "$(hides $A)" = off ] && echo 1)" "taken back: works on with the tunnel address, and says why ($r, $(hides $A))"
is "$(ask tcp 203.0.113.7 9443)" "none TimeoutError" "the PROXY port is closed"
is "$(ip netns exec lsrv ip rule | grep -c 'lookup 77')$(ip netns exec lsrv nft list table ip fastlane_real | grep -c redirect)" 00 "rules and routes are gone"
pkill -f "exit.json"; sleep 2; is "$(ip netns exec lsrv nft list tables | grep -c fastlane_real)" 0 "no table after a stop"

echo; echo "passed $pass, failed $fail"
[ $fail = 0 ] || { echo "--- entry"; strip < $T/entry.log | tail -25; echo "--- exit"; strip < $T/exit.log | tail -25; cat $T/svc.log | tail; exit 1; }
