package dnsfo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"lane/internal/config"
)

// Addr is one address of a record.
type Addr struct {
	IP     string `json:"ip"`
	Weight int    `json:"weight,omitempty"`
}

// Set is a record of one type, as a provider is asked for it.
type Set struct {
	Name, Zone string
	Type       string // A | AAAA
	TTL        int    // 0 = what suits the provider
	Proxied    bool
	Spread     bool
	Ours       []string // addresses that may be taken out of the record: those of the plan and those put there before
	ID         string   // the same for every try of one change
	Why        string
}

// Provider changes records somewhere. Write can be repeated without harm.
type Provider interface {
	// Read returns what the record holds, ErrBlind if there is no way to know.
	Read(ctx context.Context, s Set) ([]Addr, error)
	// Write makes the record hold want. Addresses that are not ours stay, unless
	// the record has nothing else than one of them.
	Write(ctx context.Context, s Set, want []Addr) error
	// Check says whether the account can be used for the zone.
	Check(ctx context.Context, zone string) error
}

// ErrBlind is returned by providers that only take orders.
var ErrBlind = errors.New("this provider cannot be read")

// ErrPerson: somebody has to change the record by hand.
var ErrPerson = errors.New("waiting for somebody to change the record by hand")

// apiError is an answer that is not the wanted one.
type apiError struct {
	who    string
	status int
	code   int // the provider's own
	msg    string
	after  time.Duration // how long it wants to be left alone
}

func (e *apiError) Error() string {
	switch {
	case e.status == http.StatusTooManyRequests:
		return e.who + ": too many requests, it asks to wait"
	case e.auth():
		return e.who + ": the token was refused (" + e.msg + ")"
	}
	return fmt.Sprintf("%s: HTTP %d %s", e.who, e.status, e.msg)
}

func (e *apiError) auth() bool {
	return e.status == 401 || e.status == 403 || e.who == "Cloudflare" && slices.Contains([]int{6003, 6111, 9106, 9109, 10000}, e.code)
}

// api is the HTTP part that the accounts share.
type api struct {
	who, base, auth string // auth is the Authorization header
	http            *http.Client
}

// call sends one request and decodes the "data" or "result" of the answer.
func (a api) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", a.auth)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := a.http.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", a.who, plain(err))
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("%s: %w", a.who, plain(err))
	}
	var r struct {
		Success *bool `json:"success"` // Cloudflare
		Errors  any   `json:"errors"`
		Message string
		Result  json.RawMessage `json:"result"`
		Data    json.RawMessage `json:"data"` // ArvanCloud
	}
	bad := json.Unmarshal(raw, &r)
	if res.StatusCode/100 != 2 || r.Success != nil && !*r.Success {
		e := &apiError{who: a.who, status: res.StatusCode, msg: short(r.Message), after: retryAfter(res.Header.Get("Retry-After"))}
		if l, ok := r.Errors.([]any); ok && len(l) > 0 {
			if m, ok := l[0].(map[string]any); ok {
				c, _ := m["code"].(float64)
				s, _ := m["message"].(string)
				e.code, e.msg = int(c), short(fmt.Sprintf("%d %s", int(c), s))
			}
		} else if r.Errors != nil && e.msg == "" {
			b, _ := json.Marshal(r.Errors)
			e.msg = short(string(b))
		}
		return e
	}
	if bad != nil {
		return fmt.Errorf("%s: the answer is no JSON", a.who)
	}
	if out == nil {
		return nil
	}
	if len(r.Result) == 0 {
		r.Result = r.Data
	}
	if err := json.Unmarshal(r.Result, out); err != nil {
		return fmt.Errorf("%s: an answer of another form than expected", a.who)
	}
	return nil
}

// plain is a network error without the address that was asked: that of a webhook
// may hold a secret.
func plain(err error) error {
	var u *url.Error
	if errors.As(err, &u) {
		if u.Timeout() {
			return errors.New("no answer in time")
		}
		return u.Err
	}
	return err
}

func retryAfter(s string) time.Duration {
	if n, err := strconv.Atoi(s); err == nil && n > 0 {
		return min(time.Duration(n)*time.Second, time.Hour)
	}
	if t, err := http.ParseTime(s); err == nil {
		return max(0, min(time.Until(t), time.Hour))
	}
	return 0
}

func short(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' {
			return ' '
		}
		return r
	}, s)
	if len(s) > 200 {
		s = strings.ToValidUTF8(s[:200], "") + "…"
	}
	return s
}

// result is what a record must hold: want, and what somebody else put there.
func result(s Set, have, want []Addr) []Addr {
	out := slices.Clone(want)
	if len(have) == 1 {
		return out
	}
	for _, h := range have {
		if !holds(out, h.IP) && !slices.Contains(s.Ours, h.IP) {
			out = append(out, h)
		}
	}
	return out
}

func holds(l []Addr, ip string) bool {
	return slices.ContainsFunc(l, func(a Addr) bool { return a.IP == ip })
}

// Clients gives the HTTP clients that providers use. Account is for the API of an
// account; Hook is for a webhook, whose certificate may be pinned.
type Clients struct {
	Account func(direct bool) *http.Client
	Hook    func(host, pin string) *http.Client
}

// Open makes the provider that the configuration describes.
func Open(p config.DNSProvider, c Clients) (Provider, error) {
	switch p.Kind {
	case "cloudflare":
		return &cloudflare{api{"Cloudflare", CloudflareURL, "Bearer " + p.Token, c.Account(p.Direct)}}, nil
	case "arvancloud":
		return &arvan{api{"ArvanCloud", ArvanURL, "Apikey " + p.Token, c.Account(p.Direct)}}, nil
	case "webhook":
		u, err := url.Parse(p.URL)
		if err != nil {
			return nil, errors.New("bad address")
		}
		return &hook{url: p.URL, key: p.Token, http: c.Hook(u.Hostname(), p.Pin)}, nil
	case "manual":
		return manual{}, nil
	}
	return nil, fmt.Errorf("unknown provider %q", p.Kind)
}

// manual leaves the change to a person; the panel tells them.
type manual struct{}

func (manual) Read(context.Context, Set) ([]Addr, error) { return nil, ErrBlind }
func (manual) Write(context.Context, Set, []Addr) error  { return ErrPerson }
func (manual) Check(context.Context, string) error       { return nil }
