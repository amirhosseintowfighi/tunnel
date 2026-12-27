#!/bin/bash
# The most each carrier can move when only the processors limit it: two
# namespaces joined by a veth pair (no delay, no loss, no rate limit).
#   WANT="fastlane sayeh" SECS=4 test/bench.sh
#   PROF=/tmp/p with a binary built with -tags profile: CPU profiles of both sides
#   MEM=1: memory of both sides after the run
# "cores" is what FastLane and its helpers used on both servers together, plus
# "per server for 10G": cores one server would need for 10 Gbit/s at that cost.
set -u
cd "$(dirname "$0")/.."
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
cleanup(){ pkill -f openssl.s_server; pkill -x fastlane; pkill iperf3; pkill -f '/fastlane/bin/'; for n in lcli lsrv; do ip netns del $n; done; rm -rf /run/fastlane "$T"; }
trap 'cleanup 2>/dev/null' EXIT; cleanup 2>/dev/null; mkdir -p $T
for n in lcli lsrv; do ip netns add $n; ip -n $n link set lo up; done
ip link add wa numtxqueues 4 numrxqueues 4 type veth peer name wb numtxqueues 4 numrxqueues 4
ip link set wa netns lcli; ip link set wb netns lsrv
ip -n lcli addr add 10.0.1.2/24 dev wa; ip -n lcli link set wa up; ip -n lcli route add default dev wa
ip -n lsrv addr add 10.0.2.2/24 dev wb; ip -n lsrv link set wb up; ip -n lsrv route add default dev wb
for n in lcli lsrv; do ip netns exec $n sysctl -qw net.ipv4.tcp_congestion_control=bbr net.ipv4.conf.all.rp_filter=0; done
names=$(grep -o '{Name: "[^"]*"' internal/config/catalog.go | cut -d'"' -f2)
WANT=${WANT:-fastlane fastlane-dns fastlane-icmp fastlane-raw sayeh sayeh-dns noise-dns noise-icmp web-tls ssh xray frp backhaul lightway khaymali vxlan}
SEL=$(for w in $WANT; do echo "$names" | grep -nx "$w" | cut -d: -f1; done | paste -sd,)
# one "y" for each warning about risky carriers
Y=; case " $WANT " in *" vxlan "*) Y='y\n';; esac; case " $WANT " in *" fastlane-raw "*) Y="${Y}y\n";; esac; case " $WANT " in *" fastlane-spoof "*) Y="${Y}y\n";; esac
MORE=; [ "$WANT" = fastlane-spoof ] && MORE='443\n203.0.113.7\n198.51.100.9\n' # needs addresses, so it is measured on its own
{ printf '1\n10.0.2.2\n1\n%s\n' "$SEL"; printf "$Y$MORE"; yes '' | head -40; } | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz | head -1); [ -n "$INV" ] || { tail -30 $T/wiz; exit 1; }
python3 - $T/exit.json <<'P'
import json,sys
p=sys.argv[1]; d=json.load(open(p)); d['server']['clients'][0]['public_ip']='10.0.1.2'; json.dump(d,open(p,'w'))
P
mkdir -p /etc/netns/lsrv; echo "10.0.1.2 www.microsoft.com" > /etc/netns/lsrv/hosts
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout $T/k.pem -out $T/c.pem -days 2 -subj /CN=www.microsoft.com -addext subjectAltName=DNS:www.microsoft.com 2>/dev/null
ip netns exec lcli openssl s_server -accept 10.0.1.2:443 -cert $T/c.pem -key $T/k.pem -tls1_3 -alpn h2,http/1.1 -www -quiet >/dev/null 2>&1 &
FASTLANE_CPUPROFILE=${PROF:+$PROF.exit} ip netns exec lsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 &
sleep 2
printf "2\n%s\nde\n${Y}1\n10.8.0.0/24\n1\ny\n1m\n10\nn\n" "$INV" | ip netns exec lcli $BIN setup -c $T/entry.json > $T/wen 2>&1
python3 - $T/entry.json <<'P'
import json,sys
p=sys.argv[1]; d=json.load(open(p)); d['client']['speed_every']='24h'; d['client'].pop('panel',None); json.dump(d,open(p,'w'))
P
FASTLANE_CPUPROFILE=${PROF:+$PROF.entry} ip netns exec lcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
sleep ${UP:-12}
ip netns exec lsrv iperf3 -s -D >/dev/null 2>&1; sleep .3
python3 - "$T/entry.json" ${SECS:-4} ${P:-8} $WANT <<'P'
import json,sys,subprocess,os,glob,time
cfg=json.load(open(sys.argv[1])); secs,par,want=sys.argv[2],sys.argv[3],sys.argv[4:]
def mark():
    if os.environ.get('PROF'): subprocess.run(['pkill','-USR2','-f',' run -c '])
def cs(e): return {c['name']:c for c in e['carriers']}
ex=(cfg['client'].get('exits') or [cfg['client']])[0]; C=cs(ex); HZ=os.sysconf('SC_CLK_TCK')
def cpu():
    t=0
    for p in glob.glob('/proc/[0-9]*'):
        try:
            exe=os.readlink(p+'/exe'); f=open(p+'/stat').read().rsplit(')',1)[1].split()
        except OSError: continue
        if 'fastlane' in exe or os.path.basename(exe).startswith('fl-'): t+=int(f[11])+int(f[12])
    return t/HZ
def run(peer,addr,*a):
    mark(); c0,t0=cpu(),time.time()
    r=subprocess.run(['ip','netns','exec','lcli','timeout','20','iperf3','-c',peer,'-B',addr,'-t',secs,'-O','1','-P',par,'-J',*a],capture_output=True,text=True)
    c=(cpu()-c0)/(time.time()-t0); mark()
    try: return json.loads(r.stdout)['end']['sum_received']['bits_per_second']/1e6,c
    except Exception:
        if os.environ.get("LOGS"): print("   ",(r.stdout+r.stderr)[-300:],r.returncode)
        return 0,c
for n in want:
    if n not in C: print(f'  {n:14} not in the invite'); continue
    net=C[n]['subnet'].split('/')[0].rsplit('.',1); b=int(net[1])
    peer,addr=f'{net[0]}.{b+1}',f'{net[0]}.{b+2}'
    d,cd=run(peer,addr,'-R'); time.sleep(2) # the iperf3 server is still closing the first test
    u,cu=run(peer,addr); time.sleep(1)
    per=lambda m,c: f'{c/2/m*10000:5.1f}' if m>1 and c>.05 else '    -'
    print(f'  {n:14} down {d:7.0f}  up {u:7.0f} Mbit/s   cores {cd:.1f}/{cu:.1f}   per server for 10G {per(d,cd)}/{per(u,cu)}',flush=True)
P
[ -z "${MEM:-}" ] || ps -C "$(basename $BIN)" -o rss=,args= | cut -c1-90
[ -z "${LOGS:-}" ] || { grep -v "tuning" $T/exit.log $T/entry.log | tail -40; } || true
