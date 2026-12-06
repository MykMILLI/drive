package fbhttp

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"

	"github.com/filebrowser/filebrowser/v2/settings"
)

// Video meetings in Drive: a self-hosted Jitsi (meet.millitop.net) that only lets people in with a
// short-lived token Drive signs for one room. There are no open rooms: every person joins through
// Drive (as the host or an invited person), or through an expiring guest link the host creates.
// Meetings are small JSON records kept in /config/calls so they survive Drive's updates.

// Call is one video meeting (instant or scheduled).
type Call struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Host      string    `json:"host"`
	Invitees  []string  `json:"invitees"`
	Room      string    `json:"room"`
	Start     time.Time `json:"start"`
	End       time.Time `json:"end"`
	Instant   bool      `json:"instant"`
	Notes     string    `json:"notes,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type callStore struct {
	mu  sync.Mutex
	dir string
}

func newCallStore() *callStore {
	dir := strings.TrimSpace(os.Getenv("DRIVE_CALLS_DIR"))
	if dir == "" {
		dir = "/config/calls"
	}
	return &callStore{dir: dir}
}

var calls = newCallStore()

func (s *callStore) path(id string) string { return filepath.Join(s.dir, id+".json") }

func validCallID(id string) bool {
	if len(id) != 24 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func (s *callStore) save(c *Call) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.dir, 0o750); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path(c.ID) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o640); err != nil {
		return err
	}
	return os.Rename(tmp, s.path(c.ID))
}

func (s *callStore) get(id string) (*Call, error) {
	if !validCallID(id) {
		return nil, os.ErrNotExist
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := os.ReadFile(s.path(id))
	if err != nil {
		return nil, err
	}
	var c Call
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *callStore) remove(id string) error {
	if !validCallID(id) {
		return os.ErrNotExist
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.Remove(s.path(id))
}

func (s *callStore) all() []*Call {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil
	}
	var out []*Call
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(s.dir, e.Name()))
		if err != nil {
			continue
		}
		var c Call
		if json.Unmarshal(b, &c) == nil && validCallID(c.ID) {
			out = append(out, &c)
		}
	}
	return out
}

// callsFor are the meetings a person hosts or is invited to (the last day to the next 90 days).
func (s *callStore) callsFor(email string, from, to time.Time) []*Call {
	var out []*Call
	for _, c := range s.all() {
		if !c.involves(email) || c.End.Before(from) || c.Start.After(to) {
			continue
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out
}

func (c *Call) involves(email string) bool {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return false
	}
	if strings.EqualFold(c.Host, email) {
		return true
	}
	for _, i := range c.Invitees {
		if strings.EqualFold(i, email) {
			return true
		}
	}
	return false
}

func randomToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// randomRoom is a long random room name (128 bits), so a room can only be found if it was shared.
func randomRoom() string {
	return "mm" + randomToken(16)
}

// ------------------------------------------------------------------ Jitsi tokens

func callSetting(env, file string) string {
	if v := strings.TrimSpace(os.Getenv(env)); v != "" {
		return v
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func jitsiConfig() (base, secret string) {
	base = strings.TrimRight(callSetting("DRIVE_JITSI_URL", "/config/mavae/jitsi_url"), "/")
	secret = callSetting("DRIVE_JITSI_SECRET", "/config/mavae/jitsi_jwt_secret")
	return base, secret
}

// joinURL is the address that opens the meeting in Jitsi for one person: a token for this room
// only, valid for the meeting's length plus a margin.
func joinURL(c *Call, name, email string, moderator bool, now time.Time) (string, error) {
	base, secret := jitsiConfig()
	if base == "" || secret == "" {
		return "", errors.New("video meetings aren't set up yet")
	}
	exp := c.End.Add(2 * time.Hour)
	if limit := now.Add(12 * time.Hour); exp.After(limit) {
		exp = limit
	}
	if !exp.After(now) {
		return "", errors.New("this meeting has ended")
	}
	affiliation := "member"
	if moderator {
		affiliation = "owner"
	}
	claims := jwt.MapClaims{
		"iss": "millitop-drive", "aud": "millitop-meet", "sub": "meet.jitsi", "room": c.Room,
		"nbf": now.Add(-time.Minute).Unix(), "exp": exp.Unix(),
		"moderator": moderator,
		"context": map[string]any{
			"user": map[string]any{"name": name, "email": email, "id": strings.ToLower(email), "moderator": moderator, "affiliation": affiliation},
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	return base + "/" + c.Room + "?jwt=" + signed, nil
}

// onThisHost keeps a meeting served by Drive's own /jitsi/ route on whichever Drive address the
// person is using (files.millitop.net and drive.millitop.net both work), so they stay on one site.
func onThisHost(raw string, r *http.Request) string {
	u, err := url.Parse(raw)
	if err != nil || r.Host == "" || !strings.HasPrefix(u.Path, "/jitsi/") {
		return raw
	}
	u.Host = r.Host
	return u.String()
}

// ------------------------------------------------------------------ guest links

type guestClaims struct {
	Call string `json:"c"`
	Exp  int64  `json:"e"`
}

func guestSign(key []byte, c guestClaims) string {
	body, _ := json.Marshal(c)
	mac := hmac.New(sha256.New, append([]byte("guest|"), key...))
	mac.Write(body)
	return base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func guestVerify(key []byte, token string, now time.Time) (guestClaims, error) {
	var c guestClaims
	body64, sig64, ok := strings.Cut(token, ".")
	if !ok {
		return c, errors.New("bad link")
	}
	body, err1 := base64.RawURLEncoding.DecodeString(body64)
	sig, err2 := base64.RawURLEncoding.DecodeString(sig64)
	if err1 != nil || err2 != nil {
		return c, errors.New("bad link")
	}
	mac := hmac.New(sha256.New, append([]byte("guest|"), key...))
	mac.Write(body)
	if !hmac.Equal(sig, mac.Sum(nil)) || json.Unmarshal(body, &c) != nil {
		return c, errors.New("bad link")
	}
	if now.Unix() > c.Exp {
		return c, errors.New("this invite has expired")
	}
	return c, nil
}

// ------------------------------------------------------------------ handlers

type callIn struct {
	Title    string   `json:"title"`
	Start    string   `json:"start"`
	End      string   `json:"end"`
	Minutes  int      `json:"minutes"`
	Invitees []string `json:"invitees"`
	Instant  bool     `json:"instant"`
	Notes    string   `json:"notes"`
}

func cleanEmails(in []string, host string) []string {
	seen := map[string]bool{strings.ToLower(host): true}
	var out []string
	for _, raw := range in {
		a, err := mail.ParseAddress(strings.TrimSpace(raw))
		if err != nil {
			continue
		}
		e := strings.ToLower(a.Address)
		if !seen[e] && len(e) <= 254 {
			seen[e] = true
			out = append(out, e)
		}
		if len(out) >= 100 {
			break
		}
	}
	return out
}

func callJSON(c *Call, who string) map[string]any {
	return map[string]any{
		"id": c.ID, "title": c.Title, "host": c.Host, "invitees": c.Invitees, "start": c.Start, "end": c.End,
		"instant": c.Instant, "notes": c.Notes, "isHost": strings.EqualFold(c.Host, who),
	}
}

var callsListHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	now := time.Now()
	list := calls.callsFor(d.user.Username, now.Add(-24*time.Hour), now.Add(90*24*time.Hour))
	out := make([]map[string]any, 0, len(list))
	for _, c := range list {
		out = append(out, callJSON(c, d.user.Username))
	}
	return renderJSON(w, r, out)
})

var callsCreateHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	var in callIn
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		return http.StatusBadRequest, nil
	}
	host := strings.ToLower(d.user.Username)
	if !strings.Contains(host, "@") {
		return http.StatusForbidden, nil
	}
	now := time.Now().UTC().Truncate(time.Second)
	c := &Call{
		ID: randomToken(12), Title: strings.TrimSpace(in.Title), Host: host, Invitees: cleanEmails(in.Invitees, host),
		Room: randomRoom(), Instant: in.Instant, CreatedAt: now, Notes: strings.TrimSpace(in.Notes),
	}
	if len(c.Title) > 160 {
		c.Title = c.Title[:160]
	}
	if len(c.Notes) > 4000 {
		c.Notes = c.Notes[:4000]
	}
	if c.Title == "" {
		c.Title = "Meeting"
	}
	minutes := in.Minutes
	if minutes <= 0 || minutes > 12*60 {
		minutes = 60
	}
	if in.Instant {
		c.Start = now
		c.End = now.Add(time.Duration(minutes) * time.Minute)
	} else {
		start, err := time.Parse(time.RFC3339, in.Start)
		if err != nil {
			return http.StatusBadRequest, nil
		}
		c.Start = start.UTC()
		c.End = c.Start.Add(time.Duration(minutes) * time.Minute)
		if in.End != "" {
			if end, err := time.Parse(time.RFC3339, in.End); err == nil && end.After(c.Start) && end.Sub(c.Start) <= 12*time.Hour {
				c.End = end.UTC()
			}
		}
	}
	if err := calls.save(c); err != nil {
		return http.StatusInternalServerError, err
	}
	// Scheduled meetings also go on the host's Home Hub calendar (invited people who have Home Hub
	// get it too), with the address that opens Drive's Meetings page. Failing quietly is fine:
	// Drive's own calendar always shows it.
	if !c.Instant {
		go addToHubCalendar(c, d.settings)
	}
	return renderJSON(w, r, callJSON(c, host))
})

var callsDeleteHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	c, err := calls.get(mux.Vars(r)["id"])
	if err != nil || !c.involves(d.user.Username) {
		return http.StatusNotFound, nil
	}
	if !strings.EqualFold(c.Host, d.user.Username) {
		return http.StatusForbidden, nil
	}
	if err := calls.remove(c.ID); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusNoContent, nil
})

// callsJoinHandler gives the person their token-bearing address (the host is the moderator).
var callsJoinHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	c, err := calls.get(mux.Vars(r)["id"])
	if err != nil || !c.involves(d.user.Username) {
		return http.StatusNotFound, nil
	}
	now := time.Now()
	// People can join a little before the start (the host to set up, others to wait in the lobby).
	if now.Before(c.Start.Add(-15 * time.Minute)) {
		return renderJSON(w, r, map[string]any{"error": "This meeting hasn't started yet. You can join 15 minutes before.", "start": c.Start})
	}
	name := d.user.Username
	if at := strings.Index(name, "@"); at > 0 {
		name = name[:at]
	}
	u, err := joinURL(c, name, d.user.Username, strings.EqualFold(c.Host, d.user.Username), now)
	if err != nil {
		return renderJSON(w, r, map[string]any{"error": err.Error()})
	}
	return renderJSON(w, r, map[string]any{"url": onThisHost(u, r)})
})

// callsGuestLinkHandler (host only) makes an expiring address anyone can open to ask to join.
var callsGuestLinkHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	c, err := calls.get(mux.Vars(r)["id"])
	if err != nil || !strings.EqualFold(c.Host, d.user.Username) {
		return http.StatusNotFound, nil
	}
	exp := c.End.Add(time.Hour)
	if max := time.Now().Add(7 * 24 * time.Hour); exp.After(max) {
		exp = max
	}
	token := guestSign(d.settings.Key, guestClaims{Call: c.ID, Exp: exp.Unix()})
	return renderJSON(w, r, map[string]any{"path": "/meet/" + token, "expires": exp})
})

// callsGuestPublic is open to anyone with the link (no Drive account): they give a name and are
// sent to the meeting as a guest.
func callsGuestPublic(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	guestJoin(w, r, d.settings)
	return 0, nil
}

func guestJoin(w http.ResponseWriter, r *http.Request, s *settings.Settings) {
	token := mux.Vars(r)["token"]
	claims, err := guestVerify(s.Key, token, time.Now())
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		w.WriteHeader(http.StatusGone)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	c, err := calls.get(claims.Call)
	if err != nil {
		w.WriteHeader(http.StatusGone)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "This meeting was cancelled."})
		return
	}
	if r.Method == http.MethodGet {
		_ = json.NewEncoder(w).Encode(map[string]any{"title": c.Title, "start": c.Start, "host": strings.SplitN(c.Host, "@", 2)[0]})
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in)
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 60 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Please type your name."})
		return
	}
	now := time.Now()
	if now.Before(c.Start.Add(-15 * time.Minute)) {
		w.WriteHeader(http.StatusTooEarly)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "This meeting hasn't started yet. Come back closer to the start.", "start": c.Start})
		return
	}
	// Guests have no email: they're identified by the invite and the name they give.
	u, err := joinURL(c, name+" (guest)", "", false, now)
	if err != nil {
		w.WriteHeader(http.StatusGone)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"url": onThisHost(u, r)})
}

// addToHubCalendar puts a scheduled meeting on Home Hub's calendar through MILLITOP.
func addToHubCalendar(c *Call, _ *settings.Settings) {
	base, key := studyConfig()
	if key == "" {
		return
	}
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		loc = time.UTC
	}
	start, end := c.Start.In(loc), c.End.In(loc)
	body, _ := json.Marshal(map[string]any{
		"email": c.Host, "title": c.Title, "start_date": start.Format("2006-01-02"), "start_time": start.Format("15:04"),
		"end_time": end.Format("15:04"), "invitees": c.Invitees, "notes": c.Notes,
		"link": strings.TrimRight(callSetting("DRIVE_PUBLIC_URL", "/config/mavae/drive_url"), "/") + "/meetings",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/drive/calendar/hub/create", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-drive-key", key)
	if resp, err := studyClient.Do(req); err == nil {
		resp.Body.Close()
	}
}
