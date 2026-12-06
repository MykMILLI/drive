package fbhttp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJitsiProxyRewritesBaseAndPrefix(t *testing.T) {
	var gotPath string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<head><base href="/" /></head> wss://files.example.net/jitsi/`))
	}))
	defer up.Close()
	t.Setenv("DRIVE_JITSI_UPSTREAM", up.URL)
	t.Setenv("DRIVE_JITSI_URL", "https://files.example.net/jitsi")

	rec := httptest.NewRecorder()
	jitsiProxy().ServeHTTP(rec, httptest.NewRequest("GET", "http://drive.example.net/jitsi/room", nil))
	body, _ := io.ReadAll(rec.Result().Body)

	if gotPath != "/room" {
		t.Fatalf("upstream path = %q, want /room", gotPath)
	}
	if !strings.Contains(string(body), `<base href="/jitsi/" />`) {
		t.Fatalf("base not rewritten: %s", body)
	}
	if !strings.Contains(string(body), "wss://drive.example.net/jitsi/") {
		t.Fatalf("host not switched to the one the request used: %s", body)
	}
}

func TestOfficeProxySwitchesSocketHost(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors files.example.net:* millitop-drive:*")
		_, _ = w.Write([]byte(`host = "wss://files.example.net"`))
	}))
	defer up.Close()
	t.Setenv("DRIVE_OFFICE_URL", up.URL)

	rec := httptest.NewRecorder()
	officeProxy().ServeHTTP(rec, httptest.NewRequest("GET", "http://drive.example.net/browser/dist/cool.html", nil))
	body, _ := io.ReadAll(rec.Result().Body)
	if csp := rec.Result().Header.Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'self'") || strings.Contains(csp, "files.example.net") {
		t.Fatalf("frame-ancestors not opened to Drive's own addresses: %s", csp)
	}
	if string(body) != `host = "wss://drive.example.net"` {
		t.Fatalf("socket host not switched: %s", body)
	}
}
