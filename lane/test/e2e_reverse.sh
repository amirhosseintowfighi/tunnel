#!/bin/bash
# Reversed carriers: the path lets no connection of the entry through to the
# exit, so the exit connects to the entry with frp, xray and backhaul. They come
# up from an invite, carry traffic and speed tests, serve a forwarded port, take
# over from each other and come back after a restart of either side. Then what
# a stranger, a wrong key and a stolen key get out of the entry's open ports.
# PART=main is the first half, PART=keys the second (default: both).
# Needs xray, frpc, frps and backhaul in /usr/local/lib/fastlane/bin.
set -u
cd "$(dirname "$0")/.." || exit
PART=${PART:-all}; BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d); rc=0; LIB=/usr/local/lib/fastlane/bin
for b in xray frpc frps backhaul; do [ -x $LIB/$b ] || { echo "SKIP: $b is not installed (fastlane addon fetch)"; exit 77; }; done
command -v iperf3 >/dev/null || { echo "SKIP: iperf3 is not installed"; exit 77; }
cleanup(){ pkill -x fastlane 2>/dev/null; sleep 1; pkill -f "$T/" 2>/dev/null; for n in tcli tmid tsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane /etc/netns/tcli "$T"; true; }
cleanup 2>/dev/null; mkdir -p $T; trap cleanup EXIT
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
ok(){ echo "  ok   $1"; }; bad(){ echo "  FAIL $1"; rc=1; }
check(){ local n=$1; shift; if "$@"; then ok "$n"; else bad "$n"; fi; }
for n in tcli tmid tsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns tcli; ip link set m0 netns tmid
ip link add m1 type veth peer name s0; ip link set m1 netns tmid; ip link set s0 netns tsrv
ip -n tcli addr add 10.0.1.2/24 dev c0; ip -n tcli link set c0 up; ip -n tcli route add default via 10.0.1.1
ip -n tmid addr add 10.0.1.1/24 dev m0; ip -n tmid addr add 10.0.2.1/24 dev m1; ip -n tmid link set m0 up; ip -n tmid link set m1 up
ip -n tsrv addr add 10.0.2.2/24 dev s0; ip -n tsrv link set s0 up; ip -n tsrv route add default via 10.0.2.1
ip netns exec tmid sysctl -qw net.ipv4.ip_forward=1
# from the entry to the exit only answers pass
ip netns exec tmid nft -f - <<'N'
table ip wall {
 chain f {
  type filter hook forward priority 0; policy accept;
  ip saddr 10.0.1.2 ip daddr 10.0.2.2 ct direction original counter drop
 }
}
N
# the site that the entry borrows for Reality
mkdir -p /etc/netns/tcli; echo "10.0.1.1 site.test" > /etc/netns/tcli/hosts
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout $T/k.pem -out $T/c.pem -days 2 -subj /CN=site.test -addext subjectAltName=DNS:site.test 2>/dev/null
cat > $T/site.py <<'P'
import http.server,ssl,sys
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self): self.send_response(200); self.send_header('Content-Length','13'); self.end_headers(); self.wfile.write(b'borrowed site')
s=http.server.ThreadingHTTPServer(('10.0.1.1',443),H); c=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
c.minimum_version=ssl.TLSVersion.TLSv1_3; c.set_alpn_protocols(['h2','http/1.1']); c.load_cert_chain(sys.argv[1]+'/c.pem',sys.argv[1]+'/k.pem')
s.socket=c.wrap_socket(s.socket,server_side=True,do_handshake_on_connect=False); s.serve_forever()
P
ip netns exec tmid python3 $T/site.py $T 2>/dev/null &

cat > $T/hello.py <<'P'
import socket,sys
s=socket.socket(); s.setsockopt(1,2,1); s.bind((sys.argv[1],int(sys.argv[2]))); s.listen(64)
while True:
    c,a=s.accept(); c.sendall(b'hello '+a[0].encode()+b'\n'); c.close()
P

