// Package connect holds what lets other apps reach a Drive account: app passwords for
// WebDAV and CalDAV, the private calendar subscription link, events that calendar apps
// create, and connections to other CalDAV accounts. It uses only the standard library and
// the caldav package, so it can be built and tested on its own.
package connect

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/filebrowser/filebrowser/v2/caldav"
)

// Password is one app password. Only a digest of the secret is kept.
type Password struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Scope     string    `json:"scope"` // files | calendar | all
	Digest    string    `json:"digest"`
	CreatedAt time.Time `json:"createdAt"`
	LastUsed  time.Time `json:"lastUsed,omitempty"`
}

// FeedToken is the private subscription link's secret (as a digest).
type FeedToken struct {
	Digest    string    `json:"digest"`
	CreatedAt time.Time `json:"createdAt"`
}

// Account is a connection to another CalDAV server. The password is sealed.
type Account struct {
	ID        string                  `json:"id"`
	Name      string                  `json:"name"`
	URL       string                  `json:"url"`
	Username  string                  `json:"username"`
	Secret    string                  `json:"secret"`
	Color     string                  `json:"color"`
	Calendars []caldav.RemoteCalendar `json:"calendars"`
	CreatedAt time.Time               `json:"createdAt"`
}

// State is everything kept for one person (besides their own calendar events).
type State struct {
	Email     string     `json:"email"`
	Username  string     `json:"username,omitempty"` // the Drive account name, as spelled there
	Passwords []Password `json:"passwords,omitempty"`
	Feed      *FeedToken `json:"feed,omitempty"`
	Accounts  []Account  `json:"accounts,omitempty"`
}

// Hub is the shared store. Make one per process.
type Hub struct {
	dir func() string // the folder the files live in, read on every use
	// HTTP is used to reach other CalDAV servers. Give it a client that refuses private addresses.
	HTTP *http.Client

	mu      sync.Mutex // guards the files
	guard   sync.Mutex // guards touched, fails, cache
	touched map[string]time.Time
	fails   map[string]failure
	cache   map[string]cached
}

type failure struct {
	n     int
	since time.Time
}

// New makes a Hub. dir is called whenever a file is needed.
func New(dir func() string, client *http.Client) *Hub {
	return &Hub{dir: dir, HTTP: client, touched: map[string]time.Time{}, fails: map[string]failure{}, cache: map[string]cached{}}
}

// Key names a person's files. It matches the calendar settings file's name.
func Key(email string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))
	return hex.EncodeToString(sum[:10])
}

func (h *Hub) path(key, kind string) string {
	return filepath.Join(h.dir(), key+"."+kind+".json")
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (h *Hub) loadLocked(key string) State {
	var s State
	if b, err := os.ReadFile(h.path(key, "conn")); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

// Load returns a person's state.
func (h *Hub) Load(email string) State {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.loadLocked(Key(email))
}

func (h *Hub) loadKey(key string) State {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.loadLocked(key)
}

// Update changes a person's state under the lock. If fn returns an error nothing is saved.
func (h *Hub) Update(email string, fn func(*State) error) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	key := Key(email)
	s := h.loadLocked(key)
	s.Email = strings.ToLower(strings.TrimSpace(email))
	if err := fn(&s); err != nil {
		if err == errNoChange {
			return nil
		}
		return err
	}
	return writeJSON(h.path(key, "conn"), s)
}

// Remember keeps how the Drive account's name is spelled, so a lowercase email typed into a
// phone can be matched back to the account.
func (h *Hub) Remember(email, username string) error {
	return h.Update(email, func(s *State) error {
		if s.Username == username {
			return errNoChange
		}
		s.Username = username
		return nil
	})
}

// Username returns the remembered account name, or email if none was kept.
func (h *Hub) Username(email string) string {
	if s := h.Load(email); s.Username != "" {
		return s.Username
	}
	return strings.ToLower(strings.TrimSpace(email))
}

var errNoChange = errors.New("no change")

var errTooMany = errors.New("too many sign-in attempts; wait a few minutes")

// ErrTooMany is returned when someone has failed to sign in too often.
func ErrTooMany() error { return errTooMany }
