#!/bin/bash
# Loopback throughput of khaymali (exit + entry + port-forward) measured with iperf3.
# Keys/secret are generated fresh on every run (nothing is hardcoded).
#   KHAYMALI=./khaymali LABEL=udp EXIT_EXTRA="--udp-listen 127.0.0.1:4445 --camo-secret \$SEC --camo-fallback 127.0.0.1:9" \
#   ENTRY_EXIT="udp://127.0.0.1:4445" ENTRY_EXTRA="--camo-secret \$SEC --camo-sni example.com" ./khaymali_loop.sh
set -u
B=${KHAYMALI:-./khaymali}; LABEL=${LABEL:-tcp}; DUR=${DUR:-8}; WARM=${WARM:-3}
EXIT_EXTRA=${EXIT_EXTRA:-}; ENTRY_EXIT=${ENTRY_EXIT:-127.0.0.1:4443}; ENTRY_EXTRA=${ENTRY_EXTRA:-}
LOG=${LOGDIR:-/tmp/khaymali-bench-logs}; mkdir -p "$LOG"
read -r EXIT_PRIV EXIT_PUB < <($B keygen | awk '/^private:/{a=$2}/^public:/{b=$2}END{print a,b}')
read -r ENTRY_PRIV ENTRY_PUB < <($B keygen | awk '/^private:/{a=$2}/^public:/{b=$2}END{print a,b}')
export SEC=${SEC:-$($B secret | grep -oE '[0-9a-f]{64}' | head -1)}
pkill -f "khaymali (exit|entry)" 2>/dev/null; pkill iperf3 2>/dev/null; sleep 0.5
iperf3 -s -1 -B 127.0.0.1 -p 5201 >"$LOG/$LABEL.iperf-server.log" 2>&1 &
KHAYMALI_KEY=$EXIT_PRIV eval "exec $B exit --listen 127.0.0.1:4443 --allow $ENTRY_PUB --allow-private $EXIT_EXTRA" >"$LOG/$LABEL.exit.log" 2>&1 &
EXIT_PID=$!; sleep 1
KHAYMALI_KEY=$ENTRY_PRIV eval "exec $B entry --exit-pub $EXIT_PUB --exit '$ENTRY_EXIT' --socks 127.0.0.1:11080 --forward '15201@name=iperf,target=127.0.0.1:5201' $ENTRY_EXTRA" >"$LOG/$LABEL.entry.log" 2>&1 &
ENTRY_PID=$!; sleep "$WARM"
echo "== $LABEL: iperf3 through khaymali (${DUR}s) =="
c0=$(( $(awk '{print $14+$15}' /proc/$EXIT_PID/stat) + $(awk '{print $14+$15}' /proc/$ENTRY_PID/stat) ))
timeout $((DUR+15)) iperf3 -c 127.0.0.1 -p 15201 -t "$DUR" -J >"$LOG/$LABEL.iperf.json" 2>"$LOG/$LABEL.iperf.err"
c1=$(( $(awk '{print $14+$15}' /proc/$EXIT_PID/stat) + $(awk '{print $14+$15}' /proc/$ENTRY_PID/stat) ))
python3 - "$LOG/$LABEL.iperf.json" <<'PY'
import json,sys
try:
    e=json.load(open(sys.argv[1]))["end"]; s=e["sum_sent"]; r=e["sum_received"]
    print(f"  sent {s['bits_per_second']/1e6:.1f} Mbit/s  received {r['bits_per_second']/1e6:.1f} Mbit/s  retransmits={s.get('retransmits','?')}")
except Exception as ex: print("  FAILED:", ex)
PY
echo "  khaymali CPU (exit+entry): $((c1-c0)) ticks over ${DUR}s  (= $(awk -v t=$((c1-c0)) -v d=$DUR 'BEGIN{printf "%.2f",t/100/d}') cores)"
kill $ENTRY_PID $EXIT_PID 2>/dev/null; pkill iperf3 2>/dev/null
