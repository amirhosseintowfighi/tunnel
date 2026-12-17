#!/usr/bin/env bash
# pasarguard-pro: add-only installer of censorship-resistant configs for a PasarGuard panel.
#
#   bash <(curl -Ls https://raw.githubusercontent.com/amirhosseintowfighi/tunnel/main/pasarguard-pro/install.sh)
#
# A port of pdnczone/pro-config (MIT, Copyright (c) 2026 pdnczone), which does the same for 3x-ui,
# to PasarGuard's API: it adds inbounds to an Xray core, hosts for the subscription links, a group
# that holds the new inbounds and, optionally, a user. Nothing that exists is changed or deleted,
# and everything it adds is listed in a state file that `--remove` uses to take it out again.
# Run with --help for the options. See LICENSE in this folder.
set -euo pipefail
command -v python3 >/dev/null 2>&1 || { echo "pasarguard-pro needs python3 (apt install -y python3)"; exit 1; }
T=$(mktemp /tmp/pasarguard-pro.XXXXXX.py)
trap 'rm -f "$T"' EXIT
cat > "$T" <<'PYEOF'
import argparse, base64, concurrent.futures as cf, getpass, ipaddress, json, os, re, secrets, shutil
import socket, ssl, subprocess, sys, time, urllib.error, urllib.parse, urllib.request

VERSION = "1.0.0"
G, Y, R, D, B, N = "\033[32m", "\033[33m", "\033[31m", "\033[2m", "\033[1m", "\033[0m"
if not sys.stdout.isatty():
    G = Y = R = D = B = N = ""
def ok(m): print(f"  {G}✔{N} {m}")
def warn(m): print(f"  {Y}!{N} {m}")
def fail(m): print(f"  {R}✘{N} {m}")
def info(m): print(f"  {D}{m}{N}")
def step(m): print(f"\n{B}» {m}{N}")
def die(m): fail(m); sys.exit(1)
def hx(n): return secrets.token_hex(n)

# ---------------------------------------------------------------- catalog ------------------------
# key: (remark, needs) - needs: "" none, "cert" a TLS certificate for --domain, "cdn" a Cloudflare domain
CATALOG = {
    "rv": ("⚡ Reality · Vision", ""),
    "rx": ("🌀 Reality · XHTTP", ""),
    "rg": ("🔷 Reality · gRPC", ""),
    "tv": ("🔐 TLS · Vision", "cert"),
    "tx": ("🛰 TLS · XHTTP", "cert"),
    "ws": ("☁ CDN · WebSocket", "cdn"),
    "hu": ("🔗 CDN · HTTPUpgrade", "cdn"),
    "hy": ("🚄 Hysteria2 · UDP", "cert"),
    "pq": ("🧬 Post-Quantum · Sudoku", ""),
    "ss": ("🛟 Shadowsocks · Backup", ""),
}
PREF = {
    "rv": [443, 2443, 3443, 6443, 7443],
    "rx": [8443, 2443, 3443, 5443, 6443],
    "rg": [4443, 5443, 7443, 9444],
    "tv": [9443, 9444, 10444, 11444],
    "tx": [2087, 2053, 2083, 2096, 8443],
    "ws": [2053, 2083, 2087, 2096, 8443],
    "hu": [2083, 2053, 2087, 2096, 8443],
    "hy": [443, 8443, 4443, 2053, 10443],
    "pq": [10443, 11443, 12443, 13443],
    "ss": [8080, 8388, 18080, 28080],
}
# which transport each config listens on (hy: UDP only; ss: TCP and UDP)
WIRE = {"hy": {"udp"}, "ss": {"tcp", "udp"}}
CF_HTTPS = [443, 2053, 2083, 2087, 2096, 8443]
CDN_KEYS = ("tx", "ws", "hu")  # reachable through Cloudflare: only on Cloudflare's HTTPS ports
SNI_POOL = ["dl.google.com", "addons.mozilla.org", "www.samsung.com", "www.nvidia.com",
            "www.speedtest.net", "www.amd.com", "www.asus.com", "www.lovelive-anime.jp"]
CF_NETS = [ipaddress.ip_network(n) for n in (
    "173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 "
    "190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 "
    "104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 "
    "2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32").split()]
CLEAN_URL = "https://raw.githubusercontent.com/pdnczone/pro-config/main/clean-ips.txt"
FALLBACK_CLEAN = """time.is creativecommons.org www.digitalocean.com www.canva.com www.npmjs.com www.udemy.com
cdnjs.com 172.67.153.64 141.101.120.172 104.19.214.18 104.16.165.243 188.114.98.19 172.66.160.120
190.93.246.88 188.114.99.132 104.17.24.19 104.21.114.162 104.24.68.75 188.114.97.156 162.159.140.108
141.101.121.20 104.21.63.243 188.114.97.251 104.27.49.141 190.93.244.210 104.25.60.147 104.16.77.102
188.114.96.74 104.27.96.96 104.18.29.233 104.19.44.112""".split()
SNIFF = {"enabled": True, "destOverride": ["http", "tls", "quic"], "routeOnly": True}
FRAGMENT = {"xray": {"packets": "tlshello", "length": "10-30", "interval": "5-15"}}

