package connect

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/filebrowser/filebrowser/v2/caldav"
)

func newHub(t *testing.T) *Hub {
	dir := t.TempDir()
	return New(func() string { return dir }, caldav.NewHTTPClient(http.DefaultTransport, 5*time.Second))
}

func TestAppPasswords(t *testing.T) {
	h := newHub(t)
	secret, p, err := h.NewPassword("Me@Example.com", "Phone", ScopeAll)
	if err != nil {
		t.Fatal(err)
	}
	if len(secret) != 23 || strings.Count(secret, "-") != 3 {
		t.Fatalf("secret shape: %q", secret)
	}
	// the secret must not be in the file
	raw, _ := os.ReadFile(filepath.Join(h.dir(), Key("me@example.com")+".conn.json"))
	if strings.Contains(string(raw), strings.ReplaceAll(secret, "-", "")) || strings.Contains(string(raw), secret) {
		t.Fatal("secret was stored in plain text")
	}
	info, _ := os.Stat(filepath.Join(h.dir(), Key("me@example.com")+".conn.json"))
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode %v", info.Mode().Perm())
	}
	for _, try := range []string{secret, strings.ToUpper(secret), strings.ReplaceAll(secret, "-", ""), " " + secret + " "} {
		if ok, _ := h.Authenticate("me@example.com", try, ScopeFiles, "1.1.1.1"); !ok {
			t.Fatalf("should accept %q", try)
		}
	}
	if ok, _ := h.Authenticate("other@example.com", secret, ScopeFiles, "1.1.1.1"); ok {
		t.Fatal("another account accepted this password")
	}
	if ok, _ := h.Authenticate("me@example.com", "aaaaa-bbbbb-ccccc-ddddd", ScopeFiles, "9.9.9.9"); ok {
		t.Fatal("wrong password accepted")
	}
	if got := h.Load("me@example.com").Passwords[0].LastUsed; got.IsZero() {
		t.Fatal("last-used not recorded")
	}

	// scopes
	calOnly, _, _ := h.NewPassword("me@example.com", "Calendar only", ScopeCalendar)
	if ok, _ := h.Authenticate("me@example.com", calOnly, ScopeCalendar, "2.2.2.2"); !ok {
		t.Fatal("calendar password refused for calendar")
	}
	if ok, _ := h.Authenticate("me@example.com", calOnly, ScopeFiles, "2.2.2.2"); ok {
		t.Fatal("calendar-only password opened files")
	}

	// revoke
	if found, err := h.RevokePassword("me@example.com", p.ID); !found || err != nil {
		t.Fatalf("revoke: %v %v", found, err)
	}
	if ok, _ := h.Authenticate("me@example.com", secret, ScopeFiles, "3.3.3.3"); ok {
		t.Fatal("revoked password still works")
	}

	// bad input
	if _, _, err := h.NewPassword("me@example.com", "", ScopeAll); err == nil {
		t.Fatal("empty name accepted")
	}
	if _, _, err := h.NewPassword("me@example.com", "x", "admin"); err == nil {
		t.Fatal("bad scope accepted")
	}
	for i := 0; i < maxPasswords; i++ {
		_, _, _ = h.NewPassword("me@example.com", "d", ScopeAll)
	}
	if _, _, err := h.NewPassword("me@example.com", "one more", ScopeAll); err == nil {
		t.Fatal("limit not enforced")
	}
}

func TestGuessingIsSlowedDown(t *testing.T) {
	h := newHub(t)
	good, _, _ := h.NewPassword("me@example.com", "Phone", ScopeAll)
	var last error
	for i := 0; i < maxFails+2; i++ {
		_, last = h.Authenticate("me@example.com", "wrong-wrong-wrong-wrong", ScopeFiles, "5.5.5.5")
	}
	if last != ErrTooMany() {
		t.Fatalf("expected lockout, got %v", last)
	}
	if ok, err := h.Authenticate("me@example.com", good, ScopeFiles, "5.5.5.5"); ok || err == nil {
		t.Fatal("even the right password should wait out the lockout from that address")
	}
	if ok, _ := h.Authenticate("me@example.com", good, ScopeFiles, "6.6.6.6"); !ok {
		t.Fatal("a different address should not be locked out")
	}
}

