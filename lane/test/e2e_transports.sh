#!/bin/bash
# Every transport of xray, frp and backhaul between an exit and an entry, three
# at a time: made by the wizard, taken over by the entry from the invite, ping
# and iperf3 both ways, and what somebody on the path or a scanner can see.
# PART=forward the entry connects; PART=cdn the same through something that opens
# the TLS like a CDN; PART=reverse the exit connects (default: all).
# ROUND="xray-transport frp-transport backhaul-transport [cdn.test]" runs that one alone.
# Needs xray, frpc, frps and backhaul in /usr/local/lib/fastlane/bin.
set -u
cd "$(dirname "$0")/.." || exit
PART=${PART:-all}; BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d); rc=0; LIB=/usr/local/lib/fastlane/bin
for b in xray frpc frps backhaul; do [ -x $LIB/$b ] || { echo "SKIP: $b is not installed (fastlane addon fetch)"; exit 77; }; done
command -v iperf3 >/dev/null || { echo "SKIP: iperf3 is not installed"; exit 77; }
cleanup(){ pkill -x fastlane 2>/dev/null; sleep 1; pkill -f "$T/" 2>/dev/null; for n in tcli tmid tsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane /etc/netns/tcli /etc/netns/tsrv "$T"; true; }
cleanup 2>/dev/null; mkdir -p $T; trap cleanup EXIT
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
ok(){ echo "  ok   $1"; }; bad(){ echo "  FAIL $1"; rc=1; }
for n in tcli tmid tsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns tcli; ip link set m0 netns tmid
ip link add m1 type veth peer name s0; ip link set m1 netns tmid; ip link set s0 netns tsrv
ip -n tcli addr add 10.0.1.2/24 dev c0; ip -n tcli link set c0 up; ip -n tcli route add default via 10.0.1.1
ip -n tmid addr add 10.0.1.1/24 dev m0; ip -n tmid addr add 10.0.2.1/24 dev m1; ip -n tmid link set m0 up; ip -n tmid link set m1 up
ip -n tsrv addr add 10.0.2.2/24 dev s0; ip -n tsrv link set s0 up; ip -n tsrv route add default via 10.0.2.1
ip netns exec tmid sysctl -qw net.ipv4.ip_forward=1
mkdir -p /etc/netns/tcli /etc/netns/tsrv
printf '10.0.1.1 site.test\n10.0.1.1 cdn.test\n' > /etc/netns/tcli/hosts; echo "10.0.2.1 site.test" > /etc/netns/tsrv/hosts
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout $T/k.pem -out $T/c.pem -days 2 -subj /CN=site.test -addext subjectAltName=DNS:site.test,DNS:cdn.test 2>/dev/null
cat > $T/site.py <<'P' # the site that Reality borrows
import http.server,ssl,sys
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self): self.send_response(200); self.send_header('Content-Length','13'); self.end_headers(); self.wfile.write(b'borrowed site')
s=http.server.ThreadingHTTPServer(('0.0.0.0',443),H); c=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
c.minimum_version=ssl.TLSVersion.TLSv1_3; c.set_alpn_protocols(['h2','http/1.1']); c.load_cert_chain(sys.argv[1]+'/c.pem',sys.argv[1]+'/k.pem')
s.socket=c.wrap_socket(s.socket,server_side=True,do_handshake_on_connect=False); s.serve_forever()
P
ip netns exec tmid python3 $T/site.py $T 2>/dev/null &
cat > $T/cdn.py <<'P' # takes TLS for cdn.test with its own certificate, reads everything, passes it on in TLS to the exit
import socket,ssl,sys,threading
T=sys.argv[1]; log=open(T+'/cdn.seen','ab',0)
c=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER); c.load_cert_chain(T+'/c.pem',T+'/k.pem'); c.set_alpn_protocols(['h2','http/1.1'])
def pipe(a,b):
    try:
        while d:=a.recv(65536): log.write(d); b.sendall(d)
    except OSError: pass
    for x in (a,b):
        try: x.shutdown(2)
        except OSError: pass
def one(s):
    try:
        a=c.wrap_socket(s,server_side=True); o=ssl.create_default_context(); o.check_hostname=False; o.verify_mode=ssl.CERT_NONE
        o.set_alpn_protocols([a.selected_alpn_protocol() or 'http/1.1']); b=o.wrap_socket(socket.create_connection(('10.0.2.2',8443)),server_hostname='cdn.test')
    except OSError: return
    for x in (a,b): x.setsockopt(6,socket.TCP_NODELAY,1)
    threading.Thread(target=pipe,args=(a,b),daemon=True).start(); pipe(b,a)
l=socket.create_server(('10.0.1.1',8443),backlog=64)
while True: threading.Thread(target=one,args=(l.accept()[0],),daemon=True).start()
P
cat > $T/sniff.py <<'P' # SECONDS WORD...: packets on the entry's line, and in how many each word is
import socket,sys,time
s=socket.socket(socket.AF_PACKET,socket.SOCK_RAW,socket.htons(3)); s.bind(('m0',0)); s.settimeout(.2)
end=time.time()+float(sys.argv[1]); w=[x.encode() for x in sys.argv[2:]]; n=0; seen=[0]*len(w)
while time.time()<end:
    try: p=s.recv(65535)
    except TimeoutError: continue
    n+=1
    for i,x in enumerate(w): seen[i]+=x in p
