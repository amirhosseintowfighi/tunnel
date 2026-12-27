#!/bin/bash
# SSH carrier end to end: exit wizard -> run -> entry wizard -> run -> carrier
# up -> user TCP rides the SSH pool.
set -u
cd "$(dirname "$0")/.."
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
cleanup(){ pkill -x fastlane 2>/dev/null; for n in hcli hmid hsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
cleanup; trap cleanup EXIT
for n in hcli hmid hsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns hcli; ip link set m0 netns hmid
ip link add m1 type veth peer name s0; ip link set m1 netns hmid; ip link set s0 netns hsrv
ip -n hcli addr add 10.0.1.2/24 dev c0; ip -n hcli link set c0 up; ip -n hcli route add default via 10.0.1.1
ip -n hmid addr add 10.0.1.1/24 dev m0; ip -n hmid addr add 10.0.2.1/24 dev m1; ip -n hmid link set m0 up; ip -n hmid link set m1 up
ip -n hsrv addr add 10.0.2.2/24 dev s0; ip -n hsrv link set s0 up; ip -n hsrv route add default via 10.0.2.1
ip netns exec hmid sysctl -qw net.ipv4.ip_forward=1
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
echo "### 1. exit wizard: ssh (carrier 11)"
printf '1\n10.0.2.2\n1\n11\n\ny\ns0\nentry\nn\n' | ip netns exec hsrv $BIN setup -c $T/exit.json > $T/we.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/we.out | head -1)
[ -n "$INV" ] || { strip < $T/we.out | tail -20; exit 1; }
python3 -c "import json;d=json.load(open('$T/exit.json'));c=d['server']['carriers'][0];print('  carrier',c['name'],'proto',c['proto'],'port',c['port'],'pool',c.get('ssh_pool'))"
ip netns exec hsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 &
sleep 2
echo "### 2. entry wizard"
printf '2\n%s\nde\n1\n10.8.0.0/24\n1\ny\n1m\n10\nn\n' "$INV" | ip netns exec hcli $BIN setup -c $T/entry.json > $T/wen.out 2>&1
python3 -c "import json;d=json.load(open('$T/entry.json'));d['client']['check_every']='3s';d['client']['speed_every']='20s';json.dump(d,open('$T/entry.json','w'),indent=2)"
ip netns exec hcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
EPID=$!
for i in $(seq 1 60); do grep -q 'ACTIVE carrier' $T/entry.log && break; sleep 1; done
strip < $T/entry.log | grep -E 'is up|did not come up' | sed 's/^/  /'
UP=$(python3 -c "import json;print(' '.join(c['name'] for c in json.load(open('/run/fastlane/de.json'))['carriers'] if c.get('up')))" 2>/dev/null)
echo "  up: $UP"; rc=0; case " $UP " in *" ssh "*) echo "  ssh: UP";; *) echo "  ssh: DOWN"; rc=1;; esac
echo "### 3. user TCP through the SSH pool"
ip -n hcli addr add 10.8.0.5/32 dev lo; ip -n hsrv addr add 203.0.113.9/32 dev lo
ip netns exec hsrv iperf3 -s -1 -B 203.0.113.9 >/dev/null 2>&1 &
sleep 0.5
ip netns exec hcli iperf3 -c 203.0.113.9 -B 10.8.0.5 -t 3 -J 2>/dev/null | python3 -c "import json,sys
try: print('  OK, %.0f Mbit/s'%(json.load(sys.stdin)['end']['sum_received']['bits_per_second']/1e6))
except Exception: print('  FAIL');exit(1)" || rc=1
echo "### 4. host-key pin: wrong pin must be refused"
kill $EPID 2>/dev/null; wait $EPID 2>/dev/null; sleep 2   # free the TUN, keep the exit running
python3 -c "import json;d=json.load(open('$T/entry.json'));d['client']['exits'][0]['carriers'][0]['server_pin']=''+('b'*43);json.dump(d,open('$T/bad.json','w'),indent=2)"
for x in json key; do cp $T/entry.secrets.$x $T/bad.secrets.$x; done
ip netns exec hcli timeout 12 $BIN run -c $T/bad.json > $T/bad.log 2>&1 &
BPID=$!; sleep 8; kill $BPID 2>/dev/null; wait $BPID 2>/dev/null
grep -q 'pin mismatch' $T/bad.log && echo "  wrong pin refused: OK" || { echo "  wrong pin NOT refused"; rc=1; }
[ $rc = 0 ] && echo PASS || echo FAIL
exit $rc
