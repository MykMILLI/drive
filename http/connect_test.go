package fbhttp

import (
	"net/http/httptest"
	"testing"
)

func TestPublicBase(t *testing.T) {
	r := httptest.NewRequest("GET", "http://internal:8080/caldav/", nil)
	r.Host = "drive.example.com"
	r.Header.Set("X-Forwarded-Proto", "https")
	if got := publicBase(r, ""); got != "https://drive.example.com" {
		t.Fatalf("got %q", got)
	}
	r.Header.Set("X-Forwarded-Host", "files.example.org, proxy.internal")
	if got := publicBase(r, "/drive/"); got != "https://files.example.org/drive" {
		t.Fatalf("got %q", got)
	}
	// a forwarded host that isn't a plain host name is ignored
	r.Header.Set("X-Forwarded-Host", `evil.com/"><script>`)
	if got := publicBase(r, ""); got != "https://drive.example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestDayEvent(t *testing.T) {
	ev, ok := dayEvent("goal-1@drive", "Launch", "2026-12-31", "https://x/projects/p")
	if !ok || !ev.AllDay || ev.End.Sub(ev.Start).Hours() != 24 {
		t.Fatalf("%+v %v", ev, ok)
	}
	for _, bad := range []string{"", "soon", "12/31/2026", "2026-13-40"} {
		if _, ok := dayEvent("x", "y", bad, ""); ok {
			t.Fatalf("%q accepted", bad)
		}
	}
}
