package config

import (
	"errors"
	"fmt"
	"slices"
)

// Reverse is the Direction of a carrier whose connections the exit opens.
const Reverse = "reverse"

// Reversed reports whether the exit connects to the entry.
func (c Carrier) Reversed() bool { return c.Direction == Reverse }

// CanReverse reports whether carriers of a protocol work in both directions.
func CanReverse(proto string) bool {
	return slices.Contains([]string{"frp", "xray", "backhaul"}, proto)
}

const minToken = 16

func (c Carrier) checkDirection() error {
	switch c.Direction {
	case "":
		if c.Xray != nil && c.Xray.PrivateKey != "" {
			return errors.New("it holds a private key of the exit")
		}
		return nil
	case Reverse:
	default:
		return fmt.Errorf("unknown direction %q", c.Direction)
	}
	switch {
	case !CanReverse(c.Proto):
		return errors.New(c.Proto + " cannot be reversed")
	case c.Port == 0:
		return errors.New("a reversed carrier needs a port of the entry")
	case !c.Sealed || len(c.Token) < minToken:
		return errors.New("a reversed carrier needs its own secret")
	case c.Proto == "backhaul" && !c.Wrapped && !c.Via().TLS:
		return errors.New("a reversed backhaul has to be wrapped")
	case c.Proto == "xray" && (c.Xray == nil || c.Xray.UUID == "" || (c.Xray.PrivateKey == "") == c.Reality()):
		return errors.New("a reversed xray needs its xray keys, and no others")
	}
	return nil
}

// ReversePorts lists the TCP ports that this entry opens for reversed carriers,
// and the exit each belongs to. skip leaves out one exit.
func (c *Client) ReversePorts(skip string) map[int]string {
	m := map[int]string{}
	for _, e := range c.Exits {
		if e.Name == skip {
			continue
		}
		for _, x := range e.Carriers {
			if x.Reversed() && !x.Off {
				m[x.Port] = e.Name
			}
		}
	}
	return m
}
