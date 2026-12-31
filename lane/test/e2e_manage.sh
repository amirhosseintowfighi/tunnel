#!/bin/bash
# The entry's panel changes the tunnels of an exit: tried, confirmed, taken back.
# PART=auto tests the automatic choice instead: 4 minutes. PART=reverse adds
# tunnels that the exit opens (needs frps, frpc and xray).
#   lcli = Iran (entry), lmid = the internet, lsrv = exit
set -u
cd "$(dirname "$0")/.." || exit
BIN=${BIN:-$PWD/bin/fastlane}; T=$(mktemp -d)
NS="lcli lmid lsrv"
cleanup(){ pkill -x fastlane 2>/dev/null; sleep 0.5; for n in $NS; do ip netns del $n 2>/dev/null; done; rm -rf /run/fastlane; }
if [ "${PART:-}" = reverse ]; then for b in frps frpc xray; do [ -x /usr/local/lib/fastlane/bin/$b ] || { echo "SKIP: $b is not installed (fastlane addon fetch)"; exit 77; }; done; fi
cleanup; trap cleanup EXIT
for n in $NS; do ip netns add $n; ip netns exec $n ip link set lo up; done
link(){ ip link add $1 type veth peer name $2; ip link set $1 netns $3; ip link set $2 netns lmid; ip -n $3 link set $1 up; ip -n lmid link set $2 up; }
link c0 m0 lcli; link s0 m1 lsrv
ip -n lcli addr add 10.0.1.2/24 dev c0; ip -n lcli route add default via 10.0.1.1; ip -n lmid addr add 10.0.1.1/24 dev m0
ip -n lsrv addr add 10.0.2.2/24 dev s0; ip -n lsrv route add default via 10.0.2.1; ip -n lmid addr add 10.0.2.1/24 dev m1
ip netns exec lmid sysctl -qw net.ipv4.ip_forward=1
strip(){ sed 's/\x1b\[[0-9;]*m//g'; }
pass=0; fail=0
ok(){ if [ $# -ge 2 ] && [ "$1" = 1 ]; then echo "  ✔ $2"; pass=$((pass+1)); else echo "  ✘ ${2:-$1}"; fail=$((fail+1)); fi; }
is(){ ok "$([ "$1" = "$2" ] && echo 1)" "$3 ($1)"; }
has(){ ok "$([[ $1 == *"$2"* ]] && echo 1)" "$3 (${1:0:150})"; }

echo "### setup"
names=$(grep -o '{Name: "[^"]*"' internal/config/catalog.go | cut -d'"' -f2)
SEL=$(for w in fastlane sayeh; do echo "$names" | grep -nx "$w" | cut -d: -f1; done | paste -sd,)
printf '1\n10.0.2.2\n1\n%s\n\n\ny\ns0\nentry\nn\n' "$SEL" | ip netns exec lsrv $BIN setup -c $T/exit.json > $T/wiz1.out 2>&1
INV=$(grep -o 'FL[12]:[A-Za-z0-9_-]*' $T/wiz1.out | head -1)
[ -n "$INV" ] || { strip < $T/wiz1.out | tail; exit 1; }
exitrun(){ ip netns exec lsrv $BIN run -c $T/exit.json >> $T/exit.log 2>&1 & }
exitrun; sleep 1
printf '2\n%s\nde\ny\n1\n10.8.0.0/24\n1\ny\n1m\n10\ny\n0.0.0.0:2244\nn\nn\n' "$INV" | ip netns exec lcli $BIN setup -c $T/entry.json > $T/wiz-entry.out 2>&1
PASS=$(strip < $T/wiz-entry.out | grep -o 'password [0-9a-f]\{16\}' | awk '{print $2}')
[ -n "$PASS" ] || { strip < $T/wiz-entry.out | tail -20; exit 1; }
ip netns exec lcli $BIN run -c $T/entry.json > $T/entry.log 2>&1 &
U=https://10.0.1.2:2244
C="ip netns exec lcli curl -sk --max-time 45 -b $T/jar"
P(){ $C -H 'X-FastLane: 1' -H 'Content-Type: application/json' -d "$2" $U/api/$1; }
J(){ python3 -c "import json,sys;d=json.load(sys.stdin);print($1)"; }
for _ in $(seq 1 40); do grep -q 'ACTIVE carrier' $T/entry.log && break; sleep 1; done
$C -c $T/jar -o /dev/null -H 'X-FastLane: 1' -d "{\"user\":\"admin\",\"pass\":\"$PASS\"}" $U/api/login
V(){ $C $U/api/exits/de/carriers; }
change(){ # change JSON: starts a change and waits for its end, prints phase and error
  local r; r=$(P exits/de/carriers "$1"); [[ $r == *error* ]] && { echo "$r"; return; }
  for _ in $(seq 1 100); do r=$($C $U/api/exits/de/carriers | J "d['job']['phase']+' '+d['job'].get('error','')"); case $r in done*|failed*|undone*) echo "$r"; return;; esac; sleep 1; done; echo "never ended: $r"; }
exits(){ ip netns exec lsrv python3 -c "import json;print(' '.join(c['name'] for c in json.load(open('$T/exit.json'))['server']['carriers'] if not c.get('off')))"; }
entry(){ python3 -c "import json;print(' '.join(sorted(c['name'] for c in json.load(open('$T/entry.json'))['client']['exits'][0]['carriers'])))"; }
up(){ $C $U/api/overview | J "' '.join(sorted(c['name'] for c in d['exits'][0]['carriers'] if c['up']))"; }
# pings through the tunnel in use, all the time: a change must not cut it
ip netns exec lcli ping -i 0.2 -W 2 10.77.1.1 > $T/ping.out 2>&1 & PING=$!

echo "### 1. not without permission of the exit"
is "$(V | J "d['on']")" False "off by default"
has "$(change '{"kind":"remove","name":"sayeh"}')" "manage on" "refused, and says what to do"
python3 - "$T/exit.json" <<'Y'
import json,sys
f=json.load(open(sys.argv[1])); f["server"]["clients"][0]["public_ip"]="10.0.1.2"; json.dump(f,open(sys.argv[1],"w"))
Y
ip netns exec lsrv $BIN manage on -y -c $T/exit.json | strip | grep -q saved; pkill -HUP -f "run -c $T/exit.json"; sleep 1
for _ in $(seq 1 30); do [ "$(V | J "d['on']")" = True ] && break; sleep 1; done
is "$(V | J "d['on']")" True "allowed after: fastlane manage on"
kill -INT $PING; wait $PING 2>/dev/null
ok "$(V | grep -qiE 'secret|priv|PRIVATE|"server_pub|pass"' || echo 1)" "the page gets no keys"

end(){
  ok "$(grep -hE 'panic|DATA RACE' $T/exit.log $T/entry.log | grep -q . || echo 1)" "no crash"
  echo; echo "$pass passed, $fail failed"
  [ $fail = 0 ] && exit 0
  grep -hE -A25 'panic|DATA RACE' $T/exit.log $T/entry.log | head -80; echo "--- exit"; tail -40 $T/exit.log; echo "--- entry"; tail -60 $T/entry.log; exit 1
}
if [ "${PART:-}" = auto ]; then
  echo "### automatic: the tunnels get slow, the next kind in the list is tried"
  auto(){ P exits/de/carriers/auto "{\"on\":true,\"list\":[$1],\"max_hour\":2,\"rest_min\":5,\"bad_min\":2}"; }
  has "$(auto '"gre"')" "person" "a risky kind is refused"
  is "$(auto '"ssh:9001","ssh:2222"')" '{"ok":true}' "turned on"
  sleep 35; is "$(V | J "d['auto_note']")" ok "nothing to do while a tunnel is good"; is "$(entry)" "fastlane sayeh" "and nothing is done"
  # 0.8 Mbit/s for all that is there, and the first of the list is blocked
  ip netns exec lmid nft -f - <<'N'
table inet f { chain c { type filter hook forward priority 0;
  meta l4proto udp limit rate over 100 kbytes/second drop; tcp dport 9001 drop
}
}
N
  S=$SECONDS
  for i in $(seq 1 60); do [ $((i%8)) = 1 ] && P exits/de/test '{}' > /dev/null; [ "$(entry)" != "fastlane sayeh" ] && break; sleep 5; done
  is "$(entry)" "fastlane sayeh ssh" "a tunnel was added by itself after $((SECONDS-S)) s"; is "$(exits)" "fastlane sayeh ssh" "on the exit too"
  ok "$([ $((SECONDS-S)) -ge 110 ] && echo 1)" "not before two bad minutes"
  ok "$(grep -q 'ssh:9001 is not tried, its path test says blocked' $T/entry.log && echo 1)" "the blocked one was skipped after a path test"
  for _ in $(seq 1 30); do A=$($C $U/api/overview | J "d['exits'][0]['active']"); [ "$A" = ssh ] && break; sleep 2; done; is "$A" ssh "the traffic uses it"
  is "$(V | J "d['job']['by']")" auto "the page says who did it"
  end
fi
if [ "${PART:-}" = reverse ]; then
  echo "### the exit connects to the entry"
  fwd(){ P forwards "{\"exit\":\"de\",\"ports\":\"$1\",\"proto\":\"tcp\"}"; }
  dir(){ python3 -c "import json;print(*[(c['port'] if '$2'=='port' else c.get('$2')) for c in json.load(open('$T/entry.json'))['client']['exits'][0]['carriers'] if c['name']=='$1'])"; }
  ok "$(V | J "[k['name'] for k in d['kinds'] if k.get('reverse')]" | grep -q "'xray', 'frp', 'backhaul'" && echo 1)" "the page offers it for three kinds"
  ok "$(fwd 7000 | grep -q error || echo 1)" "a customer's port 7000"
  has "$(change '{"kind":"add","new":{"template":"frp","direction":"reverse","port":7000}}')" "forwarded port" "that one is refused"
  has "$(change '{"kind":"add","new":{"template":"frp","direction":"reverse","port":2244}}')" "this server itself" "so is the panel's"
  has "$(change '{"kind":"add","new":{"template":"ssh","direction":"reverse"}}')" "cannot open the connections of ssh" "ssh has no such direction"
  has "$(change '{"kind":"add","new":{"template":"frp","direction":"sideways"}}')" "direction" "an unknown direction is refused"
  is "$(exits)" "fastlane sayeh" "nothing changed"
  is "$(change '{"kind":"add","new":{"template":"frp","direction":"reverse"}}')" "done " "frp added without saying a port"
  FP=$(dir frp port); is "$(dir frp direction)" reverse "reversed, on port $FP of the entry"
  ok "$(ip netns exec lcli ss -Hltn sport = :$FP | grep -q . && ! ip netns exec lsrv ss -Hltn sport = :$FP | grep -q . && echo 1)" "the entry listens, the exit does not"
  is "$(up)" "fastlane frp sayeh" "it works"
  has "$(fwd "$FP")" "used by FastLane itself" "nobody can forward that port now"
  has "$(change "{\"kind\":\"add\",\"new\":{\"template\":\"frp\",\"direction\":\"reverse\",\"port\":$FP}}")" "tunnel frp" "nor another tunnel have it"
  echo "### an entry whose firewall is closed"
  ip netns exec lcli nft -f - <<'N'
table inet fw { chain i { type filter hook input priority 0;
  tcp dport 7443 drop
}
}
N
  mkdir -p $T/w; has "$(change '{"kind":"add","secs":25,"new":{"template":"xray","direction":"reverse","port":7443,"sni":"site.test"}}')" "open in its firewall" "taken back, and the reason names the firewall"
  sleep 2; is "$(exits)" "fastlane sayeh frp" "nothing changed on the exit"; is "$(entry)" "fastlane frp sayeh" "nor on the entry"
  ok "$(ip netns exec lcli ss -Hltn sport = :7443 | grep -q . || echo 1)" "the port is closed again"
  echo "### the other way round, and back"
  is "$(change '{"kind":"replace","name":"frp","new":{"template":"frp"}}')" "done " "replaced by an ordinary frp"
  is "$(entry)" "fastlane frp-2 sayeh" "the entry has it"; is "$(dir frp-2 direction)" None "in the usual direction"
  H=$(V | J "d['history'][0]['id']"); is "$(change "{\"kind\":\"back\",\"back\":\"$H\"}")" "done " "back to the reversed one"
  is "$(dir frp port) $(dir frp direction)" "$FP reverse" "on its old port"
  is "$(change '{"kind":"off","name":"frp"}')" "done " "off"; sleep 1
  ok "$(ip netns exec lcli ss -Hltn sport = :$FP | grep -q . || echo 1)" "the entry closed the port"
  is "$(change '{"kind":"on","name":"frp"}')" "done " "on again"; is "$(up)" "fastlane frp sayeh" "it works"
  echo "### other transports"
  has "$(change '{"kind":"add","new":{"template":"frp","transport":"carrier-pigeon"}}')" "does not know the transport" "an unknown one is refused"
  has "$(change '{"kind":"add","new":{"template":"frp","transport":"kcp","direction":"reverse"}}')" "only when the entry connects" "so is a reversed one over UDP"
  has "$(change '{"kind":"add","new":{"template":"xray","transport":"ws","cdn":"x\",\"y"}}')" "domain" "and a CDN name that is none"
  is "$(exits)" "fastlane sayeh frp" "nothing changed"
  is "$(change '{"kind":"add","new":{"template":"xray","transport":"grpc","sni":"www.example.com"}}')" "done " "xray with gRPC in TLS added"
  is "$(dir xray transport) $(dir xray port)" "grpc 443" "on the port of web sites"; is "$(up)" "fastlane frp sayeh xray" "it works"
  is "$(change '{"kind":"replace","name":"xray","new":{"template":"xray","transport":"kcp"}}')" "done " "replaced by mKCP"
  is "$(dir xray-2 transport)" kcp "the entry has it"; is "$(up)" "fastlane frp sayeh xray-2" "it works, too"
  ok "$(V | grep -qiE '"token"|private_key|"uuid"|tls_key|"path"' || echo 1)" "the page gets no keys"
  end
