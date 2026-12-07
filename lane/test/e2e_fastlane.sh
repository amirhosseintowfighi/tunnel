#!/bin/bash
# Full E2E of the FastLane product through the nftables filter simulator:
#   wizard (exit) -> run exit -> tester probe -> wizard (entry) -> supervisor -> kill UDP/53 -> failover
set -u
cd "$(dirname "$0")/.."
BIN=$PWD/bin/fastlane; T=$(mktemp -d)
cleanup(){ pkill -x fastlane 2>/dev/null; for n in lcli lmid lsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
cleanup; trap cleanup EXIT
for n in lcli lmid lsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns lcli; ip link set m0 netns lmid
ip link add m1 type veth peer name s0; ip link set m1 netns lmid; ip link set s0 netns lsrv
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli link set c0 up; ip -n lcli route add default via 10.0.1.1
ip -n lmid addr add 10.0.1.1/24 dev m0; ip -n lmid addr add 10.0.2.1/24 dev m1; ip -n lmid link set m0 up; ip -n lmid link set m1 up
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv link set s0 up; ip -n lsrv route add default via 10.0.2.1
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
ip netns exec lmid nft -f - <<'NFT'
table inet f {
  chain fchain {
    type filter hook forward priority 0; policy accept;
    udp dport 53 @th,96,16 1 @th,81,4 0 accept
    udp sport 53 @th,96,16 1 @th,81,4 0 accept
    meta l4proto udp ct packets > 6 counter drop
    meta l4proto tcp ct bytes > 4096 counter drop
  }
}
NFT
echo "### 1. exit wizard (scripted answers)"
# type=exit, host, index, carriers, udp port, web port, sni, NAT, iface, client name, install service?
printf '1\n10.0.2.2\n1\n1,2,3,5,7\n\n\n\ny\ns0\nentry\nn\n' | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz-exit.out 2>&1
grep -E '✔|!|✘' $T/wiz-exit.out | sed 's/\x1b\[[0-9;]*m//g'
INV=$(grep -o 'FL1:[A-Za-z0-9_-]*' $T/wiz-exit.out | head -1)
[ -n "$INV" ] || { echo "no invite produced"; cat $T/wiz-exit.out; exit 1; }
ip netns exec lsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 &
sleep 2
echo; echo "### 2. tester probe from the 'Iran' side (invite only, filter ON)"
ip netns exec lcli $BIN probe --invite "$INV" --isp "TestISP" --out $T/report.json 2>&1 | sed 's/\x1b\[[0-9;]*m//g' | grep -E '✔|✘'
echo; echo "### 3. entry wizard + supervisor"
printf '2\n%s\nde\n1\n10.8.0.0/24\n1\n3h\nn\nn\n' "$INV" | ip netns exec lcli $BIN setup -c $T/entry.json > $T/wiz-entry.out 2>&1
grep -E '✔|✘' $T/wiz-entry.out | sed 's/\x1b\[[0-9;]*m//g'
python3 - $T/entry.json <<'PY'
import json,sys
p=sys.argv[1]; d=json.load(open(p)); d['client']['check_every']='3s'; json.dump(d,open(p,'w'),indent=2)
PY
ip netns exec lcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
for i in $(seq 1 120); do grep -q 'ACTIVE carrier' $T/entry.log && break; sleep 1; done
grep -E 'ACTIVE|probing|:  ' $T/entry.log | sed 's/\x1b\[[0-9;]*m//g'
ACTIVE=$(ip netns exec lcli $BIN status 2>/dev/null | sed 's/\x1b\[[0-9;]*m//g' | grep -o 'active: [a-z-]*')
echo "status: $ACTIVE"
echo "ip rules on entry:"; ip -n lcli rule | grep -E '10.8.0.0' 
echo; echo "### 4. block UDP/53 completely -> supervisor must fail over"
ip netns exec lmid nft insert rule inet f fchain udp dport 53 drop
ip netns exec lmid nft insert rule inet f fchain udp sport 53 drop
for i in $(seq 1 90); do grep -q 'failing over' $T/entry.log && break; sleep 1; done
for i in $(seq 1 90); do [ $(grep -c 'ACTIVE carrier' $T/entry.log) -ge 2 ] && break; sleep 1; done
grep -E 'dead|failing|ACTIVE|switching' $T/entry.log | sed 's/\x1b\[[0-9;]*m//g'
echo; echo "final status:"; ip netns exec lcli $BIN status | sed 's/\x1b\[[0-9;]*m//g'
cp $T/*.log /tmp/ 2>/dev/null; echo "logs in $T (copied to /tmp/{exit,entry}.log)"
