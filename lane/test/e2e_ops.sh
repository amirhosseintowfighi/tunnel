#!/bin/bash
# Running a tunnel day by day: probe an invite before adding it, change the carrier and the
# invite with a way back, invite and revoke clients, back up and restore, doctor.
#   lcli = Iran (entry), lmid = the path between, lsrv = exit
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

echo "### an exit with fastlane, noise-dns and web-tls"
printf '1\n10.0.2.2\n1\n1,6,8\n\n\n\ny\ns0\nentry\nn\n' | srv setup -c $T/exit.json > $T/wiz 2>&1
INV=$(inv < $T/wiz); [ -n "$INV" ] || { strip < $T/wiz | tail; exit 1; }
ip netns exec lsrv "$BIN" run -c $T/exit.json > $T/exit.log 2>&1 & XPID=$!
echo '{"role":"entry","approvals":1,"client":{"exits":[],"check_every":"3s"}}' > $T/entry.json
printf '0.0.0.0:2244\nsecret123\n' | "$BIN" panel-passwd -c $T/entry.json > $T/pw 2>&1
grep -q secret123 $T/pw; is $? 1 "a typed password is not shown again"
rm -f /var/lib/fastlane/metrics.gob.gz /var/lib/fastlane/forwards.json
ip netns exec lcli "$BIN" run -c $T/entry.json > $T/entry.log 2>&1 &
sleep 2
U=https://10.0.1.2:2244
C="ip netns exec lcli curl -sk --max-time 100 -b $T/jar" # only the login writes the jar: requests at the same time would lose the cookie
P(){ $C -H 'X-FastLane: 1' -d "$2" $U/api/$1; }
J(){ python3 -c "import json,sys;d=json.load(sys.stdin);print($1)"; }
active(){ $C $U/api/overview | J "d['exits'][0]['active']"; }
C="$C -c $T/jar" P login '{"user":"admin","pass":"secret123"}' > /dev/null

echo "### probe before adding"
ID=$(P probe "{\"invite\":\"$INV\"}" | J "d['id']")
for _ in $(seq 60); do $C $U/api/probe/$ID > $T/probe; J "d['phase']" < $T/probe | grep -q 'done' && break; sleep 1; done
J "'  '+', '.join('%s %s %.0f Mbit/s'%(r['name'],r['verdict'],r['down_mbps']) for r in d['rows'])" < $T/probe
is "$(J "d['good']+d['weak']" < $T/probe)" 3 "every carrier of the invite measured, all of use"
is "$($C $U/api/overview | J "len(d['exits'])")" 0 "nothing was added"
is "$(ip -n lcli -br link | grep -c '^fl')" 0 "no device is left"
P exits "{\"invite\":\"$INV\",\"name\":\"de\"}" > /dev/null
for _ in $(seq 60); do a=$(active); [ -n "$a" ] && [ "$a" != None ] && [ "$($C $U/api/overview | J "sum(c['up'] for c in d['exits'][0]['carriers'])")" = 3 ] && break; sleep 1; done
has "$(active)" "added and in use: $(active)"
P probe "{\"invite\":\"$INV\"}" | grep -q 'already used'; ok $? "an invite whose number is in use is not probed"

echo "### change the carrier, with a way back"
P exits/de/switch '{"carrier":"web-tls"}' | grep -q '"ok"'; ok $? "switched to one that works"
is "$(active)" web-tls "in use"
filter "$(block "dport 53 meta length > 300"); $(block "sport 53 meta length > 300")"
P exits/de/switch '{"carrier":"noise-dns"}' > $T/r; grep -q 'was not switched to' $T/r; ok $? "refused: $(cut -c1-110 < $T/r)"
is "$(active)" web-tls "the traffic stayed"
open_path
sleep 4
( P exits/de/switch '{"carrier":"fastlane"}' > $T/r ) & S=$!
for _ in $(seq 100); do [ "$(active)" = fastlane ] && break; sleep 0.1; done
filter "$(block "dport != 53 udp sport != 53")"; wait $S
grep -q 'failed right after' $T/r; ok $? "broke after the switch: $(cut -c1-110 < $T/r)"
is "$(active)" web-tls "back where it was"
is "$($C $U/api/overview | J "d['exits'][0].get('pinned')")" web-tls "pinned as before"
open_path

