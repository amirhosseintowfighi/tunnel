package panel

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/config"
)

// routes lists the API as the source registers it, so a new one is checked
// without anybody thinking of it.
func routes(t *testing.T) (list [][2]string) {
	files, _ := os.ReadDir(".")
	re := regexp.MustCompile(`HandleFunc\("(GET|POST|DELETE|PUT) (/api/[^"]*)"`)
	act := regexp.MustCompile(`exitAct\("([a-z]+)"`)
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f.Name())
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			if !strings.HasSuffix(m[2], "/") {
				list = append(list, [2]string{m[1], m[2]})
			}
		}
		for _, m := range act.FindAllStringSubmatch(string(b), -1) {
			list = append(list, [2]string{"POST", "/api/exits/x/" + m[1]})
		}
	}
	if len(list) < 70 {
		t.Fatalf("only %d routes found: has the way to register them changed?", len(list))
	}
	return list
}

func TestEveryRouteIsGuarded(t *testing.T) {
	_, admin, m := setup(t)
	h, _ := bcrypt.GenerateFromPassword([]byte("only looking"), 4)
	ah, _ := bcrypt.GenerateFromPassword([]byte("correct horse"), 4)
	srv := &Server{M: m, Logs: NewRing(10), Cfg: config.Panel{User: "admin", PassHash: string(ah),
		Users: []config.User{{Name: "guest", PassHash: string(h), Role: "viewer"}}}}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	client := func() *http.Client { jar, _ := cookiejar.New(nil); return &http.Client{Jar: jar} }
	stranger, viewer := client(), client()
	do(admin, "POST", ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"}, true)
	if r := do(viewer, "POST", ts.URL+"/api/login", map[string]string{"user": "guest", "pass": "only looking"}, true); r.StatusCode != 200 {
		t.Fatalf("viewer cannot sign in: %d", r.StatusCode)
	}
	own := regexp.MustCompile(`^/api/(login|logout|me/|settings/(password|lang)$)`) // everybody's own account
	n := 0
	for _, r := range routes(t) {
		url := ts.URL + regexp.MustCompile(`\{[^}]*\}`).ReplaceAllString(r[1], "x")
		if r[1] == "/api/login" {
			continue
		}
		n++
		if got := do(stranger, r[0], url, map[string]any{}, true).StatusCode; got != 401 {
			t.Errorf("%s %s without signing in: %d", r[0], r[1], got)
		}
		if r[0] == "GET" {
			continue
		}
		if got := do(admin, r[0], url, map[string]any{}, false).StatusCode; got != 403 {
			t.Errorf("%s %s without the header against CSRF: %d", r[0], r[1], got)
		}
		if !own.MatchString(r[1]) {
			if got := do(viewer, r[0], url, map[string]any{}, true).StatusCode; got != 403 {
				t.Errorf("%s %s as a viewer: %d", r[0], r[1], got)
			}
		}
	}
	t.Logf("%d routes", n)
}
