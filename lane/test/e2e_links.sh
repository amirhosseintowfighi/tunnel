#!/bin/bash
# frp, backhaul and xray through a link instead of straight to the exit: over which path
# their packets really go, that the automatic choice leaves a dead link and comes back,
# that the fixed ones stay, that the engines keep running with the same configuration, the
# size of the segments, and that a link lets nothing else through.
#   PART=wss     all three over link-wss: sizes, what is let through, fixed paths (default)
#   PART=auto    all three over link-wss: the automatic path
#   PART=kernel  frp over link-gre, link-6to4 and link-4in6 (needs ip_gre, sit, ip6_gre, IPv6)
#   lcli = Iran (entry), lmid = the path between, lsrv = exit
set -u
cd "$(dirname "$0")/.." || exit
PART=${PART:-wss}; BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d); LIB=/usr/local/lib/fastlane/bin; W=${WAIT:-1}
for b in xray frpc frps backhaul; do [ -x $LIB/$b ] || { echo "SKIP: $b is not installed (fastlane addon fetch)"; exit 77; }; done
if [ "$PART" = kernel ]; then
  modprobe -a ip_gre sit ip6_gre 2>/dev/null
  ip netns add probe || exit 1; why=
  ip -n probe link add g1 type gre remote 192.0.2.1 key 1 2>/dev/null || why="$why GRE"
  ip -n probe link add g2 type sit remote 192.0.2.1 2>/dev/null || why="$why 6in4"
  ip -n probe link add g3 type ip6gre remote 2001:db8::1 2>/dev/null || why="$why GRE-in-IPv6"
  ip netns del probe
  [ -z "$why" ] || { echo "SKIP: this kernel has no$why"; exit 77; }
fi
cleanup(){ pkill -x fastlane 2>/dev/null; sleep 1; pkill -f "$T/" 2>/dev/null; for n in lcli lmid lsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane /etc/netns/lsrv; }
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

if [ "$PART" = kernel ]; then
  ip -n lcli addr add 2001:db8:1::2/64 dev c0 nodad; ip -n lmid addr add 2001:db8:1::1/64 dev m0 nodad
  ip -n lmid addr add 2001:db8:2::1/64 dev m1 nodad; ip -n lsrv addr add 2001:db8:2::2/64 dev s0 nodad
  ip -n lcli -6 route add default via 2001:db8:1::1; ip -n lsrv -6 route add default via 2001:db8:2::1
  mid sysctl -qw net.ipv6.conf.all.forwarding=1
  ENGINES="frp"; LINKS="link-gre link-6to4 link-4in6"; PORTS=7000
  # ports of fastlane and frp, the exit's IPv6, which link and path, NAT, iface, client, its IPv4 and IPv6, service
  ANSWERS='1\n10.0.2.2\n1\n1,13,27,28,29\n\n\n\n2001:db8:2::2\n1\n1\ny\ns0\nentry\n10.0.1.2\n2001:db8:1::2\nn\n'
else
  ENGINES="frp backhaul xray"; LINKS="link-wss"; PORTS="7000, 3080, 2443"
  mkdir -p /etc/netns/lsrv; echo "10.0.2.1 site.test" > /etc/netns/lsrv/hosts
  openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout $T/k.pem -out $T/c.pem -days 2 -subj /CN=site.test -addext subjectAltName=DNS:site.test 2>/dev/null
  mid openssl s_server -accept 10.0.2.1:443 -cert $T/c.pem -key $T/k.pem -tls1_3 -alpn h2,http/1.1 -www -quiet >/dev/null 2>&1 &
  # ports: fastlane, xray + its site, frp, backhaul, link-wss + site, path, Host; the path of each engine
  ANSWERS='1\n10.0.2.2\n1\n1,12,13,14,30\n\n\n2443\nsite.test\n7000\n3080\n8443\n\n\n\n1\n1\n1\ny\ns0\nentry\nn\n'
