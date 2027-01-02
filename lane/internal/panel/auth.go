package panel

import (
	"bufio"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lane/internal/config"
)

// ---- sessions -------------------------------------------------------------------

type session struct {
	user, role string
	exp, seen  time.Time
}

// who is the caller of an API request: an account or a token.
type who struct {
	Name  string `json:"name"`
	Role  string `json:"role"` // admin | viewer | token
	Scope string `json:"scope,omitempty"`
}

func (s *Server) idle() time.Duration {
	n := s.panelCfg().IdleMinutes
	if n <= 0 {
		n = 60
	}
	return time.Duration(n) * time.Minute
}

func (s *Server) newSessionFor(user, role string) string {
	b := make([]byte, 24)
	rand.Read(b)
	t := hex.EncodeToString(b)
	s.mu.Lock()
	s.sessions[t] = &session{user: user, role: role, exp: time.Now().Add(12 * time.Hour), seen: time.Now()}
	s.mu.Unlock()
	return t
}

func (s *Server) session(r *http.Request) (*session, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil, false
	}
	idle := s.idle()
	s.mu.Lock()
	defer s.mu.Unlock()
	ss, ok := s.sessions[c.Value]
	now := time.Now()
	if !ok || now.After(ss.exp) || now.Sub(ss.seen) > idle {
		delete(s.sessions, c.Value)
		return nil, false
	}
	// the panel polls every few seconds; only a person's action counts as activity
	if r.Method != http.MethodGet || r.Header.Get("X-FastLane-Poll") == "" {
		ss.seen = now
	}
	return ss, true
}

func (s *Server) sessionOK(r *http.Request) bool { _, ok := s.session(r); return ok }

// dropSessions logs everyone out (or only one account's sessions).
func (s *Server) dropSessionsOf(user string) {
	s.mu.Lock()
	for k, v := range s.sessions {
		if user == "" || v.user == user {
			delete(s.sessions, k)
		}
	}
	s.mu.Unlock()
}

// renameSessions keeps an account logged in under its new name.
func (s *Server) renameSessions(old, name string) {
	s.mu.Lock()
	for k, v := range s.sessions {
		if v.user == old {
			c := *v // requests in progress may still read the old one
			c.user = name
			s.sessions[k] = &c
		}
	}
	s.mu.Unlock()
}

// hashPassword checks the length (bcrypt takes 72 bytes at most) and hashes.
func hashPassword(p string) (string, error) {
	if len(p) < 8 || len(p) > 72 {
		return "", errors.New("the password must be 8 to 72 characters (letters outside English count double)")
	}
	h, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(h), err
}

func (s *Server) dropSessions() { s.dropSessionsOf("") }

// ---- lockout --------------------------------------------------------------------

type lock struct {
	fails   []time.Time
	until   time.Time
	strikes int
	last    time.Time // the last failure
}

// maxLocks bounds the memory that failed logins can take.
const maxLocks = 10000

// lockKey is what a lock holds for: an address, or for IPv6 the /64 it is in,
// since anyone with one address there has all of them.
func lockKey(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	if a = a.Unmap(); a.Is6() {
		p, _ := a.WithZone("").Prefix(64)
		return p.String()
	}
	return a.String()
}

// pruneLocks makes room for one more: it forgets addresses that were quiet for a
// day after their lock ended, and if that is not enough, the one that is free
// for the longest time or will be next. Called with mu held.
func (s *Server) pruneLocks(now time.Time) {
	if len(s.locks) < maxLocks {
		return
	}
	var first string
	var when time.Time
	free := func(l *lock) time.Time {
		if l.until.After(l.last) {
			return l.until
		}
		return l.last
	}
	for k, l := range s.locks {
		t := free(l)
		if now.Sub(t) > 24*time.Hour {
			delete(s.locks, k)
		} else if first == "" || t.Before(when) {
			first, when = k, t
		}
	}
	if len(s.locks) >= maxLocks {
		delete(s.locks, first)
	}
}

