package dnsfo

import (
	"bytes"
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"lane/internal/config"
	"lane/internal/notify"
)

// Order is the signed message of a webhook: "this record must hold these
// addresses". It says nothing about accounts, and whoever gets it uses an account
// of its own. Another FastLane takes the same message (see Obey).
type Order struct {
	Event     string `json:"event"` // dns | dns-test
	ID        string `json:"id"`    // the same for every try of one change
	At        int64  `json:"at"`    // unix milliseconds of this try
	Name      string `json:"name,omitempty"`
	Zone      string `json:"zone,omitempty"`
	Type      string `json:"type,omitempty"`
	Addresses []Addr `json:"addresses,omitempty"`
	TTL       int    `json:"ttl,omitempty"`
	Proxied   bool   `json:"proxied,omitempty"`
	Why       string `json:"why,omitempty"`
}

// SignHeader carries HMAC-SHA256 of the body with the shared key, as "sha256=<hex>".
const SignHeader = "X-FastLane-Signature"

type hook struct {
	url, key string
	http     *http.Client
}

func (h *hook) Read(context.Context, Set) ([]Addr, error) { return nil, ErrBlind }

func (h *hook) Write(ctx context.Context, s Set, want []Addr) error {
	return h.send(ctx, Order{Event: "dns", ID: s.ID, Name: s.Name, Zone: s.Zone, Type: s.Type, Addresses: want, TTL: s.TTL, Proxied: s.Proxied, Why: s.Why})
}

func (h *hook) Check(ctx context.Context, zone string) error {
	return h.send(ctx, Order{Event: "dns-test", ID: "test", Zone: zone})
}

func (h *hook) send(ctx context.Context, o Order) error {
	o.At = time.Now().UnixMilli()
	b, err := json.Marshal(o)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.url, bytes.NewReader(b))
	if err != nil {
		return errors.New("webhook: bad address")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(SignHeader, notify.Sign(b, h.key))
	res, err := h.http.Do(req)
	if err != nil {
		return fmt.Errorf("webhook: %w", plain(err))
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if res.StatusCode/100 == 2 {
		return nil
	}
	var a struct{ Error string } // another FastLane says why
	json.Unmarshal(raw, &a)
	return &apiError{who: "webhook", status: res.StatusCode, msg: short(a.Error), after: retryAfter(res.Header.Get("Retry-After"))}
}

// maxAge is how far the clocks of two servers may be apart.
const maxAge = 5 * time.Minute

// ErrSignature: the message is not from a server that may ask.
var ErrSignature = errors.New("bad signature")

// Verify finds out which server signed the message.
func Verify(body []byte, sig string, askers []config.DNSAsker, now time.Time) (string, Order, error) {
	var o Order
	who := ""
	for _, a := range askers {
		if hmac.Equal([]byte(notify.Sign(body, a.Secret)), []byte(sig)) {
			who = a.Name
		}
	}
	if who == "" {
		return "", o, ErrSignature
	}
	if err := json.Unmarshal(body, &o); err != nil {
		return "", o, errors.New("not a message of FastLane")
	}
	if d := now.Sub(time.UnixMilli(o.At)); d > maxAge || d < -maxAge {
		return "", o, errors.New("the message is old, or the clocks of the two servers differ by more than 5 minutes")
	}
	return who, o, nil
}
