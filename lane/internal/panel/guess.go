package panel

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// hashing limits how many passwords are checked at once. A check takes a tenth
// of a second of a processor by design, and without a limit a flood of logins
// would take the server's whole time.
var hashing = make(chan struct{}, 2)

var (
	hashWait      = 10 * time.Second
	errManyLogins = errors.New("too many logins at once, try again in a moment")
)

type errLocked struct{ d time.Duration }

func (e errLocked) Error() string {
	return fmt.Sprintf("too many failed logins, wait %d minutes", int(e.d.Minutes())+1)
}

// guess runs try, which checks a password, and counts a failure against key. The
// lock is looked at again once it is our turn, so that many requests sent at
// the same moment do not get more guesses than the same number one by one.
func (s *Server) guess(ctx context.Context, key string, try func() error) error {
	if d := s.locked(key); d > 0 {
		return errLocked{d}
	}
	t := time.NewTimer(hashWait)
	defer t.Stop()
	select {
	case hashing <- struct{}{}:
	case <-ctx.Done(): // the browser is gone
		return errManyLogins
	case <-t.C:
		return errManyLogins
	}
	defer func() { <-hashing }()
	if d := s.locked(key); d > 0 {
		return errLocked{d}
	}
	err := try()
	if err != nil && err != errNeedCode {
		s.failed(key)
	}
	return err
}

// guessStatus is the HTTP status for an error of guess, or other for a wrong password.
func guessStatus(err error, other int) int {
	switch err.(type) {
	case errLocked:
		return http.StatusTooManyRequests
	}
	if err == errManyLogins {
		return http.StatusServiceUnavailable
	}
	return other
}

// confirmPass asks a signed-in person for the password of an account once more. Failures
// lock this for the account, wherever they come from: whoever found an open
// session must not be able to find out the password with it.
func (s *Server) confirmPass(w http.ResponseWriter, r *http.Request, name, pass, wrong string) bool {
	err := s.guess(r.Context(), "account "+name, func() error {
		a, ok := s.account(name)
		if bcrypt.CompareHashAndPassword([]byte(a.passHash), []byte(pass)) != nil || !ok {
			return errors.New(wrong)
		}
		return nil
	})
	if err != nil {
		errOut(w, guessStatus(err, 400), err)
	}
	return err == nil
}
