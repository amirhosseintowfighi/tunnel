package carrier

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"lane/internal/config"
	"lane/internal/xray"
)

// made is a carrier of the exit as Make creates it, checked like an invite.
func made(t testing.TB, s Spec) config.ServerCarrier {
	t.Helper()
	tp, ok := Template(s.Template)
	if !ok {
		t.Fatal(s.Template)
	}
	if err := CheckSpec(s); err != nil {
		t.Fatalf("%+v: %v", s, err)
	}
	c := config.ServerCarrier{Carrier: config.Carrier{Name: tp.Name, Short: tp.Short, Proto: tp.Proto, Port: DefaultPort(tp, s.Transport), Subnet: "10.77.1.4/30"}}
	if err := Make(&c, s, "198.51.100.7", 1); err != nil {
		t.Fatal(err)
	}
	if err := c.Check(); err != nil {
		t.Fatalf("%+v: %v", s, err)
	}
	return c
}

func eachTransport(f func(s Spec, v config.Transport)) {
	for _, p := range []string{"frp", "backhaul", "xray"} {
		for _, v := range config.Transports[p] {
			s := Spec{Template: p, Transport: v.Name}
			if NeedsSite(config.Template{Proto: p}, v.Name, "") {
				s.SNI = "www.example.com"
			}
			f(s, v)
			if !v.UDP {
				r := s
				r.Direction = config.Reverse
				f(r, v)
			}
			if v.CDN {
				s.SNI, s.CDN = "", "cdn.example.com"
				f(s, v)
			}
		}
	}
}

func TestEveryTransport(t *testing.T) {
	n := 0
	eachTransport(func(s Spec, v config.Transport) {
		n++
		c := made(t, s)
		what := fmt.Sprintf("%+v", s)
		// The invite must not hold what lets a client pose as the exit.
		b, _ := json.Marshal(c.Carrier)
		if got := strings.Contains(string(b), "PRIVATE KEY"); got != (v.TLS && c.Reversed()) {
			t.Errorf("%s: private key in the invite: %v", what, got)
		}
		if v.TLS != (c.ServerPin != "" && c.SNI != "") {
			t.Errorf("%s: pin %q name %q", what, c.ServerPin, c.SNI)
		}
		if !c.Reality() && (!c.Sealed || pipeKey(c.Carrier) == nil) {
			t.Errorf("%s: no encryption of FastLane inside", what)
		}
		if c.Risk() != "" {
			t.Errorf("%s: risk %s", what, c.Risk())
		}
		if h := Holds(c.Carrier); v.UDP && h[0] != fmt.Sprint("udp ", c.Port) || !v.UDP && !strings.Contains(h[0], "tcp ") {
			t.Errorf("%s: holds %v", what, h)
		}
		old := c
		if err := Renew(&c); err != nil || c.Check() != nil {
			t.Fatal(what, err, c.Check())
		}
		if c.Token != "" && c.Token == old.Token || c.Xray != nil && (c.Xray.UUID == old.Xray.UUID || c.Xray.Path != "" && c.Xray.Path == old.Xray.Path) ||
			c.TLSKey != "" && c.TLSKey == old.TLSKey || c.SNI != old.SNI || c.Transport != old.Transport || c.Reality() && c.Xray.SNI != old.Xray.SNI {
			t.Errorf("%s: not renewed right", what)
		}
	})
	if n != 6+4+6+6+8+7+4 {
		t.Error(n)
	}
}

