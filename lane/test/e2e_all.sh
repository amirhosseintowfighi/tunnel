#!/bin/bash
# Every carrier type between an exit ns and an entry ns (no filter, then the strict filter).
#   FILTER=1 test/e2e_all.sh     -> with the nftables model of the strict Iranian path
set -u
cd "$(dirname "$0")/.."
BIN=$PWD/bin/fastlane; T=$(mktemp -d)
cleanup(){ pkill -x fastlane 2>/dev/null; pkill -f 'lightway-(server|client)' 2>/dev/null; pkill -x khaymali 2>/dev/null; for n in lcli lmid lsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
cleanup; [ -n "${KEEP:-}" ] || trap cleanup EXIT
for n in lcli lmid lsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns lcli; ip link set m0 netns lmid
ip link add m1 type veth peer name s0; ip link set m1 netns lmid; ip link set s0 netns lsrv
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli link set c0 up; ip -n lcli route add default via 10.0.1.1
ip -n lmid addr add 10.0.1.1/24 dev m0; ip -n lmid addr add 10.0.2.1/24 dev m1; ip -n lmid link set m0 up; ip -n lmid link set m1 up
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv link set s0 up; ip -n lsrv route add default via 10.0.2.1
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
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
# all carriers except golden-gre and gre (kernel modules missing in this sandbox)
SEL=${ONLY:-}; [ -n "$SEL" ] || SEL=$(python3 -c "
import json,sys
names=['fastlane','fastlane-dns','fastlane-icmp','sayeh','sayeh-dns','noise-dns','noise-icmp','web-tls','lightway','khaymali','golden-gre','vxlan','gre']
print(','.join(str(i+1) for i,n in enumerate(names) if n not in ('golden-gre','gre')))")
# answers: type, host, index, carriers, ports(fastlane,sayeh,web,lightway,khaymali,vxlan), sni, NAT, iface, client, entry ip, service
printf '1\n10.0.2.2\n1\n%s\n\n\n\n\n\n\n\ny\ns0\nentry\n10.0.1.2\nn\n' "$SEL" | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz-exit.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz-exit.out | head -1)
[ -n "$INV" ] || { sed 's/\x1b\[[0-9;]*m//g' $T/wiz-exit.out | tail -30; exit 1; }
ip netns exec lsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 &
sleep 3
echo "### probe (filter=${FILTER:-0})"
FASTLANE_DEBUG=${DEBUG:-} ip netns exec lcli $BIN probe --invite "$INV" --out $T/report.json 2>&1 | sed 's/\x1b\[[0-9;]*m//g' | grep -E "${PAT:-✔|✘}"
grep -E 'not started|exited' $T/exit.log | sed 's/\x1b\[[0-9;]*m//g' | head
cp $T/exit.log /tmp/all-exit.log
