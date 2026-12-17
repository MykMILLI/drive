package fbhttp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/spf13/afero"
	"github.com/tomasen/realip"

	"github.com/filebrowser/filebrowser/v2/caldav"
	"github.com/filebrowser/filebrowser/v2/connect"
)

// Connecting other apps to Drive:
//
//	/dav/       the person's files as a WebDAV drive (see webdav.go)
//	/caldav/    their calendars for phone and desktop calendar apps
//	/cal/<t>.ics  a private read-only subscription of meetings and project dates
//
// Apps sign in with an app password made in Settings (never the Drive sign-in itself), so a
// password typed into a phone can be revoked on its own. The engine lives in package connect.

var davTransport = &http.Transport{
	DialContext:         (&net.Dialer{Timeout: 8 * time.Second, Control: publicOnly}).DialContext,
	TLSHandshakeTimeout: 8 * time.Second,
	MaxIdleConns:        4,
}

// connectHub keeps app passwords, the subscription token, calendar-app events and linked accounts.
var connectHub = connect.New(calDir, caldav.NewHTTPClient(davTransport, 25*time.Second))

var hostRe = regexp.MustCompile(`^[A-Za-z0-9.\-:\[\]]{1,255}$`)

// publicBase is the address people reach Drive at, taken from the request.
func publicBase(r *http.Request, baseURL string) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	} else if p := r.Header.Get("X-Forwarded-Proto"); p == "https" || p == "http" {
		scheme = p
	}
	host := r.Host
	if f, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Host"), ","); hostRe.MatchString(strings.TrimSpace(f)) {
		host = strings.TrimSpace(f)
	}
	return scheme + "://" + host + strings.TrimRight(baseURL, "/")
}

// davSignIn checks the app password sent with Basic authentication and loads the account.
// It returns 0 when the person is signed in.
func davSignIn(w http.ResponseWriter, r *http.Request, d *data, scope string) int {
	w.Header().Set("WWW-Authenticate", `Basic realm="Drive", charset="UTF-8"`)
	username, secret, ok := r.BasicAuth()
	if !ok || username == "" || len(username) > 200 || len(secret) > 100 {
		return http.StatusUnauthorized
	}
	email := strings.ToLower(strings.TrimSpace(username))
	good, err := connectHub.Authenticate(email, secret, scope, realip.FromRequest(r))
	if err != nil {
		return http.StatusTooManyRequests
	}
	if !good {
		return http.StatusUnauthorized
	}
	user, err := d.store.Users.Get(d.server.Root, d.server.FollowExternalSymlinks, connectHub.Username(email))
	if err != nil {
		return http.StatusUnauthorized
	}
	d.user = user
	return 0
}

// ------------------------------------------------------------------ meetings and project dates

type projectDates struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Parents []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Target string `json:"target"`
		Tasks  []struct {
			ID   string `json:"id"`
			Text string `json:"text"`
			Date string `json:"date"`
			St   string `json:"st"`
		} `json:"tasks"`
	} `json:"parents"`
}

func dayEvent(uid, summary, date, url string) (caldav.Event, bool) {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return caldav.Event{}, false
	}
	return caldav.Event{UID: uid, Summary: summary, Start: t, End: t.AddDate(0, 0, 1), AllDay: true, URL: url}, true
}

// projectDateEvents lists dated project items as all-day events.
func projectDateEvents(d *data, base string) []caldav.Event {
	var out []caldav.Event
	entries, err := afero.ReadDir(d.user.Fs, projectsDir)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		if !e.IsDir() || !projectSlugRe.MatchString(e.Name()) || len(out) >= 1500 {
			continue
		}
		raw, _, err := readProject(d, e.Name())
		if err != nil {
			continue
		}
		var p projectDates
		if json.Unmarshal(raw, &p) != nil {
			continue
		}
		link := base + "/projects/" + e.Name()
		for _, par := range p.Parents {
			open := len(par.Tasks) == 0
			for _, t := range par.Tasks {
				if t.St != "done" {
					open = true
				}
				if t.St == "done" {
					continue
				}
				if ev, ok := dayEvent("task-"+e.Name()+"-"+par.ID+"-"+t.ID+"@drive", "☐ "+t.Text+" ("+p.Name+")", t.Date, link); ok {
					out = append(out, ev)
				}
			}
			if open {
				if ev, ok := dayEvent("goal-"+e.Name()+"-"+par.ID+"@drive", "📌 "+par.Name+" — "+p.Name, par.Target, link); ok {
					out = append(out, ev)
				}
			}
		}
	}
	return out
}

