// Package cloudflare is a minimal Cloudflare API v4 client: just enough to
// keep one DNS A/AAAA record pointed at a healthy FastLane server. It is used
// by the DNS-failover manager (internal/dnsfo) so that a domain always
// resolves to a server that is actually up.
//
// Only an API token is supported (never the legacy global key): create one
// scoped to Zone.DNS:Edit for the single zone. Every call goes to BaseURL,
// which tests point at a local server.
package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"lane/internal/safehttp"
	"net/http"
	"net/url"
	"time"
)

// BaseURL is the API root; overridable in tests.
var BaseURL = "https://api.cloudflare.com/client/v4"

// Client talks to the Cloudflare API with one token.
type Client struct {
	Token string
	HTTP  *http.Client
}

// New returns a client with a sensible timeout.
func New(token string) *Client {
	return &Client{Token: token, HTTP: &http.Client{Timeout: 15 * time.Second, CheckRedirect: safehttp.Redirects(3)}}
}

// Record is a DNS record (only the fields we use).
type Record struct {
	ID      string `json:"id,omitempty"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Content string `json:"content"`
	TTL     int    `json:"ttl"`
	Proxied bool   `json:"proxied"`
}

type apiResp struct {
	Success bool            `json:"success"`
	Errors  []apiErr        `json:"errors"`
	Result  json.RawMessage `json:"result"`
}

type apiErr struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, BaseURL+path, rdr)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var ar apiResp
	if err := json.Unmarshal(data, &ar); err != nil {
		return fmt.Errorf("cloudflare %s %s: http %d: %s", method, path, resp.StatusCode, trim(data))
	}
	if !ar.Success {
		if len(ar.Errors) > 0 {
			return fmt.Errorf("cloudflare %s: %d %s", path, ar.Errors[0].Code, ar.Errors[0].Message)
		}
		return fmt.Errorf("cloudflare %s: http %d", path, resp.StatusCode)
	}
	if out != nil && len(ar.Result) > 0 {
		return json.Unmarshal(ar.Result, out)
	}
	return nil
}

// ZoneID resolves a zone name (example.com) to its id.
func (c *Client) ZoneID(ctx context.Context, name string) (string, error) {
	var zones []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := c.do(ctx, http.MethodGet, "/zones?name="+url.QueryEscape(name), nil, &zones); err != nil {
		return "", err
	}
	if len(zones) == 0 {
		return "", fmt.Errorf("cloudflare: zone %q not found (check the token's zone scope)", name)
	}
	return zones[0].ID, nil
}

// FindRecord returns the A/AAAA record of the given name, or ok=false.
func (c *Client) FindRecord(ctx context.Context, zoneID, recType, name string) (Record, bool, error) {
	var recs []Record
	path := fmt.Sprintf("/zones/%s/dns_records?type=%s&name=%s", zoneID, url.QueryEscape(recType), url.QueryEscape(name))
	if err := c.do(ctx, http.MethodGet, path, nil, &recs); err != nil {
		return Record{}, false, err
	}
	if len(recs) == 0 {
		return Record{}, false, nil
	}
	return recs[0], true, nil
}

// SetRecord makes name resolve to content: it updates the existing record if
// one exists, otherwise creates it. It returns the record's final content so
// the caller can tell whether anything changed.
func (c *Client) SetRecord(ctx context.Context, zoneID, recType, name, content string, ttl int, proxied bool) (Record, error) {
	if ttl == 0 {
		ttl = 60
	}
	cur, ok, err := c.FindRecord(ctx, zoneID, recType, name)
	if err != nil {
		return Record{}, err
	}
	want := Record{Type: recType, Name: name, Content: content, TTL: ttl, Proxied: proxied}
	if !ok {
		var out Record
		err := c.do(ctx, http.MethodPost, "/zones/"+zoneID+"/dns_records", want, &out)
		return out, err
	}
	if cur.Content == content && cur.Proxied == proxied && (proxied || cur.TTL == ttl) { // Cloudflare sets the TTL of proxied records itself
		return cur, nil // already correct
	}
	var out Record
	err = c.do(ctx, http.MethodPut, "/zones/"+zoneID+"/dns_records/"+cur.ID, want, &out)
	return out, err
}

func trim(b []byte) string {
	if len(b) > 160 {
		b = b[:160]
	}
	return string(bytes.TrimSpace(b))
}

var errNoToken = errors.New("cloudflare: empty API token")

// Check confirms the token works by resolving the zone.
func (c *Client) Check(ctx context.Context, zoneName string) error {
	if c.Token == "" {
		return errNoToken
	}
	_, err := c.ZoneID(ctx, zoneName)
	return err
}
