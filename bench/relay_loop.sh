#!/bin/bash
# Golden-GRE relay pair on loopback: sender -> relayA --wire(dns|icmp)--> relayB -> sink
#   FACADE=dns|icmp  RATE=<Mbit/s or 0>  EXTRA="--fec 8:2 --keyfile F"  SIZE=1380  DUR=8
set -u
R=${RELAY:-./golden-gre-relay}
G=${UDPGEN:-./udpgen}
FACADE=${FACADE:-dns}; RATE=${RATE:-0}; SIZE=${SIZE:-1380}; DUR=${DUR:-8}; EXTRA=${EXTRA:-}
LOG=${LOGDIR:-/tmp/relay-bench-logs}; mkdir -p $LOG
pkill golden-gre-relay 2>/dev/null; pkill -f 'udpgen sink' 2>/dev/null; sleep 0.3
ITYPE=""; [ "$FACADE" = icmp ] && ITYPE="--itype ${ITYPE_N:-0}"
# relay A (sender side, 127.0.0.1) and relay B (receiver side, 127.0.0.2)
$R --facade $FACADE --bind 127.0.0.1 --peer 127.0.0.2 --local 127.0.0.1:7001 --reply 127.0.0.1:7005 $ITYPE $EXTRA >$LOG/relayA.$FACADE.log 2>&1 &
PA=$!
$R --facade $FACADE --bind 127.0.0.2 --peer 127.0.0.1 --local 127.0.0.2:7004 --reply 127.0.0.1:7003 $ITYPE $EXTRA >$LOG/relayB.$FACADE.log 2>&1 &
PB=$!
sleep 1
$G sink 127.0.0.1:7003 $((DUR+4)) > $LOG/sink.out 2>&1 &
SK=$!
sleep 0.5
c0=$(awk '{print $14+$15}' /proc/$PA/stat); d0=$(awk '{print $14+$15}' /proc/$PB/stat)
$G send 127.0.0.1:7001 $SIZE $DUR $RATE
c1=$(awk '{print $14+$15}' /proc/$PA/stat); d1=$(awk '{print $14+$15}' /proc/$PB/stat)
wait $SK
cat $LOG/sink.out
echo "  relay CPU: sender-side $((c1-c0)) ticks, receiver-side $((d1-d0)) ticks over ${DUR}s (100 ticks = 1 CPU-second)"
kill $PA $PB 2>/dev/null; wait 2>/dev/null