// meetingEvents is what the read-only calendar and the subscription link show: the person's
// video meetings (a few months back, a year ahead) and their project dates.
func meetingEvents(d *data, email, base string) []caldav.Event {
	now := time.Now()
	var out []caldav.Event
	for _, c := range calls.callsFor(email, now.AddDate(0, 0, -90), now.AddDate(0, 0, 400)) {
		if c.Instant {
			continue
		}
		out = append(out, caldav.Event{
			UID: "call-" + c.ID + "@drive", Summary: "🎥 " + c.Title, Start: c.Start, End: c.End,
			URL: base + "/meetings/" + c.ID, Stamp: c.CreatedAt,
		})
	}
	return append(out, projectDateEvents(d, base)...)
}

// ------------------------------------------------------------------ the servers

// caldavHandler answers calendar apps at /caldav.
var caldavHandler = func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	if s := davSignIn(w, r, d, connect.ScopeCalendar); s != 0 {
		return s, nil
	}
	email := strings.ToLower(d.user.Username)
	base := publicBase(r, d.server.BaseURL)
	h := &caldav.Handler{
		Prefix:      "/caldav",
		Backend:     connectHub.Backend(email, func() []caldav.Event { return meetingEvents(d, email, base) }),
		DisplayName: "Drive (" + email + ")",
	}
	h.ServeHTTP(w, r)
	return 0, nil
}

// calFeedHandler serves the private subscription link. The link itself is the password.
var calFeedHandler = func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	username, err := connectHub.ResolveFeed(mux.Vars(r)["token"], realip.FromRequest(r))
	if err != nil {
		if errors.Is(err, connect.ErrTooMany()) {
			return http.StatusTooManyRequests, nil
		}
		return http.StatusNotFound, nil
	}
	user, err := d.store.Users.Get(d.server.Root, d.server.FollowExternalSymlinks, username)
	if err != nil {
		return http.StatusNotFound, nil
	}
	d.user = user
	body := connect.Feed("Drive", meetingEvents(d, strings.ToLower(user.Username), publicBase(r, d.server.BaseURL)))
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Cache-Control", "private, max-age=300")
	_, _ = io.WriteString(w, body)
	return 0, nil
}

// ------------------------------------------------------------------ the Drive calendar

// ownCalendarEvents are events calendar apps saved into the Drive calendar.
func ownCalendarEvents(email string, from, to time.Time) []CalEvent {
	var out []CalEvent
	for _, ics := range connectHub.OwnICS(email) {
		for _, e := range parseICS(ics) {
			out = append(out, e.toEvents(from, to, "own", "#0b6bcb")...)
		}
	}
	return out
}

// linkedAccountEvents are events from other CalDAV accounts the person connected.
func linkedAccountEvents(ctx context.Context, d *data, email string, from, to time.Time) ([]CalEvent, []string) {
	var out []CalEvent
	var notes []string
	for _, acc := range connectHub.Load(email).Accounts {
		batches, err := connectHub.AccountEvents(ctx, d.settings.Key, acc, from, to)
		if err != nil {
			notes = append(notes, acc.Name+" couldn't be fully loaded: "+err.Error())
		}
		for _, b := range batches {
			for _, ics := range b.ICS {
				for _, e := range parseICS(ics) {
					out = append(out, e.toEvents(from, to, "dav:"+acc.ID, b.Color)...)
				}
			}
		}
	}
	return out, notes
}

// ------------------------------------------------------------------ settings screen API

type passwordView struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Scope     string    `json:"scope"`
	CreatedAt time.Time `json:"createdAt"`
	LastUsed  time.Time `json:"lastUsed,omitempty"`
}

type accountView struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	URL       string   `json:"url"`
	Username  string   `json:"username"`
	Color     string   `json:"color"`
	Calendars []string `json:"calendars"`
}

