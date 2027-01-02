package dnsfo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
)

// CloudflareURL is the API v4; tests replace it. Only API tokens are supported,
// never the global key: one with Zone.DNS:Edit for the zone is enough.
var CloudflareURL = "https://api.cloudflare.com/client/v4"

type cloudflare struct{ api }

// Cloudflare has one entry for each address of a name.
type cfRecord struct {
	ID      string `json:"id"`
	Content string `json:"content"`
	TTL     int    `json:"ttl"`
	Proxied bool   `json:"proxied"`
}

func (c *cloudflare) zone(ctx context.Context, name string) (string, error) {
	var z []struct{ ID string }
	if err := c.call(ctx, http.MethodGet, "/zones?name="+url.QueryEscape(name), nil, &z); err != nil {
		return "", err
	}
	if len(z) == 0 {
		return "", fmt.Errorf("Cloudflare: the token does not see the zone %s", name)
	}
	return z[0].ID, nil
}

func (c *cloudflare) Check(ctx context.Context, zone string) error {
	z, err := c.zone(ctx, zone)
	if err != nil {
		return err
	}
	return c.call(ctx, http.MethodGet, "/zones/"+z+"/dns_records?per_page=5", nil, nil)
}

func (c *cloudflare) list(ctx context.Context, s Set) (string, []cfRecord, error) {
	z, err := c.zone(ctx, s.Zone)
	if err != nil {
		return "", nil, err
	}
	var l []cfRecord
	err = c.call(ctx, http.MethodGet, "/zones/"+z+"/dns_records?per_page=100&type="+s.Type+"&name="+url.QueryEscape(s.Name), nil, &l)
	return z, l, err
}

func cfAddrs(l []cfRecord) []Addr {
	out := []Addr{}
	for _, r := range l {
		out = append(out, Addr{IP: canon(r.Content)})
	}
	return out
}

// canon is the usual spelling of an address, to compare with.
func canon(s string) string {
	if a, err := netip.ParseAddr(s); err == nil {
		return a.Unmap().String()
	}
	return s
}

func (c *cloudflare) Read(ctx context.Context, s Set) ([]Addr, error) {
	_, l, err := c.list(ctx, s)
	return cfAddrs(l), err
}

// Write changes entries where it can, then adds, and takes away last: at no
// moment is the name without an address.
func (c *cloudflare) Write(ctx context.Context, s Set, want []Addr) error {
	z, l, err := c.list(ctx, s)
	if err != nil {
		return err
	}
	ttl := s.TTL
	if ttl == 0 {
		ttl = 60
	}
	if s.Proxied {
		ttl = 1 // "automatic", the only one that such a record can have
	}
	path := "/zones/" + z + "/dns_records"
	final := result(s, cfAddrs(l), want)
	var add []Addr
	var free []cfRecord
	for _, r := range l {
		ip := canon(r.Content)
		switch {
		case !holds(final, ip):
			free = append(free, r)
		case holds(want, ip) && (r.TTL != ttl || r.Proxied != s.Proxied):
			if err := c.call(ctx, http.MethodPatch, path+"/"+r.ID, map[string]any{"ttl": ttl, "proxied": s.Proxied}, nil); err != nil {
				return err
			}
		}
	}
	have := cfAddrs(l)
	for _, w := range want {
		if !holds(have, w.IP) {
			add = append(add, w)
		}
	}
	for _, w := range add {
		// PATCH keeps what else the owner wrote there: a comment, tags
		m := map[string]any{"type": s.Type, "name": s.Name, "content": w.IP, "ttl": ttl, "proxied": s.Proxied}
		if len(free) > 0 {
			err, free = c.call(ctx, http.MethodPatch, path+"/"+free[0].ID, m, nil), free[1:]
		} else {
			err = c.call(ctx, http.MethodPost, path, m, nil)
		}
		var e *apiError
		if errors.As(err, &e) && e.code == 81058 { // it is there: an earlier try arrived, its answer did not
			err = nil
		}
		if err != nil {
			return err
		}
	}
	for _, r := range free {
		err := c.call(ctx, http.MethodDelete, path+"/"+r.ID, nil, nil)
		var e *apiError
		if err != nil && !(errors.As(err, &e) && e.status == http.StatusNotFound) {
			return err
		}
	}
	return nil
}
