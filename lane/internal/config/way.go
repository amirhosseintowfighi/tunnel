package config

import (
	"errors"
	"fmt"
	"slices"
)

// A link is a carrier that takes no traffic of its own. The connections of an
// engine (frp, backhaul, xray) can go through it instead of straight to the
// exit's public address. What a link is made of is its Wire: gre, 6to4, 4in6
// or wss.
//
// A link does not encrypt (wss does, but nothing relies on it). So nothing but
// the engines' ports can be reached through one, and only engines that encrypt
// everything themselves may use it.

// LinkProto is the Proto of links. Versions before them do not know it and
// leave such a carrier alone.
const LinkProto = "link"

// IsLink reports whether c only carries engines.
func (c Carrier) IsLink() bool { return c.Proto == LinkProto }

// IsWSS reports whether c is a WebSocket in TLS that FastLane speaks itself.
func (c Carrier) IsWSS() bool { return c.Proto == "wss" || c.IsLink() && c.Wire == "wss" }

// LinkText is what to know before a link is used.
func LinkText(lang string) string {
	if lang == "fa" {
		return "لینک خودش رمزنگاری ندارد (به‌جز WSS). برای همین هیچ ترافیکی مستقیم از آن رد نمی‌شود و فقط موتورهایی که خودشان همه‌چیز را رمز می‌کنند می‌توانند از آن بگذرند. پروتکل‌های ۴۷ (GRE) و ۴۱ (6to4) در خیلی از شبکه‌ها بسته‌اند؛ در این حالت مسیر خودکار سراغ آدرس عمومی می‌رود، یا می‌توانید لینک WSS یا 4in6 بسازید. پیش از استفاده، قوانین استفاده (AUP) ارائه‌دهنده‌ی هر دو سرور را درباره‌ی تونل‌ها بخوانید."
	}
	return "A link has no encryption of its own (WSS has). So no traffic goes through it directly: only engines that encrypt everything themselves can use it. IP protocols 47 (GRE) and 41 (6to4) are blocked in many networks; then the automatic path takes the public address, or you can use a WSS or 4in6 link. Read what the acceptable use policy (AUP) of both providers says about tunnels first."
}

// The paths an engine can take to the exit.
const (
	WayAuto   = ""       // the link while it works, the public address otherwise
	WayLink   = "gre"    // always the link
	WayPublic = "public" // always the public address
)

// Way is how the connections of an engine reach the exit. It is a choice of the
// entry alone: the engine and the exit do not notice a change.
type Way struct {
	Over string `json:"over"`           // the name of a link
	Path string `json:"path,omitempty"` // WayAuto, WayLink or WayPublic
}

// CanRide tells why the connections of c cannot go through a link.
func (c Carrier) CanRide() error {
	switch {
	case !CanReverse(c.Proto):
		return errors.New(c.Name + " is not one of frp, backhaul and xray")
	case c.Reversed():
		return errors.New("the exit opens the connections of " + c.Name + ": only an engine that connects from here can take a link")
	case c.Via().UDP:
		return errors.New(c.Name + " uses UDP: only an engine over TCP can take a link")
	case c.CDN != "":
		return errors.New(c.Name + " goes through a CDN, not to the exit itself")
	case c.Risk() != "" || !c.Sealed && !c.Reality():
		return errors.New(c.Name + " is not encrypted: seal it first (fastlane carriers seal " + c.Name + ", on both servers)")
	}
	return nil
}

func (w Way) check() error {
	if !carrierNameRe.MatchString(w.Over) {
		return fmt.Errorf("bad link name %q", w.Over)
	}
	if !slices.Contains([]string{WayAuto, WayLink, WayPublic}, w.Path) {
		return fmt.Errorf("unknown path %q: auto, gre or public", w.Path)
	}
	return nil
}

// CheckWays tells what is wrong with the ways of a list of carriers. One of a
// carrier or a link that is not there does no harm: it is not used.
func CheckWays(ways map[string]Way, l []Carrier) error {
	for name, w := range ways {
		if !carrierNameRe.MatchString(name) {
			return fmt.Errorf("bad carrier name %q", name)
		}
		if err := w.check(); err != nil {
			return fmt.Errorf("the way of %s: %w", name, err)
		}
		for _, c := range l {
			if c.Name == name {
				if err := c.CanRide(); err != nil {
					return err
				}
			}
			if c.Name == w.Over && !c.IsLink() {
				return fmt.Errorf("%s is not a link", w.Over)
			}
		}
	}
	return nil
}

// WaysOf keeps the ways of the carriers in l; the link may come back.
func WaysOf(ways map[string]Way, l []Carrier) map[string]Way {
	var out map[string]Way
	for _, c := range l {
		if w, ok := ways[c.Name]; ok && c.CanRide() == nil {
			if out == nil {
				out = map[string]Way{}
			}
			out[c.Name] = w
		}
	}
	return out
}