# ---------------------------------------------------------------- helpers ------------------------
def sh(cmd, timeout=15):
    try:
        return subprocess.run(cmd, shell=True, capture_output=True, text=True, timeout=timeout).stdout
    except Exception:
        return ""

def x25519(k, u):
    """RFC 7748 X25519, so REALITY keys need no xray binary on this machine."""
    p, a24 = 2**255 - 19, 121665
    k = bytearray(k); k[0] &= 248; k[31] &= 127; k[31] |= 64
    k = int.from_bytes(k, "little")
    x1 = int.from_bytes(u, "little") & ((1 << 255) - 1)
    x2, z2, x3, z3, swap = 1, 0, x1, 1, 0
    for t in reversed(range(255)):
        kt = (k >> t) & 1
        if swap ^ kt:
            x2, x3, z2, z3 = x3, x2, z3, z2
        swap = kt
        a, b, c, d = x2 + z2, x2 - z2, x3 + z3, x3 - z3
        aa, bb, da, cb = a * a, b * b, d * a, c * b
        e = aa - bb
        x3, z3 = (da + cb) ** 2 % p, x1 * (da - cb) ** 2 % p
        x2, z2 = aa * bb % p, e * (aa + a24 * e) % p
    if swap:
        x2, z2 = x3, z3
    return (x2 * pow(z2, p - 2, p) % p).to_bytes(32, "little")

def vless_enc_keys():
    """VLESS Encryption with X25519 authentication, as `xray vlessenc` prints it (its key exchange is
    post-quantum ML-KEM-768 either way): the server's decryption holds the private key, the clients'
    encryption the public one."""
    priv, pub = reality_keys()
    return f"mlkem768x25519plus.native.600s.{priv}", f"mlkem768x25519plus.native.0rtt.{pub}"

def inbound_wire(ib):
    """The transports an inbound already in the core listens on."""
    proto, net = ib.get("protocol"), (ib.get("streamSettings") or {}).get("network", "tcp")
    if proto in ("hysteria", "wireguard") or net in ("kcp", "hysteria", "quic"):
        return {"udp"}
    if proto in ("shadowsocks", "socks", "mixed", "dokodemo-door", "tunnel"):
        return {"tcp", "udp"}
    return {"tcp"}

def reality_keys():
    k = bytearray(secrets.token_bytes(32)); k[0] &= 248; k[31] &= 127; k[31] |= 64
    b64 = lambda b: base64.urlsafe_b64encode(bytes(b)).decode().rstrip("=")
    return b64(k), b64(x25519(bytes(k), (9).to_bytes(32, "little")))

def resolve(host):
    try:
        return sorted({a[4][0] for a in socket.getaddrinfo(host, None, proto=socket.IPPROTO_TCP)})
    except Exception:
        return []

def is_cf(ip):
    try:
        a = ipaddress.ip_address(ip)
        return any(a in n for n in CF_NETS)
    except ValueError:
        return False

def public_ip():
    for u in ("https://api.ipify.org", "https://ifconfig.me/ip", "https://icanhazip.com"):
        ip = sh(f"curl -4 -fsS -m 6 {u}").strip()
        try:
            ipaddress.IPv4Address(ip)
            return ip
        except ValueError:
            continue
    return ""

def busy_ports(flag="t"):
    ports = set()
    for line in sh(f"ss -H -{flag}ln").splitlines():
        m = re.search(r":(\d+)\s", line.split()[3] + " ") if len(line.split()) > 3 else None
        if m:
            ports.add(int(m.group(1)))
    return ports

def ask(prompt, default="", secret=False):
    if ARGS.yes:
        return default
    s = f"  ? {prompt}" + (f" [{default}]" if default and not secret else "") + ": "
    v = getpass.getpass(s) if secret else input(s)
    return v.strip() or default

def confirm(prompt, default=True):
    if ARGS.yes:
        return default
    v = input(f"  ? {prompt} [{'Y/n' if default else 'y/N'}]: ").strip().lower()
    return default if not v else v.startswith("y")

# ---------------------------------------------------------------- panel API ----------------------
class Panel:
    def __init__(self, url, insecure):
        self.url = url.rstrip("/")
        self.ctx = ssl.create_default_context()
        if insecure:
            self.ctx.check_hostname = False
            self.ctx.verify_mode = ssl.CERT_NONE
        self.headers = {}

    def req(self, method, path, body=None, form=None, query=None):
        url = self.url + path + ("?" + urllib.parse.urlencode(query) if query else "")
        h = dict(self.headers)
        data = None
        if form is not None:
            data = urllib.parse.urlencode(form).encode()
            h["Content-Type"] = "application/x-www-form-urlencoded"
        elif body is not None:
            data = json.dumps(body).encode()
            h["Content-Type"] = "application/json"
        r = urllib.request.Request(url, data=data, method=method, headers=h)
        try:
            with urllib.request.urlopen(r, context=self.ctx, timeout=60) as resp:
                raw = resp.read()
                return json.loads(raw) if raw.strip() else {}
        except urllib.error.HTTPError as e:
            detail = e.read().decode(errors="replace")[:600]
            raise RuntimeError(f"{method} {path}: HTTP {e.code} {detail}") from None
        except urllib.error.URLError as e:
            raise RuntimeError(f"{method} {path}: {e.reason}") from None

    def login(self, user, password, api_key):
        if api_key:
            self.headers["X-Api-Key"] = api_key
        else:
            tok = self.req("POST", "/api/admin/token", form={"username": user, "password": password})
            self.headers["Authorization"] = "Bearer " + tok["access_token"]
        self.req("GET", "/api/cores")  # proves the credentials work