func TestBadTransports(t *testing.T) {
	for _, s := range []Spec{
		{Template: "frp", Transport: "udp"},
		{Template: "ssh", Transport: "ws"},
		{Template: "backhaul", Transport: "udp"},
		{Template: "frp", Transport: "wss"},
		{Template: "frp", Transport: "kcp", Direction: config.Reverse},
		{Template: "xray", Transport: "reality-grpc", SNI: "www.example.com", CDN: "cdn.example.com"},
		{Template: "xray", Transport: "ws", CDN: "cdn.example.com", Direction: config.Reverse},
		{Template: "xray", Transport: "ws", CDN: `cdn.example.com","x":"`},
		{Template: "xray", Transport: "ws", CDN: "198.51.100.7"},
		{Template: "xray", Transport: "ws"},
	} {
		if CheckSpec(s) == nil {
			t.Errorf("accepted: %+v", s)
		}
	}
	bad := func(what string, s Spec, f func(c *config.Carrier)) {
		c := made(t, s).Carrier
		f(&c)
		if c.Check() == nil {
			t.Errorf("accepted: %s", what)
		}
	}
	ws := Spec{Template: "xray", Transport: "ws", SNI: "www.example.com"}
	bad("no Noise inside", ws, func(c *config.Carrier) { c.Sealed = false })
	bad("no pin", ws, func(c *config.Carrier) { c.ServerPin = "" })
	bad("no path", ws, func(c *config.Carrier) { x := *c.Xray; x.Path = ""; c.Xray = &x })
	bad("path that breaks out", ws, func(c *config.Carrier) { x := *c.Xray; x.Path = `abcdefgh"}`; c.Xray = &x })
	bad("the exit's key", ws, func(c *config.Carrier) { c.TLSKey = "x" })
	bad("unknown", ws, func(c *config.Carrier) { c.Transport = "quic" })
	bad("a CDN without a transport", Spec{Template: "frp"}, func(c *config.Carrier) { c.CDN = "cdn.example.com" })
	bad("backhaul wss wrapped twice", Spec{Template: "backhaul", Transport: "wss", SNI: "www.example.com"}, func(c *config.Carrier) { c.Wrapped = true })
	bad("backhaul ws open", Spec{Template: "backhaul", Transport: "ws"}, func(c *config.Carrier) { c.Wrapped = false })
}

// The files that the helper programs get for every transport.
func TestTransportConfigs(t *testing.T) {
	exit, entry, _ := pipeAddrs("10.77.1.4/30")
	for proto, l := range config.Transports {
		for _, v := range l[1:] {
			c := config.Carrier{Name: proto, Proto: proto, Port: 8443, Subnet: "10.77.1.4/30", Token: "TOKEN", Transport: v.Name, SNI: "www.example.com", ServerPin: "PIN",
				Xray: &config.XrayParams{UUID: "UUID", PublicKey: "PUB", ShortID: "ab12", SNI: "www.example.com", Path: "secretpath"}}
			var out []string
			add := func(what, s string) { out = append(out, "### "+what+"\n"+s) }
			switch proto {
			case "frp":
				add("client", frpClientConfig(c, "198.51.100.7", entry))
				add("server", frpServerConfig(c, "0.0.0.0", exit))
				if !v.UDP {
					add("reversed, exit", frpExitConfig(c, "203.0.113.9", exit))
					add("reversed, entry", frpEntryConfig(c, entry))
				}
			case "backhaul":
				add("client", backhaulClientConfig(c, "127.0.0.1:1"))
				add("server", backhaulServerConfig(c, "127.0.0.1:1", at(exit, pipeExitPort), at(entry, pipeEntryPort)))
			case "xray":
				srv, cli := xrayKeys(c, "PRIV", "CERT\nCERT2\n", "KEY\nKEY2\n"), xrayKeys(c, "", "", "")
				add("client", xray.ClientConfig(cli, "198.51.100.7", 8443, entry, pipeEntryPort))
				add("server", xray.ServerConfig(srv, "0.0.0.0", 8443, exit, pipeExitPort))
				if v.CDN {
					cli.CDN, cli.SNI = "cdn.example.com", "cdn.example.com"
					s := xray.ClientConfig(cli, "198.51.100.7", 8443, entry, pipeEntryPort)
					if strings.Contains(s, "PIN") || strings.Contains(s, "198.51.100.7") {
						t.Errorf("%s: a pin or the exit's address for a CDN:\n%s", v.Name, s)
					}
					add("client, through a CDN", s)
				}
				if !v.UDP {
					add("reversed, exit", xray.ReverseExitConfig(xrayKeys(c, "", "", ""), "203.0.113.9", 8443, 1, exit, pipeExitPort))
					add("reversed, entry", xray.ReverseEntryConfig(srv, entry, pipeDoorPort, pipeEntryPort))
				}
			}
			for _, s := range out {
				if strings.Contains(s, "nsecure") || strings.Contains(s, "%!") {
					t.Error(s)
				}
				if proto == "xray" && !json.Valid([]byte(s[strings.Index(s, "\n"):])) {
					t.Error("no JSON:", s)
				}
			}
			check(t, "transport-"+proto+"-"+v.Name+".txt", strings.Join(out, "\n"))
		}
	}
}

