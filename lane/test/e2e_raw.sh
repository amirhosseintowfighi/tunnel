#!/bin/bash
# Raw carriers end to end: fastlane-raw (payload in raw TCP segments) and
# fastlane-spoof (forged-source UDP). Exit wizard -> run -> entry wizard -> run
# -> both carriers come up -> user TCP rides the active one.
set -u
cd "$(dirname "$0")/.." || exit
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
cleanup(){ pkill -x fastlane 2>/dev/null; for n in rcli rmid rsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
cleanup; trap cleanup EXIT
for n in rcli rmid rsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns rcli; ip link set m0 netns rmid
ip link add m1 type veth peer name s0; ip link set m1 netns rmid; ip link set s0 netns rsrv
ip -n rcli addr add 10.0.1.2/24 dev c0; ip -n rcli link set c0 up; ip -n rcli route add default via 10.0.1.1
ip -n rmid addr add 10.0.1.1/24 dev m0; ip -n rmid addr add 10.0.2.1/24 dev m1; ip -n rmid link set m0 up; ip -n rmid link set m1 up
ip -n rsrv addr add 10.0.2.2/24 dev s0; ip -n rsrv link set s0 up; ip -n rsrv route add default via 10.0.2.1
ip netns exec rmid sysctl -qw net.ipv4.ip_forward=1
# this path lets forged sources through; Ubuntu's default (2) would drop them here
for i in all m0 m1; do ip netns exec rmid sysctl -qw net.ipv4.conf.$i.rp_filter=0; done
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }

echo "### 1. exit wizard: fastlane-raw (9) + fastlane-spoof (10)"
# step1 index-host  index ; step2 carriers, two warnings (raw, spoof) accepted, raw-tcp port(enter=random), spoof port(enter=443),
# spoof entry addr, spoof exit addr ; step3 NAT y, iface ; step4 client name, entry public IP ; step6 no
printf '1\n10.0.2.2\n1\n9,10\ny\ny\n\n\n203.0.113.7\n198.51.100.9\ny\ns0\nentry\n10.0.1.2\nn\n' \
  | ip netns exec rsrv $BIN setup -c $T/exit.json > $T/wiz-exit.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz-exit.out | head -1)
[ -n "$INV" ] || { echo "no invite:"; strip < $T/wiz-exit.out | tail -25; exit 1; }
python3 - $T/exit.json <<'PY'
import json,sys
d=json.load(open(sys.argv[1]));
for c in d['server']['carriers']: print("  carrier",c['name'],"wire",c.get('wire'),"port",c.get('port'),"spoof",c.get('spoof_entry'),c.get('spoof_exit'))
PY
# exit must allow source spoofing out of its veth
ip netns exec rsrv sysctl -qw net.ipv4.conf.all.rp_filter=0
ip netns exec rsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 &
sleep 2

echo "### 2. entry wizard (no panel, strategy fastest)"
printf '2\n%s\nde\ny\ny\n1\n10.8.0.0/24\n1\ny\n1m\n10\nn\n' "$INV" \
  | ip netns exec rcli $BIN setup -c $T/entry.json > $T/wiz-entry.out 2>&1
python3 - $T/entry.json <<'PY'
import json,sys
d=json.load(open(sys.argv[1])); d['client']['check_every']='3s'; d['client']['speed_every']='20s'
json.dump(d,open(sys.argv[1],'w'),indent=2)
PY
ip netns exec rcli sysctl -qw net.ipv4.conf.all.rp_filter=0
ip netns exec rcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
up(){ python3 -c "import json;print(' '.join(c['name'] for c in json.load(open('/run/fastlane/de.json'))['carriers'] if c.get('up')))" 2>/dev/null; }
for i in $(seq 1 60); do grep -q 'ACTIVE carrier' $T/entry.log && break; sleep 1; done
# the second one can need a moment longer than the first
for i in $(seq 1 60); do UP=$(up); case "$UP" in *fastlane-raw*fastlane-spoof*|*fastlane-spoof*fastlane-raw*) break;; esac; sleep 1; done
echo "  carriers that came up:"
strip < $T/entry.log | grep -E 'is up|did not come up' | sed 's/^/    /'

echo "### 3. both raw carriers up?"
echo "  up: $UP"
rc=0
for n in fastlane-raw fastlane-spoof; do case " $UP " in *" $n "*) echo "  $n: UP";; *) echo "  $n: DOWN"; rc=1;; esac; done

echo "### 4. user TCP through the active carrier"
ip -n rcli addr add 10.8.0.5/32 dev lo; ip -n rsrv addr add 203.0.113.9/32 dev lo
# The first speed test may move the traffic to the faster carrier, and that ends
# open connections (each carrier has its own address): measure after it.
for i in $(seq 1 30); do python3 -c "import json;exit(any(not c.get('down_mbps') or not c.get('up_mbps') for c in json.load(open('/run/fastlane/de.json'))['carriers']))" 2>/dev/null && break; sleep 1; done
sleep 1; ip netns exec rsrv iperf3 -s -1 -B 203.0.113.9 >/dev/null 2>&1 &
sleep 1.5
ip netns exec rcli timeout 20 iperf3 -c 203.0.113.9 -B 10.8.0.5 -t 3 -J 2>/dev/null | python3 -c "import json,sys
try: v=json.load(sys.stdin)['end']['sum_received']['bits_per_second']/1e6
except Exception: v=0
print('  OK, %.0f Mbit/s' % v if v>5 else '  FAIL: %.1f Mbit/s' % v); exit(v<=5)" || rc=1

[ $rc = 0 ] && echo "PASS" || echo "FAIL"
exit $rc
