#!/bin/bash
# Servers that a panel looks after without SSH: each has its own network, files
# and services. One joins through NAT, an empty one becomes an exit, and the panel
# makes tunnels between them.
#   lcli = the center (an entry with a panel), lir = another entry, behind NAT
#   lsrv = a server with nothing on it, lmid = the internet
set -u
cd "$(dirname "$0")/.." || exit
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d); chmod 755 "$T"
cleanup(){ [ "${KEEP:-}" ] || rm -rf "$T"; jobs -p | xargs -r kill 2>/dev/null; for n in lcli lmid lsrv lir; do ip netns pids $n 2>/dev/null | xargs -r kill -9 2>/dev/null; ip netns del $n 2>/dev/null; done; }
trap cleanup EXIT
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
pass=0; fail=0
ok(){ local r=$?; [ $# -ge 2 ] && { r=$1; shift; }; if [ "$r" = 0 ]; then echo "  ✔ $1"; pass=$((pass+1)); else echo "  ✘ $1"; fail=$((fail+1)); fi; }
is(){ [ "$1" = "$2" ]; ok $? "$3 (${1:0:200})"; }
has(){ [[ $1 == *"$2"* ]]; ok $? "$3 (${1:0:300})"; }
until_(){ local n=$1; shift; for _ in $(seq "$n"); do "$@" && return 0; sleep 1; done; return 1; }

for n in lcli lmid lsrv lir; do ip netns add $n; ip netns exec $n ip link set lo up; done
link(){ ip link add e$2 netns $1 type veth peer name m$2 netns lmid; ip -n $1 addr add $3.2/24 dev e$2; ip -n $1 link set e$2 up; ip -n lmid addr add $3.1/24 dev m$2; ip -n lmid link set m$2 up; ip -n $1 route add default via $3.1; }
link lcli 1 10.0.1; link lsrv 2 10.0.2; link lir 3 192.168.3
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
# nobody can open a connection to lir
ip netns exec lmid nft -f - <<'N'
table ip nat {
  chain p {
    type nat hook postrouting priority 100
    ip saddr 192.168.3.0/24 masquerade
  }
}
table ip f {
  chain c {
    type filter hook forward priority 0
    ip daddr 192.168.3.0/24 ct state new drop
  }
}
N
ok $? "one server is behind NAT"
declare -A PID
host(){ # its own files
  mkdir -p "$T/$1/bin"; cp "$BIN" "$T/$1/bin/fastlane"; cp test/fake_systemctl.sh "$T/$1/bin/systemctl"
  printf '#!/bin/sh\ncat %s/fastlane.out 2>/dev/null | tail -n 200\n' "$T/$1" > "$T/$1/bin/journalctl"; chmod +x "$T/$1/bin/journalctl"
  ip netns exec "$1" unshare -m bash -c 'mount --make-rprivate /; mkdir -p /etc/fastlane /etc/systemd/system
    for d in /etc/fastlane /run/fastlane /var/lib/fastlane /etc/systemd/system; do mkdir -p $d; mount -t tmpfs t $d; done; echo $$ > '"$T/$1/pid"'; exec sleep infinity' &
  until [ -s "$T/$1/pid" ]; do sleep 0.1; done; PID[$1]=$(cat "$T/$1/pid"); }
on(){ local h=$1; shift; nsenter -t "${PID[$h]}" -m -n env PATH="$T/$h/bin:$PATH" FAKE="$T/$h" "$@"; }
mkdir -p /run/fastlane; for h in lcli lsrv lir; do host $h; done

entry(){ printf '{"role":"entry","approvals":1,"client":{"exits":[],"check_every":"3s"}}' | on "$1" tee /etc/fastlane/config.json > /dev/null
  printf '0.0.0.0:2244\nsecret123\n' | on "$1" fastlane panel-passwd > /dev/null; on "$1" fastlane service | strip | grep -q "installed and started"; }
entry lcli; ok $? "the center runs"; entry lir; ok $? "another entry runs"
U=https://10.0.1.2:2244
C="on lcli curl -sk --max-time 110 -b $T/jar"
P(){ $C -H 'X-FastLane: 1' -d "$2" $U/api/$1; }
J(){ python3 -c "import json,sys;d=json.load(sys.stdin);print($1)"; }
N(){ $C $U/api/nodes | J "$1"; }
node_(){ N "[$2 for n in d['nodes'] if n['name']=='$1'][0]"; }
online(){ [ "$(node_ "$1" "n['live']['online']")" = True ]; }
token(){ P nodes/token "{\"name\":\"$1\",\"want\":[\"update\"]}" | J "d['token']"; }
job(){ # job JSON: starts it, waits, prints state, steps and error
  local id; id=$(P nodes/jobs "$1" | tee "$T/job" | J "d['id']" 2>/dev/null) || { cat "$T/job"; return; }
  for _ in $(seq 190); do [ "$(N "[j['state'] for j in d['jobs'] if j['id']=='$id'][0]")" = running ] || break; sleep 1; done
  N "[j['state']+': '+' '.join(s['state'] for s in j['steps'])+' '+j.get('error','') for j in d['jobs'] if j['id']=='$id'][0]"; }
C="$C -c $T/jar" P login '{"user":"admin","pass":"secret123"}' > /dev/null

echo "### join"
has "$(P nodes/token '{"name":"ir"}')" "addresses" "no token before the panel knows its own address"
is "$(P nodes/center '{"addrs":["10.0.1.2:2244"]}')" '{"ok":true}' "the address is set"
TOK=$(token ir)
echo "$TOK" | on lir fastlane node join -allow tunnels,backup,update -y > "$T/join" 2>&1; ok $? "joined through NAT"
grep -q "$TOK" "$T/join"; is $? 1 "the token is not shown again"
until_ 20 online ir; ok $? "the panel sees it"
on lir fastlane node status | strip | grep -q "the panel answers"; ok $? "the server sees the panel"
is "$(node_ ir "n['live']['hello']['status']['role']")" entry "its role"
echo "$TOK" | on lsrv fastlane node join -allow all -y 2>&1 | strip | grep -q "wrong, used or too old"; ok $? "the token works once"
on lsrv test -e /etc/fastlane/node.json; is $? 1 "and leaves nothing behind"
token ex | on lsrv fastlane node join -allow all -y > "$T/join2" 2>&1; ok $? "an empty server joined"
until_ 20 online ex; ok $? "the panel sees it too"
is "$(on lsrv stat -c %a /etc/fastlane/node.json)" 600 "the key is readable by root only"
is "$(on lir nft list tables 2>/dev/null | grep -c node)$(ip netns exec lir ss -Hltn | grep -vcE ':2244|127.0.0')" 00 "the agent opens no port"
on lcli grep -lF "$(echo "$TOK" | cut -d: -f2 | python3 -c 'import base64,json,sys;s=sys.stdin.read().strip();print(json.loads(base64.urlsafe_b64decode(s+"="*(-len(s)%4)))["k"])')" -r /etc/fastlane /var/lib/fastlane > /dev/null; is $? 1 "the secret of a token is not stored"

echo "### who may ask"
K(){ ip netns exec lsrv curl -sk --noproxy '*' -o /dev/null -w '%{http_code}' --connect-timeout 5 --resolve "$1:2244:10.0.1.2" "https://$1:2244$2" 2>/dev/null; }
SNI=$(on lcli python3 -c "import json;print(json.load(open('/etc/fastlane/config.json'))['client']['panel']['nodes']['sni'])")
is "$(K "$SNI" /poll)" 000 "no answer without a key"
is "$(K "$SNI" /api/nodes)" 000 "nor is the panel there under that name"
is "$(K 10.0.1.2 /api/nodes)" 401 "the page needs a login"
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -keyout "$T/k" -out "$T/c" -subj /CN=node -days 9 2>/dev/null
has "$(ip netns exec lsrv curl -sSk --noproxy '*' --cert "$T/c" --key "$T/k" --resolve "$SNI:2244:10.0.1.2" "https://$SNI:2244/hello" 2>&1)" "not known" "an unknown key is refused"
has "$(P nodes/jobs '{"kind":"update","nodes":["ir"],"version":"v1.0.0; id"}')" "looks like" "no words but a version"
has "$(P nodes/jobs '{"kind":"sh","nodes":["ir"]}')" "no such job" "no other jobs"

echo "### look"
has "$(P nodes/ir/logs '{"lines":50}' | J "d['text'][-400:]")" "web panel" "the log"
has "$(P nodes/ir/doctor '{}')" '"checks"' "the doctor"
has "$(job '{"kind":"tune","nodes":["ir","ex"]}')" "done: done done" "tuned both"

echo "### a tunnel between two servers, one of them empty"
has "$(P nodes/jobs '{"kind":"tunnel","entry":"ir","exit":"ex","name":"de"}')" "address" "an empty server needs an address"
R=$(job '{"id":"t1","kind":"tunnel","entry":"ir","exit":"ex","name":"de","host":"10.0.2.2","index":7}'); has "$R" "done: done done done done" "made"
has "$(P nodes/jobs '{"id":"t1","kind":"tunnel","entry":"ir","exit":"ex","name":"de","host":"10.0.2.2","index":7}')" '"state":"done"' "the same job again does nothing"
ping_(){ on lir ping -c1 -W2 10.77.7.1 > /dev/null; }
until_ 30 ping_; ok $? "traffic goes through"
is "$(on lsrv python3 -c "import json;print([c['name'] for c in json.load(open('/etc/fastlane/config.json'))['server']['clients']])")" "['node-ir']" "the exit knows that entry"
grep -hoE 'FL2:[A-Za-z0-9_-]{20}|FLN1:[A-Za-z0-9_-]{20}' "$T"/*/*.out | wc -l | { read -r n; is "$n" 0 "no invite and no token in a log"; }
has "$(job '{"kind":"path-test","nodes":["ir"],"path":{"Kind":"tcp","Port":9100}}')" "manage on" "a path test needs the permission of the exit, and says so"
on lsrv fastlane manage on -y > /dev/null 2>&1; sleep 2
has "$(job '{"kind":"path-test","nodes":["ir"],"path":{"Kind":"tcp","Port":9100}}')" "done: done" "with it, it runs"
# the panel's own server is the entry of the next one
has "$(job '{"kind":"tunnel","exit":"ex","name":"ex7"}')" "done: done done done" "another one, from the panel's own server"
is "$($C $U/api/overview | J "[e['name'] for e in d['exits']]")" "['ex7']" "it is an exit of the panel"

echo "### a tunnel that does not come up is taken back"
has "$(job '{"kind":"untunnel","exit":"ex","name":"ex7"}')" "done: done done" "removed from both ends"
# only the panel is still reached
ip netns exec lmid nft add rule ip f c ip saddr 10.0.1.2 ip daddr 10.0.2.2 tcp sport != 2244 drop; ip netns exec lmid nft add rule ip f c ip saddr 10.0.1.2 ip daddr 10.0.2.2 meta l4proto != tcp drop; ok $? "the way from the panel's server to the exit is blocked"
is "$($C $U/api/overview | J "d['exits']")" "[]" "and gone"
before=$(on lsrv cat /etc/fastlane/config.json | md5sum)
has "$(job '{"kind":"tunnel","exit":"ex","name":"ex7"}')" "both servers are as they were" "blocked: taken back"
is "$($C $U/api/overview | J "d['exits']")" "[]" "no exit is left at the entry"
is "$(on lsrv cat /etc/fastlane/config.json | md5sum)" "$before" "the exit's configuration is what it was"
until_ 30 ping_; ok $? "the first tunnel still works"

echo "### backup and restore"
$C -H 'X-FastLane: 1' -d '{"pass":"backup-pass"}' -o "$T/b.enc" $U/api/nodes/ir/backup; grep -q fastlane_backup_enc "$T/b.enc"; ok $? "an encrypted backup arrived"
grep -rqF backup-pass "$T"/*/*.out; is $? 1 "its password is in no log"
on lir grep -rqF backup-pass /var/lib/fastlane /etc/fastlane; is $? 1 "nor on the server"
R_(){ $C -H 'X-FastLane: 1' -H "X-Backup-Pass: $2" --data-binary "@$1" $U/api/nodes/ir/restore; }
has "$(R_ "$T/b.enc" wrong-pass)" "wrong backup password" "not with another password"
is "$(R_ "$T/b.enc" backup-pass)" '{"ok":true}' "restored"
until_ 40 ping_; ok $? "the tunnel works after it"

echo "### the center is gone"
on lcli systemctl stop fastlane; sleep 3
ping_; ok $? "the tunnel works without it"
on lir systemctl is-active -q fastlane-node; ok $? "the agent goes on trying"
on lcli systemctl start fastlane; sleep 2; C="$C -c $T/jar" P login '{"user":"admin","pass":"secret123"}' > /dev/null
until_ 60 online ir; ok $? "and comes back by itself"

echo "### the server decides"
on lir fastlane node allow none > /dev/null; not(){ [ "$(node_ ir "n['live']['hello']['allow']")" = "[]" ]; }; until_ 40 not; ok $? "the panel sees that nothing is allowed"
has "$(P nodes/jobs '{"kind":"restart","nodes":["ir"]}')" "node allow update" "refused, and it says what to do"
on lir fastlane node allow all > /dev/null

echo "### another center takes over"
# a new one from the key of the old one: the old server is lost
until_ 40 online ex
$C -H 'X-FastLane: 1' -d '{"pass":"center-pass"}' -o "$T/center.enc" $U/api/nodes/export; grep -q fastlane_backup_enc "$T/center.enc"; ok $? "the key of the center is saved"
on lcli systemctl stop fastlane
U2=https://127.0.0.1:2244; C2="on lir curl -sk --max-time 60 -b $T/jar2"
C2_="$C2 -c $T/jar2"; $C2_ -H 'X-FastLane: 1' -d '{"user":"admin","pass":"secret123"}' $U2/api/login > /dev/null
ip netns exec lmid nft flush chain ip f c
has "$($C2 -H 'X-FastLane: 1' -H 'X-Backup-Pass: nope-nope' --data-binary "@$T/center.enc" $U2/api/nodes/import)" "wrong" "not with another password"
is "$($C2 -H 'X-FastLane: 1' -H 'X-Backup-Pass: center-pass' -H 'X-Addrs: 192.168.3.2:2244' --data-binary "@$T/center.enc" $U2/api/nodes/import)" '{"ok":true}' "imported at the other entry"
on lsrv fastlane node move 192.168.3.2:2244 2>&1 | strip | grep -q "the panel answers at 192.168.3.2"; ok $? "the exit found it, and it proved to be the same"
seen(){ [ "$($C2 $U2/api/nodes | J "[n['live']['online'] for n in d['nodes'] if n['name']=='ex'][0]")" = True ]; }; until_ 40 seen; ok $? "connected to the new center"
# and with a new token to a center of its own key
on lcli systemctl start fastlane; sleep 2; C="$C -c $T/jar" P login '{"user":"admin","pass":"secret123"}' > /dev/null
T2=$(token ex2)
is "$($C2 -H 'X-FastLane: 1' -d "{\"token\":\"$T2\"}" $U2/api/nodes/ex/move | grep -o 'belongs to already')" "belongs to already" "a token of the same center is no move"

echo "### leave"
until_ 60 online ir; ok $? "the other server is back at the first panel"
is "$(P nodes/ir/remove '{}' | J "'unreached' in d or d")" "{'ok': True}" "removed, and the server was told"
gone(){ ! on lir test -e /etc/fastlane/node.json; }; until_ 20 gone; ok $? "it forgot the panel"
sleep 2; on lir systemctl is-active -q fastlane-node; is $? 3 "the agent ended"
ping_; ok $? "its tunnel works on"
has "$(P nodes/ex/remove '{}')" '"unreached":true' "one that is not there is removed only with force"
is "$(P nodes/ex/remove '{"force":true}')" '{"ok":true}' "with it"
has "$($C $U/api/audit | J "' '.join(a['action'] for a in d)" 2>/dev/null || $C $U/api/audit)" "node job tunnel" "the audit log has the jobs"
! grep -qE 'panic|DATA RACE' "$T"/*/*.out; ok $? "no crash"
on lsrv fastlane uninstall -y > "$T/un" 2>&1; ok $? "uninstalled"; on lsrv test -e /etc/systemd/system/fastlane-node.service; is $? 1 "the agent's unit too"
echo; echo "$pass passed, $fail failed"
[ $fail = 0 ] || { for h in lcli lir lsrv; do for f in "$T/$h"/*.out; do echo "--- $f"; tail -25 "$f"; done; done; cat "$T/join" "$T/join2"; exit 1; }
