#!/bin/bash
# Protocols without ports through a forward: ping, GRE, ESP, AH, one by number, and
# the choice for L2TP over IPsec. Small programs in Python make the packets, so
# most of it needs no module of the kernel; a real GRE tunnel and real ESP follow
# where the kernel has them (PART=kernel runs only those, 77 = it has neither).
#   lusr = clients on the internet, lcli = Iran (entry), lmid = the internet, lsrv = exit "de", lsrv2 = exit "nl"
set -u
cd "$(dirname "$0")/.." || exit
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d); PART=${PART:-main}
NS="lusr lcli lmid lsrv lsrv2"
cleanup(){ pkill -x fastlane 2>/dev/null; sleep 0.5; pkill -f fl-e2e-raw 2>/dev/null; for n in $NS; do ip netns del $n 2>/dev/null; done; }
cleanup; trap cleanup EXIT
if [ "$PART" = kernel ]; then
  modprobe -q ip_gre; modprobe -q esp4
  ip link add flgre type gre local 192.0.2.1 remote 192.0.2.2 2>/dev/null && GRE=1; ip link del flgre 2>/dev/null
  K="enc cbc(aes) 0x00112233445566778899aabbccddeeff auth hmac(sha256) 0x00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"
  ip xfrm state add src 192.0.2.1 dst 192.0.2.2 proto esp spi 0x9 mode tunnel $K 2>/dev/null && ESP=1 && ip xfrm state del src 192.0.2.1 dst 192.0.2.2 proto esp spi 0x9
  [ -n "${GRE:-}${ESP:-}" ] || { echo "SKIP: this kernel has no GRE and no ESP"; exit 77; }
