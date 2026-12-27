#!/bin/bash
# Two exits ("locations") behind one entry; users of subnet A leave through exit 1, subnet B through exit 2.
set -u
cd "$(dirname "$0")/.."
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
cleanup(){ pkill -x fastlane 2>/dev/null; for n in lcli lsrv1 lsrv2; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
cleanup; trap cleanup EXIT
for n in lcli lsrv1 lsrv2; do ip netns add $n; ip netns exec $n ip link set lo up; done
i=0; for s in lsrv1 lsrv2; do i=$((i+1))
  ip link add c$i type veth peer name s$i; ip link set c$i netns lcli; ip link set s$i netns $s
  ip -n lcli addr add 10.0.$((i+1)).1/24 dev c$i; ip -n lcli link set c$i up
  ip -n $s addr add 10.0.$((i+1)).2/24 dev s$i; ip -n $s link set s$i up
  ip -n $s addr add 203.0.113.$i/32 dev lo      # the "internet" each exit can reach
done
# exit 1: noise-dns only; exit 2: fastlane + noise-dns
printf '1\n10.0.2.2\n1\n6\ny\ns1\nentry\nn\n' | ip netns exec lsrv1 $BIN setup -c $T/e1.json > $T/w1.out 2>&1
printf '1\n10.0.3.2\n2\n1,6\n\ny\ns2\nentry\nn\n' | ip netns exec lsrv2 $BIN setup -c $T/e2.json > $T/w2.out 2>&1
I1=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/w1.out | head -1); I2=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/w2.out | head -1)
ip netns exec lsrv1 $BIN run -c $T/e1.json > $T/x1.log 2>&1 &
ip netns exec lsrv2 $BIN run -c $T/e2.json > $T/x2.log 2>&1 &
sleep 2
printf '2\n%s\nde\n1\n10.8.0.0/24\n1\ny\n1m\n10\nn\nn\nn\n' "$I1" | ip netns exec lcli $BIN setup -c $T/entry.json > $T/we1.out 2>&1
printf '2\n%s\nnl\n1\n10.8.1.0/24\n1\ny\n1m\n10\nn\nn\nn\n' "$I2" | ip netns exec lcli $BIN setup -c $T/entry.json > $T/we2.out 2>&1
echo "entry config exits: $(python3 -c "import json;print([e['name'] for e in json.load(open('$T/entry.json'))['client']['exits']])")"
ip netns exec lcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
for i in $(seq 1 90); do [ $(grep -c 'ACTIVE carrier' $T/entry.log) -ge 2 ] && break; sleep 1; done
sed 's/\x1b\[[0-9;]*m//g' $T/entry.log | grep ACTIVE
echo "--- policy rules on entry"; ip -n lcli rule | grep 10.8
# simulate users: addresses from each user subnet
ip -n lcli addr add 10.8.0.5/32 dev lo; ip -n lcli addr add 10.8.1.5/32 dev lo
bad=0
[ $(grep -c 'ACTIVE carrier' $T/entry.log) -ge 2 ] || { echo "not both exits came up"; bad=1; }
# t FROM TO yes|no: does FROM reach TO, as it should?
t(){ local r=no; for i in 1 2 3; do ip netns exec lcli ping -c1 -W2 -I $1 $2 >/dev/null 2>&1 && { r=yes; break; }; done
  echo "--- user $1 reaches $2: $r (should be: $3)"; [ $r = $3 ] || bad=1; }
# 10.8.0.0/24 leaves through 'de' (which has 203.0.113.1), 10.8.1.0/24 through 'nl' (203.0.113.2)
t 10.8.0.5 203.0.113.1 yes; t 10.8.0.5 203.0.113.2 no; t 10.8.1.5 203.0.113.1 no; t 10.8.1.5 203.0.113.2 yes
echo "--- status"; ip netns exec lcli $BIN status | sed 's/\x1b\[[0-9;]*m//g'
[ $bad = 0 ] && echo PASS || { echo FAIL; exit 1; }