fi
echo "### 2. path test"
for x in tcp:8443 udp:8443 icmp:0 gre:0 ip41:0 esp:0; do
  r=$(P exits/de/carriers/path "{\"kind\":\"${x%:*}\",\"port\":${x#*:}}"); is "$(J "d.get('verdict') or d" <<< "$r")" ok "${x%:*} gets through"
done
ip netns exec lmid nft -f - <<'N'
table inet f { chain c { type filter hook forward priority 0;
  tcp dport 9001 drop; ip protocol gre drop; udp sport 9002 drop; udp dport 9003 meta length > 600 drop; }
}
N
v(){ P exits/de/carriers/path "$1" | J "d.get('verdict') or d"; }
is "$(v '{"kind":"tcp","port":9001}')" blocked "tcp 9001, blocked on the way"
is "$(v '{"kind":"gre"}')" blocked "gre, blocked on the way"
is "$(v '{"kind":"udp","port":9002}')" noanswer "udp 9002, only the answers are blocked"
is "$(v '{"kind":"udp","port":9003}')" small "udp 9003, large packets are blocked"
is "$(v '{"kind":"tcp","port":8444,"reverse":true}')" ok "from the exit to the entry"
FP=$(python3 -c "import json;print([c['port'] for c in json.load(open('$T/exit.json'))['server']['carriers'] if c['name']=='fastlane'][0])")
r=$(P exits/de/carriers/path "{\"kind\":\"udp\",\"port\":$FP}"); is "$(J "d.get('used')" <<< "$r")" fastlane "a port in use is named"
ok "$(P exits/de/carriers/path '{"kind":"tcp;id","port":1}' | grep -q error && echo 1)" "an unknown kind is refused"