echo "### 1. the wizards"
printf '1\n10.0.2.2\n1\n12,13,14\n2\n8443\nsite.test\n8443\n7000\n3080\ny\ns0\nentry\nnot-an-ip\n10.0.1.2\nn\n' | ip netns exec tsrv $BIN setup -c $T/exit.json > $T/we.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/we.out | head -1)
[ -n "$INV" ] || { strip < $T/we.out | tail -30; exit 1; }
check "the exit's wizard says which server needs the ports open" grep -q "TCP 7000 on the ENTRY server" $T/we.out
python3 - $T/exit.json <<'P' || rc=1
import json,sys
s=json.load(open(sys.argv[1]))['server']; c={x['name']:x for x in s['carriers']}
good=[(x['port'],x['direction'],x.get('sealed')) for x in c.values()]==[(8443,'reverse',True),(7000,'reverse',True),(3080,'reverse',True)] and s['clients'][0]['public_ip']=='10.0.1.2'
print('  ok   ports',{n:x['port'] for n,x in c.items()}) if good else (print('  FAIL',c),sys.exit(1))
P
printf '2\n%s\nde\n1\n10.8.0.0/24\n1\ny\n1m\n10\nn\nn\nn\nn\n' "$INV" | ip netns exec tcli $BIN setup -c $T/entry.json > $T/wen.out 2>&1
[ -s $T/entry.json ] || { strip < $T/wen.out | tail -20; exit 1; }
python3 - $T/entry.json <<'P'
import json,sys
d=json.load(open(sys.argv[1])); d['client'].update(check_every='2s',speed_every='30s',forwards=[{'id':1,'exit':'de','ports':'9000','proto':'tcp','to':9001}])
json.dump(d,open(sys.argv[1],'w'),indent=1)
P
run_exit(){ ip netns exec tsrv $BIN run -c $T/exit.json >> $T/exit.log 2>&1 & XPID=$!; }
run_entry(){ ip netns exec tcli $BIN run -c $T/entry.json >> $T/entry.log 2>&1 & EPID=$!; }
st(){ python3 -c "import json;d=json.load(open('/run/fastlane/de.json'));$1" 2>/dev/null; }
peer(){ case $1 in xr) echo 10.77.1.1;; frp) echo 10.77.1.5;; bh) echo 10.77.1.9;; esac; }
answers(){ ip netns exec tcli ping -c1 -W1 -I fl1$1 "$(peer $1)" >/dev/null 2>&1; }
pings(){ local n=0 c; for c in xr frp bh; do answers $c && n=$((n+1)); done; echo $n; }
wait_all(){ local i; for i in $(seq 1 $1); do [ "$(pings)" = 3 ] && { ok "all 3 up after ${i}s"; return 0; }; sleep 1; done; bad "only $(pings) of 3 up"; return 1; }

echo "### 2. they come up, with the entry first and the exit first"
run_entry; sleep 4; run_exit
wait_all 40 || { strip < $T/entry.log | tail -30; strip < $T/exit.log | tail -30; }
check "the entry cannot reach the exit itself" bash -c "! ip netns exec tcli timeout 2 bash -c '</dev/tcp/10.0.2.2/7777' 2>/dev/null"
check "the exit opened no port" bash -c "! ip netns exec tsrv ss -Hltn | grep -E ':(8443|7000|3080) '"
check "on the entry the helper programs listen on loopback only" bash -c "! ip netns exec tcli ss -Hltnp | grep -E 'frps|xray|backhaul' | grep -vE '127\.77\.'"
check "the status says that they are reversed" st "assert all(c['direction']=='reverse' for c in d['carriers']) and len(d['carriers'])==3"
if [ "$PART" != keys ]; then
echo "### 3. traffic"
ip netns exec tsrv iperf3 -s -D --pidfile $T/iperf.pid >/dev/null 2>&1; sleep .5
cat > $T/speed.py <<'P' # DEV PEER [-R]; iperf3's server needs a moment after each test, and says so before it measures
import json,subprocess,sys,time
c,peer,d=sys.argv[1],sys.argv[2],sys.argv[3:]
for _ in range(8):
    r=json.loads(subprocess.run(['timeout','20','iperf3','-c',peer,'--bind-dev','fl1'+c,'-t','2','-J']+d,capture_output=True,text=True).stdout or '{"error":"it hangs"}')
    e=r.get('error','')
    if r.get('intervals') or not any(x in e for x in ('busy','refused','reset by peer')): break
    time.sleep(.5)
v=r.get('end',{}).get('sum_received',{}).get('bits_per_second',0)/1e6
print('  %s %-4s %-3s %.0f Mbit/s %s'%('ok  ' if v>=5 else 'FAIL',c,' '.join(d),v,e)); sys.exit(v<5)
P
for c in xr frp bh; do for d in "" -R; do
  ip netns exec tcli python3 $T/speed.py $c "$(peer $c)" $d || rc=1