// locked says how long ip must still wait. 5 failures within 10 minutes lock
// it for 15 minutes; each later lock doubles, up to 24 hours.
func (s *Server) locked(ip string) time.Duration {
	ip = lockKey(ip)
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.locks[ip]
	if l == nil {
		return 0
	}
	return time.Until(l.until)
}

func (s *Server) failed(ip string) {
	ip = lockKey(ip)
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.locks[ip]
	if l == nil {
		s.pruneLocks(time.Now())
		l = &lock{}
		s.locks[ip] = l
	}
	var keep []time.Time
	for _, t := range l.fails {
		if time.Since(t) < 10*time.Minute {
			keep = append(keep, t)
		}
	}
	l.fails, l.last = append(keep, time.Now()), time.Now()
	if len(l.fails) >= 5 {
		d := 15 * time.Minute << min(l.strikes, 7)
		l.until = time.Now().Add(min(d, 24*time.Hour))
		l.strikes++
		l.fails = nil
	}
}

// throttled is kept for the tests: whether ip is locked out (fail=true records a failure first).
func (s *Server) throttled(ip string, fail bool) bool {
	if fail {
		s.failed(ip)
	}
	return s.locked(ip) > 0
}

// ---- accounts -------------------------------------------------------------------

type account struct {
	name, role, passHash, totp string
	recovery                   []string
	main                       bool
}

func (s *Server) account(name string) (account, bool) {
	p := s.panelCfg()
	if subtle.ConstantTimeCompare([]byte(name), []byte(p.User)) == 1 {
		return account{name: p.User, role: "admin", passHash: p.PassHash, totp: p.TOTP, recovery: p.Recovery, main: true}, true
	}
	for _, u := range p.Users {
		if u.Name == name {
			return account{name: u.Name, role: u.Role, passHash: u.PassHash, totp: u.TOTP, recovery: u.Recovery}, true
		}
	}
	return account{}, false
}

// editAccount changes the stored fields of an account.
func (s *Server) editAccount(name string, fn func(totp *string, recovery *[]string, passHash *string) error) error {
	return s.editPanel(func(p *config.Panel) error {
		if p.User == name {
			return fn(&p.TOTP, &p.Recovery, &p.PassHash)
		}
		for i := range p.Users {
			if p.Users[i].Name == name {
				u := &p.Users[i]
				return fn(&u.TOTP, &u.Recovery, &u.PassHash)
			}
		}
		return errors.New("no such account")
	})
}

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("x"), bcrypt.DefaultCost)

// checkLogin verifies a password and, when the account has one, a two-step
// code or a recovery code (which is then used up).
func (s *Server) checkLogin(user, pass, code string) (account, error) {
	a, ok := s.account(user)
	h := []byte(a.passHash)
	if !ok {
		h = dummyHash
	}
	if bcrypt.CompareHashAndPassword(h, []byte(pass)) != nil || !ok {
		return a, errors.New("wrong username or password")
	}
	if a.totp == "" {
		return a, nil
	}
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if code == "" {
		return a, errNeedCode
	}
	if n := totpStep(a.totp, code, time.Now()); n > 0 {
		// each code signs in once: one that was seen over a shoulder is spent
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.steps == nil {
			s.steps = map[string]int64{}
		}
		if n <= s.steps[a.name] {
			return a, errors.New("this code was used already; wait for the next one")
		}
		s.steps[a.name] = n
		return a, nil
	}
	code, pepper := strings.ToLower(code), s.panelCfg().Pepper
	for _, r := range a.recovery {
		if hashOf(r, pepper, code) || hashOf(r, pepper, strings.ReplaceAll(code, "-", "")) {
			used := false
			if err := s.editAccount(a.name, func(_ *string, rec *[]string, _ *string) error {
				n := len(*rec)
				*rec = without(*rec, r)
				used = len(*rec) < n
				return nil
			}); err != nil || !used { // not spent, or spent by another login just now
				return a, errors.New("wrong two-step code")
			}
			s.M.logf("[panel] %s used a recovery code (%d left)", a.name, len(a.recovery)-1)
			return a, nil
		}
	}
	return a, errors.New("wrong two-step code")
}

