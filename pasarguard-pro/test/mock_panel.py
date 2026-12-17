"""A stand-in for PasarGuard's REST API, for testing install.sh without a real panel.

It accepts only what PasarGuard's models accept (app/models/{core,host,group,user}.py and
app/routers/*.py on main): form login at /api/admin/token, Bearer tokens, restart_nodes required
on core edits, the host fields and their enum values, required group/user fields. Anything else
is a 422, like FastAPI would answer. GET /__state returns everything stored.
"""
import json
import re
import sys
import urllib.parse
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

TOKEN = "test-token"
HOST_FIELDS = {"id", "remark", "address", "inbound_tag", "port", "sni", "host", "path", "security", "alpn",
               "fingerprint", "allowinsecure", "is_disabled", "http_headers", "transport_settings", "mux_settings",
               "fragment_settings", "noise_settings", "random_user_agent", "use_sni_as_host", "vless_route",
               "priority", "status", "ech", "pinned_peer_cert_sha256", "verify_peer_cert_by_name",
               "wireguard_overrides", "subscription_templates", "final_mask_settings", "cipher_suites"}
SECURITY = {"inbound_default", "none", "tls"}
ALPN = {"http/1.1", "h2", "h3"}
FP = {"", "chrome", "firefox", "safari", "ios", "android", "edge", "360", "qq", "random", "randomized",
      "randomizednoalpn", "unsafe"}
RANGE = re.compile(r"^[\d-]{1,16}$")

STATE = {
    "cores": {1: {"id": 1, "name": "xray-core", "type": "xray", "exclude_inbound_tags": [],
                  "fallbacks_inbound_tags": [],
                  "config": {"log": {"loglevel": "warning"},
                             "inbounds": [{"tag": "existing", "listen": "0.0.0.0", "port": 2096, "protocol": "vless",
                                           "settings": {"clients": [], "decryption": "none"},
                                           "streamSettings": {"network": "tcp", "security": "none"}}],
                             "outbounds": [{"protocol": "freedom", "tag": "DIRECT"}]}}},
    "hosts": {7: {"id": 7, "remark": "old", "address": ["1.2.3.4"], "inbound_tag": "existing", "priority": 3}},
    "groups": {}, "users": {}, "restarts": 0,
}


def invalid(why):
    raise ValueError(why)


def check_host(h):
    extra = set(h) - HOST_FIELDS
    if extra:
        invalid(f"unknown host fields {extra}")
    if not h.get("remark"):
        invalid("remark required")
    if "priority" not in h or not isinstance(h["priority"], int):
        invalid("priority (int) required")
    if not isinstance(h.get("address", []), list):
        invalid("address must be a list")
    for k in ("sni", "host"):
        if h.get(k) is not None and not isinstance(h[k], list):
            invalid(f"{k} must be a list")
    if h.get("security", "inbound_default") not in SECURITY:
        invalid("security")
    if any(a not in ALPN for a in h.get("alpn") or []):
        invalid("alpn")
    if h.get("fingerprint", "") not in FP:
        invalid("fingerprint")
    fs = h.get("fragment_settings")
    if fs is not None:
        x = fs.get("xray")
        if not x or not re.match(r"^(:?tlshello|[\d-]{1,16})$", x.get("packets", "")) \
                or not RANGE.match(x.get("length", "")) or not RANGE.match(x.get("interval", x.get("delay", ""))):
            invalid("fragment_settings.xray")
    tags = {i.get("tag") for c in STATE["cores"].values() for i in c["config"].get("inbounds", [])}
    if h.get("inbound_tag") and h["inbound_tag"] not in tags:
        invalid(f"inbound_tag {h['inbound_tag']} not in any core")


