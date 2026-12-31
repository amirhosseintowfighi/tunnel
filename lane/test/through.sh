# shellcheck shell=bash disable=SC2034
# Sourced by e2e_all: a connection of the VPN's users that is open while the traffic moves
# through every carrier of the exit, one after the other. Uses $BIN $T $INV and $WANT.
# lightway replaces every address by its own, so it is left out.
echo '{"role":"entry","approvals":1,"client":{"exits":[],"check_every":"2s","speed_test":false}}' > $T/entry.json
printf '0.0.0.0:2244\nsecret123\n' | $BIN panel-passwd -c $T/entry.json > /dev/null 2>&1
ip netns exec lcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
W="ip netns exec lcli curl -sk --max-time 60 -b $T/jar -H X-FastLane:1"; U=https://10.0.1.2:2244/api
for _ in $(seq 60); do $W $U/login -o /dev/null && break; sleep 1; done
$W -c $T/jar -d '{"user":"admin","pass":"secret123"}' $U/login > /dev/null
$W -d "{\"invite\":\"$INV\",\"name\":\"de\",\"sources\":\"10.8.0.0/24\"}" $U/exits > $T/r
for c in $WANT; do case $c in vxlan|gre|4in6|6to4) $W -d "{\"carrier\":\"$c\",\"on\":true,\"accept\":true}" $U/exits/de/approve > /dev/null;; esac; done
ip -n lcli addr add 10.8.0.5/32 dev lo; ip -n lsrv addr add 203.0.113.9/32 dev lo
ip netns exec lsrv python3 test/conn.py serve & CPID=$!
state(){ $W $U/overview | python3 -c "import json,sys
for c in json.load(sys.stdin)['exits'][0]['carriers']: print(c['name'],c['up'])" 2>/dev/null; }
for _ in $(seq 40); do grep -q 'connections go on' $T/entry.log && ! state | grep -v lightway | grep -q False && break; sleep 1; done
for k in push echo; do ip netns exec lcli python3 test/conn.py $k 203.0.113.9 7000 10.8.0.5 $T/c.$k 2>/dev/null & CPID="$CPID $!"; done
sleep 2; thru=0; n=0
echo "### one connection through every carrier"
for c in $WANT; do
  [ $c = lightway ] && continue
  n=$((n+1)); good=
  $W -d "{\"carrier\":\"$c\"}" $U/exits/de/switch > $T/r.$c & CPID="$CPID $!" # answers after it has watched the carrier for a while
  for _ in $(seq 60); do grep -q "\"active\": *\"$c\"" /run/fastlane/de.json 2>/dev/null && break; sleep 0.2; done
  t0=$(date +%s.%N)
  for _ in $(seq 50); do python3 -c "import sys;sys.exit(any(not float(open('$T/c.'+k).read())>$t0+.3 for k in ('push','echo')))" 2>/dev/null && { good=1; break; }; sleep 0.2; done
  if grep -q "\"active\": *\"$c\"" /run/fastlane/de.json && [ -n "$good" ]; then echo "  ✔ $c"; else echo "  ✘ $c $(cut -c1-150 $T/r.$c)"; thru=1; fi
done
[ $n -gt 0 ] || thru=1
kill $CPID 2>/dev/null