done; done
for i in $(seq 1 60); do st "assert all(c['down_mbps']>5 and c['verdict']=='good' for c in d['carriers'])" && break; sleep 1; done
check "FastLane's own speed test measured all of them" st "assert all(c['down_mbps']>5 and c['verdict']=='good' for c in d['carriers'])"
ip netns exec tsrv python3 $T/hello.py 0.0.0.0 9001 & sleep .5
fwd(){ ip netns exec tmid timeout 3 bash -c 'exec 3<>/dev/tcp/10.0.1.2/9000; head -1 <&3' 2>/dev/null; }
check "a forwarded port works through them" bash -c "[[ '$(fwd)' == hello* ]]"

echo "### 4. failover, and back"
A=$(st "print(d['active'])")
echo "  in use: $A"
PORT=$(python3 -c "import json;print([c['port'] for c in json.load(open('$T/exit.json'))['server']['carriers'] if c['name']=='$A'][0])")
ip netns exec tmid nft add rule ip wall f tcp dport $PORT drop; ip netns exec tmid nft add rule ip wall f tcp sport $PORT drop
for i in $(seq 1 30); do [ "$(st "print(d['active'])")" != "$A" ] && [[ "$(fwd)" == hello* ]] && break; sleep 1; done
N=$(st "print(d['active'])"); [ "$N" != "$A" ] && [ $i -lt 30 ] && ok "$A was cut: $N serves the port after ${i}s" || bad "no failover from $A (now $N)"
ip netns exec tmid nft flush chain ip wall f; ip netns exec tmid nft add rule ip wall f ip saddr 10.0.1.2 ip daddr 10.0.2.2 ct direction original drop
wait_all 60
echo "### 5. restarts"
pkill -x frpc; pkill -x frps; pkill -x xray; pkill -x backhaul; sleep 2; wait_all 40
kill $XPID; wait $XPID 2>/dev/null; sleep 2; run_exit; wait_all 60
kill $EPID; wait $EPID 2>/dev/null; sleep 1
left=$(ip netns exec tcli ss -Hltn | grep -cE '127\.77\.|:(8443|7000|3080) '); [ "$left" = 0 ] && ok "a stopped entry leaves no port open" || bad "$left ports left open"
for i in $(seq 1 20); do grep -q "the entry does not answer on TCP 10.0.1.2:7000" $T/exit.log && break; sleep 1; done
check "the exit says that the entry is out of reach" grep -q "the entry does not answer on TCP 10.0.1.2:7000" $T/exit.log
run_entry; wait_all 40

fi; if [ "$PART" != main ]; then
echo "### 6. strangers and stolen keys"
cat > $T/keys.py <<'P' # what somebody with the invite of the entry has
import base64,json,sys,zlib
c={x['name']:x for x in json.loads(zlib.decompress(base64.urlsafe_b64decode(sys.argv[1][4:]+'=='),-15))['carriers']}; T=sys.argv[2]; tok=c['frp']['token']
def frpc(name,token,body): open(f'{T}/{name}.toml','w').write(f'serverAddr="10.0.1.2"\nserverPort=7000\nauth.token="{token}"\ntransport.tcpMux=false\nlog.to="console"\n'+body)
tcp='[[proxies]]\nname="{n}"\ntype="tcp"\nlocalIP="127.0.0.1"\nlocalPort=1\nremotePort={p}\n'
frpc('wrong','0'*36,tcp.format(n='fastlane-frp',p=29000))
frpc('port',tok,tcp.format(n='fastlane-frp',p=6000))
frpc('stcp',tok,'[[proxies]]\nname="relay"\ntype="stcp"\nsecretKey="x"\nlocalIP="127.0.0.1"\nlocalPort=1\n')
frpc('socks',tok,'[[proxies]]\nname="fastlane-frp2"\ntype="tcp"\nremotePort=29000\n[proxies.plugin]\ntype="socks5"\n')
x=c['xray']; r=x['xray']
json.dump({"log":{"loglevel":"info"},"inbounds":[{"listen":"127.0.0.1","port":1080,"protocol":"socks"}],"outbounds":[{"protocol":"vless","settings":{"vnext":[{"address":"10.0.1.2","port":8443,"users":[{"id":r['uuid'],"encryption":"none"}]}]},
 "streamSettings":{"network":"tcp","security":"reality","realitySettings":{"serverName":r['sni'],"fingerprint":"chrome","publicKey":r['public_key'],"shortId":r['short_id']}}}]},open(T+'/steal.json','w'))
