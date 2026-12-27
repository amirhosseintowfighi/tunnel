#!/bin/bash
# Panel E2E: forwarded ports through a real tunnel, plans (speed, IPs, traffic, expiry),
# per-exit speed cap, history, speed-test jobs, API tokens, webhook and backup.
#   lcli = Iran (entry) server, lmid = the internet, lsrv = exit server
set -u
cd "$(dirname "$0")/.."
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
cleanup(){ pkill -x fastlane 2>/dev/null; pkill -f 'fl-e2e-web' 2>/dev/null; pkill iperf3 2>/dev/null; for n in lcli lmid lsrv; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane /etc/netns/lsrv; }
cleanup; trap cleanup EXIT
for n in lcli lmid lsrv; do ip netns add $n; ip netns exec $n ip link set lo up; done
ip link add c0 type veth peer name m0; ip link set c0 netns lcli; ip link set m0 netns lmid
ip link add m1 type veth peer name s0; ip link set m1 netns lmid; ip link set s0 netns lsrv
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli link set c0 up; ip -n lcli route add default via 10.0.1.1
ip -n lmid addr add 10.0.1.1/24 dev m0; ip -n lmid addr add 10.0.1.3/24 dev m0; ip -n lmid addr add 10.0.2.1/24 dev m1
ip -n lmid link set m0 up; ip -n lmid link set m1 up
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv link set s0 up; ip -n lsrv route add default via 10.0.2.1
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
pass=0; fail=0
ok(){ if [ $# -ge 2 ] && [ "$1" = 1 ]; then echo "  ✔ $2"; pass=$((pass+1)); else echo "  ✘ ${2:-$1}"; fail=$((fail+1)); fi; }

echo "### setup: exit (fastlane, fastlane-dns) + entry with panel"
printf '1\n10.0.2.2\n1\n1,2\n\ny\ns0\nentry\nn\n' | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz-exit.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz-exit.out | head -1); [ -n "$INV" ] || { strip < $T/wiz-exit.out | tail; exit 1; }
# the exit resolves api.telegram.org to a stand-in on itself (for the Telegram relay test)
mkdir -p /etc/netns/lsrv; { cat /etc/hosts; echo '10.0.2.2 api.telegram.org'; } > /etc/netns/lsrv/hosts
ip netns exec lsrv $BIN run -c $T/exit.json > $T/exit.log 2>&1 &
sleep 2
printf '2\n%s\nde\n1\n10.8.0.0/24\n1\ny\n1m\n10\ny\n0.0.0.0:2244\nn\nn\n' "$INV" | ip netns exec lcli $BIN setup -c $T/entry.json > $T/wiz-entry.out 2>&1
PASS=$(strip < $T/wiz-entry.out | grep -o 'password [0-9a-f]\{16\}' | awk '{print $2}')
[ -n "$PASS" ] || { strip < $T/wiz-entry.out | tail -20; exit 1; }
python3 - $T/entry.json <<'PY'
import json,sys
p=sys.argv[1]; d=json.load(open(p)); d['client']['check_every']='3s'; json.dump(d,open(p,'w'),indent=2)
PY
rm -f /var/lib/fastlane/metrics.gob.gz /var/lib/fastlane/forwards.json; ip netns exec lcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
for i in $(seq 1 60); do grep -q 'ACTIVE carrier' $T/entry.log && break; sleep 1; done
strip < $T/entry.log | grep -E 'ACTIVE' | head -2

U=https://10.0.1.2:2244
C="ip netns exec lcli curl -sk --max-time 8 -c $T/jar -b $T/jar"
P(){ $C -H 'X-FastLane: 1' -H 'Content-Type: application/json' -d "$2" $U/api/$1; }
J(){ python3 -c "import json,sys;d=json.load(sys.stdin);print($1)"; }
$C -o /dev/null -H 'X-FastLane: 1' -d "{\"user\":\"admin\",\"pass\":\"$PASS\"}" $U/api/login
ok $([ "$($C -o /dev/null -w '%{http_code}' $U/api/overview)" = 200 ] && echo 1) "logged in, overview answers"
ok $($C $U/ | grep -q 'assets/app.js' && echo 1) "new panel page served"
ok $([ "$($C -o /dev/null -w '%{http_code}' $U/assets/estedad-arabic.woff2)" = 200 ] && echo 1) "font served"

echo "### services on the exit"
ip netns exec lsrv bash -c "cd $T && head -c 8000000 /dev/urandom > big && exec -a fl-e2e-web python3 -m http.server 8080 --bind 0.0.0.0" >/dev/null 2>&1 &
ip netns exec lsrv iperf3 -s -D -p 5201
for i in $(seq 1 60); do [ "$(ip netns exec lsrv ss -Hltn | grep -cE ':(8080|5201) ')" -ge 2 ] && break; sleep 0.5; done

echo "### 1. forward a port to the exit"
R=$(P forwards '{"exit":"de","ports":"8080","proto":"tcp","label":"web"}'); echo "  $R"
ID=$(echo "$R" | J "d['id']")
sleep 1
code=$(ip netns exec lmid curl -s --max-time 5 -o /dev/null -w '%{http_code}' http://10.0.1.2:8080/big)
ok $([ "$code" = 200 ] && echo 1) "internet -> entry:8080 -> tunnel -> exit:8080 (HTTP $code)"
ok $([ "$(P forwards '{"exit":"de","ports":"8080","proto":"tcp"}' | grep -c error)" = 1 ] && echo 1) "overlapping port refused"
ok $([ "$(P forwards '{"exit":"de","ports":"2244","proto":"tcp"}' | grep -c error)" = 1 ] && echo 1) "panel port refused"
sleep 11
F=$($C $U/api/forwards)
rx=$(echo "$F" | J "[f for f in d if f['id']==$ID][0]['month']['rx']+[f for f in d if f['id']==$ID][0]['month']['tx']")
ok $([ "$rx" -gt 7000000 ] && echo 1) "traffic counted: $rx bytes"
cl=$($C "$U/api/forwards/clients?id=$ID")
echo "  clients: $cl" | cut -c1-160

echo "### 2. plan: speed cap 20 Mbit/s on an iperf port"
R=$(P forwards '{"exit":"de","ports":"5201","proto":"tcp","plan":{"customer":"test","rate_mbit":20}}'); ID2=$(echo "$R" | J "d['id']")
sleep 1
mb=$(ip netns exec lmid iperf3 -c 10.0.1.2 -p 5201 -t 8 -J 2>/dev/null | J "round(d['end']['sum_received']['bits_per_second']/1e6,1)")
ok $(python3 -c "print(1 if 16<=$mb<=22.5 else 0)") "download capped near 20 Mbit/s: $mb"
P forwards/plan "{\"id\":$ID2,\"plan\":{\"customer\":\"test\"}}" >/dev/null
sleep 1
mb2=$(ip netns exec lmid iperf3 -c 10.0.1.2 -p 5201 -t 3 -J 2>/dev/null | J "round(d['end']['sum_received']['bits_per_second']/1e6,1)")
ok $(python3 -c "print(1 if $mb2>40 else 0)") "cap removed: $mb2 Mbit/s"

echo "### 3. plan: one IP at a time"
P forwards/plan "{\"id\":$ID,\"plan\":{\"customer\":\"ali\",\"max_ips\":1}}" >/dev/null
sleep 1
a=$(ip netns exec lmid curl -s --max-time 4 --interface 10.0.1.1 -o /dev/null -w '%{http_code}' http://10.0.1.2:8080/)
b=$(ip netns exec lmid curl -s --max-time 4 --interface 10.0.1.3 -o /dev/null -w '%{http_code}' http://10.0.1.2:8080/)
ok $([ "$a" = 200 ] && [ "$b" != 200 ] && echo 1) "first IP served ($a), second IP refused ($b)"

echo "### 4. plan: traffic quota closes the port"
P forwards/plan "{\"id\":$ID,\"plan\":{\"customer\":\"ali\",\"quota_gb\":0.005},\"restart\":true}" >/dev/null
ip netns exec lmid curl -s --max-time 5 -o /dev/null http://10.0.1.2:8080/big
sleep 12
st=$($C $U/api/forwards | J "[f for f in d if f['id']==$ID][0]['closed']")
c=$(ip netns exec lmid curl -s --max-time 3 -o /dev/null -w '%{http_code}' http://10.0.1.2:8080/)
ok $([ "$st" = quota ] && [ "$c" != 200 ] && echo 1) "closed=$st, request now gets $c"
P forwards/renew "{\"id\":$ID,\"days\":30,\"reset\":true}" >/dev/null; sleep 1
c=$(ip netns exec lmid curl -s --max-time 3 -o /dev/null -w '%{http_code}' http://10.0.1.2:8080/)
ok $([ "$c" = 200 ] && echo 1) "renewed with a new period: open again ($c)"

echo "### 5. plan: expiry"
P forwards/plan "{\"id\":$ID,\"plan\":{\"customer\":\"ali\",\"expires\":$(( $(date +%s) - 60 ))}}" >/dev/null; sleep 1
st=$($C $U/api/forwards | J "[f for f in d if f['id']==$ID][0]['closed']")
c=$(ip netns exec lmid curl -s --max-time 3 -o /dev/null -w '%{http_code}' http://10.0.1.2:8080/)
ok $([ "$st" = expired ] && [ "$c" != 200 ] && echo 1) "closed=$st, request gets $c"
P forwards/plan "{\"id\":$ID,\"plan\":null}" >/dev/null; sleep 1

echo "### 6. per-exit speed cap"
P exits/de/limits '{"rate_mbit":25}' >/dev/null; sleep 1
mb=$(ip netns exec lmid iperf3 -c 10.0.1.2 -p 5201 -t 8 -J 2>/dev/null | J "round(d['end']['sum_received']['bits_per_second']/1e6,1)")
ok $(python3 -c "print(1 if 20<=$mb<=28 else 0)") "exit capped near 25 Mbit/s: $mb"
P exits/de/limits '{"rate_mbit":0}' >/dev/null

echo "### 7. remove a forward"
P forwards/remove "{\"id\":$ID2}" >/dev/null; sleep 1
c=$(ip netns exec lmid bash -c 'timeout 3 bash -c "</dev/tcp/10.0.1.2/5201" && echo open || echo closed')
ok $([ "$c" = closed ] && echo 1) "port 5201 no longer forwarded ($c)"

echo "### 8. history"
h=$($C "$U/api/history?range=1h&keys=tun.rx,cpu,port.$ID.rx" | J "' '.join(f'{k}={len(v[\"points\"]) if isinstance(v,dict) else len(v)}' for k,v in (d['series'] if 'series' in d else d).items())")
echo "  $h"
ok $(echo "$h" | grep -q 'tun.rx=[1-9]' && echo 1) "history has points"

echo "### 9. speed-test job"
JID=$(P jobs '{"kind":"test","exit":"de","secs":5,"streams":2}' | J "d['id']")
for i in $(seq 1 40); do ph=$($C $U/api/jobs/$JID | J "d['phase']"); [ "$ph" = done ] || [ "$ph" = error ] && break; sleep 1; done
$C $U/api/jobs/$JID | J "'  phase=%s ping=%.1fms down=%.0f up=%.0f Mbit/s err=%s'%(d['phase'],d.get('ping_ms',0),d.get('down_mbps',0),d.get('up_mbps',0),d.get('error',''))"
ok $($C $U/api/jobs/$JID | J "1 if d['phase']=='done' and d.get('down_mbps',0)>0 else 0") "speed test finished"

echo "### 10. API tokens"
RT=$(P tokens '{"name":"reader","scope":"read"}' | J "d['token']")
PT=$(P tokens '{"name":"ports","scope":"ports"}' | J "d['token']")
T(){ ip netns exec lcli curl -sk --max-time 5 -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $1" "${@:2}"; }
ok $([ "$(T $RT $U/api/overview)" = 200 ] && echo 1) "read token can read"
ok $([ "$(T $RT -d '{"exit":"de","ports":"9000","proto":"tcp"}' $U/api/forwards)" = 403 ] && echo 1) "read token cannot add a port"
ok $([ "$(T $PT -d '{"exit":"de","ports":"9000","proto":"tcp"}' $U/api/forwards)" = 200 ] && echo 1) "ports token can add a port"
ok $([ "$(T $PT -d '{}' $U/api/settings/password)" = 403 ] && echo 1) "ports token cannot touch settings"
ok $([ "$(T fl_wrong $U/api/overview)" = 401 ] && echo 1) "wrong token refused"

echo "### 11. webhook"
ip netns exec lcli python3 -c "
import http.server,sys
class H(http.server.BaseHTTPRequestHandler):
    def do_POST(s):
        b=s.rfile.read(int(s.headers['Content-Length']));open('$T/hook','w').write(s.headers.get('X-FastLane-Signature','')+'\n'+b.decode());s.send_response(200);s.end_headers()
    def log_message(*a):pass
http.server.HTTPServer(('127.0.0.1',9911),H).handle_request()" &
sleep 0.5
P settings/webhook '{"url":"http://127.0.0.1:9911/hook","secret":"0123456789abcdef0123"}' >/dev/null
P settings/webhook/test '{}' >/dev/null; sleep 2
sig=$(head -1 $T/hook 2>/dev/null); body=$(tail -n +2 $T/hook 2>/dev/null)
want="sha256=$(printf '%s' "$body" | openssl dgst -sha256 -hmac 0123456789abcdef0123 | awk '{print $NF}')"
ok $([ -n "$sig" ] && [ "$sig" = "$want" ] && echo 1) "webhook delivered and signed ($sig)"

echo "### 12. users, roles, two-step, audit, metrics"
ok $(P users '{"name":"watcher","pass":"watchpass123","role":"viewer"}' | grep -q '"ok"' && echo 1) "viewer account created"
V="ip netns exec lcli curl -sk --max-time 8 -c $T/jarv -b $T/jarv"
$V -o /dev/null -H 'X-FastLane: 1' -d '{"user":"watcher","pass":"watchpass123"}' $U/api/login
ok $([ "$($V -s $U/api/overview | J "d['role']")" = viewer ] && echo 1) "viewer signs in and reads"
ok $([ "$($V -o /dev/null -w '%{http_code}' -H 'X-FastLane: 1' -H 'Content-Type: application/json' -d '{"exit":"de","ports":"9100","proto":"tcp"}' $U/api/forwards)" = 403 ] && echo 1) "viewer cannot add a port"
ok $([ "$($V -o /dev/null -w '%{http_code}' $U/api/users)" = 403 ] && echo 1) "viewer cannot list users"
SEC=$($V -s -H 'X-FastLane: 1' -d '{}' $U/api/me/2fa/start | J "d['secret']")
CODE=$(python3 -c "
import base64,hmac,hashlib,struct,time,sys
k=base64.b32decode(sys.argv[1]+'='*(-len(sys.argv[1])%8));c=struct.pack('>Q',int(time.time())//30)
h=hmac.new(k,c,hashlib.sha1).digest();o=h[-1]&15;print('%06d'%((struct.unpack('>I',h[o:o+4])[0]&0x7fffffff)%1000000))" "$SEC")
REC=$($V -s -H 'X-FastLane: 1' -H 'Content-Type: application/json' -d "{\"secret\":\"$SEC\",\"code\":\"$CODE\"}" $U/api/me/2fa/enable | J "d['recovery'][0]")
ok $([ -n "$REC" ] && echo 1) "viewer turned on two-step sign-in"
rm -f $T/jarv
ok $([ "$($V -s -H 'X-FastLane: 1' -d '{"user":"watcher","pass":"watchpass123"}' $U/api/login | J "d.get('need_code')")" = True ] && echo 1) "password alone now asks for a code"
ok $([ "$($V -o /dev/null -w '%{http_code}' -H 'X-FastLane: 1' -d "{\"user\":\"watcher\",\"pass\":\"watchpass123\",\"code\":\"$REC\"}" $U/api/login)" = 200 ] && echo 1) "recovery code signs in"
ok $([ "$($V -o /dev/null -w '%{http_code}' -H 'X-FastLane: 1' -d "{\"user\":\"watcher\",\"pass\":\"watchpass123\",\"code\":\"$REC\"}" $U/api/login)" = 401 ] && echo 1) "recovery code works only once"
ok $($C -s "$U/api/audit?n=50" | J "1 if any(x['action']=='POST /api/users' and x['who']=='admin' for x in d) else 0") "audit log records who added the user"
ok $(T $RT $U/metrics >/dev/null; ip netns exec lcli curl -sk -H "Authorization: Bearer $RT" $U/metrics | grep -q '^fastlane_exit_up' && echo 1) "prometheus metrics for a token"

echo "### 12b. Telegram bot and its route through the tunnel"
ip netns exec lsrv python3 -c "
import socket
l=socket.socket();l.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);l.bind(('10.0.2.2',443));l.listen(1)
c,_=l.accept();c.sendall(b'echo:'+c.recv(100))" &
sleep 0.5
PEER=$($C -s $U/api/overview | J "d['exits'][0]['peer']")
got=$(ip netns exec lcli python3 -c "
import socket;s=socket.create_connection(('$PEER',7777),5);s.sendall(b'T\x00hello-tg');s.settimeout(5);print(s.recv(100).decode())" 2>&1)
ok $([ "$got" = "echo:hello-tg" ] && echo 1) "exit relays to api.telegram.org, through the tunnel only ($PEER:7777 -> $got)"
ok $(P telegram '{"bot_token":"1:fake","bot":true,"route":"tunnel"}' | grep -q '"ok"' && echo 1) "bot turned on without a chat id"
ok $([ "$(P telegram/pair '{"role":"viewer"}' | J "len(d['code'])")" = 8 ] && echo 1) "pairing code made"
ok $([ "$($C -s $U/api/telegram | J "d['route']+','+str(d['bot'])")" = "tunnel,True" ] && echo 1) "telegram settings read back"
P telegram '{"off":true}' >/dev/null

echo "### 12c. doctor"
DID=$(P doctor '{"exit":"de","secs":5}' | J "d['id']")
for i in $(seq 1 40); do ph=$($C -s $U/api/doctor/$DID | J "d['phase']"); [ "$ph" = done ] || [ "$ph" = error ] && break; sleep 1; done
$C -s $U/api/doctor/$DID > $T/doc.json
J "'  ping %s/%s loss %s%% avg %sms jitter %s | mtu %s | drift %s | ports %s | route %s' % (d['ping']['recv'], d['ping']['sent'], d['ping']['loss_pct'], d['ping']['avg_ms'], d['ping']['jitter_ms'], d['mtu'], d.get('drift_ms'), [(p['port'],p['state']) for p in d['ports']], [h.get('ip') for h in d['route']])" < $T/doc.json
ok $(J "1 if d['phase']=='done' and d['ping']['recv']>=15 and d['ping']['loss_pct']<5 else 0" < $T/doc.json) "doctor: pings through the tunnel"
ok $(J "1 if 1200 <= d['mtu'] <= 1500 else 0" < $T/doc.json) "doctor: largest packet through the tunnel found"
ok $(J "1 if d.get('drift_ms') is not None and abs(d['drift_ms']) < 1000 else 0" < $T/doc.json) "doctor: clocks compared"
ok $(J "1 if any(p['port']==8080 and p['state']=='open' for p in d['ports']) else 0" < $T/doc.json) "doctor: service on the exit reached through the tunnel"
ok $(J "1 if [h.get('ip') for h in d['route']][-1:]==['10.0.2.2'] and len(d['route'])==2 else 0" < $T/doc.json) "doctor: route to the exit (via 10.0.1.1)"
ok $(J "1 if d['verdicts'] and d['verdicts'][0]['level']=='ok' else 0" < $T/doc.json) "doctor: verdicts"

echo "### 13. backup"
ok $([ "$($C -o /dev/null -w '%{http_code}' $U/api/backup)" = 400 ] && echo 1) "no backup without a password"
$C -o $T/backup.enc -H 'X-FastLane: 1' -d '{"pass":"backup-pass-123"}' $U/api/backup
ok $(grep -q fastlane_backup_enc $T/backup.enc && ! grep -q pass_hash $T/backup.enc && echo 1) "backup is encrypted"
python3 test/backup_open.py $T/backup.enc backup-pass-123 > $T/backup.json
ok $(J "1 if d['fastlane_backup']==1 and len(d['config']['client']['forwards'])>=1 else 0" < $T/backup.json) "backup holds the config and forwards"

echo "### 14. stop: rules removed"
before=$(ip netns exec lcli nft list tables | tr '\n' ' ')
pkill -x fastlane; for i in $(seq 1 15); do pgrep -x fastlane >/dev/null || break; sleep 1; done
left=$(ip netns exec lcli nft list tables | grep -E 'fastlane_(fwd|limits)' | tr '\n' ' ')
echo "  tables while running: $before"
ok $([ -z "$left" ] && echo 1) "port and limit tables removed on exit ${left:+(left: $left)}"
echo
echo "passed $pass, failed $fail"
[ $fail = 0 ] || { echo "--- entry log tail"; strip < $T/entry.log | tail -30; exit 1; }