fi
mid nft -f - <<N || exit 1
table inet path {
  counter straight { }
  counter pieces { }
  counter link-gre { }
  counter link-6to4 { }
  counter link-4in6 { }
  counter link-wss { }
  chain cut { }
  chain f {
    type filter hook forward priority 0; policy accept;
    tcp dport { $PORTS } counter name straight
    ip protocol 47 counter name link-gre
    ip protocol 41 counter name link-6to4
    meta l4proto 47 meta nfproto ipv6 counter name link-4in6
    tcp dport 8443 counter name link-wss
    ip frag-off & 0x3fff != 0 counter name pieces
    exthdr frag exists counter name pieces
    jump cut
  }
}
N
declare -A KEY=([link-gre]="ip protocol 47" [link-6to4]="ip protocol 41" [link-4in6]="meta nfproto ipv6 meta l4proto 47" [link-wss]="tcp dport 8443")
count(){ mid nft list counter inet path "$1" | grep -o 'bytes [0-9]*' | cut -d' ' -f2; }
sever(){ mid nft add rule inet path cut "$@" drop; }
mend(){ mid nft flush chain inet path cut; }

echo "### an exit with $ENGINES and $LINKS"
printf "$ANSWERS" | srv "$BIN" setup -c $T/exit.json > $T/wiz 2>&1
INV=$(strip < $T/wiz | grep -o 'FL2:[A-Za-z0-9_-]*' | head -1); [ -n "$INV" ] || { strip < $T/wiz | tail -30; exit 1; }
strip < $T/wiz | grep -q "A link has no encryption of its own"; ok $? "setup says what a link is"
srv "$BIN" run -c $T/exit.json >> $T/exit.log 2>&1 &
echo '{"role":"entry","approvals":1,"client":{"exits":[],"check_every":"2s","speed_test":false}}' > $T/entry.json
printf '0.0.0.0:2244\nsecret123\n' | "$BIN" panel-passwd -c $T/entry.json > /dev/null 2>&1
cli "$BIN" run -c $T/entry.json > $T/entry.log 2>&1 &
U=https://10.0.1.2:2244/api; C="cli curl -sk --max-time 30 -b $T/jar -H X-FastLane:1"
for _ in $(seq $((30*W))); do $C $U/login -o /dev/null && break; sleep .5; done
$C -c $T/jar -d '{"user":"admin","pass":"secret123"}' $U/login > /dev/null
$C -d "{\"invite\":\"$INV\",\"name\":\"de\",\"sources\":\"10.8.0.0/24\"}" $U/exits > /dev/null
q(){ $C $U/overview | python3 -c "
import json,sys
e=json.load(sys.stdin)['exits'][0]; c={x['name']:x for x in e['carriers']}
$1" 2>/dev/null; }
up(){ q "print(' '.join(sorted(n for n in c if c[n]['up'])))"; }
way(){ q "print(c['$1'].get('over','-'),c['$1'].get('way','-'))"; }
all(){ for e in $ENGINES; do [ "$(way $e)" = "$1" ] || return 1; done; }
await(){ local n=$(($1*2*W)) i; shift; for i in $(seq $n); do "$@" && { echo "  after $((i/2))s"; return; }; sleep .5; done; return 1; }
WANT=$(echo fastlane $ENGINES $LINKS | tr ' ' '\n' | sort | xargs)
everything(){ [ "$(up)" = "$WANT" ]; }
await 60 everything; ok $? "all up: $(up)"
L=${LINKS%% *}
await 30 all "$L gre"; ok $? "the invite sends the engines through $L"
declare -A DEV=([frp]=fl1frp [backhaul]=fl1bh [xray]=fl1xr [link-gre]=fl1lkg [link-6to4]=fl1lk6 [link-4in6]=fl1lk4 [link-wss]=fl1lkw)
addr(){ ip -n lcli -4 -br addr show ${DEV[$1]} | awk '{sub("/.*","",$3);print $3}'; }
peer(){ local a; a=$(addr $1); echo "${a%.*}.$((${a##*.}-1))"; }
passes(){ cli ping -q -c3 -i.2 -W2 -I "$(addr $1)" "$(peer $1)" >/dev/null; }
passall(){ for e in $ENGINES; do passes $e || return 1; done; }
pids(){ for p in frpc backhaul xray; do pgrep -x $p; done | xargs; }
files(){ for p in frpc backhaul xray; do for i in $(pgrep -x $p); do tr '\0' '\n' < /proc/$i/cmdline | grep '^/.*\.\(toml\|json\)$' | xargs -r cat; done; done; }
confs(){ files | sha256sum | cut -c1-16; }
srv iperf3 -s -D >/dev/null 2>&1; sleep .5
# flow ENGINE COUNTER: where the bytes of two seconds of traffic go
flow(){ local a b v; a=$(count "$2")
  v=$(cli timeout $((20*W)) iperf3 -c "$(peer $1)" -B "$(addr $1)" -t 2 -J 2>/dev/null | python3 -c "import json,sys;print(int(json.load(sys.stdin)['end']['sum_received']['bytes']))" 2>/dev/null); b=$(count "$2")
  [ "${v:-0}" -gt 100000 ] && [ $((b-a)) -gt "$v" ]; ok $? "$1: ${v:-0} bytes, $((b-a)) of them as $2"; }

echo "### through the link"
S0=$(count straight)
for l in $LINKS; do
  [ $l = $L ] || { for e in $ENGINES; do $C -d "{\"name\":\"$e\",\"over\":\"$l\"}" $U/exits/de/carriers/way > /dev/null; done; await 30 all "$l gre"; ok $? "moved to $l"; await 30 passall; ok $? "and packets pass"; }
  for e in $ENGINES; do flow $e $l; done
done
L=$l; n=$(($(count straight)-S0)); yes "almost nothing went straight ($n bytes)" test $n -lt 20000
is "$(files | grep -c '29502\|^remote_addr = .127.77')" "$(echo $ENGINES | wc -w)" "engines that connect to the relay"

P0=$(pids); C0=$(confs); yes "engines: $P0" test -n "$P0"
if [ "$PART" != auto ]; then
cli "$BIN" status | strip | grep "^ *frp" | grep -q "over $L"; ok $? "fastlane status shows the path"
echo "### size of the packets"
case $L in link-wss) M=1360;; link-gre) M=1380;; *) M=1280;; esac
for l in $LINKS; do
  case $l in link-wss) m=1360;; link-gre) m=1380;; *) m=1280;; esac
  is "$(ip -n lcli -o link show ${DEV[$l]} | grep -o 'mtu [0-9]*' | cut -d' ' -f2)" $m "MTU of $l"
