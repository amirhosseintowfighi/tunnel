#!/bin/bash
# End-to-end test of install.sh without a real panel:
#   1. run it against mock_panel.py (a stand-in for PasarGuard's API that validates every request),
#   2. check what it stored (inbounds, hosts, group, user, state file),
#   3. run a real Xray server with the generated core config (users added the way PasarGuard does),
#   4. connect a real Xray client through every config and fetch a page,
#   5. --remove, and check the panel is back to where it started.
# Needs: python3, openssl, curl, and an Xray binary: XRAY=/path/to/xray test/run.sh
set -u
cd "$(dirname "$0")"
XRAY=${XRAY:-xray}
command -v "$XRAY" >/dev/null || { echo "set XRAY to an Xray binary"; exit 1; }
T=$(mktemp -d); PIDS=()
cleanup(){ kill "${PIDS[@]}" 2>/dev/null; rm -rf "$T"; }
trap cleanup EXIT
FAIL=0; pass(){ echo "  ✔ $1"; }; bad(){ echo "  ✘ $1"; FAIL=1; }
J(){ python3 -c "import json,sys; d=json.load(open('$T/state.json')); print($1)"; }

python3 mock_panel.py 18700 & PIDS+=($!)
# a stand-in for the REALITY target (a TLS 1.3 site) on 443, and a page to fetch through the tunnels
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 2 -subj /CN=localhost \
  -addext subjectAltName=DNS:localhost,DNS:cdn.localhost -keyout $T/key.pem -out $T/cert.pem 2>/dev/null
python3 - $T <<'PY' & PIDS+=($!)
import http.server, ssl, sys, threading
t = sys.argv[1]
ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER); ctx.minimum_version = ssl.TLSVersion.TLSv1_3
ctx.load_cert_chain(f"{t}/cert.pem", f"{t}/key.pem"); ctx.set_alpn_protocols(["h2", "http/1.1"])
s = http.server.ThreadingHTTPServer(("127.0.0.1", 443), http.server.SimpleHTTPRequestHandler)
s.socket = ctx.wrap_socket(s.socket, server_side=True)
threading.Thread(target=s.serve_forever, daemon=True).start()
class P(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200); self.end_headers(); self.wfile.write(b"through-the-tunnel")
    def log_message(self, *a): pass
http.server.ThreadingHTTPServer(("127.0.0.1", 18080), P).serve_forever()
PY
sleep 1

echo "### 1. install.sh against the mock panel"
bash ../install.sh --panel http://127.0.0.1:18700 --username admin --password pw --yes \
  --configs rv,rx,rg,tv,tx,ws,hu --address 127.0.0.1 --domain localhost --cdn cdn.localhost \
  --cert $T/cert.pem --key $T/key.pem --sni localhost --no-dns-check --clean 0 --user tester \
  --no-bbr --no-ufw --state-dir $T > $T/out.txt 2>&1
rc=$?; [ $rc = 0 ] && pass "installer finished" || { bad "installer exited $rc"; sed 's/\x1b\[[0-9;]*m//g' $T/out.txt | tail -20; exit 1; }
curl -s http://127.0.0.1:18700/__state > $T/state.json

echo "### 2. what the panel got"
[ "$(J "len(d['cores']['1']['config']['inbounds'])")" = 8 ] && pass "7 inbounds added next to the existing one" || bad "inbound count"
[ "$(J "d['cores']['1']['config']['inbounds'][0]['tag']")" = existing ] && pass "existing inbound untouched" || bad "existing inbound changed"
[ "$(J "d['restarts']")" = 1 ] && pass "core restarted once" || bad "restarts: $(J "d['restarts']")"
[ "$(J "[i['port'] for i in d['cores']['1']['config']['inbounds'] if i['tag']=='pro-rv']")" = "[2443]" ] && pass "443 busy (test site), so Reality Vision moved to 2443" || bad "rv port"
[ "$(J "2096 not in [i['port'] for i in d['cores']['1']['config']['inbounds'][1:]]")" = True ] && pass "busy port 2096 avoided" || bad "port clash"
[ "$(J "len(d['hosts'])")" = 10 ] && pass "9 hosts added next to the existing one" || bad "hosts: $(J "len(d['hosts'])")"
[ "$(J "all(h.get('fingerprint')=='chrome' for h in list(d['hosts'].values())[1:])")" = True ] && pass "every new host uses fingerprint chrome" || bad fingerprint
[ "$(J "sum(1 for h in d['hosts'].values() if h.get('fragment_settings'))")" = 4 ] && pass "fragment on the TLS-fragment and CDN hosts" || bad fragment
[ "$(J "sorted(d['groups']['1']['inbound_tags'])")" = "['pro-hu', 'pro-rg', 'pro-rv', 'pro-rx', 'pro-tv', 'pro-tx', 'pro-ws']" ] && pass "group holds the new inbounds" || bad group
[ "$(J "d['users']['tester']['proxy_settings']['vless']['flow']")" = xtls-rprx-vision ] && pass "user created with Vision flow" || bad user
grep -q "subscription:" $T/out.txt && pass "subscription link printed" || bad "no subscription link"

