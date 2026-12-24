// Package sshcarrier carries FastLane's TUN packets inside SSH channels. The
// exit runs an ordinary SSH server (OpenSSH-looking banner, host key); the
// entry opens a pool of SSH connections to it, authenticates with a public
// key, and spreads the TUN's packets across the pool. It is useful
// where only SSH reaches the foreign server. The entry pins the exit's host
// key, so a man in the middle cannot impersonate it.
package sshcarrier

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"time"

	"golang.org/x/crypto/ssh"

	"lane/internal/tun"
	"lane/internal/web"
)

const channelType = "fastlane"

// GenHostKey returns a new ed25519 host key (PEM) and its pin (sha256 of the
// SSH wire-format public key, base64).
func GenHostKey() (privPEM, pin string, err error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		return "", "", err
	}
	pem, err := marshalPEM(priv)
	if err != nil {
		return "", "", err
	}
	return pem, pinOf(signer.PublicKey()), nil
}

// GenClientKey returns a new ed25519 client key (PEM) and its authorized_keys
// public line.
func GenClientKey() (privPEM, authLine string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	sp, err := ssh.NewPublicKey(pub)
	if err != nil {
		return "", "", err
	}
	pem, err := marshalPEM(priv)
	if err != nil {
		return "", "", err
	}
	return pem, string(ssh.MarshalAuthorizedKey(sp)), nil
}

func pinOf(k ssh.PublicKey) string {
	s := sha256.Sum256(k.Marshal())
	return base64.RawStdEncoding.EncodeToString(s[:])
}

func marshalPEM(priv ed25519.PrivateKey) (string, error) {
	blk, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(blk)), nil
}

// Serve runs the exit SSH server on l until ctx ends. It authorizes exactly
// authKeys and pumps every "fastlane" channel to dev.
func Serve(ctx context.Context, l net.Listener, hostKeyPEM string, authKeys []string, dev tun.Device, logf func(string, ...any)) error {
	signer, err := ssh.ParsePrivateKey([]byte(hostKeyPEM))
	if err != nil {
		return fmt.Errorf("ssh host key: %w", err)
	}
	allowed := map[string]bool{}
	for _, a := range authKeys {
		pk, _, _, _, err := ssh.ParseAuthorizedKey([]byte(a))
		if err == nil {
			allowed[string(pk.Marshal())] = true
		}
	}
	cfg := &ssh.ServerConfig{
		ServerVersion: "SSH-2.0-OpenSSH_9.6",
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if allowed[string(key.Marshal())] {
				return &ssh.Permissions{}, nil
			}
			return nil, errors.New("unauthorized")
		},
	}
	cfg.AddHostKey(signer)
	stop := context.AfterFunc(ctx, func() { l.Close() })
	defer stop()
	defer l.Close()
	pl := web.NewPools(ctx, dev, pumpOpts)
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go serveConn(ctx, c, cfg, pl, logf)
	}
}

func serveConn(ctx context.Context, c net.Conn, cfg *ssh.ServerConfig, pl *web.Pools, logf func(string, ...any)) {
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	c.SetDeadline(time.Now().Add(handshakeTimeout))
	sc, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	open := 0
	for nc := range chans { // ends when the connection does
		if nc.ChannelType() != channelType || open >= channels {
			nc.Reject(ssh.UnknownChannelType, "no")
			continue
		}
		id := string(nc.ExtraData())
		ch, r, err := nc.Accept()
		if err != nil {
			continue
		}
		open++
		c.SetDeadline(time.Time{})
		go ssh.DiscardRequests(r)
		if open == 1 {
			logf("ssh session from %s", sc.RemoteAddr())
		}
		pctx, dev := pl.Join(id)
		go pump(pctx, ch, c, dev)
	}
}

// chanConn is an SSH channel as the pump sees it. The read deadline is that of
// the TCP connection below, so a connection that went silent (or whose peer
// vanished) is closed as a whole, which also releases a blocked Write.
type chanConn struct {
	ssh.Channel
	net.Conn
}

func (c chanConn) Read(b []byte) (int, error)  { return c.Channel.Read(b) }
func (c chanConn) Write(b []byte) (int, error) { return c.Channel.Write(b) }
func (c chanConn) Close() error                { return c.Conn.Close() }

func pump(ctx context.Context, ch ssh.Channel, c net.Conn, dev tun.Device) error {
	cc := chanConn{ch, c}
	return web.Pump(ctx, cc, bufio.NewReaderSize(cc, 64<<10), dev, pumpOpts)
}

var pumpOpts = web.PumpOpts{Keepalive: 5 * time.Second, Idle: 20 * time.Second}

// channels is how many SSH channels one connection carries. The SSH library lets
// no more than 2 MB be on the way in a channel, which is 0.2 Gbit/s at 85 ms.
const channels = 4

// handshakeTimeout bounds everything up to the open tunnel channel.
var handshakeTimeout = 15 * time.Second

// Dial opens a pool of SSH connections to addr and pumps them to dev. It keeps
// the pool full, reconnecting dropped members, until ctx ends.
func Dial(ctx context.Context, addr, clientKeyPEM, hostPin string, pool int, dev tun.Device, logf func(string, ...any)) error {
	signer, err := ssh.ParsePrivateKey([]byte(clientKeyPEM))
	if err != nil {
		return fmt.Errorf("ssh client key: %w", err)
	}
	pool = max(pool, web.PoolSize)
	cfg := &ssh.ClientConfig{
		User:          "fastlane",
		ClientVersion: "SSH-2.0-OpenSSH_9.6",
		Auth:          []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			if pinOf(key) != hostPin {
				return errors.New("host key pin mismatch")
			}
			return nil
		},
		Timeout: 10 * time.Second,
	}
	id := make([]byte, 16)
	rand.Read(id)
	web.KeepPool(ctx, pool, dev, func(_ int, dev tun.Device) {
		if err := dialOne(ctx, addr, cfg, id, dev); err != nil && ctx.Err() == nil {
			logf("ssh dial: %v", err)
		}
	})
	return ctx.Err()
}

func dialOne(ctx context.Context, addr string, cfg *ssh.ClientConfig, id []byte, dev tun.Device) error {
	d := net.Dialer{Timeout: cfg.Timeout}
	raw, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer raw.Close()
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	raw.SetDeadline(time.Now().Add(handshakeTimeout))
	sc, chans, reqs, err := ssh.NewClientConn(raw, addr, cfg)
	if err != nil {
		return err
	}
	go ssh.DiscardRequests(reqs)
	go func() {
		for nc := range chans {
			nc.Reject(ssh.Prohibited, "no")
		}
	}()
	errc := make(chan error, channels)
	for i := range channels {
		ch, r, err := sc.OpenChannel(channelType, id)
		if err != nil && i > 0 { // a server older than v1.1.1 allows one
			break
		}
		if err != nil {
			return err
		}
		go ssh.DiscardRequests(r)
		if i == 0 {
			raw.SetDeadline(time.Time{})
		}
		go func() { errc <- pump(ctx, ch, raw, dev) }()
	}
	err = <-errc // one ends, all end: they share the connection
	return fmt.Errorf("connection ended: %w", err)
}
