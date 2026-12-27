#!/bin/bash
# Uninstall: set up and run an exit and an entry, then remove FastLane from both
# (exit: "fastlane uninstall -y", entry: the wizard's Uninstall option) and check nothing is left.
set -u
cd "$(dirname "$0")/.."
# uninstall removes /usr/local/lib/fastlane (the bundled tunnels); keep a copy to put back afterwards
B=$(mktemp -d); [ -d /usr/local/lib/fastlane ] && cp -a /usr/local/lib/fastlane $B/
T=$(mktemp -d)
cleanup(){ pkill -x fastlane 2>/dev/null; for n in lcli lmid lsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane "$T"
  [ -d $B/fastlane ] && { rm -rf /usr/local/lib/fastlane; cp -a $B/fastlane /usr/local/lib/; }; rm -rf $B; }
pkill -x fastlane 2>/dev/null; for n in lcli lmid lsrv; do ip netns del $n 2>/dev/null; done; trap cleanup EXIT
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
# each "server" gets its own copy of the binary, since uninstall deletes it
BIN=${BIN:-$PWD/bin/fastlane}; cp $BIN $T/fl-exit; cp $BIN $T/fl-entry
for n in lcli lmid lsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns lcli; ip link set m0 netns lmid
ip link add m1 type veth peer name s0; ip link set m1 netns lmid; ip link set s0 netns lsrv
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli link set c0 up; ip -n lcli route add default via 10.0.1.1
ip -n lmid addr add 10.0.1.1/24 dev m0; ip -n lmid addr add 10.0.2.1/24 dev m1; ip -n lmid link set m0 up; ip -n lmid link set m1 up
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv link set s0 up; ip -n lsrv route add default via 10.0.2.1
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
printf '1\n10.0.2.2\n1\n1,2,5,6,7\n\ny\ns0\nentry\nn\n' | ip netns exec lsrv $T/fl-exit setup -c $T/exit.json > $T/wiz-exit.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz-exit.out | head -1); [ -n "$INV" ] || { strip < $T/wiz-exit.out | tail; exit 1; }
ip netns exec lsrv $T/fl-exit run -c $T/exit.json > $T/exit.log 2>&1 &
sleep 2
printf '2\n%s\nde\n1\n10.8.0.0/24\n1\nn\nn\nn\nn\n' "$INV" | ip netns exec lcli $T/fl-entry setup -c $T/entry.json > $T/wiz-entry.out 2>&1
ip netns exec lcli $T/fl-entry run -c $T/entry.json > $T/entry.log 2>&1 &
for i in $(seq 1 60); do grep -q 'ACTIVE carrier' $T/entry.log && break; sleep 1; done
echo "### before"
strip < $T/entry.log | grep -m1 ACTIVE
for n in lsrv lcli; do echo "  $n: links=$(ip -n $n -o link | awk -F': ' '{print $2}' | grep -cE '^(fl|fs)') nft=$(ip netns exec $n nft list tables | grep -c fastlane) rules=$(ip -n $n rule | grep -c '^1[0-9]\{4\}:') ping_off=$(ip netns exec $n sysctl -n net.ipv4.icmp_echo_ignore_all)"; done
echo "### uninstall exit (fastlane uninstall -y)"
ip netns exec lsrv $T/fl-exit uninstall -y -c $T/exit.json 2>&1 | strip | grep -E '✔|✘|!'
echo "### uninstall entry (wizard -> Uninstall -> yes -> delete config)"
printf '4\ny\ny\n' | ip netns exec lcli $T/fl-entry setup -c $T/entry.json 2>&1 | strip | grep -E '✔|✘|!'
sleep 1
echo "### after"
FAIL=0
for n in lsrv lcli; do
  L=$(ip -n $n -o link | awk -F': ' '{print $2}' | grep -cE '^(fl|fs)'); N=$(ip netns exec $n nft list tables | grep -c fastlane)
  R=$(ip -n $n rule | grep -c '^1[0-9]\{4\}:'); P=$(ip netns exec $n sysctl -n net.ipv4.icmp_echo_ignore_all)
  echo "  $n: links=$L nft=$N rules=$R ping_off=$P"; [ "$L$N$R$P" = 0000 ] || FAIL=1
done
P=$(pgrep -x fastlane | wc -l); echo "  fastlane processes: $P"; [ "$P" = 0 ] || FAIL=1
for f in $T/fl-exit $T/fl-entry $T/exit.json $T/entry.json $T/exit.secrets.json $T/exit.secrets.key $T/entry.secrets.json $T/entry.secrets.key; do [ -e $f ] && { echo "  still there: $f"; FAIL=1; }; done
[ $FAIL = 0 ] && echo "  PASS: nothing left" || { echo "  FAIL"; exit 1; }
