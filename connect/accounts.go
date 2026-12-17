package connect

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/filebrowser/filebrowser/v2/caldav"
)

const (
	maxAccounts  = 5
	cacheFor     = 3 * time.Minute
	maxCalendars = 20
)

type cached struct {
	at   time.Time
	ics  []string
	err  error
	when string
}

var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// AddAccount connects another CalDAV account: it signs in, finds the calendars, and keeps
// the password sealed with serverKey.
func (h *Hub) AddAccount(ctx context.Context, email string, serverKey []byte, name, serverURL, username, password, color string) (Account, error) {
	var acc Account
	serverURL = strings.TrimSpace(serverURL)
	if strings.HasPrefix(strings.ToLower(serverURL), "caldav://") {
		serverURL = "https://" + serverURL[len("caldav://"):]
	}
	u, err := url.Parse(serverURL)
	if err != nil || u.Host == "" || len(serverURL) > 500 {
		return acc, errors.New("that doesn't look like a calendar server address")
	}
	if u.Scheme != "https" {
		return acc, errors.New("use an https:// address, so your password isn't sent in the clear")
	}
	username = strings.TrimSpace(username)
	if username == "" || len(username) > 200 || password == "" || len(password) > 500 {
		return acc, errors.New("enter the username and password for that account")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = u.Hostname()
	}
	if len(name) > 60 {
		name = name[:60]
	}
	if !colorRe.MatchString(color) {
		color = "#d97706"
	}
	if len(h.Load(email).Accounts) >= maxAccounts {
		return acc, errors.New("that's the most calendar accounts you can connect (5)")
	}
	sealed, err := Seal(serverKey, password)
	if err != nil {
		return acc, err
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	client := &caldav.Client{HTTP: h.HTTP, Username: username, Password: password}
	cals, err := client.Discover(ctx, serverURL)
	if err != nil {
		return acc, err
	}
	if len(cals) > maxCalendars {
		cals = cals[:maxCalendars]
	}
	acc = Account{ID: randomID(6), Name: name, URL: serverURL, Username: username, Secret: sealed, Color: color, Calendars: cals, CreatedAt: time.Now().UTC()}
	err = h.Update(email, func(s *State) error {
		if len(s.Accounts) >= maxAccounts {
			return errors.New("that's the most calendar accounts you can connect (5)")
		}
		s.Accounts = append(s.Accounts, acc)
		return nil
	})
	return acc, err
}

// RemoveAccount disconnects an account. It reports whether it existed.
func (h *Hub) RemoveAccount(email, id string) (bool, error) {
	found := false
	err := h.Update(email, func(s *State) error {
		kept := s.Accounts[:0]
		for _, a := range s.Accounts {
			if a.ID == id {
				found = true
				continue
			}
			kept = append(kept, a)
		}
		s.Accounts = kept
		return nil
	})
	return found, err
}

// Batch is the events of one remote calendar, as iCalendar text.
type Batch struct {
	Calendar string
	Color    string
	ICS      []string
}

// AccountEvents reads the events of every calendar on a connected account that touch
// [from, to). Answers are kept for a few minutes. If some calendars fail but others work,
// the ones that work are returned along with the first error.
func (h *Hub) AccountEvents(ctx context.Context, serverKey []byte, acc Account, from, to time.Time) ([]Batch, error) {
	password, err := Open(serverKey, acc.Secret)
	if err != nil {
		return nil, errors.New("reconnect this account (its saved password can't be read)")
	}
	client := &caldav.Client{HTTP: h.HTTP, Username: acc.Username, Password: password}
	var out []Batch
	var firstErr error
	for _, cal := range acc.Calendars {
		ck := acc.ID + "|" + cal.URL + "|" + from.Format("2006-01-02") + "|" + to.Format("2006-01-02")
		h.guard.Lock()
		c, ok := h.cache[ck]
		h.guard.Unlock()
		if !ok || time.Since(c.at) > cacheFor {
			cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
			ics, err := client.Events(cctx, cal.URL, from.AddDate(0, 0, -1), to.AddDate(0, 0, 1))
			cancel()
			c = cached{at: time.Now(), ics: ics, err: err}
			h.guard.Lock()
			if len(h.cache) > 200 {
				h.cache = map[string]cached{}
			}
			h.cache[ck] = c
			h.guard.Unlock()
		}
		if c.err != nil {
			if firstErr == nil {
				firstErr = c.err
			}
			continue
		}
		color := cal.Color
		if color == "" {
			color = acc.Color
		}
		out = append(out, Batch{Calendar: cal.Name, Color: color, ICS: c.ics})
	}
	return out, firstErr
}
