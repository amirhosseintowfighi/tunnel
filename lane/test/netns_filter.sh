#!/bin/bash
# E2E: client ns -- [mid ns: nftables filter simulator] -- server ns, fastlane over real TUN.
#   test/netns_filter.sh <scenario>   scenario: udp | dns | auto
# The filter models *third-party measurements* of Iranian paths (UDP cut after ~6 pkts,
# TCP cut after ~4 KB, valid-looking DNS on :53 passes). It is NOT real Iranian DPI.
set -u
cd "$(dirname "$0")/.."
BIN=$PWD/bin/fastlane; SC=${1:-dns}; DUR=${DUR:-6}
case $SC in
  udp)  PORT=5353; FAC=udp ;;
  dns)  PORT=53;   FAC=dns ;;
  auto) PORT=53;   FAC=udp,dns ;;
  rakhsh) PORT=5353; FAC=rakhsh ;;   # UDP+DTLS+KCP+FEC+TUN
  rakhsh53) PORT=53; FAC=rakhsh ;;
esac
cleanup(){ pkill -x fastlane 2>/dev/null; pkill iperf3 2>/dev/null; for n in lcli lmid lsrv; do ip netns del $n 2>/dev/null; done; }
cleanup; trap cleanup EXIT
for n in lcli lmid lsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns lcli; ip link set m0 netns lmid
ip link add m1 type veth peer name s0; ip link set m1 netns lmid; ip link set s0 netns lsrv
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli link set c0 up; ip -n lcli route add default via 10.0.1.1
ip -n lmid addr add 10.0.1.1/24 dev m0; ip -n lmid addr add 10.0.2.1/24 dev m1; ip -n lmid link set m0 up; ip -n lmid link set m1 up
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv link set s0 up; ip -n lsrv route add default via 10.0.2.1
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
[ "${NOFILTER:-0}" = 1 ] || ip netns exec lmid nft -f - <<'NFT'
table inet f {
  chain fchain {
    type filter hook forward priority 0; policy accept;
    # "valid DNS" structural test: port 53, QDCOUNT==1, opcode==0
    udp dport 53 @th,96,16 1 @th,81,4 0 accept
    udp sport 53 @th,96,16 1 @th,81,4 0 accept
    meta l4proto udp ct packets > 6 counter drop
    meta l4proto tcp ct bytes > 4096 counter drop
  }
}
NFT
if [ $FAC = rakhsh ]; then
  K=$(mktemp -d); SPIN=$($BIN gencert $K/s | awk '{print $2}'); CPIN=$($BIN gencert $K/c | awk '{print $2}')
  ip netns exec lsrv $BIN server -proto rakhsh -listen 0.0.0.0:$PORT -cert $K/s -peer-pin $CPIN -tun fl0 >/tmp/fl-srv.log 2>&1 &
  sleep 0.5
  ip -n lsrv addr add 10.9.0.1/24 dev fl0; ip -n lsrv link set fl0 mtu 1200 up
  ip netns exec lcli $BIN client -proto rakhsh -server 10.0.2.2:$PORT -cert $K/c -peer-pin $SPIN -tun fl0 >/tmp/fl-cli.log 2>&1 &
  sleep 0.5
  ip -n lcli addr add 10.9.0.2/24 dev fl0; ip -n lcli link set fl0 mtu 1200 up
else
read SPRIV SPUB < <($BIN genkey | awk '{print $2}' | paste -sd' ')
read CPRIV CPUB < <($BIN genkey | awk '{print $2}' | paste -sd' ')
ip netns exec lsrv $BIN server -listen 0.0.0.0:$PORT -key $SPRIV -allow $CPUB -facade dns,udp -tun fl0 >/tmp/fl-srv.log 2>&1 &
sleep 0.5
ip -n lsrv addr add 10.9.0.1/24 dev fl0; ip -n lsrv link set fl0 mtu 1200 up
ip netns exec lcli $BIN client -server 10.0.2.2:$PORT -key $CPRIV -server-pub $SPUB -facade $FAC -tun fl0 >/tmp/fl-cli.log 2>&1 &
sleep 0.5
ip -n lcli addr add 10.9.0.2/24 dev fl0; ip -n lcli link set fl0 mtu 1200 up
fi
echo "== scenario=$SC facades=$FAC port=$PORT =="
ok=0; for i in $(seq 1 ${PINGS:-12}); do ip netns exec lcli ping -c1 -W1 10.9.0.1 >/dev/null 2>&1 && { ok=1; break; }; done
if [ $ok = 1 ]; then echo "ping through tunnel: OK (after $i tries)"; else echo "ping through tunnel: FAIL"; fi
if [ $ok = 1 ]; then
  ip netns exec lsrv iperf3 -s -1 -B 10.9.0.1 >/dev/null 2>&1 &
  sleep 0.5
  ip netns exec lcli iperf3 -c 10.9.0.1 -t $DUR -J 2>/dev/null | python3 -c "
import json,sys
try:
    e=json.load(sys.stdin)['end']; print('iperf3 TCP over tunnel: %.1f Mbit/s sent, %.1f received' % (e['sum_sent']['bits_per_second']/1e6, e['sum_received']['bits_per_second']/1e6))
except Exception as x: print('iperf3 FAILED', x)"
fi
echo "-- filter counters (drops) --"; ip netns exec lmid nft list ruleset | grep -E 'counter packets' | sed 's/^ *//'
echo "-- logs --"; tail -n 3 /tmp/fl-cli.log /tmp/fl-srv.log