def panel_default():
    """The local panel's address, from /opt/pasarguard/.env."""
    env = {}
    try:
        for line in open("/opt/pasarguard/.env"):
            m = re.match(r"\s*([A-Z_]+)\s*=\s*(.*?)\s*$", line)
            if m and not line.lstrip().startswith("#"):
                env[m.group(1)] = m.group(2).strip("\"'")
    except OSError:
        pass
    port = env.get("UVICORN_PORT", "8000")
    scheme = "https" if env.get("UVICORN_SSL_CERTFILE") else "http"
    return f"{scheme}://127.0.0.1:{port}"

# ---------------------------------------------------------------- certificates -------------------
def cert_ok(cert, domain):
    if not (os.path.isfile(cert)):
        return False
    if sh(f"openssl x509 -checkend 86400 -noout -in '{cert}' >/dev/null 2>&1 && echo y").strip() != "y":
        return False
    san = sh(f"openssl x509 -noout -ext subjectAltName -in '{cert}' 2>/dev/null")
    parent = domain.split(".", 1)[1] if "." in domain else domain
    return f"DNS:{domain}" in san or f"DNS:*.{parent}" in san

def find_cert(domain):
    cands = [
        (f"/root/cert/{domain}/fullchain.pem", f"/root/cert/{domain}/privkey.pem"),
        (f"/root/.acme.sh/{domain}_ecc/fullchain.cer", f"/root/.acme.sh/{domain}_ecc/{domain}.key"),
        (f"/root/.acme.sh/{domain}/fullchain.cer", f"/root/.acme.sh/{domain}/{domain}.key"),
        (f"/etc/letsencrypt/live/{domain}/fullchain.pem", f"/etc/letsencrypt/live/{domain}/privkey.pem"),
        (f"/var/lib/pasarguard/certs/{domain}/fullchain.pem", f"/var/lib/pasarguard/certs/{domain}/privkey.pem"),
    ]
    for c, k in cands:
        if os.path.isfile(k) and cert_ok(c, domain):
            return c, k
    return None, None

def issue_cert(domain):
    if sh("ss -H -tln 'sport = :80'").strip():
        warn("TCP 80 is in use; acme.sh standalone needs it free to issue a certificate")
        return None, None
    acme = os.path.expanduser("~/.acme.sh/acme.sh")
    if not os.path.isfile(acme):
        sh(f"curl -fsSL https://get.acme.sh | sh -s email=admin@{domain}", timeout=180)
    if not os.path.isfile(acme):
        warn("could not install acme.sh")
        return None, None
    d = f"/root/cert/{domain}"
    os.makedirs(d, exist_ok=True)
    sh(f"{acme} --set-default-ca --server letsencrypt", timeout=60)
    sh(f"{acme} --issue -d {domain} --standalone --httpport 80 --keylength ec-256 --force", timeout=300)
    sh(f"{acme} --install-cert -d {domain} --ecc --fullchain-file {d}/fullchain.pem --key-file {d}/privkey.pem", timeout=60)
    if cert_ok(f"{d}/fullchain.pem", domain):
        return f"{d}/fullchain.pem", f"{d}/privkey.pem"
    return None, None

def pem_lines(path):
    return [l for l in open(path).read().splitlines() if l.strip()]

# ---------------------------------------------------------------- REALITY targets ----------------
def good_snis(pool):
    def test(s):
        out = sh(f"echo | timeout 6 openssl s_client -connect {s}:443 -servername {s} -alpn h2 -tls1_3 2>/dev/null", 10)
        return s if "TLSv1.3" in out and "ALPN protocol: h2" in out else None
    with cf.ThreadPoolExecutor(8) as ex:
        good = [s for s in ex.map(test, pool) if s]
    return good or pool

# ---------------------------------------------------------------- inbound builders ---------------
def tls_settings(alpn):
    return {"serverName": ARGS.domain, "minVersion": "1.2", "alpn": alpn,
            "certificates": [{"certificate": pem_lines(CERT), "key": pem_lines(KEY)}]}

def reality_settings(target):
    priv, pub = reality_keys()
    return {"show": False, "dest": f"{target}:443", "xver": 0, "serverNames": [target],
            "privateKey": priv, "shortIds": [hx(4), hx(8)]}, pub