// Xray itself reads every file, if it is installed.
func TestXrayTakesTheConfigs(t *testing.T) {
	bin, err := FindBin("xray")
	if err != nil {
		t.Skip("xray is not installed: ", err)
	}
	dir := t.TempDir()
	exit, entry, _ := pipeAddrs("10.77.1.4/30")
	eachTransport(func(s Spec, v config.Transport) {
		if s.Template != "xray" {
			return
		}
		c := made(t, s)
		files := []string{xray.ClientConfig(xrayKeys(c.Carrier, "", "", ""), "198.51.100.7", c.Port, entry, pipeEntryPort), xray.ServerConfig(xrayKeys(c.Carrier, c.XrayPriv, c.CertPEM, c.KeyPEM), "0.0.0.0", c.Port, exit, pipeExitPort)}
		if c.Reversed() {
			files = []string{xray.ReverseExitConfig(xrayKeys(c.Carrier, "", "", ""), "203.0.113.9", c.Port, 2, exit, pipeExitPort),
				xray.ReverseEntryConfig(xrayKeys(c.Carrier, c.Xray.PrivateKey, c.TLSCert, c.TLSKey), entry, pipeDoorPort, pipeEntryPort)}
		}
		for i, f := range files {
			p := filepath.Join(dir, "x.json")
			if err := writeFile(p, f, 0o600); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command(bin, "run", "-test", "-c", p).CombinedOutput(); err != nil {
				t.Errorf("%+v file %d: %v\n%s", s, i, err, out)
			}
		}
	})
}

// Whatever an invite or a request says, it cannot add a line or a key to the
// files of the helper programs.
func FuzzTransportConfigs(f *testing.F) {
	f.Add("frp", "wss", "www.example.com", "", "abcdefghijkl", "tok", "198.51.100.7", 443)
	f.Add("xray", "ws", "a.b", "cdn.example.com", `x","y":"`, "tok\n", "h\"", 443)
	f.Add("backhaul", "wsmux", "a\nb", "c.d", "e", "f]", "g=", 1)
	f.Fuzz(func(t *testing.T, proto, tr, sni, cdn, path, token, host string, port int) {
		CheckSpec(Spec{Template: proto, Transport: tr, SNI: sni, CDN: cdn, Port: port})
		c := config.Carrier{Name: "a", Short: "a", Proto: proto, Port: port, Subnet: "10.77.1.4/30", Token: token, Transport: tr, SNI: sni, CDN: cdn, Sealed: true,
			ServerPin: strings.Repeat("a", 64), Xray: &config.XrayParams{UUID: token, PublicKey: token, ShortID: path, SNI: sni, Path: path}}
		v, ok := config.TransportOf(proto, tr)
		c.Wrapped = proto == "backhaul" && !v.TLS
		if _, err := config.DecodeInvite(config.EncodeInvite(config.Exit{Name: "x", Host: host, Index: 1, Carriers: []config.Carrier{c}})); err != nil {
			return
		}
		if !ok {
			t.Fatal("unknown transport accepted")
		}
		lines := func(s string, want int) {
			if n := strings.Count(s, "\n"); n != want {
				t.Fatalf("%d lines, not %d:\n%s", n, want, s)
			}
		}
		plain := config.Carrier{Name: "a", Port: 1, Transport: tr, Proto: proto}
		switch proto {
		case "frp":
			lines(frpClientConfig(c, host, "l"), strings.Count(frpClientConfig(plain, "", ""), "\n"))
			lines(frpServerConfig(c, "b", "r"), strings.Count(frpServerConfig(plain, "", ""), "\n"))
		case "backhaul":
			lines(backhaulClientConfig(c, host), strings.Count(backhaulClientConfig(plain, ""), "\n"))
		case "xray":
			var got struct {
				Outbounds []struct {
					Stream map[string]json.RawMessage `json:"streamSettings"`
				}
			}
			d := json.NewDecoder(strings.NewReader(xray.ClientConfig(xrayKeys(c, "", "", ""), host, port, "l", 1)))
			if err := d.Decode(&got); err != nil || len(got.Outbounds) != 1 || len(got.Outbounds[0].Stream) > 3 {
				t.Fatal(err, got)
			}
		}
	})
}

