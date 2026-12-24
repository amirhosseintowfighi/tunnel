package ops

import (
	"context"
	"net"
	"net/netip"

	"golang.org/x/net/bpf"
	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

// EchoResponder answers pings that arrive through the tunnels (source inside
// tunnels) while the kernel ignores every ping (net.ipv4.icmp_echo_ignore_all=1,
// which the ICMP carriers need on the exit). Without it the exit's tunnel
// addresses could not be pinged from the entry, and ping-based checks such as
// Golden-GRE's would fail. Pings from anywhere else stay unanswered, as before.
// The reply leaves from the address that was pinged. Runs until ctx ends.
func EchoResponder(ctx context.Context, tunnels netip.Prefix, logf func(string, ...any)) {
	c, err := net.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		logf("ping responder for %s: %v", tunnels, err)
		return
	}
	go func() { <-ctx.Done(); c.Close() }()
	p := ipv4.NewPacketConn(c)
	if err := p.SetControlMessage(ipv4.FlagDst, true); err != nil {
		logf("ping responder for %s: %v", tunnels, err)
		c.Close()
		return
	}
	// Let the kernel hand over only echo requests from the tunnels, not a copy
	// of every ICMP packet (the ICMP carriers' traffic is ICMP too).
	if f, err := echoFilter(tunnels); err == nil {
		p.SetBPF(f)
	}
	buf := make([]byte, 65536)
	for {
		n, cm, src, err := p.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			continue
		}
		if n < 8 || buf[0] != 8 || buf[1] != 0 { // echo request only
			continue
		}
		ia, ok := src.(*net.IPAddr)
		if !ok {
			continue
		}
		from, ok := netip.AddrFromSlice(ia.IP.To4())
		if !ok || !tunnels.Contains(from) {
			continue
		}
		m, err := icmp.ParseMessage(1, buf[:n])
		if err != nil {
			continue
		}
		echo, ok := m.Body.(*icmp.Echo)
		if !ok {
			continue
		}
		reply, err := (&icmp.Message{Type: ipv4.ICMPTypeEchoReply, Body: echo}).Marshal(nil)
		if err != nil {
			continue
		}
		var wcm *ipv4.ControlMessage
		if cm != nil && cm.Dst != nil {
			wcm = &ipv4.ControlMessage{Src: cm.Dst}
		}
		p.WriteTo(reply, wcm, src)
	}
}

// echoFilter: IPv4 source inside tunnels and ICMP type 8 (offsets are from the IP header).
func echoFilter(tunnels netip.Prefix) ([]bpf.RawInstruction, error) {
	t := tunnels.Masked().Addr().As4()
	mask := ^uint32(0) << (32 - tunnels.Bits())
	return bpf.Assemble([]bpf.Instruction{
		bpf.LoadAbsolute{Off: 12, Size: 4},
		bpf.ALUOpConstant{Op: bpf.ALUOpAnd, Val: mask},
		bpf.JumpIf{Cond: bpf.JumpEqual, Val: uint32(t[0])<<24 | uint32(t[1])<<16 | uint32(t[2])<<8 | uint32(t[3]), SkipFalse: 4},
		bpf.LoadMemShift{Off: 0},
		bpf.LoadIndirect{Off: 0, Size: 1},
		bpf.JumpIf{Cond: bpf.JumpEqual, Val: 8, SkipFalse: 1},
		bpf.RetConstant{Val: 0xffff},
		bpf.RetConstant{Val: 0},
	})
}

// OnlyICMP lets the kernel hand pc only echo messages with the given
// identifier. A raw socket otherwise gets a copy of every ICMP packet, also of
// the other ICMP carriers.
func OnlyICMP(pc net.PacketConn, id uint16) {
	f, err := bpf.Assemble([]bpf.Instruction{
		bpf.LoadMemShift{Off: 0},
		bpf.LoadIndirect{Off: 4, Size: 2},
		bpf.JumpIf{Cond: bpf.JumpEqual, Val: uint32(id), SkipFalse: 1},
		bpf.RetConstant{Val: 0xffff},
		bpf.RetConstant{Val: 0},
	})
	if err == nil {
		ipv4.NewPacketConn(pc).SetBPF(f)
	}
}
