package safehttp

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	for a, ok := range map[string]bool{
		"https://example.com/x": true, "http://127.0.0.1:9/x": true, "http://[::1]/": true, "http://localhost/": true,
		"http://example.com/": false, "http://10.0.0.1/": false, "ftp://example.com/": false, "file:///etc/passwd": false,
		"javascript:alert(1)": false, "https://": false, "https://u:p@example.com/": false, "http://localhost.example.com/": false,
	} {
		u, err := url.Parse(a)
		if err != nil {
			t.Fatal(err)
		}
		if err := Check(u); (err == nil) != ok {
			t.Errorf("%s: %v", a, err)
		}
	}
}

type fake map[string]string // address -> where it redirects to

func (f fake) RoundTrip(r *http.Request) (*http.Response, error) {
	h := &http.Response{StatusCode: 200, Header: http.Header{}, Body: http.NoBody, Request: r}
	if to := f[r.URL.String()]; to != "" {
		h.StatusCode, h.Header = 307, http.Header{"Location": {to}}
	}
	return h, nil
}

func TestRedirects(t *testing.T) {
	c := &http.Client{CheckRedirect: Redirects(2), Transport: fake{
		"https://a/": "https://b/", "https://b/": "https://c/", "https://plain/": "http://b/",
		"https://in/": "http://127.0.0.1/", "https://loop/": "https://loop/"}}
	for a, want := range map[string]string{"https://a/": "", "https://plain/": "must start with https", "https://in/": "from https to http", "https://loop/": "more than 2"} {
		r, err := c.Get(a)
		if err == nil {
			r.Body.Close()
		}
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v", a, err)
		}
	}
}
