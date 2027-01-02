package config

import (
	"io"
	"regexp"
	"strings"
	"sync"
)

// The secrets of every configuration this process has read or written, so that
// none of them gets into a log: an error of a library or the output of a helper
// program may repeat one.
var known struct {
	sync.RWMutex
	set map[string]bool
	r   *strings.Replacer
}

func learn(f *File) {
	known.Lock()
	defer known.Unlock()
	n := len(known.set)
	if known.set == nil {
		known.set = map[string]bool{}
	}
	each(f, func(v *string) {
		for _, l := range strings.Split(*v, "\n") { // keys in PEM form have many lines
			if l = strings.TrimSpace(l); len(l) >= 8 && !strings.HasPrefix(l, "-----") {
				known.set[l] = true
			}
		}
	})
	if len(known.set) == n {
		return
	}
	var pairs []string
	for s := range known.set {
		pairs = append(pairs, s, "***")
	}
	known.r = strings.NewReplacer(pairs...)
}

// Invites and tokens of servers are secrets that no configuration has.
var tokens = regexp.MustCompile(`\b(FLN?[0-9]:)[A-Za-z0-9_+/=-]{20,}`)

// Redact blanks out the secrets in s.
func Redact(s string) string {
	if strings.Contains(s, "FL") {
		s = tokens.ReplaceAllString(s, "$1***")
	}
	known.RLock()
	defer known.RUnlock()
	if known.r == nil {
		return s
	}
	return known.r.Replace(s)
}

// RedactWriter passes on what is written to it, without the secrets.
func RedactWriter(w io.Writer) io.Writer { return redactor{w} }

type redactor struct{ w io.Writer }

func (r redactor) Write(p []byte) (int, error) {
	if _, err := io.WriteString(r.w, Redact(string(p))); err != nil {
		return 0, err
	}
	return len(p), nil
}