open(T+'/bh.toml','w').write(f'[client]\nremote_addr="10.0.1.2:3080"\ntransport="tcp"\ntoken="{c["backhaul"]["token"]}"\nlog_level="info"\n')
P
python3 $T/keys.py "$INV" $T || rc=1
ip netns exec tcli python3 $T/hello.py 127.0.0.1 9999 & sleep .3
ip netns exec tmid timeout 4 $LIB/frpc -c $T/wrong.toml > $T/wrong.out 2>&1
check "frp: a wrong token cannot log in" bash -c "grep -q 'login to the server failed' $T/wrong.out && ! grep -q 'login to server success' $T/wrong.out"
for n in port stcp socks; do
  ip netns exec tmid timeout 4 $LIB/frpc -c $T/$n.toml > $T/$n.out 2>&1
  if grep -q "login to server success" $T/$n.out && grep -q "start error" $T/$n.out && ! grep -q "start proxy success" $T/$n.out; then ok "frp: the stolen token logs in, but opens nothing ($n)"; else bad "frp, $n: $(strip < $T/$n.out | tail -2)"; fi
done
check "FastLane said no to frp's other proxies" grep -q "refused what an frp client asked for" $T/entry.log
ip netns exec tmid $LIB/xray run -c $T/steal.json > $T/steal.out 2>&1 & X=$!; sleep 1
for to in 127.0.0.1:9999 10.0.1.1:443 10.77.1.1:7777; do
  out=$(ip netns exec tmid timeout 5 curl -s --noproxy '' --max-time 4 -x socks5h://127.0.0.1:1080 http://$to/ 2>&1; echo "rc=$?")
  kill -0 $X 2>/dev/null || { bad "xray with the stolen id does not run: $(tail -1 $T/steal.out)"; break; }
  [[ "$out" == *hello* || "$out" == "rc=0" ]] && bad "xray: the stolen id reaches $to" || ok "xray: a proxy with the stolen id gets nothing from $to"
done
check "xray: it did reach the entry" grep -q "tunneling request to tcp:127.0.0.1:9999 via 10.0.1.2:8443" $T/steal.out
kill $X
ip netns exec tmid timeout 5 $LIB/backhaul -c $T/bh.toml > $T/bh.out 2>&1
grep -qi "established successfully" $T/bh.out && bad "backhaul: a client without the session got in" || ok "backhaul: a client that only knows the program's token is refused"
check "to a browser the xray port is the borrowed site" bash -c "ip netns exec tmid curl -sSk --noproxy '*' --http1.1 --max-time 5 --resolve site.test:8443:10.0.1.2 https://site.test:8443/ 2>&1 | tee $T/site.out | grep -q 'borrowed site'"
ip netns exec tmid python3 - <<'P' || rc=1
import socket,sys,time
def hold(n):
    l=[]
    for _ in range(n):
        s=socket.socket(); s.settimeout(2)
        try: s.connect(('10.0.1.2',3080)); l.append(s)
        except OSError: pass
    time.sleep(.5); alive=0
    for s in l:
        s.setblocking(False)
        try: alive+= s.recv(1)!=b''
        except BlockingIOError: alive+=1
        except OSError: pass
    return alive
n=hold(300); good=0<n<=128
print('  %s of 300 connections at once from one address %d are held'%('ok  ' if good else 'FAIL',n)); sys.exit(not good)
P
wait_all 20
echo "### 7. a port that is taken"
kill $EPID; wait $EPID 2>/dev/null
cat > $T/clash.py <<'P'
import json,sys
d=json.load(open(sys.argv[1])); d['client']['exits']=[]; d['client']['forwards']=[{'id':1,'exit':'x','ports':'7000','proto':'tcp'}]
json.dump(d,open(sys.argv[2],'w'))
P
python3 $T/clash.py $T/entry.json $T/clash.json
printf '2\n%s\nde\n' "$INV" | ip netns exec tcli $BIN setup -c $T/clash.json > $T/clash.out 2>&1
check "the entry's wizard refuses a port that is forwarded" grep -q "connects to TCP 7000 of this server for frp, but the forwarded port" $T/clash.out
fi
[ $rc = 0 ] && echo PASS || { echo FAIL; [ -n "${KEEP:-}" ] && cp -a "$T" "$KEEP"; strip < $T/entry.log | tail -15; strip < $T/exit.log | tail -15; }
exit $rc
