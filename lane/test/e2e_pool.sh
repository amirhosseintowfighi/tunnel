#!/bin/bash
# Pool E2E: one port of the Iran server served by two exits. REVERSE=1: over
# tunnels that the exits open (needs frps and frpc).
#   lcli = Iran (entry) server, lmid = the internet, lsrv = exit "de", lsrv2 = exit "nl"
set -u
cd "$(dirname "$0")/.."
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
NS="lcli lmid lsrv lsrv2"
cleanup(){ pkill -x fastlane 2>/dev/null; pkill -f 'fl-e2e-web' 2>/dev/null; for n in $NS; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
cleanup; trap cleanup EXIT
for n in $NS; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns lcli; ip link set m0 netns lmid
ip link add m1 type veth peer name s0; ip link set m1 netns lmid; ip link set s0 netns lsrv
ip link add m2 type veth peer name s2; ip link set m2 netns lmid; ip link set s2 netns lsrv2
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli link set c0 up; ip -n lcli route add default via 10.0.1.1
ip -n lmid addr add 10.0.1.1/24 dev m0; ip -n lmid addr add 10.0.2.1/24 dev m1; ip -n lmid addr add 10.0.3.1/24 dev m2
for d in m0 m1 m2; do ip -n lmid link set $d up; done
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv link set s0 up; ip -n lsrv route add default via 10.0.2.1
ip -n lsrv2 addr add 10.0.3.2/24 dev s2; ip -n lsrv2 link set s2 up; ip -n lsrv2 route add default via 10.0.3.1
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
pass=0; fail=0
ok(){ if [ $# -ge 2 ] && [ "$1" = 1 ]; then echo "  ✔ $2"; pass=$((pass+1)); else echo "  ✘ ${2:-$1}"; fail=$((fail+1)); fi; }

echo "### setup: two exits (fastlane), entry with panel"
if [ -n "${REVERSE:-}" ]; then # both exits connect to the entry, with frp; no new connection gets out of the entry
  [ -x /usr/local/lib/fastlane/bin/frps ] && [ -x /usr/local/lib/fastlane/bin/frpc ] || { echo "SKIP: frp is not installed (fastlane addon fetch)"; exit 77; }
  W1='13\n2\n7000\n' W2='13\n2\n7001\n' W3='10.0.1.2\n'
  ip netns exec lmid nft add table ip wall; ip netns exec lmid nft add chain ip wall f '{ type filter hook forward priority 0; }'
  ip netns exec lmid nft add rule ip wall f iifname m0 ct direction original drop
else W1='1\n\n' W2='1\n\n' W3=''; fi
printf "1\n10.0.2.2\n1\n${W1}y\ns0\nentry\n${W3}n\n" | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz1.out 2>&1
printf "1\n10.0.3.2\n2\n${W2}y\ns2\nentry\n${W3}n\n" | ip netns exec lsrv2 $BIN setup -c $T/exit2.json > $T/wiz2.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz1.out | head -1); INV2=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz2.out | head -1)
[ -n "$INV" ] && [ -n "$INV2" ] || { strip < $T/wiz2.out | tail; exit 1; }
ip netns exec lsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 &
ip netns exec lsrv2 $BIN run -c $T/exit2.json > $T/exit2.log 2>&1 &
sleep 2
printf '2\n%s\nde\n1\n10.8.0.0/24\n1\ny\n1m\n10\ny\n0.0.0.0:2244\nn\nn\n' "$INV" | ip netns exec lcli $BIN setup -c $T/entry.json > $T/wiz-entry.out 2>&1
PASS=$(strip < $T/wiz-entry.out | grep -o 'password [0-9a-f]\{16\}' | awk '{print $2}')
[ -n "$PASS" ] || { strip < $T/wiz-entry.out | tail -20; exit 1; }
rm -f /var/lib/fastlane/metrics.gob.gz /var/lib/fastlane/forwards.json
ip netns exec lcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
for i in $(seq 1 60); do grep -q 'ACTIVE carrier' $T/entry.log && break; sleep 1; done

U=https://10.0.1.2:2244
C="ip netns exec lcli curl -sk --max-time 8 -c $T/jar -b $T/jar"
P(){ $C -H 'X-FastLane: 1' -H 'Content-Type: application/json' -d "$2" $U/api/$1; }
J(){ python3 -c "import json,sys;d=json.load(sys.stdin);print($1)"; }
$C -o /dev/null -H 'X-FastLane: 1' -d "{\"user\":\"admin\",\"pass\":\"$PASS\"}" $U/api/login
echo "  add exit nl: $(P exits "{\"invite\":\"$INV2\",\"name\":\"nl\"}")"
for i in $(seq 1 60); do [ "$($C $U/api/overview | J "sum(1 for e in d['exits'] if e.get('peer'))")" = 2 ] && break; sleep 1; done
$C $U/api/overview | J "'  exits: '+', '.join(e['name']+'='+str(e.get('peer')) for e in d['exits'])"

web(){ # web NS NAME: a web server answering its own name
  mkdir -p $T/w-$2; echo $2 > $T/w-$2/who
  ip netns exec $1 bash -c "cd $T/w-$2 && exec -a fl-e2e-web-$2 python3 -m http.server 8080 --bind 0.0.0.0" >/dev/null 2>&1 &
}
web lsrv de; web lsrv2 nl; sleep 1
who(){ ip netns exec lmid curl -s --max-time 3 http://10.0.1.2:8080/who; }
many(){ for i in $(seq 1 $1); do who; done | sort | uniq -c | awk '{printf "%s=%s ", $2, $1}'; }
view(){ $C $U/api/forwards | J "' | '.join(m['exit']+':'+m['state']+':'+str(round(m['share']*100))+'%' for m in [f for f in d if f['id']==$ID][0]['pool'])"; }

echo "### 1. failover pool with a service check"
ID=$(P forwards '{"ports":"8080","proto":"tcp","mode":"failover","check":"tcp","check_every":1,"members":[{"exit":"de","priority":0},{"exit":"nl","priority":1}]}' | J "d['id']")
sleep 3; echo "  $(view)"
ok $([ "$(many 5)" = "de=5 " ] && echo 1) "all traffic on de (priority 0)"
pkill -f fl-e2e-web-de; t0=$(date +%s)
for i in $(seq 1 15); do [ "$(who)" = nl ] && break; sleep 1; done
ok $([ "$(who)" = nl ] && echo 1) "service on de stopped: moved to nl after $(( $(date +%s)-t0 ))s ($(view))"
web lsrv de; t0=$(date +%s)
for i in $(seq 1 15); do [ "$(who)" = de ] && break; sleep 1; done
ok $([ "$(who)" = de ] && echo 1) "service back: returned to de after $(( $(date +%s)-t0 ))s"

echo "### 2. manual failback"
P forwards/update "{\"id\":$ID,\"ports\":\"8080\",\"proto\":\"tcp\",\"mode\":\"failover\",\"check\":\"tcp\",\"check_every\":1,\"manual_failback\":true,\"members\":[{\"exit\":\"de\"},{\"exit\":\"nl\",\"priority\":1}]}" >/dev/null
pkill -f fl-e2e-web-de; for i in $(seq 1 15); do [ "$(who)" = nl ] && break; sleep 1; done
web lsrv de; sleep 10 # back in the pool after a few good checks
ok $([ "$(who)" = nl ] && echo 1) "de is back but the pool stays on nl"
P forwards/failback "{\"id\":$ID}" >/dev/null; sleep 1
ok $([ "$(who)" = de ] && echo 1) "fail back now: on de again"

echo "### 3. balance and sticky"
P forwards/update "{\"id\":$ID,\"ports\":\"8080\",\"proto\":\"tcp\",\"mode\":\"balance\",\"members\":[{\"exit\":\"de\",\"weight\":1},{\"exit\":\"nl\",\"weight\":1}]}" >/dev/null; sleep 2
r=$(many 40); echo "  balance 1:1 -> $r ($(view))"
ok $(echo "$r" | grep -q 'de=' && echo "$r" | grep -q 'nl=' && echo 1) "both exits get connections"
P forwards/update "{\"id\":$ID,\"ports\":\"8080\",\"proto\":\"tcp\",\"mode\":\"sticky\",\"members\":[{\"exit\":\"de\"},{\"exit\":\"nl\"}]}" >/dev/null; sleep 2
r=$(many 20); echo "  sticky -> $r"
ok $([ $(echo "$r" | wc -w) = 1 ] && echo 1) "one client always lands on the same exit"

echo "### 4. drain and standby"
P forwards/update "{\"id\":$ID,\"ports\":\"8080\",\"proto\":\"tcp\",\"mode\":\"balance\",\"members\":[{\"exit\":\"de\"},{\"exit\":\"nl\",\"standby\":true}]}" >/dev/null; sleep 2
ok $([ "$(many 10)" = "de=10 " ] && echo 1) "standby nl gets nothing while de works"
P forwards/member "{\"id\":$ID,\"member\":{\"exit\":\"de\",\"drain\":true}}" >/dev/null; sleep 2
ok $([ "$(many 10)" = "nl=10 " ] && echo 1) "de drained: new connections go to the standby ($(view))"

echo "### 5. a member's own port, and a whole exit going down"
ip netns exec lsrv2 bash -c "cd $T/w-nl && exec -a fl-e2e-web-nl2 python3 -m http.server 9090 --bind 0.0.0.0" >/dev/null 2>&1 &
P forwards/update "{\"id\":$ID,\"ports\":\"8080\",\"proto\":\"tcp\",\"mode\":\"failover\",\"members\":[{\"exit\":\"de\"},{\"exit\":\"nl\",\"priority\":1,\"port\":9090}]}" >/dev/null; sleep 2
pkill -f "fastlane run -c $T/exit.json"; t0=$(date +%s)
for i in $(seq 1 40); do [ "$(who)" = nl ] && break; sleep 1; done
ok $([ "$(who)" = nl ] && echo 1) "exit de down: nl serves it on its port 9090 after $(( $(date +%s)-t0 ))s"

echo
echo "passed $pass, failed $fail"
[ $fail = 0 ] || { echo "--- entry log tail"; strip < $T/entry.log | tail -30; exit 1; }