fi
for n in $NS; do ip netns add $n; ip netns exec $n ip link set lo up; done
link(){ ip link add $1 type veth peer name $2; ip link set $1 netns $3; ip link set $2 netns lmid; ip -n $3 link set $1 up; ip -n lmid link set $2 up; }
link c0 m0 lcli; link s0 m1 lsrv; link s2 m2 lsrv2; link u0 m3 lusr
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli route add default via 10.0.1.1; ip -n lmid addr add 10.0.1.1/24 dev m0
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv route add default via 10.0.2.1; ip -n lmid addr add 10.0.2.1/24 dev m1
ip -n lsrv2 addr add 10.0.3.2/24 dev s2; ip -n lsrv2 route add default via 10.0.3.1; ip -n lmid addr add 10.0.3.1/24 dev m2
for i in 7 8 200; do ip -n lusr addr add 203.0.113.$i/24 dev u0; done; ip -n lusr route add default via 203.0.113.1; ip -n lmid addr add 203.0.113.1/24 dev m3
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
pass=0; fail=0
ok(){ if [ $# -ge 2 ] && [ "$1" = 1 ]; then echo "  ✔ $2"; pass=$((pass+1)); else echo "  ✘ ${2:-$1}"; fail=$((fail+1)); fi; }
is(){ ok "$([ "$1" = "$2" ] && echo 1)" "$3 ($1)"; }

cat > $T/raw.py <<'P'
# raw.py TAG serve NAME PROTO...   answers each packet with "NAME SOURCE" and writes it down
# raw.py TAG ask PROTO SRC DST [SECONDS]   sends every 0.3 s, prints the last answer
import select,socket,struct,sys,time
def head(p,n=0): # what the kernel expects at the start of such a packet
    return {47:struct.pack('>HH',0,0x88b5),50:struct.pack('>II',0x1234,n),51:struct.pack('>BBHII',59,1,0,7,n)}.get(p,b'\0'*8)
def body(b): return b[(b[0]&15)*4:]
if sys.argv[2]=='serve':
    ss={}
    for p in map(int,sys.argv[4:]): ss[socket.socket(socket.AF_INET,socket.SOCK_RAW,p)]=p
    while 1:
        for s in select.select(list(ss),[],[])[0]:
            b,(ip,_)=s.recvfrom(3000); p=ss[s]
            if b'ask' not in b: continue
            print(sys.argv[3],p,ip,flush=True)
            o=socket.socket(socket.AF_INET,socket.SOCK_RAW,p); o.bind((socket.inet_ntoa(b[16:20]),0)) # as VPN servers do
            o.sendto(head(p)+('%s %s'%(sys.argv[3],ip)).encode(),(ip,0)); o.close()
p,src,dst=int(sys.argv[3]),sys.argv[4],sys.argv[5]; secs=float(sys.argv[6]) if len(sys.argv)>6 else 3
s=socket.socket(socket.AF_INET,socket.SOCK_RAW,p); s.bind((src,0)); s.settimeout(0.3); last='none'; n=0; end=time.time()+secs
while time.time()<end:
    n+=1; s.sendto(head(p,n)+b'ask '+b'.'*40,(dst,0))
    try:
        while 1:
            b,a=s.recvfrom(3000)
            if a[0]==dst and b'ask' not in b: last=body(b)[len(head(p)):].decode()
            if len(sys.argv)<=6: print(last); sys.exit()
    except socket.timeout: pass
print(last)
P
cat > $T/udp.py <<'P'
# udp.py TAG serve NAME PORT...  |  udp.py TAG ask SRC DST PORT
import select,socket,sys
if sys.argv[2]=='serve':
    ss=[]
    for p in sys.argv[4:]: s=socket.socket(type=socket.SOCK_DGRAM); s.bind(('0.0.0.0',int(p))); ss.append(s)
    while 1:
        for s in select.select(ss,[],[])[0]: b,a=s.recvfrom(3000); s.sendto(('%s %s'%(sys.argv[3],a[0])).encode(),a)
if len(sys.argv)>6: # never pauses, prints the last answer
    import time
    s=socket.socket(type=socket.SOCK_DGRAM); s.bind((sys.argv[3],0)); s.settimeout(0.3); last='none'; end=time.time()+float(sys.argv[6])
    while time.time()<end:
        s.sendto(b'x',(sys.argv[4],int(sys.argv[5])))
        try: last=s.recvfrom(99)[0].decode()
        except Exception: pass
        time.sleep(0.2)
    print(last); sys.exit()
s=socket.socket(type=socket.SOCK_DGRAM); s.bind((sys.argv[3],0)); s.settimeout(3); s.sendto(b'x',(sys.argv[4],int(sys.argv[5])))
try: print(s.recvfrom(99)[0].decode())
except Exception: print('none')
P
ask(){ ip netns exec lusr python3 $T/raw.py fl-e2e-raw ask "$1" "$2" 10.0.1.2 ${3:-}; }
askudp(){ ip netns exec lusr python3 $T/udp.py fl-e2e-raw ask "$1" 10.0.1.2 "$2" ${3:-}; }

echo "### setup"
names=$(grep -o '{Name: "[^"]*"' internal/config/catalog.go | cut -d'"' -f2)
SEL=$(for w in fastlane sayeh; do echo "$names" | grep -nx "$w" | cut -d: -f1; done | paste -sd,)
printf '1\n10.0.2.2\n1\n%s\ny\ns0\nentry\nn\n' "$SEL" | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz1.out 2>&1
printf '1\n10.0.3.2\n2\n1\n\ny\ns2\nentry\nn\n' | ip netns exec lsrv2 $BIN setup -c $T/exit2.json > $T/wiz2.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz1.out | head -1); INV2=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz2.out | head -1)
[ -n "$INV" ] && [ -n "$INV2" ] || { strip < $T/wiz1.out | tail; strip < $T/wiz2.out | tail; exit 1; }
for x in "lsrv exit" "lsrv2 exit2"; do set -- $x
  ip netns exec $1 $BIN real-ip on -y -c $T/$2.json > /dev/null
  ip netns exec $1 $BIN run -c $T/$2.json > $T/$2.log 2>&1 &
