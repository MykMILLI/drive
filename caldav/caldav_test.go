package caldav

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

type memBackend struct {
	mu   sync.Mutex
	cals []Calendar
	objs map[string]map[string]Object
}

func newMem() *memBackend {
	return &memBackend{
		cals: []Calendar{{ID: "events", Name: "Drive", Color: "#0b6bcb"}, {ID: "meetings", Name: "Meetings", ReadOnly: true}},
		objs: map[string]map[string]Object{"events": {}, "meetings": {}},
	}
}

func etagOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return `"` + hex.EncodeToString(h[:8]) + `"`
}

func (m *memBackend) Calendars() []Calendar { return m.cals }
func (m *memBackend) CTag(id string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var names []string
	for n, o := range m.objs[id] {
		names = append(names, n+o.ETag)
	}
	sort.Strings(names)
	return etagOf(strings.Join(names, ","))
}
func (m *memBackend) Objects(id string) ([]Object, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Object
	for _, o := range m.objs[id] {
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
func (m *memBackend) Object(id, name string) (*Object, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.objs[id][name]
	if !ok {
		return nil, ErrNotFound
	}
	return &o, nil
}
func (m *memBackend) Put(id, name, data string) (*Object, bool, error) {
	info, err := Parse(data)
	if err != nil {
		return nil, false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	_, existed := m.objs[id][name]
	o := Object{Name: name, ETag: etagOf(data), Data: data, Start: info.Start, End: info.End, Recurring: info.Recurring}
	m.objs[id][name] = o
	return &o, !existed, nil
}
func (m *memBackend) Delete(id, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.objs[id], name)
	return nil
}

func do(t *testing.T, srv *httptest.Server, method, path, body string, hdr map[string]string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, string(b)
}

const sampleEvent = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Phone//EN\r\nBEGIN:VEVENT\r\nUID:abc-1\r\nDTSTAMP:20261201T000000Z\r\nDTSTART;TZID=America/New_York:20261218T090000\r\nDTEND;TZID=America/New_York:20261218T100000\r\nSUMMARY:Dentist\\, cleaning\r\nBEGIN:VALARM\r\nACTION:DISPLAY\r\nTRIGGER:-PT15M\r\nDESCRIPTION:x\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"

func TestServerFlow(t *testing.T) {
	mem := newMem()
	h := &Handler{Prefix: "/caldav", Backend: mem, DisplayName: "Drive (me@x.com)"}
	srv := httptest.NewServer(h)
	defer srv.Close()

	resp, _ := do(t, srv, "OPTIONS", "/caldav/", "", nil)
	if !strings.Contains(resp.Header.Get("DAV"), "calendar-access") {
		t.Fatalf("DAV header: %q", resp.Header.Get("DAV"))
	}

	// discovery: root -> principal -> home -> calendars
	_, body := do(t, srv, "PROPFIND", "/caldav/", `<propfind xmlns="DAV:"><prop><current-user-principal/></prop></propfind>`, map[string]string{"Depth": "0"})
	if !strings.Contains(body, "/caldav/me/") {
		t.Fatalf("root: %s", body)
	}
	_, body = do(t, srv, "PROPFIND", "/caldav/me/", `<propfind xmlns="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav"><prop><c:calendar-home-set/><displayname/></prop></propfind>`, map[string]string{"Depth": "0"})
	if !strings.Contains(body, "/caldav/me/calendars/") || !strings.Contains(body, "Drive (me@x.com)") {
		t.Fatalf("principal: %s", body)
	}
	resp, body = do(t, srv, "PROPFIND", "/caldav/me/calendars/", `<propfind xmlns="DAV:" xmlns:cs="http://calendarserver.org/ns/"><prop><resourcetype/><displayname/><cs:getctag/><current-user-privilege-set/></prop></propfind>`, map[string]string{"Depth": "1"})
	if resp.StatusCode != 207 || !strings.Contains(body, "/caldav/me/calendars/events/") || !strings.Contains(body, "/caldav/me/calendars/meetings/") || !strings.Contains(body, "<C:calendar/>") {
		t.Fatalf("home: %d %s", resp.StatusCode, body)
	}

	// create
	resp, _ = do(t, srv, "PUT", "/caldav/me/calendars/events/abc-1.ics", sampleEvent, map[string]string{"If-None-Match": "*", "Content-Type": "text/calendar"})
	if resp.StatusCode != 201 || resp.Header.Get("ETag") == "" {
		t.Fatalf("create: %d", resp.StatusCode)
	}
	etag := resp.Header.Get("ETag")
	resp, _ = do(t, srv, "PUT", "/caldav/me/calendars/events/abc-1.ics", sampleEvent, map[string]string{"If-None-Match": "*"})
	if resp.StatusCode != 412 {
		t.Fatalf("duplicate create should be 412, got %d", resp.StatusCode)
	}
	resp, _ = do(t, srv, "PUT", "/caldav/me/calendars/events/abc-1.ics", strings.Replace(sampleEvent, "Dentist", "Dentist 2", 1), map[string]string{"If-Match": `"stale"`})
	if resp.StatusCode != 412 {
		t.Fatalf("stale update should be 412, got %d", resp.StatusCode)
	}
	resp, _ = do(t, srv, "PUT", "/caldav/me/calendars/events/abc-1.ics", strings.Replace(sampleEvent, "Dentist", "Dentist 2", 1), map[string]string{"If-Match": etag})
	if resp.StatusCode != 204 {
		t.Fatalf("update: %d", resp.StatusCode)
	}

	// refuse: read-only calendar, junk, tasks, odd names
	resp, _ = do(t, srv, "PUT", "/caldav/me/calendars/meetings/x.ics", sampleEvent, nil)
	if resp.StatusCode != 403 {
		t.Fatalf("read-only put: %d", resp.StatusCode)
	}
	resp, _ = do(t, srv, "PUT", "/caldav/me/calendars/events/junk.ics", "hello", nil)
	if resp.StatusCode != 403 {
		t.Fatalf("junk put: %d", resp.StatusCode)
	}
	resp, _ = do(t, srv, "PUT", "/caldav/me/calendars/events/todo.ics", "BEGIN:VCALENDAR\r\nBEGIN:VTODO\r\nUID:1\r\nEND:VTODO\r\nEND:VCALENDAR\r\n", nil)
	if resp.StatusCode != 403 {
		t.Fatalf("todo put: %d", resp.StatusCode)
	}
	resp, _ = do(t, srv, "PUT", "/caldav/me/calendars/events/..%2Fescape.ics", sampleEvent, nil)
	if resp.StatusCode == 201 || resp.StatusCode == 204 {
		t.Fatalf("path escape accepted: %d", resp.StatusCode)
	}
	resp, _ = do(t, srv, "PUT", "/caldav/me/calendars/events/big.ics", strings.Repeat("A", 2<<20), nil)
	if resp.StatusCode != 413 {
		t.Fatalf("big put: %d", resp.StatusCode)
	}

	// read back
	resp, body = do(t, srv, "GET", "/caldav/me/calendars/events/abc-1.ics", "", nil)
	if resp.StatusCode != 200 || !strings.Contains(body, "Dentist 2") || !strings.Contains(body, "VALARM") {
		t.Fatalf("get: %d %s", resp.StatusCode, body)
	}

	// list with etags (depth 1)
	_, body = do(t, srv, "PROPFIND", "/caldav/me/calendars/events/", `<propfind xmlns="DAV:"><prop><getetag/><getcontenttype/></prop></propfind>`, map[string]string{"Depth": "1"})
	if !strings.Contains(body, "abc-1.ics") || !strings.Contains(body, "<D:getetag>") {
		t.Fatalf("list: %s", body)
	}

	// time-range query: in range, then out of range
	q := func(start, end string) string {
		_, b := do(t, srv, "REPORT", "/caldav/me/calendars/events/", `<c:calendar-query xmlns:c="urn:ietf:params:xml:ns:caldav" xmlns:d="DAV:"><d:prop><d:getetag/><c:calendar-data/></d:prop><c:filter><c:comp-filter name="VCALENDAR"><c:comp-filter name="VEVENT"><c:time-range start="`+start+`" end="`+end+`"/></c:comp-filter></c:comp-filter></c:filter></c:calendar-query>`, map[string]string{"Depth": "1"})
		return b
	}
	if b := q("20261201T000000Z", "20270101T000000Z"); !strings.Contains(b, "abc-1.ics") || !strings.Contains(b, "Dentist 2") {
		t.Fatalf("query in range: %s", b)
	}
	if b := q("20270201T000000Z", "20270301T000000Z"); strings.Contains(b, "abc-1.ics") {
		t.Fatalf("query out of range returned the event: %s", b)
	}

	// multiget, including a missing one
	_, body = do(t, srv, "REPORT", "/caldav/me/calendars/events/", `<c:calendar-multiget xmlns:c="urn:ietf:params:xml:ns:caldav" xmlns:d="DAV:"><d:prop><d:getetag/><c:calendar-data/></d:prop><d:href>/caldav/me/calendars/events/abc-1.ics</d:href><d:href>/caldav/me/calendars/events/nope.ics</d:href></c:calendar-multiget>`, nil)
	if !strings.Contains(body, "Dentist 2") || !strings.Contains(body, "404 Not Found") {
		t.Fatalf("multiget: %s", body)
	}

	// a task query returns nothing, not an error
	resp, body = do(t, srv, "REPORT", "/caldav/me/calendars/events/", `<c:calendar-query xmlns:c="urn:ietf:params:xml:ns:caldav" xmlns:d="DAV:"><d:prop><d:getetag/></d:prop><c:filter><c:comp-filter name="VCALENDAR"><c:comp-filter name="VTODO"/></c:comp-filter></c:filter></c:calendar-query>`, nil)
	if resp.StatusCode != 207 || strings.Contains(body, "abc-1") {
		t.Fatalf("todo query: %d %s", resp.StatusCode, body)
	}

	// ctag changes with content
	c1 := mem.CTag("events")
	do(t, srv, "DELETE", "/caldav/me/calendars/events/abc-1.ics", "", nil)
	if mem.CTag("events") == c1 {
		t.Fatal("ctag did not change after delete")
	}
	resp, _ = do(t, srv, "GET", "/caldav/me/calendars/events/abc-1.ics", "", nil)
	if resp.StatusCode != 404 {
		t.Fatalf("after delete: %d", resp.StatusCode)
	}

	// unknown paths and calendars
	resp, _ = do(t, srv, "PROPFIND", "/caldav/me/calendars/ghost/", "", nil)
	if resp.StatusCode != 404 {
		t.Fatalf("ghost calendar: %d", resp.StatusCode)
	}
	resp, _ = do(t, srv, "MKCALENDAR", "/caldav/me/calendars/new/", "", nil)
	if resp.StatusCode != 403 {
		t.Fatalf("mkcalendar: %d", resp.StatusCode)
	}
	resp, body = do(t, srv, "PROPPATCH", "/caldav/me/calendars/events/", `<propertyupdate xmlns="DAV:" xmlns:i="http://apple.com/ns/ical/"><set><prop><i:calendar-color>#ff0000</i:calendar-color></prop></set></propertyupdate>`, nil)
	if resp.StatusCode != 207 || !strings.Contains(body, "403 Forbidden") {
		t.Fatalf("proppatch: %d %s", resp.StatusCode, body)
	}
}

func TestParse(t *testing.T) {
	info, err := Parse(sampleEvent)
	if err != nil {
		t.Fatal(err)
	}
	if info.UID != "abc-1" || info.Summary != "Dentist, cleaning" {
		t.Fatalf("%+v", info)
	}
	ny, _ := time.LoadLocation("America/New_York")
	if !info.Start.Equal(time.Date(2026, 12, 18, 9, 0, 0, 0, ny)) || info.End.Sub(info.Start) != time.Hour {
		t.Fatalf("times %v %v", info.Start, info.End)
	}
	if info.Recurring {
		t.Fatal("not recurring")
	}
	rep, _ := Parse("BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:r\nDTSTART;VALUE=DATE:20261224\nRRULE:FREQ=YEARLY\nEND:VEVENT\nEND:VCALENDAR")
	if !rep.Recurring || rep.End.Sub(rep.Start) != 24*time.Hour {
		t.Fatalf("%+v", rep)
	}
	dur, _ := Parse("BEGIN:VCALENDAR\nBEGIN:VEVENT\nDTSTART:20261224T100000Z\nDURATION:PT90M\nEND:VEVENT\nEND:VCALENDAR")
	if dur.End.Sub(dur.Start) != 90*time.Minute {
		t.Fatalf("%+v", dur)
	}
	for _, bad := range []string{"", "nope", "BEGIN:VCALENDAR\nEND:VCALENDAR", "BEGIN:VCALENDAR\nBEGIN:VTODO\nEND:VTODO\nEND:VCALENDAR"} {
		if _, err := Parse(bad); err != ErrInvalid {
			t.Fatalf("%q should be invalid", bad)
		}
	}
}

func TestVEventRoundTrip(t *testing.T) {
	start := time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)
	long := strings.Repeat("é", 80)
	ev := Event{UID: "call-1@drive", Summary: "Plan; review, " + long, Location: "Room\nB", Start: start, End: start.Add(time.Hour), URL: "https://drive.example/meetings/1"}
	text := Wrap("Drive meetings", ev.VEvent(), Event{UID: "d", Summary: "Holiday", Start: time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC), AllDay: true}.VEvent())
	for _, line := range strings.Split(text, "\r\n") {
		if len(line) > 75 {
			t.Fatalf("line too long (%d): %q", len(line), line)
		}
	}
	if strings.Contains(text, "\n\n") || !strings.HasSuffix(text, "END:VCALENDAR\r\n") {
		t.Fatal("bad line endings")
	}
	info, err := Parse(text)
	if err != nil || info.UID != "call-1@drive" || !strings.HasPrefix(info.Summary, "Plan; review, é") {
		t.Fatalf("%v %+v", err, info)
	}
	if !info.Start.Equal(start) || info.End.Sub(info.Start) != time.Hour {
		t.Fatalf("times %v %v", info.Start, info.End)
	}
	if !strings.Contains(text, "DTSTART;VALUE=DATE:20261225") || !strings.Contains(text, "DTEND;VALUE=DATE:20261226") {
		t.Fatalf("all-day wrong:\n%s", text)
	}
}

