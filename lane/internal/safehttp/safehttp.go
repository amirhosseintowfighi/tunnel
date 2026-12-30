// Package safehttp holds the rules for addresses that FastLane sends to or
// downloads from: https, except on this machine, also after a redirect.
package safehttp

import (
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
)

// Check refuses an address that is not https://host/. http:// is allowed for
// this machine only.
func Check(u *url.URL) error {
	if u.Hostname() == "" || u.User != nil {
		return errors.New("bad address")
	}
	ip, _ := netip.ParseAddr(u.Hostname())
	if u.Scheme == "https" || u.Scheme == "http" && (ip.IsLoopback() || u.Hostname() == "localhost") {
		return nil
	}
	return errors.New("the address must start with https:// (http:// only for this server itself)")
}

// Redirects is for http.Client.CheckRedirect: at most max, each to an address
// that Check allows, and never from another machine to this one.
func Redirects(max int) func(*http.Request, []*http.Request) error {
	return func(r *http.Request, via []*http.Request) error {
		if len(via) > max {
			return fmt.Errorf("more than %d redirects", max)
		}
		if err := Check(r.URL); err != nil {
			return fmt.Errorf("redirected to %s://%s: %w", r.URL.Scheme, r.URL.Host, err)
		}
		if r.URL.Scheme == "http" && via[len(via)-1].URL.Scheme != "http" {
			return errors.New("redirected from https to http")
		}
		return nil
	}
}