done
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
is "$(ups)" 2 "both exits work"
live(){ $C $U/api/overview | J "sum(1 for e in d['exits'] if any(c.get('up') for c in e.get('carriers') or []))"; }
fwd(){ P forwards "$1" | J "d.get('id') or d.get('error')"; }
# with the client's own address: a slow exit may not have answered yet
own(){ for _ in $(seq 1 15); do r=$(fwd "$1"); [[ $r =~ ^[0-9]+$ ]] && break; sleep 1; done; echo "$r"; }
hides(){ $C $U/api/forwards | J "[f for f in d if f['id']==$1][0].get('hides_ip','')"; }
seen(){ for _ in $(seq 1 25); do [ -z "$(hides $1)" ] && return; sleep 1; done; }
del(){ P forwards/remove "{\"id\":$1}" > /dev/null; }
bye(){
  echo; echo "passed $pass, failed $fail"
  [ $fail = 0 ] && exit 0
  echo "--- entry"; strip < $T/entry.log | tail -25; echo "--- exit"; strip < $T/exit.log | tail -15; ip netns exec lcli nft list table ip fastlane_fwd; tail $T/de.log $T/nl.log 2>/dev/null; exit 1; }
N='"allow_from":["203.0.113.0/25"],"accept_ip_protos":true,"exit":"de"'

if [ "$PART" = kernel ]; then
  R=$(own "{\"proto\":\"ip\",\"ip_protos\":[\"gre\",\"esp\"],\"client_ip\":\"preserve\",$N}"); seen "$R"
  peer=$($C $U/api/overview | J "[e['peer'] for e in d['exits'] if e['name']=='de'][0]")
  if [ -n "${GRE:-}" ]; then
    echo "### a real GRE tunnel from a client to the exit"
    ip -n lusr link add g1 type gre local 203.0.113.7 remote 10.0.1.2 ttl 64; ip -n lusr addr add 172.31.0.1/30 dev g1; ip -n lusr link set g1 up mtu 1200
    ip -n lsrv link add g1 type gre local "$peer" remote 203.0.113.7 ttl 64; ip -n lsrv addr add 172.31.0.2/30 dev g1; ip -n lsrv link set g1 up mtu 1200
    ok "$(ip netns exec lusr ping -c 5 -i 0.3 -W 2 -s 1100 172.31.0.2 | grep -q ' 0% packet loss' && echo 1)" "pings of 1100 bytes inside it"
  else echo "SKIP: this kernel has no GRE"; fi
  if [ -n "${ESP:-}" ]; then
    echo "### real ESP in tunnel mode, keys set by hand"
    # each side knows the other by the address that it sees
    ip -n lusr addr add 172.31.1.1/32 dev lo; ip -n lsrv addr add 172.31.1.2/32 dev lo
    ip -n lusr xfrm state add src 203.0.113.7 dst 10.0.1.2 proto esp spi 0x101 mode tunnel $K; ip -n lusr xfrm state add src 10.0.1.2 dst 203.0.113.7 proto esp spi 0x102 mode tunnel $K
    ip -n lsrv xfrm state add src 203.0.113.7 dst "$peer" proto esp spi 0x101 mode tunnel $K; ip -n lsrv xfrm state add src "$peer" dst 203.0.113.7 proto esp spi 0x102 mode tunnel $K
    ip -n lusr xfrm policy add src 172.31.1.1 dst 172.31.1.2 dir out tmpl src 203.0.113.7 dst 10.0.1.2 proto esp mode tunnel; ip -n lusr xfrm policy add src 172.31.1.2 dst 172.31.1.1 dir in tmpl src 10.0.1.2 dst 203.0.113.7 proto esp mode tunnel
    ip -n lsrv xfrm policy add src 172.31.1.2 dst 172.31.1.1 dir out tmpl src "$peer" dst 203.0.113.7 proto esp mode tunnel; ip -n lsrv xfrm policy add src 172.31.1.1 dst 172.31.1.2 dir in tmpl src 203.0.113.7 dst "$peer" proto esp mode tunnel
    ip -n lusr route add 172.31.1.2/32 via 203.0.113.1 src 172.31.1.1; ip -n lsrv route add 172.31.1.1/32 via 10.0.2.1 src 172.31.1.2
    ok "$(ip netns exec lusr ping -c 5 -i 0.3 -W 2 -s 1000 -I 172.31.1.1 172.31.1.2 | grep -q ' 0% packet loss' && echo 1)" "pings of 1000 bytes inside it"
  else echo "SKIP: this kernel has no ESP"; fi
  bye