// The door of wss: the other server gets through to the program, everybody
// else sees a site, and nothing on the way tells what it is.
func TestSiteLock(t *testing.T) {
	c := made(t, Spec{Template: "frp", Transport: "wss", SNI: "www.example.com"})
	plain := c.Carrier
	plain.Transport = "ws"
	for _, x := range []config.Carrier{c.Carrier, plain} {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		srv, err := lockOf(x, "", c.CertPEM, c.KeyPEM)
		if err != nil {
			t.Fatal(err)
		}
		program, _ := net.Listen("tcp", "127.0.0.1:0")
		heads := make(chan *http.Request, 9)
		go http.Serve(program, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			heads <- r
			b, _ := io.ReadAll(r.Body)
			w.Write(append([]byte("program:"), b...))
		}))
		door, _ := net.Listen("tcp", "127.0.0.1:0")
		go serveGate(ctx, door, program.Addr().String(), srv, "", t.Logf)
		way := func(x config.Carrier) string {
			t.Helper()
			lk, err := lockOf(x, "198.51.100.7", "", "")
			if err != nil {
				t.Fatal(err)
			}
			l, _ := net.Listen("tcp", "127.0.0.1:0")
			here := l.Addr().String()
			l.Close()
			if err := wrapDial(ctx, here, door.Addr().String(), lk); err != nil {
				t.Fatal(err)
			}
			n, err := net.Dial("tcp", here)
			if err != nil {
				t.Fatal(err)
			}
			defer n.Close()
			fmt.Fprint(n, "GET /~!frp HTTP/1.1\r\nHost: "+here+"\r\nOri")
			fmt.Fprint(n, "gin: http://"+here+"\r\nContent-Length: 5\r\n\r\nhello")
			r, err := http.ReadResponse(bufio.NewReader(n), nil)
			if err != nil {
				return ""
			}
			b, _ := io.ReadAll(r.Body)
			return string(b)
		}
		if s := way(x); s != "program:hello" {
			t.Errorf("%s: %q", x.Transport, s)
		}
		r := <-heads
		want := "www.example.com"
		if x.Transport == "ws" {
			want = "198.51.100.7"
		}
		if r.URL.Path != "/~!frp" || r.Host != want || !strings.HasSuffix(r.Header.Get("Origin"), "//"+want) {
			t.Error(r.URL.Path, r.Host, r.Header)
		}
		thief := x
		thief.Token = strings.Repeat("0", 36)
		if s := way(thief); !strings.Contains(s, "Welcome to nginx") {
			t.Errorf("another secret: %q", s)
		}
		if x.Transport == "wss" {
			other := x
			other.ServerPin = strings.Repeat("0", 64)
			if s := way(other); s != "" {
				t.Errorf("another certificate: %q", s)
			}
			if err := reach(ctx, door.Addr().String(), siteLockOf(t, other)); err == nil {
				t.Error("reach took another certificate")
			}
			if err := reach(ctx, door.Addr().String(), siteLockOf(t, x)); err != nil {
				t.Error(err)
			}
		} else {
			n, _ := net.Dial("tcp", door.Addr().String())
			fmt.Fprint(n, "GET /~!frp HTTP/1.1\r\nHost: x\r\n\r\n")
			if b, _ := io.ReadAll(n); !strings.Contains(string(b), "Welcome to nginx") {
				t.Errorf("a scanner that knows frp: %q", b)
			}
		}
		if len(heads) != 0 {
			t.Error("a stranger got through to the program")
		}
	}
}

func siteLockOf(t *testing.T, c config.Carrier) lock {
	l, err := lockOf(c, "198.51.100.7", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return l
}