print(n,sum(seen),seen)
P
cat > $T/speed.py <<'P' # DEV PEER [-R]; iperf3's server needs a moment after each test, and says so before it measures
import json,subprocess,sys,time
dev,peer,d=sys.argv[1],sys.argv[2],sys.argv[3:]
for _ in range(8):
    r=json.loads(subprocess.run(['timeout','15','iperf3','-c',peer,'--bind-dev',dev,'-t','1','-J']+d,capture_output=True,text=True).stdout or '{"error":"it hangs"}')
    e=r.get('error','')
    if r.get('intervals') or not any(x in e for x in ('busy','refused','reset by peer')): break
    time.sleep(.3)
v=r.get('end',{}).get('sum_received',{}).get('bits_per_second',0)/1e6
print('%.0f'%v,e); sys.exit(v<5)
P
ip netns exec tsrv iperf3 -s >/dev/null 2>&1 &
num(){ # PROTO NAME: its number in the wizard, which leaves out UDP when the exit connects
  local l i=1 x; case $1 in
    frp) l="- tcpmux kcp quic ws wss";; backhaul) l="- tcpmux ws wsmux wss wssmux";; xray) l="- reality-xhttp reality-grpc kcp ws httpupgrade xhttp grpc";; esac
  for x in $l; do [ $DIR = reverse ] && [[ $x = kcp || $x = quic ]] && continue; [ $x = $2 ] && { echo $i; return; }; i=$((i+1)); done; }
peer(){ echo "10.77.1.$(( $1*4+1 ))"; }
round(){ # XRAY FRP BACKHAUL [CDN]: the transports, "-" for the usual one
  local x=$1 f=$2 b=$3 cdn=${4:-} way=3 in s i c n names=("xray $1" "frp $2" "backhaul $3") short=(xr frp bh)
  [ $DIR = reverse ] && way=4
  echo "### $DIR: xray $x, frp $f, backhaul $b${cdn:+, xray through a CDN}"
  in="1\n10.0.2.2\n1\n12,13,14\n$way\n$(num xray $x)\n"
  [ $DIR = forward ] && case $x in ws|httpupgrade|xhttp|grpc) in+="$cdn\n";; esac
  in+="8443\n"; [ -z "$cdn" ] && [ $x != kcp ] && in+="site.test\n"
  in+="$(num frp $f)\n7000\n"; [ $f = wss ] && in+="site.test\n"
  in+="$(num backhaul $b)\n3080\n"; case $b in wss*) in+="site.test\n";; esac
  in+="y\ns0\nentry\n"; [ $DIR = reverse ] && in+="10.0.1.2\n"; in+="n\n"
  rm -rf $T/w; mkdir $T/w
  # shellcheck disable=SC2059
  printf "$in" | ip netns exec tsrv $BIN setup -c $T/w/exit.json > $T/w/we.out 2>&1
  INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/w/we.out | head -1)
  [ -n "$INV" ] || { bad "the exit's wizard"; strip < $T/w/we.out | tail -30; return; }
  python3 - $T/w/exit.json "$x" "$f" "$b" $DIR <<'P' || { rc=1; return; }
