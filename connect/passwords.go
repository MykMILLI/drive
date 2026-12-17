package connect

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

const (
	maxPasswords = 20
	maxFails     = 10
	failWindow   = 15 * time.Minute
	touchEvery   = 10 * time.Minute
)

// Scopes an app password can have.
const (
	ScopeFiles    = "files"
	ScopeCalendar = "calendar"
	ScopeAll      = "all"
)

// ValidScope reports whether s is one of the scopes.
func ValidScope(s string) bool { return s == ScopeFiles || s == ScopeCalendar || s == ScopeAll }

const alphabet = "abcdefghjkmnpqrstuvwxyz23456789" // 31 characters, no look-alikes

// newSecret makes 20 characters (about 99 bits), shown as xxxxx-xxxxx-xxxxx-xxxxx.
func newSecret() (string, error) {
	var out []byte
	for len(out) < 20 {
		var buf [32]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return "", err
		}
		for _, b := range buf {
			if b < 248 { // 248 = 31 * 8, so every character is equally likely
				out = append(out, alphabet[int(b)%len(alphabet)])
				if len(out) == 20 {
					break
				}
			}
		}
	}
	s := string(out)
	return s[0:5] + "-" + s[5:10] + "-" + s[10:15] + "-" + s[15:20], nil
}

func normalizeSecret(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "-", "")
	return strings.ReplaceAll(s, " ", "")
}

func digestOf(s string) string {
	sum := sha256.Sum256([]byte(normalizeSecret(s)))
	return hex.EncodeToString(sum[:])
}

func randomID(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// NewPassword creates an app password. The secret is returned once and never stored.
func (h *Hub) NewPassword(email, name, scope string) (secret string, p Password, err error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 60 {
		return "", p, errors.New("give the device a short name")
	}
	if !ValidScope(scope) {
		return "", p, errors.New("choose what the password can reach")
	}
	secret, err = newSecret()
	if err != nil {
		return "", p, err
	}
	p = Password{ID: randomID(8), Name: name, Scope: scope, Digest: digestOf(secret), CreatedAt: time.Now().UTC()}
	err = h.Update(email, func(s *State) error {
		if len(s.Passwords) >= maxPasswords {
			return errors.New("that's the most app passwords you can have (20); remove one you no longer use")
		}
		s.Passwords = append(s.Passwords, p)
		return nil
	})
	if err != nil {
		return "", Password{}, err
	}
	return secret, p, nil
}

// RevokePassword removes one. It reports whether it existed.
func (h *Hub) RevokePassword(email, id string) (bool, error) {
	found := false
	err := h.Update(email, func(s *State) error {
		kept := s.Passwords[:0]
		for _, p := range s.Passwords {
			if p.ID == id {
				found = true
				continue
			}
			kept = append(kept, p)
		}
		s.Passwords = kept
		return nil
	})
	return found, err
}

// throttled records a failed attempt (when fail is true) and says whether to refuse.
func (h *Hub) throttled(key string, fail bool) bool {
	h.guard.Lock()
	defer h.guard.Unlock()
	now := time.Now()
	f := h.fails[key]
	if now.Sub(f.since) > failWindow {
		f = failure{since: now}
	}
	if fail {
		f.n++
	}
	h.fails[key] = f
	if len(h.fails) > 5000 {
		for k, v := range h.fails {
			if now.Sub(v.since) > failWindow {
				delete(h.fails, k)
			}
		}
	}
	return f.n >= maxFails
}

// Authenticate checks an app password for email. ip is only used to slow down guessing.
func (h *Hub) Authenticate(email, secret, scope, ip string) (bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	bucket := email + "|" + ip
	if h.throttled(bucket, false) {
		return false, errTooMany
	}
	want := digestOf(secret)
	st := h.Load(email)
	var hit *Password
	for i := range st.Passwords {
		p := &st.Passwords[i]
		// compare every entry so timing doesn't say which one was close
		if subtle.ConstantTimeCompare([]byte(p.Digest), []byte(want)) == 1 && (p.Scope == ScopeAll || p.Scope == scope) {
			hit = p
		}
	}
	if hit == nil {
		if h.throttled(bucket, true) {
			return false, errTooMany
		}
		return false, nil
	}
	h.guard.Lock()
	last, seen := h.touched[hit.ID]
	if !seen || time.Since(last) > touchEvery {
		h.touched[hit.ID] = time.Now()
		h.guard.Unlock()
		id := hit.ID
		_ = h.Update(email, func(s *State) error {
			for i := range s.Passwords {
				if s.Passwords[i].ID == id {
					s.Passwords[i].LastUsed = time.Now().UTC()
				}
			}
			return nil
		})
	} else {
		h.guard.Unlock()
	}
	return true, nil
}
