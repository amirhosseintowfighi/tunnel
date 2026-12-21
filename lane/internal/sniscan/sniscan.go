// Package sniscan tests candidate hostnames for use as a Reality disguise SNI.
//
// Reality borrows a real site's TLS 1.3 handshake, so the borrowed site (the
// "dest" / serverName in the xray carrier) has to be a genuine, reachable
// HTTPS host that negotiates TLS 1.3 with an X25519 key share, offers HTTP/2
// (h2) over ALPN, and presents a certificate a public CA chains to and that
// matches the name. A site that fails any of these is a poor disguise: the
// mimicked handshake would not match what a real visit looks like.
//
// This is the "Jafar" SNI finder rebuilt natively: feed it a list of
// candidate hosts and it reports which ones qualify, with the reason any one
// does not. It makes ordinary outbound TLS connections and reads nothing but
// the handshake, so it is safe to run from the exit server before you pick an
// SNI for the xray carrier.
package sniscan

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"sort"
	"sync"
	"time"
)

// Result is one host's verdict.
type Result struct {
	Host   string        // the candidate hostname
	IP     string        // the address it resolved to (first A/AAAA)
	OK     bool          // suitable as a Reality SNI (all checks passed)
	TLS13  bool          // negotiated TLS 1.3
	X25519 bool          // negotiated an X25519 (or hybrid) key exchange
	H2     bool          // negotiated HTTP/2 over ALPN
	Cert   bool          // certificate chains to a public CA and matches the name
	Issuer string        // leaf certificate issuer (organisation or CN)
	Expiry time.Time     // leaf certificate NotAfter
	RTT    time.Duration // time to complete the handshake
	Reason string        // why OK is false (empty when OK)
}

// Probe tests one host. It never returns an error; a failure is reported in
// the Result's Reason with OK false.
func Probe(ctx context.Context, host string, timeout time.Duration) Result {
	r := Result{Host: host}
	start := time.Now()

	d := net.Dialer{Timeout: timeout}
	dctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := d.DialContext(dctx, "tcp", net.JoinHostPort(host, "443"))
	if err != nil {
		r.Reason = "cannot reach :443 (" + trimErr(err) + ")"
		return r
	}
	defer conn.Close()
	if ra, ok := conn.RemoteAddr().(*net.TCPAddr); ok {
		r.IP = ra.IP.String()
	}

	// Handshake with verification off so we always get the peer chain and can
	// say exactly why a bad one is unsuitable; the chain is verified by hand
	// below. CurvePreferences lists only X25519 so a successful handshake
	// proves the site supports it (Reality's key exchange).
	cfg := &tls.Config{
		ServerName:         host,
		NextProtos:         []string{"h2", "http/1.1"},
		MinVersion:         tls.VersionTLS12,
		CurvePreferences:   []tls.CurveID{tls.X25519},
		InsecureSkipVerify: true,
	}
	tc := tls.Client(conn, cfg)
	_ = tc.SetDeadline(time.Now().Add(timeout))
	if err := tc.HandshakeContext(dctx); err != nil {
		r.Reason = "TLS handshake failed (" + trimErr(err) + ")"
		return r
	}
	r.RTT = time.Since(start)
	st := tc.ConnectionState()

	r.TLS13 = st.Version == tls.VersionTLS13
	r.X25519 = true // only X25519 was offered, so a completed handshake used it
	r.H2 = st.NegotiatedProtocol == "h2"

	if len(st.PeerCertificates) > 0 {
		leaf := st.PeerCertificates[0]
		r.Issuer = issuerName(leaf)
		r.Expiry = leaf.NotAfter
		r.Cert = verifyChain(host, st.PeerCertificates) == nil
	}

	switch {
	case !r.TLS13:
		r.Reason = "no TLS 1.3"
	case !r.H2:
		r.Reason = "no HTTP/2 (h2) over ALPN"
	case !r.Cert:
		r.Reason = "certificate does not chain to a public CA for this name"
	default:
		r.OK = true
	}
	return r
}

// Scan probes every host with at most parallel workers and returns the
// results sorted (suitable first, then by handshake time).
func Scan(ctx context.Context, hosts []string, timeout time.Duration, parallel int) []Result {
	if parallel < 1 {
		parallel = 1
	}
	in := make(chan string)
	out := make(chan Result)
	var wg sync.WaitGroup
	for i := 0; i < parallel; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for h := range in {
				out <- Probe(ctx, h, timeout)
			}
		}()
	}
	go func() {
		for _, h := range hosts {
			select {
			case <-ctx.Done():
				close(in)
				return
			case in <- h:
			}
		}
		close(in)
	}()
	go func() { wg.Wait(); close(out) }()

	var res []Result
	for r := range out {
		res = append(res, r)
	}
	sort.SliceStable(res, func(i, j int) bool {
		if res[i].OK != res[j].OK {
			return res[i].OK
		}
		return res[i].RTT < res[j].RTT
	})
	return res
}

func verifyChain(host string, chain []*x509.Certificate) error {
	if len(chain) == 0 {
		return errors.New("no certificate")
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		return err
	}
	inter := x509.NewCertPool()
	for _, c := range chain[1:] {
		inter.AddCert(c)
	}
	_, err = chain[0].Verify(x509.VerifyOptions{
		DNSName:       host,
		Roots:         roots,
		Intermediates: inter,
	})
	return err
}

func issuerName(c *x509.Certificate) string {
	if len(c.Issuer.Organization) > 0 {
		return c.Issuer.Organization[0]
	}
	return c.Issuer.CommonName
}

func trimErr(err error) string {
	s := err.Error()
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}