import json,sys
c=json.load(open(sys.argv[1]))['server']['carriers']; got=[(x['port'],x.get('transport','-'),x.get('direction','forward')) for x in c]
want=[(p,t,sys.argv[5]) for p,t in zip((8443,7000,3080),sys.argv[2:5])]
if got!=want: sys.exit(f'  FAIL the wizard made {got}, not {want}')
P
  printf '2\n%s\nde\n1\n10.8.0.0/24\n1\ny\n1m\n10\nn\nn\nn\nn\n' "$INV" | ip netns exec tcli $BIN setup -c $T/w/entry.json > $T/w/wen.out 2>&1
  [ -s $T/w/entry.json ] || { bad "the entry's wizard"; strip < $T/w/wen.out | tail; return; }
  TOK=$(python3 -c "
import base64,json,sys,zlib
print(*[c['token'] for c in json.loads(zlib.decompress(base64.urlsafe_b64decode(sys.argv[1][4:]+'=='),-15))['carriers'] if c.get('token')])" "$INV")
  : > $T/cdn.seen; ip netns exec tmid python3 $T/sniff.py 5 NOT-FOR-YOUR-EYE '~!frp' Bearer $TOK > $T/w/start & s=$!
  ip netns exec tsrv $BIN run -c $T/w/exit.json > $T/w/exit.log 2>&1 & XP=$!
  # xray trusts only the public authorities in the program itself: for the CDN of this test, those of SSL_CERT_FILE
  if [ -n "$cdn" ]; then
    mv $LIB/xray $LIB/xray.real; printf '#!/bin/bash\nfor f; do case $f in */fl1xr/xray.json) sed -i '"'s/\"serverName\"/\"useSystemCA\": true, &/'"' "$f";; esac; done\nexec %s/xray.real "$@"\n' $LIB > $LIB/xray; chmod 755 $LIB/xray
    cp $LIB/xray.sum $LIB/xray.real.sum; echo "$(cut -d' ' -f1 $LIB/xray.real.sum) $(sha256sum < $LIB/xray | cut -d' ' -f1)" > $LIB/xray.sum # FastLane checks its programs
  fi
  sleep 1; SSL_CERT_FILE=$T/c.pem ip netns exec tcli $BIN run -c $T/w/entry.json > $T/w/entry.log 2>&1 & EP=$!
  for i in $(seq 1 30); do n=0; for c in 0 1 2; do ip netns exec tcli ping -c1 -W1 -I fl1${short[$c]} "$(peer $c)" >/dev/null 2>&1 && n=$((n+1)); done; [ $n = 3 ] && break; sleep 1; done
  [ $n = 3 ] || strip < $T/w/entry.log | tail -20
  wait $s; read -r n seen all < $T/w/start
  [ "$n" -gt 20 ] && [ "$seen" = 0 ] && ok "$n packets while they start: no token and no name of frp in them" || bad "seen while they start: $n packets, $all"
  for c in 0 1 2; do
    ip netns exec tmid python3 $T/sniff.py 2 NOT-FOR-YOUR-EYE > $T/w/seen & s=$!
    sleep .5; ip netns exec tcli ping -q -c4 -i.2 -s 200 -p 4e4f542d464f522d594f55522d455945 -I fl1${short[$c]} "$(peer $c)" > $T/w/ping 2>&1; i=$?
    wait $s; read -r n seen all < $T/w/seen
    up=$(ip netns exec tcli python3 $T/speed.py fl1${short[$c]} "$(peer $c)") || i=1
    down=$(ip netns exec tcli python3 $T/speed.py fl1${short[$c]} "$(peer $c)" -R) || i=1
    [ $i = 0 ] && [ "$n" -gt 4 ] && [ "$seen" = 0 ] && ok "$DIR ${names[$c]}: up $up down $down Mbit/s, text inside not readable" || bad "$DIR ${names[$c]}: ping $i, up $up down $down, seen $seen of $n"
  done
  if [ $DIR = forward ]; then H=10.0.2.2 N=tmid; else H=10.0.1.2 N=tmid; fi
  if [ $f = ws ]; then ip netns exec $N curl -sm5 "http://$H:7000/~!frp" | grep -q "Welcome to nginx" && ok "a scanner that asks for frp's path sees a site" || bad "the door of frp ws"; fi
  if [ $f = wss ]; then ip netns exec $N curl -skm5 "https://$H:7000/~!frp" | grep -q "Welcome to nginx" && ok "a scanner of frp wss sees a site" || bad "the door of frp wss"; fi
  case $b in wss*) ip netns exec $N curl -skm5 -H 'Authorization: Bearer x' "https://$H:3080/channel" | grep -q "Welcome to nginx" && ok "a scanner of backhaul $b sees a site" || bad "the door of backhaul $b";; esac
  if [ -n "$cdn" ]; then
    n=$(stat -c %s $T/cdn.seen 2>/dev/null || echo 0)
    [ "$n" -gt 1000000 ] && ! grep -qaE "NOT-FOR-YOUR-EYE|${TOK// /|}" $T/cdn.seen && ok "the CDN passed $((n>>20)) MB on and could read none of it" || bad "the CDN: $n bytes"
  fi
  [ -z "${KEEP:-}" ] || cp $T/w/*.log "$KEEP"
  kill $EP $XP; wait $EP $XP 2>/dev/null; [ ! -e $LIB/xray.real ] || { mv $LIB/xray.real $LIB/xray; mv $LIB/xray.real.sum $LIB/xray.sum; }
  n=$(for c in tcli tsrv; do ip netns exec $c ss -Hltun; done | grep -cE ':(8443|7000|3080) '); [ "$n" = 0 ] || bad "$n ports left open"
}
if [ -n "${ROUND:-}" ]; then DIR=${PART/all/forward}
  [ "${ROUND##* }" != cdn.test ] || { ip netns exec tmid python3 $T/cdn.py $T & sleep .5; }
  # shellcheck disable=SC2086
  round $ROUND; [ $rc = 0 ] && echo PASS || echo FAIL; exit $rc
fi
if [ $PART = forward ] || [ $PART = all ]; then DIR=forward
  round reality-xhttp tcpmux tcpmux
  round reality-grpc kcp ws
  round kcp quic wsmux
  round ws ws wss
  round httpupgrade wss wssmux
  round xhttp - -
  round grpc - -
fi
if [ $PART = cdn ] || [ $PART = all ]; then DIR=forward
  ip netns exec tmid python3 $T/cdn.py $T & sleep .5
  round ws - - cdn.test
  round xhttp - - cdn.test
fi
if [ $PART = reverse ] || [ $PART = all ]; then DIR=reverse
  round reality-xhttp tcpmux tcpmux
  round reality-grpc ws ws
  round ws wss wss
  round httpupgrade - wsmux
  round xhttp - wssmux
  round grpc - -
fi
[ $rc = 0 ] && echo PASS || echo FAIL
exit $rc