var errNeedCode = errors.New("enter the 6-digit code from your authenticator app")

// ---- TOTP (RFC 6238: SHA-1, 6 digits, 30 seconds) ----------------------------------

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func newTOTPSecret() string {
	b := make([]byte, 20)
	rand.Read(b)
	return b32.EncodeToString(b)
}

func totpAt(secret string, t time.Time) string {
	key, err := b32.DecodeString(strings.ToUpper(secret))
	if err != nil {
		return ""
	}
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(t.Unix()/30))
	m := hmac.New(sha1.New, key)
	m.Write(msg[:])
	h := m.Sum(nil)
	o := h[len(h)-1] & 0xf
	v := binary.BigEndian.Uint32(h[o:o+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", v%1000000)
}

// totpStep returns the time step code belongs to, 0 if it is wrong. The codes of
// now and of the 30 seconds before and after are right.
func totpStep(secret, code string, now time.Time) int64 {
	if len(code) != 6 {
		return 0
	}
	for _, d := range []time.Duration{0, -30 * time.Second, 30 * time.Second} {
		if c := totpAt(secret, now.Add(d)); c != "" && subtle.ConstantTimeCompare([]byte(c), []byte(code)) == 1 {
			return now.Add(d).Unix() / 30
		}
	}
	return 0
}

func totpCheck(secret, code string, now time.Time) bool { return totpStep(secret, code, now) > 0 }

// newRecoveryCodes makes 8 codes of 80 random bits.
func newRecoveryCodes() (plain []string) {
	for range 8 {
		b := make([]byte, 10)
		rand.Read(b)
		c := strings.ToLower(b32.EncodeToString(b)) // 16 characters
		plain = append(plain, c[:4]+"-"+c[4:8]+"-"+c[8:12]+"-"+c[12:])
	}
	return
}

func hashCodes(p *config.Panel, codes []string) (h []string) {
	for _, c := range codes {
		h = append(h, newHash(p, strings.ReplaceAll(c, "-", "")))
	}
	return
}

// ---- audit log ------------------------------------------------------------------

type AuditEntry struct {
	T      int64  `json:"t"`
	Who    string `json:"who"`
	IP     string `json:"ip"`
	Action string `json:"action"` // METHOD /path
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
}

type auditLog struct {
	mu   sync.Mutex
	path string
}

func (a *auditLog) add(e AuditEntry) {
	if a == nil || a.path == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	os.MkdirAll(filepath.Dir(a.path), 0o700)
	if st, err := os.Stat(a.path); err == nil && st.Size() > 4<<20 {
		os.Rename(a.path, a.path+".1")
	}
	f, err := os.OpenFile(a.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	b, _ := json.Marshal(e)
	f.Write(append(b, '\n'))
}

// last returns the newest n entries, newest first.
func (a *auditLog) last(n int) []AuditEntry {
	a.mu.Lock()
	defer a.mu.Unlock()
	var all []AuditEntry
	for _, p := range []string{a.path + ".1", a.path} {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var e AuditEntry
			if json.Unmarshal(sc.Bytes(), &e) == nil {
				all = append(all, e)
			}
		}
		f.Close()
	}
	if len(all) > n {
		all = all[len(all)-n:]
	}
	for i, j := 0, len(all)-1; i < j; i, j = i+1, j-1 {
		all[i], all[j] = all[j], all[i]
	}
	return all
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(c int) { w.code = c; w.ResponseWriter.WriteHeader(c) }

// viewerAllowed: a viewer account may read, except secrets.
func viewerAllowed(method, path string) bool {
	if path == "/api/logout" || path == "/api/me/password" || strings.HasPrefix(path, "/api/me/2fa") {
		return true
	}
	if method != http.MethodGet {
		return false
	}
	for _, p := range []string{"/api/backup", "/api/tokens", "/api/settings/webhook", "/api/telegram", "/api/audit", "/api/users", "/api/settings/panel", "/api/servers", "/api/fleet", "/api/nodes"} {
		if strings.HasPrefix(path, p) {
			return false
		}
	}
	return true
}
