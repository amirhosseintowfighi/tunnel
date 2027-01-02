#!/bin/bash
# IPv6 clients: through the entry's port, the tunnel (which carries IPv4 only) and
# the exit to the service.
#   lu4 = a client with IPv4 only, lu6 = one with IPv6 only, lcli = Iran (entry), lmid = the internet,
#   lsrv = exit "de" with every carrier, lsrv2 = exit "nl"
# Needs a kernel with IPv6 and sit; without them it ends with 77. To run it on
# PART=main or PART=carriers runs a half of it. Such a machine: go build -o bin/fastlane ./cmd/fastlane && sudo bash test/iso.sh test/e2e_ipv6.sh
set -u
cd "$(dirname "$0")/.." || exit
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
[ -d /proc/sys/net/ipv6 ] || { echo "SKIP: this kernel has no IPv6"; exit 77; }
ip link add flcheck6 type sit local 192.0.2.1 remote 192.0.2.2 2>/dev/null || { echo "SKIP: this kernel has no sit (IPv6 in IPv4) links"; exit 77; }
ip link del flcheck6
NS="lu4 lu6 lcli lmid lsrv lsrv2"
cleanup(){ pkill -x fastlane 2>/dev/null; sleep 0.5; pkill -f fl-e2e-svc 2>/dev/null; pkill -f 'lightway-(server|client)' 2>/dev/null; pkill -x khaymali 2>/dev/null; for n in $NS; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
cleanup; trap cleanup EXIT
for n in $NS; do ip netns add $n; ip netns exec $n sysctl -qw net.ipv6.conf.all.disable_ipv6=0 net.ipv6.conf.default.disable_ipv6=0 net.ipv6.conf.default.accept_dad=0; ip -n $n link set lo up; done
link(){ ip link add $1 type veth peer name $2; ip link set $1 netns $3; ip link set $2 netns lmid; ip -n $3 link set $1 up; ip -n lmid link set $2 up; }
link c0 m0 lcli; link s0 m1 lsrv; link s2 m2 lsrv2; link u0 m3 lu4; link u6 m4 lu6
v4(){ ip -n $1 addr add $3.$4/24 dev $2; ip -n lmid addr add $3.1/24 dev $5; ip -n $1 route add default via $3.1; }
v6(){ ip -n $1 addr add $3::$4/64 dev $2 nodad; ip -n lmid addr add $3::1/64 dev $5 nodad; ip -n $1 -6 route add default via $3::1; }
v4 lcli c0 10.0.1 2 m0; v4 lsrv s0 10.0.2 2 m1; v4 lsrv2 s2 10.0.3 2 m2; v4 lu4 u0 203.0.113 7 m3
v6 lcli c0 2001:db8:1 2 m0; v6 lsrv s0 2001:db8:2 2 m1; v6 lsrv2 s2 2001:db8:3 2 m2; v6 lu6 u6 2001:db8:7 7 m4
ip -n lu6 addr add 2001:db8:7::8/64 dev u6 nodad; ip -n lu6 addr add 2001:db8:7:1::9/128 dev u6 nodad; ip -n lmid -6 route add 2001:db8:7:1::/64 via 2001:db8:7::7
ip -n lmid addr add 2001:db8:9::1/128 dev lo nodad
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1 net.ipv6.conf.all.forwarding=1
# as many servers have it: IPv6 is off for new interfaces of the exit
ip netns exec lsrv sysctl -qw net.ipv6.conf.default.disable_ipv6=1
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
pass=0; fail=0
ok(){ if [ $# -ge 2 ] && [ "$1" = 1 ]; then echo "  ✔ $2"; pass=$((pass+1)); else echo "  ✘ ${2:-$1}"; fail=$((fail+1)); fi; }
is(){ ok "$([ "$1" = "$2" ] && echo 1)" "$3 ($1)"; }

cat > $T/svc.py <<'P'
# svc.py NAME plain|pp|udp ADDR PORT: answers "NAME IP PORT", what it sees of the client
import socket,struct,sys,threading
name,mode,addr,port=sys.argv[2],sys.argv[3],sys.argv[4],int(sys.argv[5])
fam=socket.AF_INET6 if ':' in addr else socket.AF_INET
show=lambda ip: ip[7:] if ip.startswith('::ffff:') else ip
def full(c,n):
    b=b''
    while len(b)<n:
        x=c.recv(n-len(b))
        if not x: raise EOFError
        b+=x
    return b
def tcp(c,p):
    try:
        ip,pt=show(p[0]),p[1]
        if mode=='pp':
            c.settimeout(3); h=full(c,16); assert h[:12]==bytes.fromhex('0d0a0d0a000d0a515549540a')
            a=full(c,struct.unpack('>H',h[14:])[0]); k={0x11:(socket.AF_INET,4),0x21:(socket.AF_INET6,16)}[h[13]]
            ip=socket.inet_ntop(k[0],a[:k[1]]); pt,dp=struct.unpack('>HH',a[2*k[1]:2*k[1]+4]); ip+=' to '+str(dp)
        q=c.recv(100); c.sendall(('%s %s %s'%(name,ip,pt)).encode()+(b' '+q if q!=b'big' else b' '+b'x'*3000000)); c.shutdown(1)
        while c.recv(1000): pass
    except Exception as e: print(e,flush=True)
    finally: c.close()
if mode=='udp':
    s=socket.socket(fam,socket.SOCK_DGRAM); s.bind((addr,port))
    while 1:
        q,p=s.recvfrom(4000); s.sendto(('%s %s %s '%(name,show(p[0]),p[1])).encode()+q,p)
s=socket.socket(fam); s.setsockopt(1,2,1); s.bind((addr,port)); s.listen(200)
while 1:
    c,p=s.accept(); threading.Thread(target=tcp,args=(c,p),daemon=True).start()
P
cat > $T/ask.py <<'P'
# ask.py tcp|udp FROM PORT [WORD|+SIZE]: connects to the entry, prints the answer and whether it names our own port
import socket,sys,time
k,src,port=sys.argv[1],sys.argv[2],int(sys.argv[3]); w=sys.argv[4] if len(sys.argv)>4 else 'hi'
w=b'y'*int(w[1:]) if w[0]=='+' else w.encode()
v6=':' in src; t=time.time()
s=socket.socket(socket.AF_INET6 if v6 else socket.AF_INET,socket.SOCK_STREAM if k=='tcp' else socket.SOCK_DGRAM); s.settimeout(6); s.bind((src,0))
try:
    s.connect(('2001:db8:1::2' if v6 else '10.0.1.2',port)); me=s.getsockname()[1]
    if w==b'hold': time.sleep(9)
    s.send(w); b=b''
    while 1:
        x=s.recv(65536); b+=x
        if k=='udp' or not x: break
except Exception as e: print('none',type(e).__name__); sys.exit()
f=b.decode().split(' ')
if f[-1][:3] in ('xxx','yyy'): f[-1]='%s%d'%(f[-1][0],len(f[-1]))
elif len(f)>3: f=f[:-1]
if w==b'big': open(sys.argv[0]+'.took','w').write('%.1f'%(time.time()-t))
print(' '.join('own' if x==str(me) else x for x in f))
P
svc(){ ip netns exec $1 python3 $T/svc.py fl-e2e-svc "$2" $3 $4 $5 >> $T/svc.log 2>&1 & }
a4(){ ip netns exec lu4 python3 $T/ask.py $1 203.0.113.7 "${@:2}"; }
a6(){ ip netns exec lu6 python3 $T/ask.py $1 2001:db8:7::7 "${@:2}"; }

echo "### setup"
PART=${PART:-all}; [ $PART = main ] && WANT=${WANT:-fastlane sayeh}
WANT=${WANT:-fastlane fastlane-dns fastlane-icmp sayeh sayeh-dns noise-dns noise-icmp web-tls lightway khaymali vxlan $(modprobe -q ip_gre && echo gre golden-gre) $(modprobe -q xfrm_interface && modprobe -q esp4 && echo ipsec-udp ipsec-esp)}
names=$(grep -o '{Name: "[^"]*"' internal/config/catalog.go | cut -d'"' -f2)
SEL=$(for w in $WANT; do echo "$names" | grep -nx "$w" | cut -d: -f1; done | paste -sd,)
printf '1\n10.0.2.2\n1\n%s\ny\n\n\n\n\n\n\n\n\ny\ns0\nentry\n10.0.1.2\nn\n' "$SEL" | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz1.out 2>&1
printf '1\n10.0.3.2\n2\n1\n\ny\ns2\nentry\nn\n' | ip netns exec lsrv2 $BIN setup -c $T/exit2.json > $T/wiz2.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz1.out | head -1); INV2=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz2.out | head -1)
[ -n "$INV" ] && [ -n "$INV2" ] || { strip < $T/wiz1.out | tail; strip < $T/wiz2.out | tail; exit 1; }
# how many questions setup asks depends on the carriers: this one may have gone by
python3 -c "
import json,sys;f=json.load(open(sys.argv[1]))
for c in f['server']['clients']: c['public_ip']='10.0.1.2'
json.dump(f,open(sys.argv[1],'w'))" $T/exit.json
ip netns exec lsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 &
X1=$!
ip netns exec lsrv2 $BIN run -c $T/exit2.json > $T/exit2.log 2>&1 &
sleep 2
printf '2\n%s\nde\ny\n1\n10.8.0.0/24\n1\ny\n1m\n10\ny\n0.0.0.0:2244\nn\nn\n' "$INV" | ip netns exec lcli $BIN setup -c $T/entry.json > $T/wiz-entry.out 2>&1
PASS=$(strip < $T/wiz-entry.out | grep -o 'password [0-9a-f]\{16\}' | awk '{print $2}')
[ -n "$PASS" ] || { strip < $T/wiz-entry.out | tail -20; exit 1; }
ip netns exec lcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
E1=$!
U=https://10.0.1.2:2244
C="ip netns exec lcli curl -sk --max-time 12 -b $T/jar"
P(){ $C -H 'X-FastLane: 1' -H 'Content-Type: application/json' -d "$2" $U/api/$1; }
J(){ python3 -c "import json,sys;d=json.load(sys.stdin);print($1)"; }
for _ in $(seq 1 60); do grep -q 'ACTIVE carrier' $T/entry.log && break; sleep 1; done
$C -c $T/jar -o /dev/null -H 'X-FastLane: 1' -d "{\"user\":\"admin\",\"pass\":\"$PASS\"}" $U/api/login
P exits "{\"invite\":\"$INV2\",\"name\":\"nl\"}" > /dev/null
ups(){ $C $U/api/overview | J "sum(1 for e in d['exits'] if e.get('peer'))"; }
for _ in $(seq 1 60); do [ "$(ups)" = 2 ] && break; sleep 1; done
P exits/de/pin '{"carrier":"sayeh"}' > /dev/null # so that no switch falls into a check
for x in "lsrv de" "lsrv2 nl"; do set -- $x; svc $1 $2 plain :: 8080; svc $1 $2 udp :: 5300; svc $1 $2 pp 127.0.0.1 9443; done
svc lsrv de plain 0.0.0.0 8088; svc lmid web plain :: 80
fwd(){ P forwards "$1" | J "d.get('id') or d.get('error')"; }
upd(){ local r; for _ in $(seq 1 10); do r=$(P forwards/update "$1"); [[ $r == *error* ]] || return; sleep 1; done; echo "  $r"; }
get(){ $C $U/api/forwards | J "[f for f in d if f['id']==$1][0].get('$2','')"; }
table(){ ip netns exec lcli nft list tables | grep fastlane_fwd; }

echo "### 1. as before without IPv6"
fwd '{"ports":"8080","proto":"tcp","exit":"de"}' > /dev/null
r=$(a4 tcp 8080); ok "$([[ $r == "de 10.77.1."* ]] && echo 1)" "IPv4 works ($r)"
is "$(a6 tcp 8080 | cut -d' ' -f1)" none "the port does not answer on IPv6"
is "$(table)" "table ip fastlane_fwd" "the rules are for IPv4 only"
is "$(ip -n lcli -o link | grep -c fl6-)" 0 "no link for IPv6"

echo "### 2. one port, both families"
B=$(fwd '{"ports":"8081","to":8080,"proto":"tcp","exit":"de","listen":"dual"}'); D=$(fwd '{"ports":"5300","proto":"udp","exit":"de","listen":"dual"}')
for i in $(seq 1 40); do [ -z "$(get $B v6_why)$(get $D v6_why)" ] && break; sleep 1; done; echo "  ready after ${i}s"
r=$(a4 tcp 8081); ok "$([[ $r == "de 10.77.1."* ]] && echo 1)" "TCP over IPv4 ($r)"
r=$(a6 tcp 8081); ok "$([[ $r == "de fd66:6c61:7374::a4d:1"* ]] && echo 1)" "TCP over IPv6 ($r)"
is "$(a4 udp 5300 | cut -d' ' -f1)" de "UDP over IPv4"
is "$(a6 udp 5300 | cut -d' ' -f1)" de "UDP over IPv6"
is "$(a6 udp 5300 +1200 | cut -d' ' -f4)" y1200 "UDP over IPv6, 1200 bytes"
r0=$(get $B rx); is "$(a6 tcp 8081 big | cut -d' ' -f4)" x3000000 "3 MB over IPv6"
for _ in $(seq 1 12); do sleep 1; n=$(($(get $B rx)-r0)); [ $n -gt 3000000 ] && break; done; sleep 3; n=$(($(get $B rx)-r0)); ok "$([ $n -gt 3000000 ] && [ $n -lt 5000000 ] && echo 1)" "counted once ($n bytes)" # twice would be over 6 MB; some of it is sent again when the carrier changes
is "$(a6 tcp 8080 | cut -d' ' -f1)" none "the port for IPv4 stays closed for IPv6"
r=$($C "$U/api/forwards/clients?id=$B" | J "sorted(c['ip'] for c in d['clients'])"); is "$r" "['2001:db8:7::7', '203.0.113.7']" "both clients are listed"

if [ $PART != main ]; then
echo "### 3. through every carrier"
N=$(echo $WANT | wc -w)
cs(){ $C $U/api/overview | python3 -c "
import json,sys,ipaddress
for c in [e for e in json.load(sys.stdin)['exits'] if e['name']=='de'][0]['carriers']:
  if c['up']: print(c['name'],c['dev'],ipaddress.ip_address('fd66:6c61:7374::'+c['peer']))"; }
for _ in $(seq 1 60); do cs > $T/cs; [ "$(wc -l < $T/cs)" -ge "$N" ] && break; sleep 1; done
is "$(wc -l < $T/cs)" "$N" "carriers that work"
while read -r name dev a; do
  for _ in $(seq 1 15); do ip netns exec lcli ping -6 -n -c1 -W1 "$a" > /dev/null 2>&1 && break; sleep 1; done
  r=$(ip netns exec lcli ping -6 -n -c3 -i0.3 -W3 -s 1232 "$a" 2>&1 | grep -o '[0-9]* received'); is "$r" "3 received" "$name: full packets ($dev)"
  if [ -n "${DEBUG:-}" ] && [ "$r" != "3 received" ]; then for n in "lcli fl6-1" "lsrv fs6-"; do set -- $n; ip -n $1 -d -o link show dev "$2${dev#fl1}" | cut -c1-300; ip -n $1 -s -s link show dev "$2${dev#fl1}"; done; fi
done < $T/cs
fi
if [ $PART != carriers ]; then
echo "### 4. limits are shared by both"
upd "{\"id\":$B,\"ports\":\"8081\",\"to\":8080,\"proto\":\"tcp\",\"exit\":\"de\",\"listen\":\"dual\",\"plan\":{\"max_ips\":1}}"
is "$(a6 tcp 8081 | cut -d' ' -f1)" de "one address allowed: the first"
is "$(ip netns exec lu6 python3 $T/ask.py tcp 2001:db8:7::8 8081 | cut -d' ' -f1)" de "another one of the same /64 is the same client"
is "$(ip netns exec lu6 python3 $T/ask.py tcp 2001:db8:7:1::9 8081 | cut -d' ' -f1)" none "one of another /64 is refused"
upd "{\"id\":$B,\"ports\":\"8081\",\"to\":8080,\"proto\":\"tcp\",\"exit\":\"de\",\"listen\":\"dual\",\"plan\":{\"max_conns\":2}}"
sleep 1; a4 tcp 8081 hold > $T/h1 & h1=$!
a6 tcp 8081 hold > $T/h2 & h2=$!
sleep 3; is "$(a6 tcp 8081 | cut -d' ' -f1)" none "two connections allowed: one of each family, then no more"
wait $h1 $h2; is "$(cut -d' ' -f1 $T/h1 $T/h2 | paste -sd' ')" "de de" "the two go on"
upd "{\"id\":$B,\"ports\":\"8081\",\"to\":8080,\"proto\":\"tcp\",\"exit\":\"de\",\"listen\":\"dual\",\"plan\":{\"rate_mbit\":6}}"
a6 tcp 8081 big > /dev/null; s=$(cat $T/ask.py.took); ok "$(python3 -c "print(int(3<$s<7))")" "3 MB at 6 Mbit/s takes about 4 s ($s)"
upd "{\"id\":$B,\"ports\":\"8081\",\"to\":8080,\"proto\":\"tcp\",\"exit\":\"de\",\"listen\":\"dual\",\"allow_from\":[\"2001:db8:7:1::/64\"],\"plan\":{}}"
is "$(a6 tcp 8081 | cut -d' ' -f1) $(a4 tcp 8081 | cut -d' ' -f1) $(ip netns exec lu6 python3 $T/ask.py tcp 2001:db8:7:1::9 8081 | cut -d' ' -f1)" "none none de" "only from one IPv6 network"

echo "### 5. IPv6 only, and a service without IPv6"
G=$(fwd '{"ports":"8088","proto":"tcp","exit":"de","listen":"ipv6"}')
for i in $(seq 1 20); do [ -n "$(get $G v6_deaf)" ] && break; sleep 1; done
is "$(a4 tcp 8088 | cut -d' ' -f1)" none "closed for IPv4"
is "$(get $G v6_deaf)" "tcp 8088" "the panel says that the service does not listen on IPv6"

echo "### 6. the clients' own addresses"
for x in "lsrv exit" "lsrv2 exit2"; do set -- $x; ip netns exec $1 $BIN real-ip on -y -c $T/$2.json > /dev/null; done
pkill -HUP -f "run -c $T/exit"; sleep 3
for _ in $(seq 1 60); do [ "$(ups)" = 2 ] && break; sleep 1; done
upd "{\"id\":$B,\"ports\":\"8081\",\"to\":8080,\"proto\":\"tcp\",\"exit\":\"de\",\"listen\":\"dual\",\"client_ip\":\"preserve\",\"allow_from\":[],\"plan\":{}}"
upd "{\"id\":$D,\"ports\":\"5300\",\"proto\":\"udp\",\"exit\":\"de\",\"listen\":\"dual\",\"client_ip\":\"preserve\"}"
H=$(fwd '{"ports":"9443","proto":"tcp","exit":"de","listen":"dual","client_ip":"proxy_v2"}'); [[ $H =~ ^[0-9]+$ ]] || { sleep 5; H=$(fwd '{"ports":"9443","proto":"tcp","exit":"de","listen":"dual","client_ip":"proxy_v2"}'); }; echo "  port $H"
for i in $(seq 1 30); do [ "$(a6 tcp 8081)" = "de 2001:db8:7::7 own" ] && [ -z "$(get $H v6_why)$(get $H hides_ip)" ] && break; sleep 1; done
is "$(a6 tcp 8081)" "de 2001:db8:7::7 own" "TCP over IPv6"
is "$(a4 tcp 8081)" "de 203.0.113.7 own" "TCP over IPv4"
is "$(a6 udp 5300)" "de 2001:db8:7::7 own" "UDP over IPv6"
is "$(a6 tcp 9443)" "de 2001:db8:7::7 to 9443 own" "PROXY v2 over IPv6, to a service on 127.0.0.1"
is "$(a4 tcp 9443)" "de 203.0.113.7 to 9443 own" "PROXY v2 over IPv4"
is "$(a6 tcp 8081 big | cut -d' ' -f4)" x3000000 "3 MB with the client's address"

echo "### 7. a pool, and an exit that restarts"
Q=$(fwd '{"ports":"8090","to":8080,"proto":"tcp","listen":"dual","mode":"balance","members":[{"exit":"de"},{"exit":"nl"}]}')
r=""; for i in $(seq 1 30); do r="$r $(a6 tcp 8090 | cut -d' ' -f1)"; [[ $r == *de*nl* || $r == *nl*de* ]] && break; sleep 0.5; done
ok "$([[ $r == *de* && $r == *nl* ]] && echo 1)" "IPv6 clients of pool $Q reach both exits"
[[ $r == *de* && $r == *nl* ]] || echo "    answers: $r; why: $(get $Q v6_why); $($C $U/api/overview | head -c 3000)"
kill -9 $X1; sleep 1; ip netns exec lsrv $BIN run -c $T/exit.json >> $T/exit.log 2>&1 &
sleep 2; for i in $(seq 1 60); do [ "$(a6 tcp 8081)" = "de 2001:db8:7::7 own" ] && break; sleep 1; done
is "$(a6 tcp 8081)" "de 2001:db8:7::7 own" "after the exit was killed and started again"

echo "### 8. networks sent through the exit"
P exits/de/routing '{"sources":"10.8.0.0/24","dests":"2001:db8:9::/64"}' > $T/r; cat $T/r; echo
g(){ ip netns exec lcli python3 -c "
import socket;s=socket.socket(socket.AF_INET6);s.settimeout(3)
try: s.connect(('2001:db8:9::1',80));s.send(b'hi');print(s.recv(99).decode().split(' ')[1])
except Exception as e: print('none')"; }
for i in $(seq 1 40); do r=$(g); [ "$r" = 2001:db8:2::2 ] && break; sleep 1; done
is "$r" 2001:db8:2::2 "the website sees the exit's IPv6 address"
if [ -n "${DEBUG:-}" ]; then ip -n lcli -6 rule; ip -n lcli -6 route show table 101; ip netns exec lsrv nft list ruleset ip6; tail -20 $T/entry.log $T/exit.log; fi

fi
echo "### 9. the end"
kill $E1; S=$SECONDS
for _ in $(seq 1 100); do ip netns pids lcli | grep -qx "$E1" || break; sleep .2; done
ok "$(ip netns pids lcli | grep -qx "$E1" || echo 1)" "the entry has stopped, after $((SECONDS-S)) s"
is "$(ip -n lcli -o link | grep -c fl6-)" 0 "no link is left on the entry"
echo "passed $pass, failed $fail"
[ $fail = 0 ] || { tail -15 $T/entry.log; tail -8 $T/exit.log; cat $T/svc.log | tail -5; exit 1; }
