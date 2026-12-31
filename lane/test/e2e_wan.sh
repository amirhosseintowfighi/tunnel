#!/bin/bash
# Speed of the carriers over a long, lossy link (what a loopback test cannot show).
#   LOSS=1 DELAY=42ms RATE=300 ONLY=1,9 test/e2e_wan.sh
# TRANSPORTS="kcp quic wss" measures xray, frp and backhaul with those ("-" = the usual one)
set -u
# LEAST=5: what every carrier must reach, in Mbit/s, for the test to pass
for b in xray frpc frps backhaul; do [ -n "${WANT:-}" ] || [ -x /usr/local/lib/fastlane/bin/$b ] || { echo "SKIP: $b is not installed (fastlane addon fetch)"; exit 77; }; done
cd "$(dirname "$0")/.."
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
cleanup(){ kill ${RES:-} ; pkill -f openssl.s_server; pkill -x fastlane; pkill -x wanlink; pkill -f '/fastlane/bin/'; for n in lcli lsrv; do ip netns del $n; done; rm -rf /run/fastlane "$T"; }
trap 'cleanup 2>/dev/null' EXIT; cleanup 2>/dev/null; mkdir -p $T
[ -n "${WANLINK:-}" ] && cp "$WANLINK" $T/wanlink || ${GO:-go} build -o $T/wanlink ./test/wanlink || exit 1
for n in lcli lsrv; do ip netns add $n; ip -n $n link set lo up; done
$T/wanlink -a wa -b wb -delay ${DELAY:-42ms} -loss ${LOSS:-0} -rate ${RATE:-300} -queue ${QUEUE:-60ms} &
sleep 0.5
ip link set wa netns lcli; ip link set wb netns lsrv
ip -n lcli addr add 10.0.1.2/24 dev wa; ip -n lcli link set wa up txqueuelen 10000 mtu 1500; ip -n lcli route add default dev wa
ip -n lsrv addr add 10.0.2.2/24 dev wb; ip -n lsrv link set wb up txqueuelen 10000 mtu 1500; ip -n lsrv route add default dev wb
for n in lcli lsrv; do ip netns exec $n sysctl -qw net.ipv4.tcp_congestion_control=bbr; done
names=$(grep -o '{Name: "[^"]*"' internal/config/catalog.go | cut -d'"' -f2)
WANT=${WANT:-fastlane fastlane-dns fastlane-raw sayeh noise-dns web-tls ssh xray frp backhaul}
SEL=$(for w in $WANT; do echo "$names" | grep -nx "$w" | cut -d: -f1; done | paste -sd,)
# one "y" for each warning about risky carriers
Y=; case " $WANT " in *" vxlan "*) Y='y\n';; esac; case " $WANT " in *" fastlane-raw "*) Y="${Y}y\n";; esac; case " $WANT " in *" fastlane-spoof "*) Y="${Y}y\n";; esac
W=
if [ -n "${TRANSPORTS:-}" ]; then
  num(){ local x i=1 l; case $1 in frp) l="- tcpmux kcp quic ws wss";; backhaul) l="- tcpmux ws wsmux wss wssmux";; xray) l="- reality-xhttp reality-grpc kcp ws httpupgrade xhttp grpc";; esac; for x in $l; do [ "$x" = "$2" ] && echo $i; i=$((i+1)); done; }
  read -r x f b <<< "$TRANSPORTS"; WANT="xray frp backhaul" SEL=12,13,14
  W="3\n$(num xray $x)\n"; case $x in ws|httpupgrade|xhttp|grpc) W+='\n';; esac; [ $x = kcp ] && W+='\n' || W+='\n\n'
  W+="$(num frp $f)\n\n"; [ $f = wss ] && W+='\n'; W+="$(num backhaul $b)\n\n"; case $b in wss*) W+='\n';; esac
fi
{ printf '1\n10.0.2.2\n1\n%s\n' "$SEL"; printf "$Y$W"; yes '' | head -40; } | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz | head -1); [ -n "$INV" ] || { sed 's/\x1b\[[0-9;]*m//g' $T/wiz | tail -30; exit 1; }
# the entry's address and the site Reality borrows its handshake from
python3 - $T/exit.json <<'P'
import json,sys
p=sys.argv[1]; d=json.load(open(p)); d['server']['clients'][0]['public_ip']='10.0.1.2'; json.dump(d,open(p,'w'))
P
mkdir -p /etc/netns/lsrv; echo "10.0.1.2 www.microsoft.com" > /etc/netns/lsrv/hosts
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout $T/k.pem -out $T/c.pem -days 2 -subj /CN=www.microsoft.com -addext subjectAltName=DNS:www.microsoft.com 2>/dev/null
ip netns exec lcli openssl s_server -accept 10.0.1.2:443 -cert $T/c.pem -key $T/k.pem -tls1_3 -alpn h2,http/1.1 -www -quiet >/dev/null 2>&1 &
# like systemd-resolved on a stock Ubuntu (PORT53=free: without it)
[ "${PORT53:-}" = free ] || ip netns exec lsrv python3 -c "
import socket,time
s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); s.bind(('127.0.0.53',53)); time.sleep(600)" & RES=$!
ip netns exec lsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 &
sleep 3
echo "### loss ${LOSS:-0}% each way, delay ${DELAY:-42ms} each way, ${RATE:-300} Mbit/s"
if [ -n "${BASE:-}" ]; then ip netns exec lsrv iperf3 -s -1 -D; ip netns exec lcli iperf3 -c 10.0.2.2 -R -P ${BASE} -t 4 | grep -E "receiver"; fi
for i in $(seq ${REPEAT:-1}); do
  printf "$Y" | FASTLANE_DEBUG=${DEBUG:-} ip netns exec lcli $BIN probe -allow-risky --invite "$INV" --out $T/report$i.json 2>&1 | sed 's/\x1b\[[0-9;]*m//g' | grep -E "${PAT:-✔|✘| ! |carriers are}"
done > $T/out
[ ${REPEAT:-1} = 1 ] && { cat $T/out; python3 test/check_report.py $T/report1.json ${LEAST:-5} "$WANT"; exit; }
python3 - $T/report*.json <<'P'
import json,sys
r={}
for f in sys.argv[1:]:
    for c in json.load(open(f))['results']: r.setdefault(c['name'],[]).append(c)
for n,l in r.items():
    g=lambda k:sorted(round(c.get(k) or 0) for c in l)
    print(f"  {n:13} down {g('down_mbps')}  up {g('up_mbps')}  up in {sum(c['up'] for c in l)}/{len(l)}")
P