echo "### 3. add, confirmed; nothing else is cut"
ip netns exec lcli ping -i 0.2 -W 2 "$($C $U/api/overview | J "d['exits'][0]['peer']")" > $T/ping.out 2>&1 & PING=$!
is "$(change '{"kind":"add","new":{"template":"ssh","port":2222}}')" "done " "ssh added"
is "$(exits)" "fastlane sayeh ssh" "saved on the exit"; is "$(entry)" "fastlane sayeh ssh" "saved on the entry"
is "$(up)" "fastlane sayeh ssh" "all three work"
is "$(V | J "d['history'][0]['what']")" "add ssh" "in the history"
is "$(change '{"kind":"replace","name":"ssh","new":{"template":"web-tls","port":8443,"sni":"www.example.com"}}')" "done " "ssh replaced by web-tls"
is "$(exits)" "fastlane sayeh web-tls" "the exit has the new one instead"; is "$(entry)" "fastlane sayeh web-tls" "so has the entry"

echo "### 4. one that does not work is taken back"
ip netns exec lmid nft add rule inet f c tcp dport 2223 drop
S=$SECONDS; r=$(change '{"kind":"add","secs":25,"new":{"template":"ssh","port":2223}}')
has "$r" "no answer through it" "failed after $((SECONDS-S)) s"; sleep 2
ip netns exec lsrv python3 -c "import socket,time;s=socket.socket();s.bind(('0.0.0.0',2224));s.listen();time.sleep(60)" & HOLD=$!
r=$(change '{"kind":"add","secs":20,"new":{"template":"ssh","port":2224}}'); kill $HOLD; has "$r" "python3" "the program that has the port on the exit is named"; sleep 2
is "$(exits)" "fastlane sayeh web-tls" "nothing changed on the exit"; is "$(entry)" "fastlane sayeh web-tls" "nor on the entry"
ok "$(ip netns exec lsrv ss -Hltn sport = :2223 | grep -q . || echo 1)" "the exit does not listen for it any more"
has "$(change '{"kind":"add","new":{"template":"fastlane-raw"}}')" "accepted" "no risky tunnel without the warning"
has "$(change '{"kind":"add","new":{"template":"ssh","port":8443}}')" "same time" "a port that is taken"
kill -INT $PING; wait $PING 2>/dev/null; L=$(grep -o '[0-9.]*% packet loss' $T/ping.out)
ok "$(python3 -c "print(1 if float('$L'.split('%')[0])<3 else 0)")" "the tunnel in use ran through all of it ($L)"

