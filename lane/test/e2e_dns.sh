#!/bin/bash
# DNS failover: a record of an old configuration, the API reached through the exit
# because this country blocks it, a second FastLane that changes the record with an
# account of its own when the tunnels are down too, and the state after a restart.
#   lcli = Iran (entry), lmid = the internet with the APIs, lsrv = exit, lcl2 = another entry
set -u
cd "$(dirname "$0")/.." || exit
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
NS="lcli lmid lsrv lcl2"
cleanup(){ pkill -x fastlane 2>/dev/null; sleep 0.5; for n in $NS; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane /etc/netns/lcli /etc/netns/lsrv /etc/netns/lcl2; }
cleanup; trap cleanup EXIT
for n in $NS; do ip netns add $n; ip netns exec $n ip link set lo up; done
link(){ ip link add $1 type veth peer name $2; ip link set $1 netns $3; ip link set $2 netns lmid; ip -n $3 link set $1 up; ip -n lmid link set $2 up; }
link c0 m0 lcli; link s0 m1 lsrv; link d0 m2 lcl2
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli route add default via 10.0.1.1; ip -n lmid addr add 10.0.1.1/24 dev m0
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv route add default via 10.0.2.1; ip -n lmid addr add 10.0.2.1/24 dev m1
ip -n lcl2 addr add 10.0.3.2/24 dev d0; ip -n lcl2 route add default via 10.0.3.1; ip -n lmid addr add 10.0.3.1/24 dev m2
ip -n lmid addr add 203.0.113.53/32 dev lo
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
# the APIs, with a CA that only this test trusts; this country lets nobody reach them
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout $T/ca.key -out $T/ca.pem -days 2 -subj /CN=test-ca 2>/dev/null
openssl req -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout $T/k.pem -out $T/r.pem -subj /CN=api 2>/dev/null
openssl x509 -req -in $T/r.pem -CA $T/ca.pem -CAkey $T/ca.key -CAcreateserial -out $T/c.pem -days 2 -extfile <(echo subjectAltName=DNS:api.cloudflare.com,DNS:napi.arvancloud.ir) 2>/dev/null
for n in lcli lsrv lcl2; do mkdir -p /etc/netns/$n; printf '127.0.0.1 localhost\n203.0.113.53 api.cloudflare.com napi.arvancloud.ir\n' > /etc/netns/$n/hosts; done
export SSL_CERT_FILE=$T/ca.pem
unset HTTPS_PROXY HTTP_PROXY https_proxy http_proxy ALL_PROXY all_proxy
ip netns exec lmid python3 test/dns_api.py 203.0.113.53 $T/c.pem $T/k.pem $T/api.log &
ip netns exec lmid nft -f - <<'N'
table inet f { chain c { type filter hook input priority 0; ip saddr 10.0.1.2 ip daddr 203.0.113.53 tcp dport 443 counter drop; }; }
N
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
pass=0; fail=0
ok(){ if [ $# -ge 2 ] && [ "$1" = 1 ]; then echo "  ✔ $2"; pass=$((pass+1)); else echo "  ✘ ${2:-$1}"; fail=$((fail+1)); fi; }
is(){ ok "$([ "$1" = "$2" ] && echo 1)" "$3 ($1)"; }
has(){ ok "$([[ $1 == *"$2"* ]] && echo 1)" "$3 (${1:0:150})"; }

echo "### setup"
names=$(grep -o '{Name: "[^"]*"' internal/config/catalog.go | cut -d'"' -f2)
SEL=$(for w in fastlane sayeh; do echo "$names" | grep -nx "$w" | cut -d: -f1; done | paste -sd,)
printf '1\n10.0.2.2\n1\n%s\n\n\ny\ns0\nentry\nn\n' "$SEL" | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz1.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz1.out | head -1)
[ -n "$INV" ] || { strip < $T/wiz1.out | tail; exit 1; }
exitrun(){ ip netns exec lsrv $BIN run -c $T/exit.json >> $T/exit.log 2>&1 & }
exitrun; sleep 1
printf '2\n%s\nde\ny\n1\n10.8.0.0/24\n1\ny\n1m\n10\ny\n0.0.0.0:2244\nn\nn\n' "$INV" | ip netns exec lcli $BIN setup -c $T/entry.json > $T/wiz-entry.out 2>&1
PASS=$(strip < $T/wiz-entry.out | grep -o 'password [0-9a-f]\{16\}' | awk '{print $2}')
[ -n "$PASS" ] || { strip < $T/wiz-entry.out | tail -20; exit 1; }
python3 - $T/entry.json $T/two.json <<'Y'
import json,sys
f=json.load(open(sys.argv[1])); c=f["client"]
c["dns"]={"token":"e2e-token-0123456789","zone":"example.com","record":"t.example.com","type":"A","targets":["10.0.1.2","10.0.3.2"],"check_port":443,"interval_sec":10}
c["forwards"]=[{"id":1,"ports":"443","proto":"tcp","exit":"de"}]
json.dump(f,open(sys.argv[1],"w"))
c["dns"]=None; c["exits"]=[]; c["forwards"]=[]
json.dump(f,open(sys.argv[2],"w"))
Y
for x in json secrets.json secrets.key; do [ "$x" = json ] || cp $T/entry.$x $T/two.$x; done; cp $T/entry.json $T/old.json
ip netns exec lsrv python3 -m http.server 443 --bind 0.0.0.0 >/dev/null 2>&1 &
ip netns exec lcl2 python3 -m http.server 443 --bind 0.0.0.0 >/dev/null 2>&1 & WEB=$!
entryrun(){ ip netns exec lcli $BIN run -c $T/entry.json >> $T/entry.log 2>&1 & ENTRY=$!; }
entryrun
U=https://10.0.1.2:2244
C="ip netns exec lcli curl -sk --max-time 45 -b $T/jar"
P(){ $C -H 'X-FastLane: 1' -H 'Content-Type: application/json' -d "$2" $U/api/$1; }
J(){ python3 -c "import json,sys;d=json.load(sys.stdin);print($1)"; }
for _ in $(seq 1 40); do grep -q 'ACTIVE carrier' $T/entry.log && break; sleep 1; done
$C -c $T/jar -o /dev/null -H 'X-FastLane: 1' -d "{\"user\":\"admin\",\"pass\":\"$PASS\"}" $U/api/login
holds(){ ip netns exec lmid curl -s --cacert $T/ca.pem --resolve api.cloudflare.com:443:203.0.113.53 https://api.cloudflare.com/holds | J "' '.join(d['$1'])"; }
wait_for(){ # SECONDS ACCOUNT ADDRESSES: until the record holds them
  for _ in $(seq 1 "$1"); do [ "$(holds $2)" = "$3" ] && break; sleep 1; done; is "$(holds $2)" "$3" "$4"; }
state(){ $C $U/api/dns | J "$1"; }

echo "### 1. the record of an old configuration, with the API blocked here"
wait_for 90 cf 10.0.1.2 "the record points at this server"
is "$(sort -u $T/api.log | cut -d' ' -f1 | sort -u)" 10.0.2.2 "every request came from the exit"
ok "$(ip netns exec lmid nft list table inet f | grep -q 'packets 0 ' || echo 1)" "the straight way was tried, and is blocked"
is "$(state "d['way']")" de "the panel says through which exit"
ok "$(cmp -s $T/old.json $T/entry.json && echo 1)" "the configuration file is as it was"
is "$(state "d['status']['current']+' '+str(len(d['plan']['records']))")" "10.0.1.2 1" "seen as a plan with one record"

echo "### 2. a plan of its own: two accounts, and another server as the second way"
# the other server: the same record, its own account, acts only on a signed message
mkdir -p $T/lib2 $T/run2
ip netns exec lcl2 unshare -m bash -c "mount --bind $T/lib2 /var/lib/fastlane; mount --bind $T/run2 /run; exec $BIN run -c $T/two.json" > $T/two.log 2>&1 &
U2=https://10.0.3.2:2244; C2="ip netns exec lcl2 curl -sk --max-time 20 -b $T/jar2"
P2(){ $C2 -H 'X-FastLane: 1' -H 'Content-Type: application/json' -d "$2" $U2/api/$1; }
for _ in $(seq 1 30); do $C2 -c $T/jar2 -o /dev/null -f -H 'X-FastLane: 1' -d "{\"user\":\"admin\",\"pass\":\"$PASS\"}" $U2/api/login && break; sleep 1; done
KEY=$(P2 dns/key '{}' | J "d['key']")
REV=$($C2 $U2/api/dns | J "d['plan']['rev']")
T2='"targets":[{"ip":"10.0.1.2"},{"ip":"10.0.3.2"}]'
is "$(P2 dns "{\"rev\":\"$REV\",\"providers\":[{\"name\":\"cf\",\"kind\":\"cloudflare\",\"token\":\"e2e-token-0123456789\"}],\"askers\":[{\"name\":\"iran1\",\"secret\":\"$KEY\"}],\"records\":[{\"name\":\"t.example.com\",\"zone\":\"example.com\",\"provider\":\"cf\",\"asker\":\"iran1\",$T2}]}")" '{"ok":true}' "the other server accepts messages of this one"
HOOK="\"name\":\"two\",\"kind\":\"webhook\",\"url\":\"$U2/hook/dns\",\"token\":\"$KEY\""
PIN=$(P dns/test "{$HOOK}" | J "d.get('pin','')")
is "$PIN" "$(ip netns exec lcl2 openssl s_client -connect 10.0.3.2:2244 </dev/null 2>/dev/null | openssl x509 -outform der 2>/dev/null | sha256sum | cut -d' ' -f1)" "its certificate has to be accepted first"
has "$(P dns/test "{$HOOK,\"pin\":\"$PIN\"}")" '"ok":true' "then it answers"
has "$(P dns/test '{"name":"x","kind":"arvancloud","token":"wrong-token-999","zone":"example.com"}')" "the token was refused" "a wrong key is named as the reason"
CK='"check":{"port":443,"every":10,"bad":2,"good":2}'
REV=$(state "d['plan']['rev']")
plan(){ echo "{\"rev\":\"$1\",\"providers\":[{\"name\":\"cloudflare\",\"kind\":\"cloudflare\"},{\"name\":\"ar\",\"kind\":\"arvancloud\",\"token\":\"Apikey e2e-token-0123456789\"},{$HOOK,\"pin\":\"$PIN\"}],\"records\":[{\"name\":\"t.example.com\",\"zone\":\"example.com\",\"provider\":\"cloudflare\",\"backup\":\"two\",$T2,$CK},{\"name\":\"all.example.com\",\"zone\":\"example.com\",\"provider\":\"ar\",\"mode\":\"spread\",$T2,$CK}]}"; }
is "$(P dns "$(plan $REV)")" '{"ok":true}' "saved; the token of the old record stays"
has "$(P dns "$(plan $REV)")" "somebody changed" "the same page cannot be saved twice"
wait_for 40 ar "10.0.1.2 10.0.3.2" "ArvanCloud: both servers in one record"
is "$(holds cf)" 10.0.1.2 "Cloudflare: unchanged"
ok "$(grep -q e2e-token $T/entry.json || echo 1)" "no token in the configuration file"

echo "### 3. a target fails, comes back"
kill $WEB; wait_for 40 ar 10.0.1.2 "the server that is down leaves the common record"
ip netns exec lcl2 python3 -m http.server 443 --bind 0.0.0.0 >/dev/null 2>&1 &
wait_for 90 ar "10.0.1.2 10.0.3.2" "and is in it again"

echo "### 4. all tunnels are down: the API is out of reach, the other server does it"
ip netns exec lmid nft add rule inet f c meta nfproto ipv4 accept
ip netns exec lmid nft add chain inet f fw '{ type filter hook forward priority 0; }'
ip netns exec lmid nft add rule inet f fw ip saddr 10.0.2.2 ip daddr 10.0.1.2 drop
wait_for 90 cf 10.0.3.2 "users are sent to the other server"
is "$(state "[s['by'] for s in d['state'] if s['record']=='t.example.com'][0]")" two "by the signed message"
has "$($C2 $U2/api/dns | J "d['history'][0]['why']")" "asked by iran1" "the other server knows who asked"
n=$(grep -c ' PATCH \| PUT \| POST ' $T/api.log); sleep 15
is "$(grep -c ' PATCH \| PUT \| POST ' $T/api.log)" "$n" "once, not again and again"
has "$(ip netns exec lcli $BIN dns | strip)" "10.0.3.2" "fastlane dns shows it"

echo "### 5. the tunnels are back, and the service starts again: users are not moved a second time"
ip netns exec lmid nft flush chain inet f fw
kill -INT $ENTRY; for _ in $(seq 1 30); do kill -0 $ENTRY 2>/dev/null || break; sleep 1; done
entryrun; sleep 75
$C -c $T/jar -o /dev/null -H 'X-FastLane: 1' -d "{\"user\":\"admin\",\"pass\":\"$PASS\"}" $U/api/login
is "$(state "[s['holds'][0]+' '+str(len(s['healthy'])) for s in d['state'] if s['record']=='t.example.com'][0]")" "10.0.3.2 2" "it knows where the record is, and that both are well"
is "$(holds cf)" 10.0.3.2 "the record stays"
is "$(P dns/move '{"key":"t.example.com@cloudflare","type":"A","ip":"10.0.1.2"}')" '{"ok":true}' "moved back by hand"
wait_for 70 cf 10.0.1.2 "the record is back at this server"
ok "$(grep -lE 'e2e-token|'$KEY $T/*.log $T/lib2/* /var/lib/fastlane/* 2>/dev/null | grep -q . || echo 1)" "no token or key in logs, state or history"
ok "$($C $U/api/dns | grep -qE 'e2e-token|'$KEY || echo 1)" "nor in the answers of the panel"
ok "$(grep -hE 'panic|DATA RACE' $T/*.log | grep -q . || echo 1)" "no crash"
echo; echo "$pass passed, $fail failed"
[ $fail = 0 ] && exit 0
grep -hE -A25 'panic|DATA RACE' $T/*.log | head -60; echo "--- api"; tail -30 $T/api.log; echo "--- two"; tail -20 $T/two.log; echo "--- entry"; grep -v handshake $T/entry.log | tail -50; exit 1