fi

ip netns exec lsrv python3 $T/raw.py fl-e2e-raw serve de 47 50 51 115 > $T/de.log 2>&1 &
ip netns exec lsrv2 python3 $T/raw.py fl-e2e-raw serve nl 47 50 51 115 > $T/nl.log 2>&1 &
ip netns exec lsrv python3 $T/udp.py fl-e2e-raw serve de 500 1701 4500 & ip netns exec lsrv2 python3 $T/udp.py fl-e2e-raw serve nl 500 1701 4500 &
sleep 1

echo "### 1. what is refused"
has(){ ok "$([[ $1 == *"$2"* ]] && echo 1)" "$3 ($1)"; }
has "$(fwd '{"proto":"ip","ip_protos":["gre"],"exit":"de","allow_from":["203.0.113.0/25"]}')" "accept the warning" "without accepting the warning"
has "$(fwd '{"proto":"ip","ip_protos":["gre"],"exit":"de","accept_ip_protos":true}')" "networks that you name" "without the clients' networks"
has "$(fwd '{"proto":"ip","ip_protos":["gre"],"exit":"de","accept_ip_protos":true,"allow_from":["0.0.0.0/0"]}')" "too large" "for everyone"
has "$(fwd "{\"proto\":\"ip\",\"ip_protos\":[\"89\"],$N}")" "cannot be forwarded" "a protocol that is not on the list"
for p in 22 7777 2244; do has "$(fwd "{\"proto\":\"udp\",\"ports\":\"$p\",\"ip_protos\":[\"esp\"],$N}")" "used by FastLane" "port $p next to ESP"; done
is "$($C $U/api/forwards | J 'len(d)')" 0 "nothing was made"

echo "### 2. GRE, ESP, AH and L2TPv3 with the tunnel's address"
is "$(ask 50 203.0.113.7)" none "nothing before"
A=$(fwd "{\"proto\":\"ip\",\"ip_protos\":[\"gre\",\"50\",\"ah\",\"115\"],$N}")
is "$($C $U/api/forwards | J "d[0]['name']")" gre+esp+ah+l2tpv3 "its name"
for p in 47 50 51 115; do r=$(ask $p 203.0.113.7); ok "$([[ $r == "de 10.77.1."* ]] && echo 1)" "protocol $p ($r)"; done
is "$(ask 50 203.0.113.200)" none "a client of another network"
is "$(grep -c 203.0.113.200 $T/de.log)" 0 "nothing of it reached the exit"
r=$($C "$U/api/forwards/clients?id=$A" | J "[c['ip'] for c in d['clients'] if c['conns']]"); is "$r" "['203.0.113.7']" "the client is listed"
for _ in $(seq 1 10); do r=$($C $U/api/forwards | J "d[0]['rx']>0 and d[0]['tx']>0"); [ "$r" = True ] && break; sleep 1; done; is "$r" True "counted"
ask 50 203.0.113.7 6 > $T/a & W=$!; sleep 2; del "$A"; sleep 2; n0=$(wc -l < $T/de.log); wait $W; is "$(($(wc -l < $T/de.log)-n0))" 0 "removed: a client that never stops sending is cut off too"
is "$(ask 50 203.0.113.8)" none "and a new one gets nothing"

echo "### 3. with the client's own address: two clients at once"
A=$(own "{\"proto\":\"ip\",\"ip_protos\":[\"gre\",\"esp\"],\"client_ip\":\"preserve\",$N}"); seen "$A"
for p in 47 50; do
  ask $p 203.0.113.7 4 > $T/a & W=$!; ask $p 203.0.113.8 4 > $T/b; wait $W
  is "$(cat $T/a), $(cat $T/b)" "de 203.0.113.7, de 203.0.113.8" "protocol $p"