def build(key, tag, port, sni):
    """The inbound for key, in Xray's format (PasarGuard adds the users' clients itself)."""
    st = {"clients": [], "decryption": "none"}
    path = "/" + hx(5)
    pub = None
    if key in ("rv", "rx", "rg"):
        rs, pub = reality_settings(sni)
        stream = {"network": {"rv": "tcp", "rx": "xhttp", "rg": "grpc"}[key], "security": "reality", "realitySettings": rs}
        if key == "rv":
            stream["tcpSettings"] = {"header": {"type": "none"}}
        elif key == "rx":
            stream["xhttpSettings"] = {"path": path, "mode": "auto", "xPaddingBytes": "100-1000"}
        else:
            stream["grpcSettings"] = {"serviceName": hx(4), "multiMode": True}
    elif key == "tv":
        stream = {"network": "tcp", "security": "tls", "tlsSettings": tls_settings(["h2", "http/1.1"]),
                  "tcpSettings": {"header": {"type": "none"}}}
    elif key == "tx":
        stream = {"network": "xhttp", "security": "tls", "tlsSettings": tls_settings(["h2", "http/1.1"]),
                  "xhttpSettings": {"path": path, "mode": "auto", "xPaddingBytes": "100-1000"}}
    elif key == "ws":
        stream = {"network": "ws", "security": "tls", "tlsSettings": tls_settings(["http/1.1"]),
                  "wsSettings": {"path": path}}
    elif key == "hu":
        stream = {"network": "httpupgrade", "security": "tls", "tlsSettings": tls_settings(["http/1.1"]),
                  "httpupgradeSettings": {"path": path}}
    elif key == "hy":
        # PasarGuard knows Xray 26's native Hysteria2 as protocol "hysteria" (TLS required); it puts each
        # user's auth in, and reads the salamander password from finalmask for the links
        st = {"version": 2, "clients": []}
        stream = {"network": "hysteria", "security": "tls", "tlsSettings": tls_settings(["h3"]),
                  "hysteriaSettings": {"version": 2, "udpIdleTimeout": 60,
                                       "masquerade": {"type": "proxy", "url": "https://www.bing.com", "rewriteHost": True}},
                  "finalmask": {"udp": [{"type": "salamander", "settings": {"password": hx(16)}}],
                                "quicParams": {"congestion": "bbr"}}}
        return {"tag": tag, "listen": "0.0.0.0", "port": port, "protocol": "hysteria", "settings": st,
                "streamSettings": stream, "sniffing": SNIFF}, None
    elif key == "pq":
        # PasarGuard reads the clients' string from settings.encryption and passes finalmask on to them
        dec, enc = vless_enc_keys()
        st = {"clients": [], "decryption": dec, "encryption": enc}
        stream = {"network": "tcp", "security": "none", "tcpSettings": {"header": {"type": "none"}},
                  "finalmask": {"tcp": [{"type": "sudoku", "settings": {"password": hx(16), "ascii": "prefer_entropy",
                                                                       "paddingMin": 2, "paddingMax": 7}}]}}
    else:  # ss: the server key here; PasarGuard derives each user's 2022 key from the user's password
        st = {"method": "2022-blake3-aes-256-gcm", "password": base64.b64encode(secrets.token_bytes(32)).decode(),
              "network": "tcp,udp", "clients": []}
        return {"tag": tag, "listen": "0.0.0.0", "port": port, "protocol": "shadowsocks", "settings": st,
                "streamSettings": {"network": "tcp", "security": "none"}, "sniffing": SNIFF}, None
    return {"tag": tag, "listen": "0.0.0.0", "port": port, "protocol": "vless", "settings": st,
            "streamSettings": stream, "sniffing": SNIFF}, pub

def host(remark, address, tag, prio, **extra):
    h = {"remark": remark, "address": [address], "inbound_tag": tag, "port": None,
         "security": "inbound_default", "fingerprint": "chrome", "priority": prio}
    h.update(extra)
    return h

# ---------------------------------------------------------------- clean IPs ----------------------
def clean_ips(cdn, port, n):
    lst = [l.split("#")[0].strip() for l in sh(f"curl -fsSL -m10 {CLEAN_URL}").splitlines()]
    lst = [l for l in lst if l] or FALLBACK_CLEAN
    def probe(c):
        ips = [c] if re.match(r"^[\d.]+$", c) else [a for a in resolve(c) if ":" not in a]
        ips = [i for i in ips if is_cf(i)]
        if not ips:
            return None
        out = sh(f"curl -s -o /dev/null -m6 -w '%{{http_code}} %{{time_connect}}' --resolve {cdn}:{port}:{ips[0]} https://{cdn}:{port}/", 10).split()
        if len(out) == 2 and out[0] != "000":
            return c, float(out[1])
        return None
    with cf.ThreadPoolExecutor(16) as ex:
        res = sorted((r for r in ex.map(probe, lst) if r), key=lambda r: r[1])
    if not res:
        warn("no clean address answered from here; keeping the Cloudflare ones untested")
        res = [(c, 9.0) for c in lst if re.match(r"^[\d.]+$", c) and is_cf(c)]
    return [c for c, _ in res[:n]]

