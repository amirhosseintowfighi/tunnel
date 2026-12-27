package carrier

// The Lightway carrier.

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/config"
	"lane/internal/ops"
)

// LightwayPKI makes a CA and a server certificate for name; returns PEMs.
func LightwayPKI(name string) (caPEM, certPEM, keyPEM string, err error) {
	ck, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return
	}
	ca := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: name + " CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(10, 0, 0), IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &ck.PublicKey, ck)
	if err != nil {
		return
	}
	caCert, _ := x509.ParseCertificate(caDER)
	sk, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return
	}
	srv := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano() + 1), Subject: pkix.Name{CommonName: name}, DNSNames: []string{name},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(10, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	sDER, err := x509.CreateCertificate(rand.Reader, srv, caCert, &sk.PublicKey, ck)
	if err != nil {
		return
	}
	kb, _ := x509.MarshalECPrivateKey(sk)
	// lightway (wolfSSL) reads PKCS#8 or SEC1; use PKCS#8 for portability
	k8, err := x509.MarshalPKCS8PrivateKey(sk)
	if err == nil {
		kb = k8
	}
	typ := "PRIVATE KEY"
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})),
		string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: sDER})),
		string(pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: kb})), nil
}

func pinOfPEM(p string) string {
	b, _ := pem.Decode([]byte(p))
	if b == nil {
		return ""
	}
	s := sha256.Sum256(b.Bytes)
	return hex.EncodeToString(s[:])
}

func lightwayClient(ctx context.Context, e config.Exit, c config.Carrier, dev, srvIP, cliIP string, lg Logf) error {
	bin, err := FindBin("lightway-client")
	if err != nil {
		return err
	}
	dir := filepath.Join(RunDir, dev)
	ca := filepath.Join(dir, "ca.crt")
	cfg := filepath.Join(dir, "client.yaml")
	mode := "udp"
	if c.Wire == "tcp" {
		mode = "tcp"
	}
	if err := writeFile(ca, c.CACert, 0o600); err != nil {
		return err
	}
	y := fmt.Sprintf(`server: %q
mode: %s
ca_cert: %q
tun_name: %s
tun_local_ip: %s
tun_peer_ip: %s
tun_dns_ip: %s
server_dn: %s
user: %s
password: %q
outside_mtu: 1500
cipher: aes256
keepalive_interval: 10s
keepalive_timeout: 30s
keepalive_continuous: true
enable_pmtud: false
route_mode: noexec
dns_config_mode: noexec
log_level: warn
`, net.JoinHostPort(e.Host, fmt.Sprint(c.Port)), mode, ca, dev, cliIP, srvIP, srvIP, c.SNI, c.LWUser, c.LWPass)
	if err := writeFile(cfg, y, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, bin, "-c", cfg) })
	spawn(ctx, func() { keepMTU(ctx, dev, 1200) })
	return nil
}

// keepMTU sets dev's MTU whenever an external program (re)creates it.
func keepMTU(ctx context.Context, dev string, mtu int) {
	for ctx.Err() == nil {
		if out, err := ops.Run("ip", "-o", "link", "show", "dev", dev); err == nil && !strings.Contains(out, fmt.Sprintf(" mtu %d ", mtu)) {
			ops.Run("ip", "link", "set", dev, "mtu", fmt.Sprint(mtu))
		}
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
}

func lightwayServer(ctx context.Context, sc config.ServerCarrier, bind, dev, srvIP, cliIP string, lg Logf) error {
	bin, err := FindBin("lightway-server")
	if err != nil {
		return err
	}
	dir := filepath.Join(RunDir, dev)
	crt, key, db := filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key"), filepath.Join(dir, "lwpasswd")
	h, err := bcrypt.GenerateFromPassword([]byte(sc.LWPass), 10)
	if err != nil {
		return err
	}
	for p, d := range map[string]string{crt: sc.LWCert, key: sc.LWKey, db: sc.LWUser + ":" + string(h) + "\n"} {
		if err := writeFile(p, d, 0o600); err != nil {
			return err
		}
	}
	mode := "udp"
	if sc.Wire == "tcp" {
		mode = "tcp"
	}
	// Lightway allocates client addresses from its own pool and translates them;
	// the /30 addresses are what the client sees. The exit-side /30 address is
	// added to the device so the speed/probe service is reachable.
	p3 := strings.Split(strings.Split(sc.Subnet, "/")[0], ".")
	pool := fmt.Sprintf("10.178.%s.0/24", p3[2])
	poolGW := fmt.Sprintf("10.178.%s.1", p3[2])
	spawn(ctx, func() {
		for ctx.Err() == nil {
			if out, err := ops.Run("ip", "-4", "-o", "addr", "show", "dev", dev); err == nil {
				if !strings.Contains(out, " "+srvIP+"/") {
					ops.Run("ip", "addr", "add", srvIP+"/32", "dev", dev)
				}
				if !strings.Contains(out, " "+poolGW+"/") {
					ops.Run("ip", "addr", "add", poolGW+"/24", "dev", dev)
					ops.Run("ip", "link", "set", dev, "mtu", "1200", "up")
				}
			}
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
		}
	})
	y := fmt.Sprintf(`bind_address: %s
mode: %s
server_cert: %q
server_key: %q
tun_name: %s
ip_pool: %s
tun_ip: %s
lightway_server_ip: %s
lightway_client_ip: %s
lightway_dns_ip: %s
log_level: warn
enable_pqc: false
enable_expresslane: false
key_update_interval: 15m
user_db: %q
udp_buffer_size: 15 MiB
`, net.JoinHostPort(bind, fmt.Sprint(sc.Port)), mode, crt, key, dev, pool, poolGW, srvIP, cliIP, srvIP, db)
	cfg := filepath.Join(dir, "server.yaml")
	if err := writeFile(cfg, y, 0o600); err != nil {
		return err
	}
	spawn(ctx, func() { supervise(ctx, lg, nil, nil, nil, bin, "-c", cfg) })
	return nil
}