echo "### 5. off, on, back, remove"
is "$(change '{"kind":"off","name":"sayeh"}')" "done " "sayeh off"; is "$(entry)" "fastlane web-tls" "not used by the entry"; is "$(exits)" "fastlane web-tls" "off on the exit"
is "$(change '{"kind":"on","name":"sayeh"}')" "done " "sayeh on again"; is "$(entry)" "fastlane sayeh web-tls" "the entry has it back"
H=$(V | J "[h['id'] for h in d['history'] if h['what'].startswith('replace')][0]")
is "$(change "{\"kind\":\"back\",\"back\":\"$H\"}")" "done " "back to the list with ssh"; is "$(exits)" "fastlane sayeh ssh" "ssh is there again, web-tls is gone"
A=$($C $U/api/overview | J "d['exits'][0]['active']")
is "$(change "{\"kind\":\"remove\",\"name\":\"$A\"}")" "done " "the tunnel in use ($A) removed"
sleep 2; B=$($C $U/api/overview | J "d['exits'][0]['active']"); ok "$([ -n "$B" ] && [ "$B" != "$A" ] && echo 1)" "the traffic moved to $B"
is "$(change '{"kind":"add","new":{"template":"sayeh"}}' | cut -d' ' -f1)" 'done' "a sayeh added"