echo "### 3. real Xray server with the generated config"
UUID=$(cat /proc/sys/kernel/random/uuid)
python3 - $T $UUID <<'PY'
import json, sys
t, uuid = sys.argv[1:]
d = json.load(open(f"{t}/state.json"))
cfg = d["cores"]["1"]["config"]
cfg["inbounds"] = cfg["inbounds"][1:]          # the mock's own sample inbound isn't a real one
for ib in cfg["inbounds"]:                       # PasarGuard adds each user's client like this
    c = {"id": uuid, "email": "tester"}
    if ib["streamSettings"]["network"] == "tcp":
        c["flow"] = "xtls-rprx-vision"
    ib["settings"]["clients"] = [c]
json.dump(cfg, open(f"{t}/server.json", "w"), indent=1)
PY
"$XRAY" run -test -c $T/server.json > $T/xtest.txt 2>&1 && pass "xray -test accepts the config" || { bad "xray -test"; tail -5 $T/xtest.txt; }
"$XRAY" run -c $T/server.json > $T/server.log 2>&1 & PIDS+=($!)
sleep 2

echo "### 4. a real Xray client through every config"
python3 - $T $UUID "$XRAY" <<'PY'
import json, subprocess, sys
t, uuid, xray = sys.argv[1:]
cfg = json.load(open(f"{t}/server.json"))
ins, outs, n = [], [], 0
for ib in cfg["inbounds"]:
    s = ib["streamSettings"]; net = s["network"]
    user = {"id": uuid, "encryption": "none"}
    if net == "tcp":
        user["flow"] = "xtls-rprx-vision"
    cs = {"network": net, "security": s["security"]}
    if s["security"] == "reality":
        r = s["realitySettings"]
        pub = subprocess.run([xray, "x25519", "-i", r["privateKey"]], capture_output=True, text=True).stdout
        pub = [l.split(": ", 1)[1] for l in pub.splitlines() if "PublicKey" in l][0]
        cs["realitySettings"] = {"serverName": r["serverNames"][0], "publicKey": pub, "shortId": r["shortIds"][1], "fingerprint": "chrome"}
    else:
        cs["tlsSettings"] = {"serverName": "localhost", "allowInsecure": True, "fingerprint": "chrome", "alpn": s["tlsSettings"]["alpn"]}
    for k in ("xhttpSettings", "grpcSettings", "wsSettings", "httpupgradeSettings"):
        if k in s:
            cs[k] = s[k]
    ins.append({"tag": f"in{n}", "listen": "127.0.0.1", "port": 21000 + n, "protocol": "socks", "settings": {"udp": False}})
    outs.append({"tag": f"out{n}", "protocol": "vless", "settings": {"vnext": [{"address": "127.0.0.1", "port": ib["port"], "users": [user]}]}, "streamSettings": cs})
    n += 1
json.dump({"inbounds": ins, "outbounds": outs, "routing": {"rules": [{"type": "field", "inboundTag": [f"in{i}"], "outboundTag": f"out{i}"} for i in range(n)]}},
          open(f"{t}/client.json", "w"), indent=1)
open(f"{t}/names", "w").write("\n".join(f"{ib['tag']} {21000+i}" for i, ib in enumerate(cfg["inbounds"])) + "\n")
PY
"$XRAY" run -c $T/client.json > $T/client.log 2>&1 & PIDS+=($!)
sleep 2
while read tag port; do
  r=$(curl -s -m 10 --socks5-hostname 127.0.0.1:$port http://127.0.0.1:18080/)
  [ "$r" = through-the-tunnel ] && pass "$tag: page fetched through it" || bad "$tag: no traffic (got '$r')"
done < $T/names

echo "### 5. --remove"
SF=$(ls $T/pasarguard-pro-state-*.json)
bash ../install.sh --panel http://127.0.0.1:18700 --username admin --password pw --yes --remove $SF > $T/rm.txt 2>&1 \
  && pass "remove finished" || { bad "remove failed"; tail $T/rm.txt; }
curl -s http://127.0.0.1:18700/__state > $T/state.json
[ "$(J "(len(d['cores']['1']['config']['inbounds']), len(d['hosts']), len(d['groups']), len(d['users']))")" = "(1, 1, 0, 0)" ] \
  && pass "panel back to the starting state" || bad "left over: $(J "(len(d['cores']['1']['config']['inbounds']), len(d['hosts']), len(d['groups']), len(d['users']))")"

[ $FAIL = 0 ] && echo "PASS" || { echo "FAIL"; exit 1; }