done
has "$(fwd "{\"proto\":\"ip\",\"ip_protos\":[\"gre\"],\"exit\":\"nl\",\"allow_from\":[\"203.0.113.8/32\"],\"accept_ip_protos\":true}")" "already forwarded" "the same clients cannot be sent to two places"

echo "### 4. the exit goes away: the VPN moves without a break in its packets"
P forwards/update "{\"id\":$A,\"proto\":\"ip\",\"ip_protos\":[\"gre\",\"esp\"],\"client_ip\":\"preserve\",\"allow_from\":[\"203.0.113.0/25\"],\"exit\":\"de\",\"backups\":[\"nl\"]}" | grep -o error
B=$(fwd '{"ports":"4500","proto":"udp","exit":"de","backups":["nl"]}')
ask 50 203.0.113.7 40 > $T/a & W=$!; askudp 203.0.113.7 4500 40 > $T/b & W2=$!; sleep 3
is "$(askudp 203.0.113.8 4500 | cut -c1-9)" "de 10.77." "UDP before"; pkill -f "run -c $T/exit.json"; wait $W $W2
r=$(cat $T/b); ok "$([[ $r == "nl 10.77.2."* ]] && echo 1)" "a UDP client that never pauses ($r)"; del "$B"
is "$(cat $T/a)" "nl 203.0.113.7" "on the other exit"
ok "$(grep -q 'connections follow the new rules' $T/entry.log && echo 1)" "the entry's log says so"
ip netns exec lsrv $BIN run -c $T/exit.json >> $T/exit.log 2>&1 &
for _ in $(seq 1 60); do [ "$(live)" = 2 ] && break; sleep 1; done; is "$(live)" 2 "both exits work again"
del "$A"

echo "### 5. ping"
ttl(){ ip netns exec lusr ping -c 1 -W 2 -I $1 10.0.1.2 | grep -o 'ttl=[0-9]*'; }
B=$(ttl 203.0.113.7); A=$(fwd "{\"proto\":\"ip\",\"ip_protos\":[\"icmp\"],\"allow_from\":[\"203.0.113.0/25\",\"10.0.0.0/8\"],\"accept_ip_protos\":true,\"exit\":\"de\"}")
ip netns exec lsrv nft -f - <<'R'
table ip pings { counter n {}
 chain i { type filter hook input priority 0; iifname "fs*" icmp type echo-request counter name n
 }
}
R
n(){ ip netns exec lsrv nft list counter ip pings n | grep -o 'packets [0-9]*'; }
n0=$(n); for _ in $(seq 1 10); do r=$(ttl 203.0.113.7); [ -n "$r" ] && [ "$r" != "$B" ] && break; sleep 1; done; n1=$(n) # the tunnel has just come back
ok "$([ "$r" != "$B" ] && [ -n "$r" ] && echo 1)" "answered from one step further away ($B before, $r now)"; ok "$([ "$n0" != "$n1" ] && echo 1)" "the exit got it ($n1)"
n0=$(n); is "$(ttl 203.0.113.200)" "$B" "another network: this server answers, as before"
r=$(ip netns exec lsrv ping -c 2 -i 0.3 -W 2 10.0.1.2 | grep -o '[0-9]* received'); is "$r, $([ "$n0" = "$(n)" ] && echo same)" "2 received, same" "an exit's own packets are not sent back to it"
del "$A"

echo "### 6. L2TP over IPsec"
A=$(own "{\"proto\":\"l2tp-ipsec\",\"client_ip\":\"preserve\",$N}"); seen "$A"
is "$($C $U/api/forwards | J "d[0]['name']")" "500,1701,4500+esp" "its name"
for p in 500 1701 4500; do is "$(askudp 203.0.113.7 $p)" "de 203.0.113.7" "UDP $p"; done
is "$(ask 50 203.0.113.7)" "de 203.0.113.7" ESP
is "$(askudp 203.0.113.200 500), $(ask 50 203.0.113.200)" "none, none" "another network"
is "$(ask 47 203.0.113.7)" none "GRE is not part of it"
ok "$($C $U/api/audit | grep -q forwards && echo 1)" "the panel's audit log has it"
bye