echo "### 6. the exit alone goes back when the entry disappears"
ok "$(P exits/de/carriers '{"kind":"add","secs":20,"new":{"template":"ssh","port":2299}}' | grep -q error || echo 1)" "a change begins"
for _ in $(seq 1 50); do ip netns exec lsrv ss -Hltn sport = :2299 | grep -q . && break; sleep 0.1; done
E0=$(exits); ip -n lmid link set m0 down
sleep 24; ok "$(ip netns exec lsrv ss -Hltn sport = :2299 | grep -q . || echo 1)" "after 20 s the new one is gone there"
is "$(exits)" "$E0" "and nothing was saved"; ip -n lmid link set m0 up
for _ in $(seq 1 60); do [ -n "$(up)" ] && break; sleep 1; done
ok "$([ -n "$(up)" ] && echo 1)" "the tunnels are back ($(up))"
is "$(entry)" "$(exits | tr ' ' '\n' | sort | paste -sd' ')" "both have the same list"

echo "### 7. forged and old requests"
PEER=$($C $U/api/overview | J "d['exits'][0]['peer']")
cat > $T/forge.py <<'Y'
# a request signed with a key of our own, twice
import socket,struct,json,sys,subprocess,base64,hashlib,os
peer,t=sys.argv[1:3]
subprocess.run(['openssl','req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:P-256','-nodes','-keyout',t+'/k.pem','-out',t+'/c.der','-outform','DER','-subj','/CN=x'],check=True,capture_output=True)
def full(c,n):
    b=b''
    while len(b)<n:
        x=c.recv(n-len(b))
        if not x: raise EOFError
        b+=x
    return b
