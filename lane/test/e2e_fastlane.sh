#!/bin/bash
# Product E2E through the strict-path filter model:
#   exit wizard -> exit run -> entry wizard (with panel) -> supervisor (hot standby, speed tests)
#   -> panel login + API -> block UDP/53 -> automatic failover -> pin via panel
set -u
cd "$(dirname "$0")/.."
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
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
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
echo "### 1. exit wizard: fastlane, fastlane-dns, sayeh-dns, noise-dns, noise-icmp"
printf '1\n10.0.2.2\n1\n1,2,5,6,7\n\ny\ns0\nentry\nn\n' | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz-exit.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz-exit.out | head -1); [ -n "$INV" ] || { strip < $T/wiz-exit.out | tail; exit 1; }
ip netns exec lsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 &
sleep 2
echo "### 2. entry wizard with web panel"
printf '2\n%s\nde\n1\n10.8.0.0/24\n1\ny\n1m\n10\ny\n0.0.0.0:2244\nn\nn\n' "$INV" | ip netns exec lcli $BIN setup -c $T/entry.json > $T/wiz-entry.out 2>&1
strip < $T/wiz-entry.out | grep -E '✔|✘|Panel:' | sed 's/password [0-9a-f]*/password <hidden>/'
PASS=$(strip < $T/wiz-entry.out | grep -o 'password [0-9a-f]\{16\}' | awk '{print $2}')
python3 - $T/entry.json <<'PY'
import json,sys
p=sys.argv[1]; d=json.load(open(p)); d['client']['check_every']='3s'; d['client']['speed_every']='20s'; json.dump(d,open(p,'w'),indent=2)
PY
ip netns exec lcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
for i in $(seq 1 90); do grep -q 'ACTIVE carrier' $T/entry.log && break; sleep 1; done
strip < $T/entry.log | grep -E 'is up|did not come up|ACTIVE|web panel'
echo "### 3. panel"
C="ip netns exec lcli curl -sk --max-time 5 -c $T/jar -b $T/jar"
echo -n "  state before login: "; $C -o /dev/null -w '%{http_code}\n' https://10.0.1.2:2244/api/state
echo -n "  login:              "; $C -o /dev/null -w '%{http_code}\n' -H 'X-FastLane: 1' -d "{\"user\":\"admin\",\"pass\":\"$PASS\"}" https://10.0.1.2:2244/api/login
echo -n "  state:              "; $C https://10.0.1.2:2244/api/state | python3 -c "import json,sys;d=json.load(sys.stdin);e=d['exits'][0];print('active=',e['active'],'|',', '.join(f\"{c['name']}:{'up' if c['up'] else 'down'}:{c['down_mbps']:.0f}\" for c in e['carriers']))"
echo -n "  page served:        "; $C https://10.0.1.2:2244/ | grep -c '<title>FastLane</title>'
echo "### 3b. the active carrier answers pings but moves no data"
bad=0; no(){ echo "  FAIL: $*"; bad=1; }
active(){ python3 -c "import json;print(json.load(open('/run/fastlane/de.json'))['active'])"; }
pin(){ $C -o /dev/null -H 'X-FastLane: 1' -d "{\"carrier\":\"$1\"}" https://10.0.1.2:2244/api/exits/de/pin; }
until_active(){ for i in $(seq 1 $(($2*5))); do [ "$(active)" = $1 ] && return 0; sleep 0.2; done; return 1; }
for i in $(seq 1 50); do grep -q 'did not come up' $T/entry.log && break; sleep 1; done   # "fastlane" is blocked: all have been tried now
pin sayeh-dns; until_active sayeh-dns 3 || no "pin sayeh-dns not applied"
ip netns exec lsrv nft add table ip stall; ip netns exec lsrv nft add chain ip stall o '{ type filter hook output priority 0; }'
ip netns exec lsrv nft add rule ip stall o oifname fssydns ip length '>' 200 drop
$C -o /dev/null -H 'X-FastLane: 1' -d '{}' https://10.0.1.2:2244/api/exits/de/test; sleep 1
t0=$(date +%s%N); pin noise-dns; until_active noise-dns 20 || no "pin noise-dns not applied"
ms=$(( ($(date +%s%N)-t0)/1000000 )); echo "  pin while a speed test hangs: applied after ${ms} ms"; [ $ms -lt 3000 ] || no "the pin waited for the speed test"
pin sayeh-dns; until_active sayeh-dns 3 || no "pin sayeh-dns not applied"
pin ""; for i in $(seq 1 60); do [ "$(active)" != sayeh-dns ] && break; sleep 1; done
echo "  automatic: $(active) after ${i}s"; [ "$(active)" != sayeh-dns ] || no "traffic stays on the stalled carrier"
ip netns exec lsrv nft delete table ip stall
echo "### 4. block UDP/53 -> failover"
n0=$(grep -c 'ACTIVE carrier' $T/entry.log)
ip netns exec lmid nft insert rule inet f fchain udp dport 53 drop
ip netns exec lmid nft insert rule inet f fchain udp sport 53 drop
t0=$(date +%s)
for i in $(seq 1 90); do [ $(grep -c 'ACTIVE carrier' $T/entry.log) -gt $n0 ] && break; sleep 1; done
echo "  switched after $(( $(date +%s)-t0 ))s"
strip < $T/entry.log | grep -E 'stopped answering|ACTIVE' | tail -4
echo "### 5. pin via panel, then back to automatic"
$C -o /dev/null -w '  pin noise-icmp: %{http_code}\n' -H 'X-FastLane: 1' -d '{"carrier":"noise-icmp"}' https://10.0.1.2:2244/api/exits/de/pin
sleep 5
$C https://10.0.1.2:2244/api/state | python3 -c "import json,sys;e=json.load(sys.stdin)['exits'][0];print('  active=',e['active'],'pinned=',e.get('pinned'))"
$C -o /dev/null -w '  unpin: %{http_code}\n' -H 'X-FastLane: 1' -d '{"carrier":""}' https://10.0.1.2:2244/api/exits/de/pin
echo "### 6. user traffic follows the active carrier"
ip -n lcli addr add 10.8.0.5/32 dev lo; ip -n lsrv addr add 203.0.113.9/32 dev lo
ip netns exec lsrv iperf3 -s -1 -B 203.0.113.9 >/dev/null 2>&1 &
sleep 0.5
echo -n "  TCP 10.8.0.5 -> 203.0.113.9 via active carrier: "
ip netns exec lcli iperf3 -c 203.0.113.9 -B 10.8.0.5 -t 3 -J 2>/dev/null | python3 -c "import json,sys
try: print('OK, %.0f Mbit/s' % (json.load(sys.stdin)['end']['sum_received']['bits_per_second']/1e6))
except Exception: print('FAIL'); sys.exit(1)" || bad=1
echo "### 6b. ping through the tunnels while the exit ignores public pings (ICMP carriers)"
echo "  exit icmp_echo_ignore_all=$(ip netns exec lsrv sysctl -n net.ipv4.icmp_echo_ignore_all)"
UP=$(python3 -c "import json;print(' '.join(c['dev'] for c in json.load(open('/run/fastlane/de.json'))['carriers'] if c.get('up')))")
for d in $(ip -n lcli -o -4 addr | awk '$2 ~ /^fl/ {print $2"="$4}'); do
  case " $UP " in *" ${d%%=*} "*) ;; *) continue;; esac
  dev=${d%%=*}; a=${d#*=}; srv=$(python3 -c "import ipaddress,sys;n=ipaddress.ip_interface(sys.argv[1]).network;print(n.network_address+1)" $a)
  ip netns exec lcli ping -c 2 -W 2 -q -I $dev $srv >/dev/null 2>&1 && r=OK || { r=FAIL; bad=1; }
  echo "  ping exit tunnel address $srv via $dev: $r"
done
ip netns exec lcli ping -c 2 -W 2 -q -I 10.8.0.5 203.0.113.9 >/dev/null 2>&1 && r=OK || { r=FAIL; bad=1; }
echo "  ping from a user (10.8.0.5) to the exit (203.0.113.9) through the tunnel: $r"
ip netns exec lmid ping -c 2 -W 1 -q 10.0.2.2 >/dev/null 2>&1 && { r="answered (bad)"; bad=1; } || r="no reply (OK)"
echo "  ping the exit's public address from outside: $r"
echo "### 7. speed-test budget and on/off switch"
SP(){ $C https://10.0.1.2:2244/api/state | python3 -c "import json,sys;d=json.load(sys.stdin);p=d['exits'][0]['speed'];print('on=%s used=%.1fMB budget=%.1fGB per_round=%s every=%s note=%s'%(p['on'],p['used_bytes']/1e6,p['budget_bytes']/1e9,p['per_round'],p['interval'],p.get('note','')))"; }
echo "  $(SP)"
SET(){ $C -o /dev/null -w '%{http_code}' -H 'X-FastLane: 1' -d "{\"check_every\":\"3s\",\"speed_test\":$1,\"speed_every\":\"30s\",\"speed_bytes\":2097152,\"speed_budget_gb\":10,\"hysteresis\":1.2,\"strategy\":\"fastest\"}" https://10.0.1.2:2244/api/settings; }
echo "  turn off: $(SET false)"; sleep 4; a=$(SP); sleep 30; b=$(SP)
echo "  $a"; echo "  after 30s: $b"
[ "$(echo $a | grep -o 'used=[0-9.]*')" = "$(echo $b | grep -o 'used=[0-9.]*')" ] && echo "  no test traffic while off: OK" || no "test traffic while off"
echo "  turn on: $(SET true)"; sleep 1; echo "  $(SP)"
grep -q 'lower latency\|speed test false' $T/entry.log && echo "  log: $(strip < $T/entry.log | grep -E 'settings changed' | tail -1 | cut -c1-120)"
echo "### final status"; ip netns exec lcli $BIN status | strip
cp $T/entry.log /tmp/fl-entry.log
until_active noise-icmp 1 || no "not on the only carrier left"
[ $bad = 0 ] && echo PASS || { echo FAIL; exit 1; }