// ------------------------------------------------------------------ client against a pretend server

func remote(t *testing.T, redirect bool) *httptest.Server {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if r.URL.Path == "/.well-known/caldav" && redirect {
			http.Redirect(w, r, "/dav/", http.StatusMovedPermanently)
			return
		}
		if !ok || user != "me" || pass != "app-pw" {
			w.WriteHeader(401)
			return
		}
		body, _ := io.ReadAll(r.Body)
		multi := func(s string) {
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(207)
			io.WriteString(w, `<?xml version="1.0"?><d:multistatus xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav" xmlns:a="http://apple.com/ns/ical/">`+s+`</d:multistatus>`)
		}
		switch {
		case r.Method == "PROPFIND" && (r.URL.Path == "/dav/" || r.URL.Path == "/"):
			multi(`<d:response><d:href>/dav/</d:href><d:propstat><d:prop><d:current-user-principal><d:href>/dav/principals/me/</d:href></d:current-user-principal></d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response>`)
		case r.Method == "PROPFIND" && r.URL.Path == "/dav/principals/me/":
			multi(`<d:response><d:href>/dav/principals/me/</d:href><d:propstat><d:prop><c:calendar-home-set><d:href>/dav/calendars/me/</d:href></c:calendar-home-set></d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response>`)
		case r.Method == "PROPFIND" && r.URL.Path == "/dav/calendars/me/":
			multi(`<d:response><d:href>/dav/calendars/me/</d:href><d:propstat><d:prop><d:resourcetype><d:collection/></d:resourcetype></d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response>
<d:response><d:href>/dav/calendars/me/work/</d:href><d:propstat><d:prop><d:displayname>Work</d:displayname><d:resourcetype><d:collection/><c:calendar/></d:resourcetype><a:calendar-color>#FF8800FF</a:calendar-color><c:supported-calendar-component-set><c:comp name="VEVENT"/></c:supported-calendar-component-set></d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response>
<d:response><d:href>/dav/calendars/me/tasks/</d:href><d:propstat><d:prop><d:displayname>Tasks</d:displayname><d:resourcetype><d:collection/><c:calendar/></d:resourcetype><c:supported-calendar-component-set><c:comp name="VTODO"/></c:supported-calendar-component-set></d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response>`)
		case r.Method == "REPORT" && r.URL.Path == "/dav/calendars/me/work/":
			if !strings.Contains(string(body), "20261201T000000Z") {
				w.WriteHeader(400)
				return
			}
			multi(`<d:response><d:href>/dav/calendars/me/work/1.ics</d:href><d:propstat><d:prop><d:getetag>"1"</d:getetag><c:calendar-data>` + strings.NewReplacer("&", "&amp;", "<", "&lt;").Replace(sampleEvent) + `</c:calendar-data></d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response>`)
		default:
			w.WriteHeader(404)
		}
	}))
	return srv
}