func viewPassword(p connect.Password) passwordView {
	return passwordView{ID: p.ID, Name: p.Name, Scope: p.Scope, CreatedAt: p.CreatedAt, LastUsed: p.LastUsed}
}

func viewAccount(a connect.Account) accountView {
	v := accountView{ID: a.ID, Name: a.Name, URL: a.URL, Username: a.Username, Color: a.Color, Calendars: []string{}}
	for _, c := range a.Calendars {
		v.Calendars = append(v.Calendars, c.Name)
	}
	return v
}

func connectSnapshot(r *http.Request, d *data) map[string]any {
	st := connectHub.Load(strings.ToLower(d.user.Username))
	base := publicBase(r, d.server.BaseURL)
	pw := []passwordView{}
	for _, p := range st.Passwords {
		pw = append(pw, viewPassword(p))
	}
	acc := []accountView{}
	for _, a := range st.Accounts {
		acc = append(acc, viewAccount(a))
	}
	out := map[string]any{
		"username":  d.user.Username,
		"webdav":    base + "/dav/",
		"caldav":    base + "/caldav/",
		"passwords": pw,
		"accounts":  acc,
		"feed":      nil,
	}
	if st.Feed != nil {
		out["feed"] = map[string]any{"createdAt": st.Feed.CreatedAt}
	}
	return out
}

func decodeSmall(w http.ResponseWriter, r *http.Request, v any) bool {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(v) == nil
}

var connectGetHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	w.Header().Set("Cache-Control", "no-store")
	return renderJSON(w, r, connectSnapshot(r, d))
})

var connectPasswordCreateHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	w.Header().Set("Cache-Control", "no-store")
	var in struct {
		Name  string `json:"name"`
		Scope string `json:"scope"`
	}
	if !decodeSmall(w, r, &in) {
		return http.StatusBadRequest, nil
	}
	email := strings.ToLower(d.user.Username)
	if err := connectHub.Remember(email, d.user.Username); err != nil {
		return http.StatusInternalServerError, err
	}
	secret, p, err := connectHub.NewPassword(email, in.Name, in.Scope)
	if err != nil {
		return renderJSON(w, r, map[string]string{"error": err.Error()})
	}
	// The secret is shown once; only a digest of it is kept.
	return renderJSON(w, r, map[string]any{"secret": secret, "password": viewPassword(p)})
})

var connectPasswordDeleteHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	found, err := connectHub.RevokePassword(strings.ToLower(d.user.Username), mux.Vars(r)["id"])
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if !found {
		return http.StatusNotFound, nil
	}
	return http.StatusNoContent, nil
})

var connectFeedCreateHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	w.Header().Set("Cache-Control", "no-store")
	email := strings.ToLower(d.user.Username)
	if err := connectHub.Remember(email, d.user.Username); err != nil {
		return http.StatusInternalServerError, err
	}
	token, err := connectHub.NewFeedToken(email)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	link := publicBase(r, d.server.BaseURL) + "/cal/" + token + ".ics"
	web := link
	if i := strings.Index(link, "://"); i >= 0 {
		web = "webcal" + link[i:]
	}
	return renderJSON(w, r, map[string]string{"url": link, "webcal": web})
})

var connectFeedDeleteHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	if err := connectHub.RevokeFeedToken(strings.ToLower(d.user.Username)); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusNoContent, nil
})

var connectAccountCreateHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	var in struct {
		Name     string `json:"name"`
		URL      string `json:"url"`
		Username string `json:"username"`
		Password string `json:"password"`
		Color    string `json:"color"`
	}
	if !decodeSmall(w, r, &in) {
		return http.StatusBadRequest, nil
	}
	acc, err := connectHub.AddAccount(r.Context(), strings.ToLower(d.user.Username), d.settings.Key, in.Name, in.URL, in.Username, in.Password, in.Color)
	if err != nil {
		return renderJSON(w, r, map[string]string{"error": err.Error()})
	}
	return renderJSON(w, r, map[string]any{"account": viewAccount(acc)})
})

var connectAccountDeleteHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	found, err := connectHub.RemoveAccount(strings.ToLower(d.user.Username), mux.Vars(r)["id"])
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if !found {
		return http.StatusNotFound, nil
	}
	return http.StatusNoContent, nil
})