# ---------------------------------------------------------------- remove -------------------------
def remove(panel, state):
    step("Removing what pasarguard-pro added")
    for hid in state.get("host_ids", []):
        try:
            panel.req("DELETE", f"/api/host/{hid}")
        except RuntimeError as e:
            warn(str(e))
    ok(f"removed {len(state.get('host_ids', []))} host(s)")
    if state.get("user"):
        try:
            panel.req("DELETE", f"/api/user/{state['user']}")
            ok(f"removed user {state['user']}")
        except RuntimeError as e:
            warn(str(e))
    if state.get("group_id"):
        try:
            panel.req("DELETE", f"/api/group/{state['group_id']}")
            ok("removed group")
        except RuntimeError as e:
            warn(str(e))
    core = panel.req("GET", f"/api/core/{state['core_id']}")
    cfg = core["config"]
    before = len(cfg.get("inbounds", []))
    cfg["inbounds"] = [i for i in cfg.get("inbounds", []) if i.get("tag") not in set(state["tags"])]
    put_core(panel, core, cfg)
    ok(f"removed {before - len(cfg['inbounds'])} inbound(s) from core {core.get('name')} and restarted it")

def put_core(panel, core, cfg):
    body = {"name": core.get("name"), "config": cfg,
            "exclude_inbound_tags": list(core.get("exclude_inbound_tags") or []),
            "fallbacks_inbound_tags": list(core.get("fallbacks_inbound_tags") or [])}
    if core.get("type"):
        body["type"] = core["type"]
    return panel.req("PUT", f"/api/core/{core['id']}", body=body, query={"restart_nodes": "true"})

