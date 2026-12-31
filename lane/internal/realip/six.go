package realip

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"lane/internal/six"
)

// natTable translates what the entry routes to the IPv6 internet through the exit.
const natTable = "fastlane_exit"

// SixRequest is what an entry asks for to send IPv6 through a tunnel.
type SixRequest struct {
	Want  bool     `json:"want"`
	Route bool     `json:"route,omitempty"` // also to the internet, not only to the exit itself
	Ports []string `json:"ports,omitempty"` // "tcp 443": is there a service on IPv6?
	Pad   string   `json:"pad,omitempty"`   // makes the question longer than one packet
}

// SixAnswer says what the exit does now.
type SixAnswer struct {
	Ready bool     `json:"ready"`
	Why   string   `json:"why,omitempty"`
	Out   bool     `json:"out,omitempty"`  // the exit reaches the IPv6 internet and lets the entry use it
	Deaf  []string `json:"deaf,omitempty"` // those of the ports that nothing listens on
	Boot  string   `json:"boot,omitempty"`
}

type link struct {
	want map[string]time.Time // by the entry's pin
	out  bool
	peer string // the entry's IPv4 address at the other end
}

// sixOps is what the kernel does, replaced in tests.
type sixOps struct {
	up      func(dev, local, remote string) error
	down    func(dev string)
	forward func() error
	outside func() bool
	deaf    func(ports []string, addr string) []string
}

var kernelSix = sixOps{six.Up, six.Down, six.Forward, six.Outside, six.Deaf}

// Handle6 answers the entry with that pin, which asked through d. nat says
// whether the exit lets its entries out to the internet. d.Peer "" is the address
// that the entry had the last time.
func (x *Exit) Handle6(d Dev, pin string, in json.RawMessage, nat bool) (SixAnswer, error) {
	var q SixRequest
	a := SixAnswer{Boot: x.boot}
	if err := json.Unmarshal(in, &q); err != nil {
		return a, errors.New("bad request")
	}
	if len(q.Ports) > 256 {
		return a, errors.New("too many ports")
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	l := x.links[d.Name]
	if !q.Want {
		if l != nil {
			if delete(l.want, pin); len(l.want) == 0 {
				x.drop(d.Name)
			}
		}
		return a, nil
	}
	if l == nil {
		l = &link{want: map[string]time.Time{}}
		x.links[d.Name] = l
		// first what checks the sources, then the way in
		if err := x.loadFamily(time.Now(), true); err != nil {
			delete(x.links, d.Name)
			a.Why = err.Error()
			return a, nil
		}
	}
	if d.Peer == "" { // asked over the link itself, so it is the one we know
		d.Peer = l.peer
	}
	l.peer = d.Peer
	if err := x.six.up(d.Name, d.Addr, d.Peer); err != nil {
		x.drop(d.Name)
		a.Why = err.Error()
		return a, nil
	}
	l.want[pin] = time.Now()
	a.Ready = true
	a.Deaf = x.six.deaf(q.Ports, six.Addr(d.Addr))
	if q.Route && nat && x.six.outside() {
		if !l.out {
			if err := x.letOut(); err != nil {
				x.logf("IPv6 to the internet: %v", err)
				return a, nil
			}
			l.out = true
		}
		a.Out = true
	}
	return a, nil
}

func (x *Exit) letOut() error {
	if err := x.six.forward(); err != nil {
		return err
	}
	return x.run(fmt.Sprintf(`table ip6 %[1]s {}
delete table ip6 %[1]s
table ip6 %[1]s {
 chain post { type nat hook postrouting priority 100; policy accept;
 ip6 saddr %[2]s oifname != "fs*" masquerade
 }
}
`, natTable, six.Subnet(x.index)), "nft", "-f", "-")
}

// drop ends IPv6 on one tunnel.
func (x *Exit) drop(dev string) {
	x.six.down(dev)
	if d := x.devs[six.Name(dev)]; d != nil {
		x.unroute(d)
		delete(x.devs, six.Name(dev))
	}
	delete(x.links, dev)
	if len(x.links) == 0 {
		x.run("", "nft", "delete", "table", "ip6", Table)
		x.run("", "nft", "delete", "table", "ip6", natTable)
	}
}

func (x *Exit) dropLinks() {
	for n := range x.links {
		x.drop(n)
	}
}