func TestFeedToken(t *testing.T) {
	h := newHub(t)
	tok, err := h.NewFeedToken("Me@Example.com")
	if err != nil {
		t.Fatal(err)
	}
	_ = h.Remember("me@example.com", "Me@Example.com")
	email, err := h.ResolveFeed(tok, "1.1.1.1")
	if err != nil || email != "Me@Example.com" {
		t.Fatalf("%q %v", email, err)
	}
	raw, _ := os.ReadFile(filepath.Join(h.dir(), Key("me@example.com")+".conn.json"))
	if strings.Contains(string(raw), strings.SplitN(tok, "-", 2)[1]) {
		t.Fatal("token stored in plain text")
	}
	tok2, _ := h.NewFeedToken("me@example.com")
	if _, err := h.ResolveFeed(tok, "1.1.1.1"); err == nil {
		t.Fatal("old link still works after a new one was made")
	}
	if _, err := h.ResolveFeed(tok2, "1.1.1.1"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "x", "abc-def", strings.Repeat("0", 20) + "-" + strings.Repeat("0", 32), "../../etc/passwd"} {
		if _, err := h.ResolveFeed(bad, "2.2.2.2"); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
	_ = h.RevokeFeedToken("me@example.com")
	if _, err := h.ResolveFeed(tok2, "1.1.1.1"); err == nil {
		t.Fatal("link works after being turned off")
	}
}

func TestSecretSealing(t *testing.T) {
	k := []byte("server-key")
	s, err := Seal(k, "hunter2")
	if err != nil || strings.Contains(s, "hunter2") {
		t.Fatal(err)
	}
	if p, err := Open(k, s); err != nil || p != "hunter2" {
		t.Fatalf("%q %v", p, err)
	}
	if _, err := Open([]byte("other"), s); err == nil {
		t.Fatal("opened with the wrong key")
	}
	if _, err := Open(k, "garbage"); err == nil {
		t.Fatal("garbage opened")
	}
	if _, err := Seal(nil, "x"); err == nil {
		t.Fatal("sealed without a key")
	}
}

const phoneEvent = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:p1\r\nDTSTART:20261218T150000Z\r\nDTEND:20261218T160000Z\r\nSUMMARY:Picnic\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"

// A phone saves an event; a meeting appears on its own; the meeting calendar can't be written to.
func TestCalDAVEndToEnd(t *testing.T) {
	h := newHub(t)
	start := time.Date(2026, 12, 20, 14, 0, 0, 0, time.UTC)
	meetings := func() []caldav.Event {
		return []caldav.Event{
			{UID: "call-abc@drive", Summary: "Weekly sync", Start: start, End: start.Add(time.Hour), URL: "https://drive.example/meetings"},
			{UID: "proj-x y/z@drive", Summary: "Ship it", Start: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), AllDay: true},
		}
	}
	mk := func(email string) http.Handler {
		return &caldav.Handler{Prefix: "/caldav", Backend: h.Backend(email, meetings)}
	}
	srv := httptest.NewServer(mk("me@example.com"))
	defer srv.Close()
	other := httptest.NewServer(mk("you@example.com"))
	defer other.Close()

	do := func(s *httptest.Server, method, path, body string) (int, string) {
		req, _ := http.NewRequest(method, s.URL+path, strings.NewReader(body))
		req.Header.Set("Depth", "1")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp.StatusCode, string(b)
	}
	if code, _ := do(srv, "PUT", "/caldav/me/calendars/events/p1.ics", phoneEvent); code != 201 {
		t.Fatalf("phone put: %d", code)
	}
	if code, _ := do(srv, "PUT", "/caldav/me/calendars/meetings/p1.ics", phoneEvent); code != 403 {
		t.Fatalf("meetings put: %d", code)
	}
	code, body := do(srv, "PROPFIND", "/caldav/me/calendars/meetings/", `<propfind xmlns="DAV:"><prop><getetag/></prop></propfind>`)
	if code != 207 || !strings.Contains(body, "call-abc@drive.ics") || !strings.Contains(body, "proj-x-y-z@drive-") {
		t.Fatalf("meetings list: %d %s", code, body)
	}
	code, body = do(srv, "GET", "/caldav/me/calendars/meetings/call-abc@drive.ics", "")
	if code != 200 || !strings.Contains(body, "SUMMARY:Weekly sync") || !strings.Contains(body, "DTSTART:20261220T140000Z") {
		t.Fatalf("meeting get: %d %s", code, body)
	}
	// someone else's calendar doesn't show the phone event, and own events reach the Drive calendar
	if _, body := do(other, "PROPFIND", "/caldav/me/calendars/events/", `<propfind xmlns="DAV:"><prop><getetag/></prop></propfind>`); strings.Contains(body, "p1.ics") {
		t.Fatal("another person's event leaked")
	}
	if ics := h.OwnICS("me@example.com"); len(ics) != 1 || !strings.Contains(ics[0], "Picnic") {
		t.Fatalf("own ics: %v", ics)
	}
	// ctag moves when the event changes
	b := h.Backend("me@example.com", meetings)
	before := b.CTag(CalEvents)
	do(srv, "DELETE", "/caldav/me/calendars/events/p1.ics", "")
	if h.Backend("me@example.com", meetings).CTag(CalEvents) == before {
		t.Fatal("ctag unchanged")
	}
}

