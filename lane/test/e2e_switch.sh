#!/bin/bash
# Open connections outlive a change of the carrier: one that somebody asks for and one
# because the carrier broke. Also a restart of the exit's service.
#   lcli = Iran (entry), lmid = the path between, lsrv = exit
# OLD_EXIT=binary: an exit of an older version; new connections must work as before.
set -u
cd "$(dirname "$0")/.." || exit
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
cleanup(){ pkill -x fastlane 2>/dev/null; for n in lcli lmid lsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
cleanup; trap cleanup EXIT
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
ok(){ local r=$?; [ $# -ge 2 ] && { r=$1; shift; }; if [ "$r" = 0 ]; then echo "  ✔ $1"; pass=$((pass+1)); else echo "  ✘ $1"; fail=$((fail+1)); fi; }
has(){ [ -n "$1" ]; ok $? "$2"; }
is(){ [ "$1" = "$2" ]; ok $? "$3 ($1)"; }
srv(){ ip netns exec lsrv "$BIN" "$@"; }
inv(){ strip | grep -o 'FL2:[A-Za-z0-9_-]*' | head -1; }
filter(){ ip netns exec lmid nft -f - <<< "add table ip path; add chain ip path f { type filter hook forward priority 0; }; $1"; }
block(){ echo "add rule ip path f udp $1 drop"; }
open_path(){ ip netns exec lmid nft delete table ip path 2>/dev/null; }

EXITBIN=${OLD_EXIT:-$BIN}
xrun(){ ip netns exec lsrv "$EXITBIN" run -c $T/exit.json >> $T/exit.log 2>&1 & XPID=$!; }

echo "### an exit with fastlane, sayeh, noise-dns, web-tls and ssh"
printf '1\n10.0.2.2\n1\n1,4,6,8,11\n\n\n\n\n\ny\ns0\nentry\nn\n' | ip netns exec lsrv "$EXITBIN" setup -c $T/exit.json > $T/wiz 2>&1
INV=$(inv < $T/wiz); [ -n "$INV" ] || { strip < $T/wiz | tail; exit 1; }
xrun
echo '{"role":"entry","approvals":1,"client":{"exits":[],"check_every":"2s","speed_test":false}}' > $T/entry.json
printf '0.0.0.0:2244\nsecret123\n' | "$BIN" panel-passwd -c $T/entry.json > /dev/null 2>&1
rm -f /var/lib/fastlane/metrics.gob.gz /var/lib/fastlane/forwards.json
ip netns exec lcli "$BIN" run -c $T/entry.json > $T/entry.log 2>&1 & EPID=$!
sleep 2
U=https://10.0.1.2:2244
C="ip netns exec lcli curl -sk --max-time 100 -b $T/jar"
P(){ $C -H 'X-FastLane: 1' -d "$2" $U/api/$1; }
J(){ python3 -c "import json,sys;d=json.load(sys.stdin);print($1)"; }
active(){ $C $U/api/overview | J "d['exits'][0]['active']"; }
C="$C -c $T/jar" P login '{"user":"admin","pass":"secret123"}' > /dev/null
P exits "{\"invite\":\"$INV\",\"name\":\"de\",\"sources\":\"10.8.0.0/24\"}" > /dev/null
allup(){ for _ in $(seq 60); do [ "$($C $U/api/overview | J "sum(c['up'] for c in d['exits'][0]['carriers'])")" = 5 ] && return; sleep 1; done; return 1; }
allup; ok $? "five carriers are up"
P forwards '{"exit":"de","proto":"tcp","ports":"7001","to":7000}' > $T/r; cut -c1-200 $T/r
P forwards '{"exit":"de","proto":"udp","ports":"7002","to":7002}' > $T/r; cut -c1-200 $T/r
P exits/de/switch '{"carrier":"fastlane"}' > /dev/null
sleep 3
# a user of the VPN on the entry, and the service: on the exit itself and beyond it
ip -n lcli addr add 10.8.0.5/32 dev lo
ip -n lsrv addr add 203.0.113.9/32 dev lo
ip netns exec lsrv python3 test/conn.py serve & SPID=$!
sleep 1
KINDS="vpn-push vpn-echo port-push port-echo port-udp"
open_all(){
  kill $CL 2>/dev/null; CL=; rm -f $T/c.*
  for k in push echo; do
    ip netns exec lcli python3 test/conn.py $k 203.0.113.9 7000 10.8.0.5 $T/c.vpn-$k 2>/dev/null & CL="$CL $!"
    ip netns exec lmid python3 test/conn.py $k 10.0.1.2 7001 10.0.1.1 $T/c.port-$k 2>/dev/null & CL="$CL $!"
  done
  ip netns exec lmid python3 test/conn.py udp 10.0.1.2 7002 10.0.1.1 $T/c.port-udp 2>/dev/null & CL="$CL $!"
  sleep 2; fresh "$1: open" 1; }
CL=
# fresh TEXT WAIT: every connection has an answer that is newer than now, within WAIT s
fresh(){ local t0; t0=$(date +%s.%N); local bad=; for k in $KINDS; do
    for _ in $(seq $(($2*5))); do python3 -c "import sys;sys.exit(not float(open('$T/c.$k').read())>$t0)" 2>/dev/null && continue 2; sleep 0.2; done; bad="$bad $k"; done
  [ -z "$bad" ]; ok $? "$1${bad:+ — broken:$bad}"; }

echo "### somebody chooses another carrier"
open_all "1"
[ -n "${OLD_EXIT:-}" ] && { P exits/de/switch '{"carrier":"web-tls"}' > /dev/null; sleep 1; open_all "new ones after the switch"
  grep -q 'open connections end' $T/entry.log; ok $? "the log says what an older exit cannot do"; kill $CL $SPID $EPID; echo "passed $pass failed $fail"; [ $fail = 0 ]; exit; }
for c in web-tls sayeh noise-dns ssh fastlane; do
  P exits/de/switch "{\"carrier\":\"$c\"}" | grep -q '"ok"'; ok $? "switched to $c"; is "$(active)" $c "in use"; fresh "every connection goes on" 5; done

echo "### the carrier breaks"
P exits/de/switch '{"carrier":""}' > /dev/null
filter "$(block "dport != 53 udp sport != 53")"
for _ in $(seq 40); do a=$(active); [ "$a" != fastlane ] && [ -n "$a" ] && break; sleep 1; done
is "$([ "$a" != fastlane ] && echo yes)" yes "moved to $a"
fresh "every connection goes on" 20
open_path

echo "### the service of the exit restarts"
kill $XPID; wait $XPID 2>/dev/null
is "$(ip -n lsrv route show table all proto 77 | wc -l) $(ip -n lsrv -4 addr show dev lo | grep -c 10.77)" "0 0" "a stopped exit leaves nothing"
xrun
fresh "every connection goes on" 60

echo "### clean"
kill $CL $SPID; kill $EPID; wait $EPID 2>/dev/null
is "$(ip -n lcli route show table all proto 77 | wc -l) $(ip netns exec lcli nft list tables | grep -c steady)" "0 0" "a stopped entry leaves nothing"
echo "passed $pass failed $fail"; [ $fail = 0 ]
