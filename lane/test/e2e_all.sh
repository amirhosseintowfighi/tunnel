#!/bin/bash
# Every carrier type between an exit ns and an entry ns (no filter, then the strict filter).
#   FILTER=1 test/e2e_all.sh     -> with the nftables model of the strict Iranian path
#   KERNEL=1 test/e2e_all.sh     -> the carriers that need kernel modules (gre, sit, ip6gre) instead
#   IPSEC=1  test/e2e_all.sh     -> the carriers that the kernel encrypts instead
#   LOSSY=1  test/e2e_all.sh     -> over a lossy, rate-limited link between stock-tuned servers
set -u
cd "$(dirname "$0")/.."
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
cleanup(){ pkill -x fastlane 2>/dev/null; pkill -f 'lightway-(server|client)' 2>/dev/null; pkill -x khaymali 2>/dev/null; for n in lcli lmid lsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
cleanup; [ -n "${KEEP:-}" ] || trap cleanup EXIT
for n in lcli lmid lsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns lcli; ip link set m0 netns lmid
ip link add m1 type veth peer name s0; ip link set m1 netns lmid; ip link set s0 netns lsrv
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli link set c0 up; ip -n lcli route add default via 10.0.1.1
ip -n lmid addr add 10.0.1.1/24 dev m0; ip -n lmid addr add 10.0.2.1/24 dev m1; ip -n lmid link set m0 up; ip -n lmid link set m1 up
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv link set s0 up; ip -n lsrv route add default via 10.0.2.1
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
# LOSSY=1: a lossy, policed long-distance link like Iran -> Europe (~1% random loss each way,
# 100 Mbit/s policer) between servers with stock VPS defaults (cubic). (No netem in some kernels,
# so this models loss and rate, not delay.)
if [ "${LOSSY:-0}" = 1 ]; then
  for n in lcli lsrv; do ip netns exec $n sysctl -qw net.ipv4.tcp_congestion_control=cubic 2>/dev/null; done
  ip netns exec lmid nft -f - <<'NFT'
table inet lossy {
  chain lchain {
    type filter hook forward priority -10; policy accept;
    numgen random mod 1000 < 10 counter drop
    limit rate over 12 mbytes/second burst 512 kbytes counter drop
  }
}
NFT
fi
if [ "${FILTER:-0}" = 1 ]; then ip netns exec lmid nft -f - <<'NFT'
table inet f {
  chain fchain {
    type filter hook forward priority 0; policy accept;
    udp dport 53 @th,96,16 1 @th,81,4 0 accept
    udp sport 53 @th,96,16 1 @th,81,4 0 accept
    meta l4proto udp ct packets > 6 counter drop
    meta l4proto tcp ct bytes > 4096 counter drop
    ip protocol { gre, 47 } counter drop
  }
}
NFT
fi
names=$(grep -o '{Name: "[^"]*"' internal/config/catalog.go | cut -d'"' -f2)
WANT="fastlane fastlane-dns fastlane-icmp sayeh sayeh-dns noise-dns noise-icmp web-tls lightway khaymali vxlan web-wss"
CUT=
# What gets through the strict filter: DNS-shaped UDP on port 53, and ICMP. Khaymali
# and vxlan answer a small ping before they are cut.
[ "${FILTER:-0}" = 1 ] && { GOOD="fastlane-dns fastlane-icmp sayeh-dns noise-dns noise-icmp"; CUT="fastlane sayeh web-tls lightway khaymali vxlan web-wss"; }
if [ "${KERNEL:-0}" = 1 ]; then
  WANT=; why=
  can(){ ip -n lmid link add t0 type "$@" 2>/dev/null && ip -n lmid link del t0; }
  can gre local 10.0.1.1 remote 10.0.1.2 && WANT="golden-gre gre" || why="no gre"
  if can ip6gre local fd01::1 remote fd01::2; then WANT="$WANT 4in6"; can sit local 10.0.1.1 remote 10.0.1.2 && WANT="$WANT 6to4" || why="$why no sit"; else why="$why no ip6gre"; fi
  [ -z "$why" ] || echo "SKIP: this kernel has $why"
  [ -n "$WANT" ] || exit 77
  ip netns exec lmid sysctl -qw net.ipv6.conf.all.forwarding=1
  for x in "lcli fd01::2 c0" "lmid fd01::1 m0" "lmid fd02::1 m1" "lsrv fd02::2 s0"; do set -- $x; ip -n $1 -6 addr add $2/64 dev $3 nodad; done
  ip -n lcli -6 route add default via fd01::1; ip -n lsrv -6 route add default via fd02::1
fi
if [ "${IPSEC:-0}" = 1 ]; then
  WANT=; why=
  can(){ ip -n lmid link add t0 type "$@" 2>/dev/null && ip -n lmid link del t0; }
  has(){ for m in "$@"; do modprobe -q $m 2>/dev/null; [ -d /sys/module/$m ] || grep -q "/$m.ko" /lib/modules/"$(uname -r)"/modules.builtin 2>/dev/null || return 1; done; }
  if can xfrm if_id 7 && has esp4; then
    WANT="ipsec-udp ipsec-esp"
    can gre local 10.0.1.1 remote 10.0.1.2 && has fou && WANT="$WANT ipsec-fou" || why="no gre or fou"
    can ipip local 10.0.1.1 remote 10.0.1.2 && has mpls_router mpls_iptunnel && WANT="$WANT ipsec-moi" || why="$why no mpls"
  else why="no xfrm interface or no esp4"; fi
  [ -z "$why" ] || echo "SKIP: this kernel has $why"
  [ -n "$WANT" ] || exit 77
fi
SEL=${ONLY:-}; [ -n "$SEL" ] || SEL=$(for w in $WANT; do echo "$names" | grep -nx "$w" | cut -d: -f1; done | paste -sd,)
# answers: type, host, index, carriers, ports(fastlane,sayeh,web), sni, ports(lightway,khaymali,vxlan), web-wss (port, sni, path, Host), NAT, iface, client, entry ip, service
ANS='\n\n\n\n\n\n\n\n\n\n\ny\ns0\nentry\n10.0.1.2\nn\n'
[ "${KERNEL:-0}" = 1 ] && { ANS='y\ns0\nentry\n10.0.1.2\n'; [[ $WANT == *4in6* ]] && ANS="fd02::2\n${ANS}fd01::2\n"; ANS="${ANS}n\n"; }  # no ports to ask for
[ "${IPSEC:-0}" = 1 ] && ANS="$(printf '\\\\n%.0s' $WANT)"'y\ns0\nentry\nn\n'  # a port each
risky=$(grep -qE ' (vxlan|gre|4in6|6to4) ' <<< " $WANT " && [ -z "${ONLY:-}" ] && echo 'y\n')
printf "1\n10.0.2.2\n1\n$SEL\n$risky$ANS" | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz-exit.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz-exit.out | head -1)
[ -n "$INV" ] || { sed 's/\x1b\[[0-9;]*m//g' $T/wiz-exit.out | tail -30; exit 1; }
ip netns exec lsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 &
sleep 3
echo "### probe (filter=${FILTER:-0})"
printf "$risky" | FASTLANE_DEBUG=${DEBUG:-} ip netns exec lcli $BIN probe -allow-risky --invite "$INV" --out $T/report.json 2>&1 | sed 's/\x1b\[[0-9;]*m//g' | grep -E "${PAT:-✔|✘| ! |carriers are}"
grep -E 'not started|exited' $T/exit.log | sed 's/\x1b\[[0-9;]*m//g' | head
if [ -n "${ONLY:-}" ]; then exit; fi
# without a filter every carrier must carry traffic; with loss, less is asked of them
python3 test/check_report.py $T/report.json $([ "${LOSSY:-0}" = 1 ] && echo 0.5 || echo 1) "${GOOD:-$WANT}" "$CUT" || exit 1
if [ "${LOSSY:-0}${FILTER:-0}" = 00 ]; then . test/through.sh; [ $thru = 0 ] || { tail -30 $T/entry.log; exit 1; }; fi
[ "${KERNEL:-0}${IPSEC:-0}" = 00 ] || [ -z "$why" ] || exit 77