echo "### clients of the exit"
srv invite second -c $T/exit.json > $T/o 2>&1; NEW=$(inv < $T/o); has "$NEW" "a second client"
srv invite second -c $T/exit.json > /dev/null 2>&1; is $? 1 "the same name twice is refused"
is "$(srv invite list -json -c $T/exit.json | J "','.join(c['name'] for c in d)")" entry,second "list"
srv invite show second -c $T/exit.json | grep -qF "$NEW"; ok $? "show gives the same invite"
kill -HUP $XPID; sleep 3

echo "### replace the invite, with a way back"
srv invite third -c $T/exit.json > $T/o 2>&1; GONE=$(inv < $T/o)
srv invite revoke third -y -c $T/exit.json > $T/o 2>&1; ok $? "third revoked"
kill -HUP $XPID; sleep 3
t0=$SECONDS
P exits/de/invite "{\"invite\":\"$GONE\"}" > $T/r; grep -q 'old one is back' $T/r; ok $? "a revoked invite does not come up; back after $((SECONDS-t0)) s"
for _ in $(seq 40); do [ -n "$(active)" ] && break; sleep 1; done; has "$(active)" "the old invite works: $(active)"
NEW=$(srv invite show second -c $T/exit.json | inv)
P exits/de/invite "{\"invite\":\"$NEW\"}" | grep -q '"ok"'; ok $? "replaced by the second client's invite"
is "$(ip netns exec lcli "$BIN" doctor -json -c $T/entry.json | J "[c['level'] for c in d['checks'] if c['check']=='exits'][-1]")" ok "doctor on the entry"

echo "### back up, revoke, restore"
printf 'backup-pass-123\n' > $T/pass
srv backup -o $T/b.enc -pass-file $T/pass -c $T/exit.json > /dev/null; ok $? "backup of the exit"
is "$(stat -c %a $T/b.enc) $(grep -c 'second\|noise_priv' $T/b.enc)" "600 0" "only for root, and encrypted"
srv invite revoke entry -y -c $T/exit.json > /dev/null 2>&1; kill -HUP $XPID; sleep 8
for _ in $(seq 40); do st=$($C $U/api/overview | J "' '.join(sorted(c['name'] for c in d['exits'][0]['carriers'] if c['up']))"); [ "$st" = "fastlane noise-dns" ] && break; sleep 1; done
is "$st" "fastlane noise-dns" "the second client goes on, but for the carrier whose secret was shared"
NEW=$(srv invite show second -c $T/exit.json | inv); P exits/de/invite "{\"invite\":\"$NEW\"}" > /dev/null
for _ in $(seq 40); do n=$($C $U/api/overview | J "sum(c['up'] for c in d['exits'][0]['carriers'])"); [ "$n" = 3 ] && break; sleep 1; done
is "$n" 3 "with its new invite all carriers are up"
printf 'wrong-pass-123\n' > $T/wrong
srv restore $T/b.enc -y -pass-file $T/wrong -c $T/exit.json > $T/o 2>&1; is $? 1 "a wrong password: $(strip < $T/o | tail -1)"
srv restore $T/b.enc -y -pass-file $T/pass -c $T/exit.json > $T/o 2>&1; ok $? "restored"
is "$(srv invite list -json -c $T/exit.json | J "','.join(c['name'] for c in d)")" entry,second "both clients are back"
is "$("$BIN" status -json | J "d[0]['exit']")" de "status as JSON"
srv doctor -json -c $T/exit.json > $T/o; J "'  '+'; '.join('%s: %s'%(c['level'],c['text']) for c in d['checks'])" < $T/o | cut -c1-600
is "$(J "[c['level'] for c in d['checks'] if 'web-tls' in c['text']]" < $T/o)" "['ok']" "doctor on the exit"
echo; echo "passed $pass, failed $fail"
[ $fail = 0 ] || { echo "--- entry log"; strip < $T/entry.log | tail -40; echo "--- exit log"; strip < $T/exit.log | tail -20; exit 1; }