func TestClientDiscoverAndEvents(t *testing.T) {
	for _, redirect := range []bool{false, true} {
		srv := remote(t, redirect)
		c := &Client{HTTP: NewHTTPClient(http.DefaultTransport, 5*time.Second), Username: "me", Password: "app-pw", Insecure: true}
		addr := srv.URL + "/dav/"
		if redirect {
			addr = srv.URL // front door: needs /.well-known/caldav and a redirect that keeps PROPFIND
		}
		cals, err := c.Discover(context.Background(), addr)
		if err != nil {
			t.Fatalf("redirect=%v: %v", redirect, err)
		}
		if len(cals) != 1 || cals[0].Name != "Work" || cals[0].Color != "#ff8800" || !strings.HasSuffix(cals[0].URL, "/dav/calendars/me/work/") {
			t.Fatalf("redirect=%v: %+v", redirect, cals)
		}
		evs, err := c.Events(context.Background(), cals[0].URL, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
		if err != nil || len(evs) != 1 || !strings.Contains(evs[0], "Dentist") {
			t.Fatalf("redirect=%v: %v %v", redirect, err, evs)
		}
		bad := &Client{HTTP: c.HTTP, Username: "me", Password: "wrong", Insecure: true}
		if _, err := bad.Discover(context.Background(), addr); err == nil || !strings.Contains(err.Error(), "refused") {
			t.Fatalf("wrong password error: %v", err)
		}
		srv.Close()
	}
	if _, err := (&Client{HTTP: NewHTTPClient(http.DefaultTransport, time.Second)}).Discover(context.Background(), "ftp://x"); err == nil {
		t.Fatal("ftp accepted")
	}
}

func TestSignInNotSentToOtherSites(t *testing.T) {
	var leaked bool
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			leaked = true
		}
		w.WriteHeader(404)
	}))
	defer other.Close()
	// 127.0.0.1 and 127.0.0.1 are the same host, so use a different name for the second site.
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, strings.Replace(other.URL, "127.0.0.1", "localhost", 1)+"/x", http.StatusTemporaryRedirect)
	}))
	defer first.Close()
	c := &Client{HTTP: NewHTTPClient(http.DefaultTransport, 3*time.Second), Username: "me", Password: "secret", Insecure: true}
	_, _ = c.Discover(context.Background(), first.URL)
	if leaked {
		t.Fatal("credentials were sent to a different site")
	}
}

func TestPlainHTTPRefusedByDefault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("a request was sent over plain http")
	}))
	defer srv.Close()
	c := &Client{HTTP: NewHTTPClient(http.DefaultTransport, time.Second), Username: "me", Password: "pw"}
	if _, err := c.Discover(context.Background(), srv.URL); err == nil || !strings.Contains(err.Error(), "https") {
		t.Fatalf("err: %v", err)
	}
}