func fakeRemote(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != "me" || p != "pw" {
			w.WriteHeader(401)
			return
		}
		multi := func(s string) {
			w.WriteHeader(207)
			io.WriteString(w, `<d:multistatus xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav">`+s+`</d:multistatus>`)
		}
		switch r.Method {
		case "PROPFIND":
			multi(`<d:response><d:href>/cal/</d:href><d:propstat><d:prop><d:displayname>Home</d:displayname><d:resourcetype><d:collection/><c:calendar/></d:resourcetype></d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response>`)
		case "REPORT":
			multi(`<d:response><d:href>/cal/1.ics</d:href><d:propstat><d:prop><c:calendar-data>` + strings.ReplaceAll(phoneEvent, "&", "&amp;") + `</c:calendar-data></d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response>`)
		}
	}))
}

func TestAccounts(t *testing.T) {
	h := newHub(t)
	remote := fakeRemote(t)
	defer remote.Close()
	key := []byte("server-key")
	ctx := context.Background()

	// the test server speaks plain http, so exercise the https rule first
	if _, err := h.AddAccount(ctx, "me@example.com", key, "Home", remote.URL+"/cal/", "me", "pw", ""); err == nil || !strings.Contains(err.Error(), "https") {
		t.Fatalf("http accepted: %v", err)
	}
	// use a TLS test server for the real flow
	tlsRemote := httptest.NewTLSServer(remote.Config.Handler)
	defer tlsRemote.Close()
	h.HTTP = caldav.NewHTTPClient(tlsRemote.Client().Transport, 5*time.Second)

	if _, err := h.AddAccount(ctx, "me@example.com", key, "Home", tlsRemote.URL+"/cal/", "me", "wrong", ""); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("wrong password: %v", err)
	}
	acc, err := h.AddAccount(ctx, "me@example.com", key, "Home", tlsRemote.URL+"/cal/", "me", "pw", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(acc.Calendars) != 1 || acc.Calendars[0].Name != "Home" || acc.Color != "#d97706" {
		t.Fatalf("%+v", acc)
	}
	raw, _ := os.ReadFile(filepath.Join(h.dir(), Key("me@example.com")+".conn.json"))
	if strings.Contains(string(raw), `"pw"`) || strings.Contains(string(raw), ":\"pw\"") {
		t.Fatal("password stored in plain text")
	}
	batches, err := h.AccountEvents(ctx, key, h.Load("me@example.com").Accounts[0], time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || len(batches) != 1 || len(batches[0].ICS) != 1 || !strings.Contains(batches[0].ICS[0], "Picnic") {
		t.Fatalf("%v %+v", err, batches)
	}
	if _, err := h.AccountEvents(ctx, []byte("rotated"), h.Load("me@example.com").Accounts[0], time.Now(), time.Now().Add(time.Hour)); err == nil || !strings.Contains(err.Error(), "reconnect") {
		t.Fatalf("rotated key: %v", err)
	}
	if found, err := h.RemoveAccount("me@example.com", acc.ID); !found || err != nil {
		t.Fatal("remove failed")
	}
	if len(h.Load("me@example.com").Accounts) != 0 {
		t.Fatal("not removed")
	}
}