def go(msg=None):
    c=socket.create_connection((peer,7777),5); c.settimeout(5); c.sendall(b'R\x01'); nonce=full(c,32)
    if msg is None:
        body=json.dumps({"op":"carriers.list","to":peer,"in":{}}).encode()
        open(t+'/d','wb').write(nonce+body); sig=subprocess.run(['openssl','dgst','-sha256','-sign',t+'/k.pem',t+'/d'],check=True,capture_output=True).stdout
        msg=json.dumps({"cert":base64.b64encode(open(t+'/c.der','rb').read()).decode(),"sig":base64.b64encode(sig).decode(),"body":base64.b64encode(body).decode()}).encode()
    c.sendall(struct.pack('>I',len(msg))+msg); n=struct.unpack('>I',full(c,4))[0]; return msg,full(c,n).decode()
m,a=go(); print(a); print(go(m)[1])
Y
r=$(ip netns exec lcli python3 $T/forge.py $PEER $T); has "$r" "unknown entry" "another key is refused"
ok "$([ "$(grep -c carriers\" <<< "$r")" = 0 ] && echo 1)" "and learns nothing"

echo "### 8. changed on the exit itself: the entry takes the list over"
ip netns exec lsrv python3 - "$T/exit.json" <<'Y'
import json,sys
f=json.load(open(sys.argv[1])); c=f["server"]["carriers"]; f["server"]["carriers"]=c[:-1]; json.dump(f,open(sys.argv[1],"w"))
Y
pkill -HUP -f "run -c $T/exit.json"; sleep 2
# its tunnels come back one after the other: until then a question may get no answer
for _ in $(seq 1 30); do D=$(V | J "d.get('differs')"); [ "$D" = True ] && break; sleep 1; done
is "$D" True "the difference is shown"
for _ in $(seq 1 10); do P exits/de/carriers/sync '{}' | grep -q error || break; sleep 1; done; is "$(V | J "d.get('differs',False)")" False "gone after taking the list over"
is "$(entry)" "$(exits | tr ' ' '\n' | sort | paste -sd' ')" "same list"

echo "### 9. records"
ok "$(grep -c '\[manage\] confirmed by entry' $T/exit.log | grep -qv '^0' && echo 1)" "the exit logs who changed what"
ok "$($C $U/api/audit | grep -q carriers && echo 1)" "the panel's audit log has it"
ok "$(grep -qE 'PRIVATE|"secret"' $T/exit.log $T/entry.log || echo 1)" "no keys in the logs"
end
