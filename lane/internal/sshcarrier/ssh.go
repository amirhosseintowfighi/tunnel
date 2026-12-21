// Package sshcarrier carries FastLane's TUN packets inside SSH channels. The
// exit runs an ordinary SSH server (OpenSSH-looking banner, host key); the
// entry opens a pool of SSH connections to it, authenticates with a public
// key, and spreads the TUN's packets across the pool's channels. It is useful
// where only SSH reaches the foreign server. The entry pins the exit's host
// key, so a man in the middle cannot impersonate it.
package sshcarrier

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/ssh"

	"lane/internal/tun"
)

const channelType = "fastlane"

// GenHostKey returns a new ed25519 host key (PEM) and its pin (sha256 of the
// SSH wire-format public key, base64).
func GenHostKey() (privPEM, pin string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		return "", "", err
	}
	_ = pub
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
	go func() { <-ctx.Done(); l.Close() }()

	lk := &link{dev: dev, logf: logf}
	go lk.fromDev(ctx)
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go serveConn(ctx, c, cfg, lk, logf)
	}
}

func serveConn(ctx context.Context, c net.Conn, cfg *ssh.ServerConfig, lk *link, logf func(string, ...any)) {
	sc, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		c.Close()
		return
	}
	defer sc.Close()
	go ssh.DiscardRequests(reqs)
	done := make(chan struct{})
	go func() { sc.Wait(); close(done) }()
	for {
		select {
		case <-ctx.Done():
			return
		case <-done:
			return
		case nc, ok := <-chans:
			if !ok {
				return
			}
			if nc.ChannelType() != channelType {
				nc.Reject(ssh.UnknownChannelType, "no")
				continue
			}
			ch, r, err := nc.Accept()
			if err != nil {
				continue
			}
			go ssh.DiscardRequests(r)
			lk.add(ch)
			logf("ssh channel from %s", sc.RemoteAddr())
		}
	}
}

// Dial opens a pool of SSH connections to addr and pumps them to dev. It keeps
// the pool full, reconnecting dropped members, until ctx ends.
func Dial(ctx context.Context, addr, clientKeyPEM, hostPin string, pool int, dev tun.Device, logf func(string, ...any)) error {
	signer, err := ssh.ParsePrivateKey([]byte(clientKeyPEM))
	if err != nil {
		return fmt.Errorf("ssh client key: %w", err)
	}
	if pool < 1 {
		pool = 1
	}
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
	lk := &link{dev: dev, logf: logf}
	go lk.fromDev(ctx)
	var wg sync.WaitGroup
	for i := 0; i < pool; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				if err := dialOne(ctx, addr, cfg, lk); err != nil && ctx.Err() == nil {
					logf("ssh dial: %v", err)
				}
				select {
				case <-ctx.Done():
				case <-time.After(2 * time.Second):
				}
			}
		}()
	}
	<-ctx.Done()
	wg.Wait()
	return ctx.Err()
}

func dialOne(ctx context.Context, addr string, cfg *ssh.ClientConfig, lk *link) error {
	d := net.Dialer{Timeout: cfg.Timeout}
	raw, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	sc, chans, reqs, err := ssh.NewClientConn(raw, addr, cfg)
	if err != nil {
		raw.Close()
		return err
	}
	defer sc.Close()
	go ssh.DiscardRequests(reqs)
	go func() {
		for range chans {
		}
	}()
	ch, r, err := sc.OpenChannel(channelType, nil)
	if err != nil {
		return err
	}
	go ssh.DiscardRequests(r)
	lk.add(ch)
	done := make(chan struct{})
	go func() { sc.Wait(); close(done) }()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return errors.New("ssh connection closed")
	}
}

// ---- link: fan TUN packets across a set of SSH channels --------------------

type link struct {
	dev    tun.Device
	logf   func(string, ...any)
	mu     sync.Mutex
	chans  []io.ReadWriteCloser
	rr     uint64
	readip sync.Once
}

func (lk *link) add(ch io.ReadWriteCloser) {
	lk.mu.Lock()
	lk.chans = append(lk.chans, ch)
	lk.mu.Unlock()
	go lk.toDev(ch)
}

func (lk *link) remove(ch io.ReadWriteCloser) {
	lk.mu.Lock()
	for i, c := range lk.chans {
		if c == ch {
			lk.chans = append(lk.chans[:i], lk.chans[i+1:]...)
			break
		}
	}
	lk.mu.Unlock()
	ch.Close()
}

// pick returns the next channel round-robin, or nil if none.
func (lk *link) pick() io.ReadWriteCloser {
	lk.mu.Lock()
	defer lk.mu.Unlock()
	if len(lk.chans) == 0 {
		return nil
	}
	i := atomic.AddUint64(&lk.rr, 1)
	return lk.chans[int(i)%len(lk.chans)]
}

// fromDev reads IP packets from the TUN and writes each, length-prefixed, to a
// pool channel chosen round-robin.
func (lk *link) fromDev(ctx context.Context) {
	var in <-chan []byte
	if pk, ok := lk.dev.(tun.Packeter); ok {
		in = pk.Packets()
	} else {
		ch := make(chan []byte, 64)
		go func() {
			buf := make([]byte, 65536)
			for {
				n, err := lk.dev.Read(buf)
				if err != nil {
					close(ch)
					return
				}
				ch <- append([]byte(nil), buf[:n]...)
			}
		}()
		in = ch
	}
	var hdr [2]byte
	for {
		select {
		case <-ctx.Done():
			return
		case p, ok := <-in:
			if !ok {
				return
			}
			ch := lk.pick()
			if ch == nil {
				continue // no channel up yet; drop (FastLane retransmits above)
			}
			binary.BigEndian.PutUint16(hdr[:], uint16(len(p)))
			if _, err := ch.Write(append(hdr[:], p...)); err != nil {
				lk.remove(ch)
			}
		}
	}
}

// toDev reads length-prefixed packets from one channel and writes them to the TUN.
func (lk *link) toDev(ch io.ReadWriteCloser) {
	var h [2]byte
	buf := make([]byte, 65536)
	for {
		if _, err := io.ReadFull(ch, h[:]); err != nil {
			lk.remove(ch)
			return
		}
		n := int(binary.BigEndian.Uint16(h[:]))
		if n == 0 || n > len(buf) {
			continue
		}
		if _, err := io.ReadFull(ch, buf[:n]); err != nil {
			lk.remove(ch)
			return
		}
		lk.dev.Write(buf[:n])
	}
}