# ---------------------------------------------------------------- main -------------------------
def main():
    global ARGS, CERT, KEY
    ap = argparse.ArgumentParser(prog="pasarguard-pro", description=
        "Add censorship-resistant inbounds, hosts, a group and optionally a user to a PasarGuard panel.")
    ap.add_argument("--panel", help="panel URL (default: the local panel from /opt/pasarguard/.env)")
    ap.add_argument("--insecure", action="store_true", help="don't verify the panel's TLS certificate (always on for 127.0.0.1)")
    ap.add_argument("--username"); ap.add_argument("--password")
    ap.add_argument("--api-key", help="a pg_key_... API key instead of username/password")
    ap.add_argument("--core-id", type=int, help="Xray core to add the inbounds to (default: the first Xray core)")
    ap.add_argument("--configs", help="comma list of " + ",".join(CATALOG) + " (default: Reality ones, plus TLS/CDN ones when --domain/--cdn are set)")
    ap.add_argument("--address", help="address clients connect to (default: --domain, else this server's public IPv4)")
    ap.add_argument("--domain", help="domain pointing straight at the server (grey cloud), for TLS configs")
    ap.add_argument("--cdn", help="Cloudflare-proxied domain (orange cloud, SSL mode Full) for CDN configs")
    ap.add_argument("--cert"); ap.add_argument("--key")
    ap.add_argument("--issue-cert", action="store_true", help="issue a Let's Encrypt certificate for --domain with acme.sh (needs TCP 80)")
    ap.add_argument("--sni", help="comma list of REALITY targets to use instead of the built-in pool")
    ap.add_argument("--origin-rule", action="store_true", help="CDN configs on a random high port behind Cloudflare "
                    "Origin Rules (clients use 443); otherwise only when Cloudflare's HTTPS ports are all taken")
    ap.add_argument("--clean", type=int, default=10, help="clean Cloudflare addresses to add as extra CDN hosts (0-30, default 10)")
    ap.add_argument("--group", default="proconfig", help="name of the group that gets the new inbounds")
    ap.add_argument("--user", help="also create this user in the new group and print its subscription link")
    ap.add_argument("--no-bbr", action="store_true"); ap.add_argument("--no-ufw", action="store_true")
    ap.add_argument("--no-dns-check", action="store_true", help="don't check where --domain/--cdn resolve")
    ap.add_argument("--dry-run", action="store_true", help="show what would be added, change nothing")
    ap.add_argument("--remove", metavar="STATE_FILE", help="take out everything a previous run added")
    ap.add_argument("--state-dir", default="/root", help="where the backup and state files go")
    ap.add_argument("-y", "--yes", action="store_true", help="no questions; use defaults")
    ARGS = ap.parse_args()
    print(f"{B}pasarguard-pro {VERSION}{N} - censorship-resistant configs for PasarGuard (port of pdnczone/pro-config)")

    # ---- panel and login
    step("Panel")
    url = ARGS.panel or ask("Panel URL", panel_default())
    if not url:
        die("no panel URL")
    local = urllib.parse.urlparse(url).hostname in ("127.0.0.1", "localhost", "::1")
    panel = Panel(url, ARGS.insecure or local)
    if not ARGS.api_key:
        ARGS.username = ARGS.username or ask("Admin username", "admin")
        ARGS.password = ARGS.password or ask("Admin password", secret=True)
    try:
        panel.login(ARGS.username, ARGS.password, ARGS.api_key)
    except RuntimeError as e:
        die(f"login failed: {e}")
    ok(f"logged in to {url}")

    if ARGS.remove:
        remove(panel, json.load(open(ARGS.remove)))
        return

    cores = panel.req("GET", "/api/cores").get("cores", [])
    xray = [c for c in cores if (c.get("type") or "xray") == "xray"]
    if ARGS.core_id:
        xray = [c for c in cores if c["id"] == ARGS.core_id]
    if not xray:
        die("no Xray core found in the panel")
    core = panel.req("GET", f"/api/core/{xray[0]['id']}")
    cfg = core["config"]
    cfg.setdefault("inbounds", [])
    ok(f"core: {core.get('name')} (id {core['id']}, {len(cfg['inbounds'])} inbounds)")

    # ---- domains and certificate
    step("Domains")
    ARGS.domain = ARGS.domain if ARGS.domain is not None else ask("Direct domain for TLS configs (grey cloud; Enter to skip)")
    ARGS.cdn = ARGS.cdn if ARGS.cdn is not None else ask("Cloudflare CDN domain (orange cloud; Enter to skip)")
    if ARGS.domain and not ARGS.no_dns_check:
        ips = resolve(ARGS.domain)
        if not ips:
            warn(f"{ARGS.domain} does not resolve; TLS configs skipped"); ARGS.domain = ""
        elif any(is_cf(i) for i in ips):
            warn(f"{ARGS.domain} is behind Cloudflare (orange cloud); it must point straight at the server. TLS configs skipped"); ARGS.domain = ""
        else:
            ok(f"{ARGS.domain} → {', '.join(ips)}")
    if ARGS.cdn and not ARGS.no_dns_check:
        ips = resolve(ARGS.cdn)
        if not ips or not all(is_cf(i) for i in ips):
            warn(f"{ARGS.cdn} is not proxied by Cloudflare (orange cloud); CDN configs skipped"); ARGS.cdn = ""
        else:
            ok(f"{ARGS.cdn} is on Cloudflare")
    CERT = KEY = None
    cert_domain = ARGS.domain
    if ARGS.cdn and not ARGS.domain:
        cert_domain = ARGS.cdn  # Cloudflare (mode Full) accepts any certificate, a self-issued one included
    if cert_domain:
        if ARGS.cert and ARGS.key:
            CERT, KEY = ARGS.cert, ARGS.key
        else:
            CERT, KEY = find_cert(cert_domain)
            if not CERT and (ARGS.issue_cert or (not ARGS.yes and ARGS.domain and confirm(f"No certificate for {cert_domain}. Issue one with acme.sh (uses TCP 80)?", True))):
                CERT, KEY = issue_cert(cert_domain)
        if CERT:
            ok(f"certificate: {CERT}")
            if not ARGS.domain:
                ARGS.domain = cert_domain
        else:
            warn("no certificate: TLS and CDN configs skipped (pass --cert/--key or --issue-cert)")
    address = ARGS.address or (ARGS.domain if ARGS.domain and ARGS.domain != ARGS.cdn else "") or public_ip()
    if not address:
        die("cannot find this server's public IP; pass --address")
    info(f"clients connect to {address}")

    # ---- plan
    step("Configs")
    keys = [k.strip() for k in ARGS.configs.split(",")] if ARGS.configs else \
        ["rv", "rx", "rg"] + (["tv", "tx", "hy"] if CERT and ARGS.domain != ARGS.cdn else []) + \
        (["ws", "hu"] if CERT and ARGS.cdn else []) + ["ss"]
    plan = []
    for k in keys:
        if k not in CATALOG:
            die(f"unknown config {k!r}; choose from {','.join(CATALOG)}")
        need = CATALOG[k][1]
        if need == "cert" and not CERT:
            warn(f"{CATALOG[k][0]}: skipped (needs --domain and a certificate)"); continue
        if need == "cdn" and not (CERT and ARGS.cdn):
            warn(f"{CATALOG[k][0]}: skipped (needs --cdn and a certificate)"); continue
        if k == "pq":
            warn(f"{CATALOG[k][0]}: needs Xray 26 or newer on the nodes and in the clients (v2rayNG / new v2rayN)")
        plan.append(k)
    if not plan:
        die("nothing to add")

    used = {"tcp": busy_ports("t"), "udp": busy_ports("u")}
    for i in cfg["inbounds"]:
        if str(i.get("port", "")).isdigit():
            for w in inbound_wire(i):
                used[w].add(int(i["port"]))
    pport = urllib.parse.urlparse(url).port
    if pport:
        used["tcp"].add(pport)
    free = lambda p, k: all(p not in used[w] for w in WIRE.get(k, {"tcp"}))
    tags = {i.get("tag") for i in cfg["inbounds"]}
    snis = [s.strip() for s in ARGS.sni.split(",") if s.strip()] if ARGS.sni else None
    if any(k in plan for k in ("rv", "rx", "rg")):
        if not snis:
            v = ask("REALITY target site(s), comma list (best: a TLS 1.3 + h2 site in this server's own "
                    "datacenter, found with RealiTLScanner; Enter = test the built-in list)")
            snis = [s.strip() for s in v.split(",") if s.strip()] or None
        if not snis:
            snis = good_snis(SNI_POOL)
            warn("using well-known REALITY targets; these are shared by many servers and are easier to spot. "
                 "A site next to your server is better (--sni)")
        info("REALITY targets: " + ", ".join(snis))
    new, pubs, ports, origin = [], {}, {}, {}
    for n, k in enumerate(plan):
        cand = [] if (k in CDN_KEYS and ARGS.origin_rule) else [p for p in PREF[k] if free(p, k)]
        if not cand and k not in CDN_KEYS:
            cand = [p for p in range(20000, 60000, 7) if free(p, k)]
        if not cand and k in CDN_KEYS:
            if ARGS.origin_rule or confirm(f"{CATALOG[k][0]}: all Cloudflare HTTPS ports are taken. Use a high port "
                                           "behind a Cloudflare Origin Rule (clients use 443)?", False):
                cand = [p for p in range(30000, 60000, 11) if free(p, k)]
                origin[k] = True
        if not cand:
            warn(f"{CATALOG[k][0]}: skipped, all Cloudflare HTTPS ports ({', '.join(map(str, CF_HTTPS))}) are in use "
                 "(--origin-rule puts it on a high port instead)")
            continue
        port = cand[0]
        for w in WIRE.get(k, {"tcp"}):
            used[w].add(port)
        tag = f"pro-{k}"
        while tag in tags:
            tag = f"pro-{k}-{hx(2)}"
        tags.add(tag)
        sni = snis[n % len(snis)] if snis and k in ("rv", "rx", "rg") else None
        ib, pub = build(k, tag, port, sni)
        new.append((k, ib))
        pubs[k], ports[k] = pub, port
        ok(f"{CATALOG[k][0]:<26} tag {tag:<12} port {port}" + ("/udp" if k == "hy" else "") +
           (f"  target {sni}" if sni else "") + ("  (Cloudflare Origin Rule → clients use 443)" if k in origin else ""))

    # ---- hosts
    hosts_now = panel.req("GET", "/api/hosts")
    hosts_now = hosts_now if isinstance(hosts_now, list) else hosts_now.get("hosts", [])
    prio = max([h.get("priority", 0) for h in hosts_now] + [0]) + 1
    hs = []
    def add(remark, addr, tag, **ex):
        nonlocal prio
        hs.append(host(remark, addr, tag, prio, **ex)); prio += 1
    clean_tag = None
    for k, ib in new:
        rem, tag = CATALOG[k][0], ib["tag"]
        if k in ("rv", "rx", "rg"):
            add(rem, address, tag)
        elif k == "tv":
            add(rem, address, tag, sni=[ARGS.domain])
            add("🧩 TLS · Vision · Fragment", address, tag, sni=[ARGS.domain], fragment_settings=FRAGMENT)
        elif k == "tx":
            if ARGS.domain != ARGS.cdn and k not in origin:
                add(rem, address, tag, sni=[ARGS.domain], host=[ARGS.domain], alpn=["h2", "http/1.1"])
            if ARGS.cdn:
                add("☁ CDN · XHTTP · Fragment", ARGS.cdn, tag, sni=[ARGS.cdn], host=[ARGS.cdn], fragment_settings=FRAGMENT,
                    **({"port": 443} if k in origin else {}))
                clean_tag = clean_tag or tag
        elif k in ("ws", "hu"):
            add(rem + " · Fragment", ARGS.cdn, tag, sni=[ARGS.cdn], host=[ARGS.cdn], alpn=["http/1.1"], fragment_settings=FRAGMENT,
                **({"port": 443} if k in origin else {}))
            clean_tag = clean_tag if clean_tag and not clean_tag.startswith("pro-tx") else tag
        elif k == "hy":
            # alpn must be on the host: PasarGuard doesn't read it from the inbound
            add(rem, address, tag, sni=[ARGS.domain], alpn=["h3"])
        else:  # pq, ss: no TLS; pq's sudoku mask comes from the inbound (a host mask would replace it)
            add(rem, address, tag)

    if ARGS.dry_run:
        step("Dry run: nothing changed")
        print(json.dumps({"inbounds": [ib for _, ib in new], "hosts": hs}, indent=2, ensure_ascii=False))
        return
    if not confirm(f"Add {len(new)} inbound(s) and {len(hs)} host(s) to the panel?", True):
        die("cancelled")

    # ---- apply: backup, core, hosts, group, user
    step("Applying")
    ts = time.strftime("%Y%m%d-%H%M%S")
    os.makedirs(ARGS.state_dir, exist_ok=True)
    backup = os.path.join(ARGS.state_dir, f"pasarguard-core-{core['id']}-backup-{ts}.json")
    with open(backup, "w") as f:
        json.dump(core, f, indent=2, ensure_ascii=False)
    os.chmod(backup, 0o600)
    ok(f"core backup: {backup}")
    state = {"panel": url, "core_id": core["id"], "tags": [ib["tag"] for _, ib in new], "host_ids": [],
             "group_id": None, "user": None, "backup": backup}
    sfile = os.path.join(ARGS.state_dir, f"pasarguard-pro-state-{ts}.json")
    def save():
        with open(sfile, "w") as f:
            json.dump(state, f, indent=2)
        os.chmod(sfile, 0o600)
    save()
    cfg["inbounds"] += [ib for _, ib in new]
    put_core(panel, core, cfg)
    ok(f"added {len(new)} inbound(s) to core {core.get('name')}; restarting it on the nodes")

    if clean_tag and ARGS.cdn and ARGS.clean > 0:
        ck = clean_tag.split("-")[1]
        port = 443 if ck in origin else ports[ck]
        info(f"testing clean Cloudflare addresses for {ARGS.cdn}:{port} ...")
        time.sleep(5)
        for i, a in enumerate(clean_ips(ARGS.cdn, port, min(max(ARGS.clean, 0), 30)), 1):
            add(f"🧊 CDN · Clean {i:02d} · {a}", a, clean_tag, sni=[ARGS.cdn], host=[ARGS.cdn], fragment_settings=FRAGMENT,
                **({"port": 443} if ck in origin else {}))
    for h in hs:
        try:
            r = panel.req("POST", "/api/host/", body=h)
            state["host_ids"].append(r["id"]); save()
        except RuntimeError as e:
            warn(f"host {h['remark']}: {e}")
    ok(f"added {len(state['host_ids'])} host(s)")

    gname, n = ARGS.group, 1
    groups = panel.req("GET", "/api/groups").get("groups", [])
    names = {g.get("name") for g in groups}
    while gname in names:
        n += 1; gname = f"{ARGS.group}{n}"
    g = panel.req("POST", "/api/group", body={"name": gname, "inbound_tags": state["tags"]})
    state["group_id"] = g["id"]; save()
    ok(f"group {gname} holds the new inbounds (add users to it to give them these configs)")

    if ARGS.user:
        u = panel.req("POST", "/api/user", body={"username": ARGS.user, "group_ids": [g["id"]],
                                                   "proxy_settings": {"vless": {"flow": "xtls-rprx-vision"}}})
        state["user"] = ARGS.user; save()
        ok(f"user {ARGS.user} created")
        if u.get("subscription_url"):
            print(f"\n  {B}subscription:{N} {u['subscription_url']}")

    # ---- server tuning and firewall (this machine)
    if not ARGS.no_bbr and "bbr" not in sh("sysctl -n net.ipv4.tcp_congestion_control") and os.geteuid() == 0:
        if confirm("Turn on BBR congestion control on this server?", True):
            with open("/etc/sysctl.d/99-bbr.conf", "w") as f:
                f.write("net.core.default_qdisc=fq\nnet.ipv4.tcp_congestion_control=bbr\n")
            sh("modprobe tcp_bbr; sysctl --system")
            ok("BBR on")
    if not ARGS.no_ufw and sh("ufw status 2>/dev/null").startswith("Status: active"):
        for k, ib in new:
            for w in WIRE.get(k, {"tcp"}):
                sh(f"ufw allow {ib['port']}/{w}")
        ok("opened the new ports in ufw")

    # ---- check: do the new ports answer like they should?
    step("Checking")
    time.sleep(3)
    for k, ib in new:
        p, ss = ib["port"], ib["streamSettings"]
        if k == "hy":
            info(f"{CATALOG[k][0]:<26} port {p}/udp: UDP, not checked from here")
            continue
        if ss["security"] == "none":  # pq, ss: is anything listening?
            try:
                socket.create_connection(("127.0.0.1", p), timeout=5).close()
                good, what = True, "listening"
            except OSError:
                good, what = False, "nothing listening on this machine"
        else:
            sni = ss["realitySettings"]["serverNames"][0] if ss["security"] == "reality" else ARGS.domain
            out = sh(f"echo | timeout 8 openssl s_client -connect 127.0.0.1:{p} -servername {sni} 2>/dev/null", 12)
            good = "BEGIN CERTIFICATE" in out or "Certificate chain" in out
            what = "answers TLS" if good else "no TLS answer on this machine"
        (ok if good else warn)(f"{CATALOG[k][0]:<26} port {p}: {what}" +
            ("" if good else " (fine if the core runs on another node; otherwise see the node's logs)"))

    step("Done")
    info(f"state file (for --remove): {sfile}")
    info("Vision configs need the user's VLESS flow set to xtls-rprx-vision (users made with --user have it).")
    info("Open the new ports in your cloud provider's firewall too: " + ", ".join(
        f"{ib['port']}/" + "+".join(sorted(WIRE.get(k, {"tcp"}))) for k, ib in new))
    if ARGS.cdn:
        info(f"Cloudflare: SSL/TLS mode Full for {ARGS.cdn}.")
    for k, ib in new:
        if k in origin:
            path = (ib["streamSettings"].get("xhttpSettings") or ib["streamSettings"].get("wsSettings")
                    or ib["streamSettings"].get("httpupgradeSettings"))["path"]
            print(f"  {Y}Cloudflare → Rules → Origin Rules:{N} if Hostname equals {ARGS.cdn} and URI Path starts with "
                  f"{path} → Destination Port {ib['port']}")
    if any(k == "pq" for k, _ in new):
        info("Post-Quantum: needs Xray 26+ on the nodes and in the clients (v2rayNG, new v2rayN).")

if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        print(); sys.exit(130)
    except RuntimeError as e:
        die(str(e))
PYEOF
python3 -I "$T" "$@"
