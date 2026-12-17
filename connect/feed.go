package connect

import (
	"crypto/subtle"
	"errors"
	"strings"
	"time"

	"github.com/filebrowser/filebrowser/v2/caldav"
)

// NewFeedToken creates (or replaces) the private subscription link's secret. The returned
// token goes in the address; only a digest is kept, so the link can be shown once.
func (h *Hub) NewFeedToken(email string) (string, error) {
	secret := randomID(16)
	err := h.Update(email, func(s *State) error {
		s.Feed = &FeedToken{Digest: digestOf(secret), CreatedAt: time.Now().UTC()}
		return nil
	})
	if err != nil {
		return "", err
	}
	return Key(email) + "-" + secret, nil
}

// RevokeFeedToken turns the subscription link off.
func (h *Hub) RevokeFeedToken(email string) error {
	return h.Update(email, func(s *State) error { s.Feed = nil; return nil })
}

// ResolveFeed finds whose calendar a subscription token opens and returns their Drive account name.
func (h *Hub) ResolveFeed(token, ip string) (string, error) {
	if h.throttled("feed|"+ip, false) {
		return "", errTooMany
	}
	key, secret, ok := strings.Cut(token, "-")
	if !ok || len(key) != 20 || len(secret) != 32 || !isHex(key) || !isHex(secret) {
		h.throttled("feed|"+ip, true)
		return "", errors.New("no such calendar")
	}
	st := h.loadKey(key)
	if st.Feed == nil || st.Email == "" || subtle.ConstantTimeCompare([]byte(st.Feed.Digest), []byte(digestOf(secret))) != 1 {
		h.throttled("feed|"+ip, true)
		return "", errors.New("no such calendar")
	}
	if st.Username != "" {
		return st.Username, nil
	}
	return st.Email, nil
}

func isHex(s string) bool {
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// Feed renders events as one subscribable calendar.
func Feed(name string, events []caldav.Event) string {
	parts := make([]string, 0, len(events))
	for _, e := range events {
		parts = append(parts, e.VEvent())
	}
	return caldav.Wrap(name, parts...)
}
