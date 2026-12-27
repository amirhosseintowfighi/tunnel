package carrier

// The raw-TCP and spoofed-source wires.

import (
	"errors"
	"fmt"
	"net"
	"net/netip"

	"lane/internal/config"
	"lane/internal/raw"
)

// rawConfig builds the raw.Config for one end. local/peer are the two real
// IPv4 addresses; entrySide is true on the Iran entry.
func rawConfig(c config.Carrier, local, peer netip.Addr, entrySide bool) (raw.Config, error) {
	cfg := raw.Config{LocalReal: local, PeerReal: peer, LocalPort: uint16(c.Port), PeerPort: uint16(c.Port), ICMPID: c.ICMPID}
	switch c.Wire {
	case "raw-tcp":
		cfg.Mode = raw.TCP
	case "spoof":
		cfg.Mode = raw.SpoofUDP
		if c.SpoofEntry == "" || c.SpoofExit == "" {
			return cfg, errors.New("spoof carrier needs spoof_entry and spoof_exit addresses")
		}
		es, err := netip.ParseAddr(c.SpoofEntry)
		if err != nil {
			return cfg, fmt.Errorf("bad spoof_entry: %w", err)
		}
		xs, err := netip.ParseAddr(c.SpoofExit)
		if err != nil {
			return cfg, fmt.Errorf("bad spoof_exit: %w", err)
		}
		if entrySide {
			cfg.LocalSpoof, cfg.PeerSpoof = es, xs
		} else {
			cfg.LocalSpoof, cfg.PeerSpoof = xs, es
		}
	default:
		return cfg, fmt.Errorf("unknown raw wire %q", c.Wire)
	}
	return cfg, nil
}

// rawPC closes the firewall settings when the PacketConn is closed.
type rawPC struct {
	*raw.Conn
	undo func()
}

func (p *rawPC) Close() error { p.undo(); return p.Conn.Close() }

// rawWire is the client-side dialer for a raw carrier.
func rawWire(c config.Carrier, host string) (dialer, error) {
	peerStr, err := endpointHost(host)
	if err != nil {
		return nil, err
	}
	peer, err := netip.ParseAddr(peerStr)
	if err != nil {
		return nil, fmt.Errorf("raw carrier needs an IPv4 exit address: %w", err)
	}
	local, err := netip.ParseAddr(localSrcFor(peerStr))
	if err != nil {
		return nil, fmt.Errorf("raw carrier could not find this host's address toward %s", peerStr)
	}
	cfg, err := rawConfig(c, local, peer, true)
	if err != nil {
		return nil, err
	}
	return func() (net.PacketConn, net.Addr, error) {
		rc, err := raw.Open(cfg)
		if err != nil {
			return nil, nil, err
		}
		undo := raw.Prepare(cfg)
		return &rawPC{Conn: rc, undo: undo}, rc.LocalAddr(), nil
	}, nil
}

// rawServerConn is the exit-side PacketConn for a raw carrier.
func rawServerConn(c config.Carrier, entryIP string) (net.PacketConn, error) {
	peer, err := netip.ParseAddr(entryIP)
	if err != nil {
		return nil, fmt.Errorf("raw carrier needs the entry's IPv4 address: %w", err)
	}
	local, err := netip.ParseAddr(localSrcFor(entryIP))
	if err != nil {
		return nil, fmt.Errorf("raw carrier could not find this host's address toward %s", entryIP)
	}
	cfg, err := rawConfig(c, local, peer, false)
	if err != nil {
		return nil, err
	}
	rc, err := raw.Open(cfg)
	if err != nil {
		return nil, err
	}
	undo := raw.Prepare(cfg)
	return &rawPC{Conn: rc, undo: undo}, nil
}