class H(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def send(self, code, obj=None):
        raw = b"" if obj is None else json.dumps(obj).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def body(self):
        n = int(self.headers.get("Content-Length") or 0)
        return self.rfile.read(n) if n else b""

    def route(self, method):
        u = urllib.parse.urlparse(self.path)
        q = urllib.parse.parse_qs(u.query)
        p = u.path
        if p == "/__state":
            return self.send(200, STATE)
        if method == "POST" and p == "/api/admin/token":
            if "application/x-www-form-urlencoded" not in (self.headers.get("Content-Type") or ""):
                return self.send(422, {"detail": "form expected"})
            f = urllib.parse.parse_qs(self.body().decode())
            if f.get("username") == ["admin"] and f.get("password") == ["pw"]:
                return self.send(200, {"access_token": TOKEN, "token_type": "bearer"})
            return self.send(401, {"detail": "Incorrect username or password"})
        if self.headers.get("Authorization") != f"Bearer {TOKEN}":
            return self.send(401, {"detail": "Not authenticated"})
        data = json.loads(self.body() or b"null")
        try:
            if method == "GET" and p == "/api/cores":
                return self.send(200, {"count": len(STATE["cores"]), "cores": list(STATE["cores"].values())})
            m = re.fullmatch(r"/api/core/(\d+)", p)
            if m:
                c = STATE["cores"][int(m.group(1))]
                if method == "GET":
                    return self.send(200, c)
                if method == "PUT":
                    if "restart_nodes" not in q:
                        invalid("restart_nodes query parameter is required")
                    if not data.get("config"):
                        invalid("config dictionary cannot be empty")
                    c.update({k: data[k] for k in ("name", "config", "exclude_inbound_tags", "fallbacks_inbound_tags", "type") if k in data})
                    STATE["restarts"] += q["restart_nodes"] == ["true"]
                    return self.send(200, c)
            if method == "GET" and p == "/api/hosts":
                return self.send(200, list(STATE["hosts"].values()))
            if method == "POST" and p == "/api/host/":
                check_host(data)
                hid = max(STATE["hosts"]) + 1
                STATE["hosts"][hid] = dict(data, id=hid)
                return self.send(201, STATE["hosts"][hid])
            m = re.fullmatch(r"/api/host/(\d+)", p)
            if m and method == "DELETE":
                STATE["hosts"].pop(int(m.group(1)))
                return self.send(204)
            if method == "GET" and p == "/api/groups":
                return self.send(200, {"groups": list(STATE["groups"].values()), "total": len(STATE["groups"])})
            if method == "POST" and p == "/api/group":
                if not (3 <= len(data.get("name", "")) <= 64) or not data.get("inbound_tags"):
                    invalid("group name 3-64 chars and non-empty inbound_tags required")
                gid = len(STATE["groups"]) + 1
                STATE["groups"][gid] = dict(data, id=gid, is_disabled=False, total_users=0)
                return self.send(201, STATE["groups"][gid])
            m = re.fullmatch(r"/api/group/(\d+)", p)
            if m and method == "DELETE":
                STATE["groups"].pop(int(m.group(1)))
                return self.send(204)
            if method == "POST" and p == "/api/user":
                if not re.fullmatch(r"[a-zA-Z0-9-_@.]{3,128}", data.get("username", "")):
                    invalid("username")
                if not data.get("group_ids"):
                    invalid("group_ids must be non-empty when given")
                STATE["users"][data["username"]] = data
                return self.send(201, dict(data, subscription_url=f"https://panel.example/sub/{data['username']}"))
            m = re.fullmatch(r"/api/user/([^/]+)", p)
            if m and method == "DELETE":
                STATE["users"].pop(m.group(1))
                return self.send(204)
        except ValueError as e:
            return self.send(422, {"detail": str(e)})
        except KeyError:
            return self.send(404, {"detail": "not found"})
        return self.send(404, {"detail": f"no route {method} {p}"})

    def do_GET(self): self.route("GET")
    def do_POST(self): self.route("POST")
    def do_PUT(self): self.route("PUT")
    def do_DELETE(self): self.route("DELETE")


if __name__ == "__main__":
    ThreadingHTTPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