done
is "$(mid nft list counter inet path pieces | grep -o 'packets [0-9]*')" "packets 0" "packets in pieces on the path"
MSS=$(cli ss -tiH state established src "$(addr $L)" | grep -o ' mss:[0-9]*' | cut -d: -f2 | sort -n | tail -1)
yes "segments of the engines fit: ${MSS:-none} bytes" test "${MSS:-9999}" -le $((M-40))

echo "### nothing else may use the link"
try(){ ip netns exec "$1" python3 -c "
import socket,sys
s=socket.socket(); s.settimeout(3); s.bind(('$2',0))
try: s.connect(('$3',$4))
except OSError: sys.exit(1)"; }
A=$(addr $L); R=$(peer $L)
try lcli "$A" "$R" 7000; ok $? "frp's port of the exit answers"
! try lcli "$A" "$R" 5201; ok $? "another port of the exit does not"
! try lsrv "$R" "$A" 2244; ok $? "the panel of the entry does not"
ip -n lcli route add 198.18.0.9/32 via "$R" dev ${DEV[$L]} onlink; ip -n lsrv addr add 198.18.0.9/32 dev s0
! try lcli "$A" 198.18.0.9 5201; ok $? "nothing is forwarded"
ip -n lcli route del 198.18.0.9/32; ip -n lsrv addr del 198.18.0.9/32 dev s0
$C -d "{\"carrier\":\"$L\"}" $U/exits/de/pin | grep -q 'link'; ok $? "the panel does not let users' traffic use it"

fi
if [ "$PART" != wss ]; then
echo "### the automatic path"
t=$SECONDS; sever ${KEY[$L]}; await 40 all "$L public"; ok $? "the link is cut: they take the public address ($((SECONDS-t))s)"
await 30 passall; ok $? "and packets pass"
for e in $ENGINES; do flow $e straight; done
q "print(c['${ENGINES%% *}'].get('way_note',''))" | grep -q .; ok $? "the panel says why: $(q "print(c['${ENGINES%% *}'].get('way_note',''))")"
n=0; for _ in $(seq 12); do mend; sleep .3; sever ${KEY[$L]}; sleep 1.7; all "$L public" || n=$((n+1)); done; is $n 0 "a link that works for moments only is not taken"
t=$SECONDS; mend; await 180 all "$L gre"; ok $? "the link works again: they return to it ($((SECONDS-t))s)"
await 30 passall; ok $? "and packets pass"
for e in $ENGINES; do flow $e $L; done
is "$(pids)" "$P0" "no engine was started again"; is "$(confs)" "$C0" "nor its configuration changed"

fi
if [ "$PART" != auto ]; then
echo "### the fixed paths"
set_way(){ for e in $ENGINES; do $C -d "{\"name\":\"$e\",\"over\":\"$L\",\"path\":\"$1\"}" $U/exits/de/carriers/way > /dev/null; done; }
set_way public; await 15 all "$L public"; ok $? "public"; await 30 passall; ok $? "packets pass"; flow "${ENGINES%% *}" straight
set_way gre; await 15 all "$L gre"; ok $? "gre"; await 30 passall; ok $? "packets pass"; flow "${ENGINES%% *}" $L
is "$(pids)" "$P0" "still the same engines"
sever ${KEY[$L]}; sleep $((25*W)); await 10 all "$L gre"; ok $? "the link is cut: they stay"
! passes "${ENGINES%% *}"; ok $? "and do not work, as asked"
is "$(q "print(e['active'])")" fastlane "the users go on with the other tunnel"
mend; await 60 passall; ok $? "and work again with the link"
for e in $ENGINES; do $C -d "{\"name\":\"$e\"}" $U/exits/de/carriers/way > /dev/null; done
await 30 all "- -"; ok $? "without the choice they go straight"; await 40 everything; ok $? "and are up"
flow "${ENGINES%% *}" straight
$C -d '{"name":"fastlane","over":"'$L'"}' $U/exits/de/carriers/way | grep -q 'not one of'; ok $? "other tunnels cannot use a link"
$C -d '{"name":"frp","over":"link-none"}' $U/exits/de/carriers/way | grep -q 'no link'; ok $? "nor can a link that is not there be used"
fi

echo "### it leaves nothing behind"
pkill -x fastlane; for _ in $(seq $((20*W))); do pgrep -x fastlane >/dev/null || break; sleep .5; done; sleep 1
is "$(for n in lcli lsrv; do ip netns exec $n nft list tables; done | grep -c fastlane_link)" 0 "firewall tables of links"
is "$(for n in lcli lsrv; do ip -n $n -br link; done | grep -c '^f[ls]1*lk')" 0 "devices"
grep -iE 'panic|DATA RACE' $T/entry.log $T/exit.log; is $? 1 "no crash in the logs"
echo "$pass passed, $fail failed"
[ $fail = 0 ] || { strip < $T/entry.log | tail -30; strip < $T/exit.log | tail -20; exit 1; }
