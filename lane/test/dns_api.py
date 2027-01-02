#!/usr/bin/env python3
"""A small copy of the DNS APIs of Cloudflare and ArvanCloud for tests.
dns_api.py ADDR CERT KEY LOG: one zone (example.com) at each, answers on port 443.
LOG gets a line for each request: client address, method, path. GET /holds lists the records."""
import json, ssl, sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

addr, cert, key, log = sys.argv[1:5]
TOKEN = "e2e-token-0123456789"
recs = {"cf": {}, "ar": {}}
count = [0]


class H(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *a):
        pass

    def out(self, code, v):
        b = json.dumps(v).encode()
        self.send_response(code)
        self.send_header("Content-Length", str(len(b)))
        self.end_headers()
        self.wfile.write(b)

    def do(self):
        path, _, query = self.path.partition("?")
        n = int(self.headers.get("Content-Length") or 0)
        body = json.loads(self.rfile.read(n)) if n else {}
        if path == "/holds":
            return self.out(200, {"cf": sorted(r["content"] for r in recs["cf"].values()),
                                  "ar": sorted(v["ip"] for r in recs["ar"].values() for v in r["value"])})
        with open(log, "a") as f:
            f.write(f"{self.client_address[0]} {self.headers.get('Host')} {self.command} {path}\n")
        ar = self.headers.get("Host", "").startswith("napi.")
        db = recs["ar" if ar else "cf"]
        good = lambda v: self.out(200, {"data": v} if ar else {"success": True, "errors": [], "result": v})
        if self.headers.get("Authorization") != ("Apikey " if ar else "Bearer ") + TOKEN:
            return self.out(403, {"message": "bad key"} if ar else {"success": False, "errors": [{"code": 9109, "message": "Invalid access token"}]})
        if path.endswith("/zones"):
            return good([{"id": "z1"}] if "name=example.com" in query else [])
        rid = path.rsplit("/", 1)[1]
        if self.command == "GET":
            return good([r for r in db.values() if ar or f"type={r['type']}&" in query + "&"])
        if self.command == "POST":
            count[0] += 1
            rid = f"r{count[0]}"
            db[rid] = {}
        if rid not in db:
            return self.out(404, {"message": "no such record"})
        if self.command == "DELETE":
            del db[rid]
            return good({"id": rid})
        if self.command == "PUT":
            db[rid] = {}
        db[rid].update(body, id=rid)
        good(db[rid])

    do_GET = do_POST = do_PUT = do_PATCH = do_DELETE = do


s = ThreadingHTTPServer((addr, 443), H)
c = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
c.load_cert_chain(cert, key)
s.socket = c.wrap_socket(s.socket, server_side=True, do_handshake_on_connect=False)
s.serve_forever()
