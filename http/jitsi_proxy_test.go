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
		_, _ = w.Write([]byte(`<head><base href="/" /></head>`))
	}))
	defer up.Close()
	t.Setenv("DRIVE_JITSI_UPSTREAM", up.URL)

	rec := httptest.NewRecorder()
	jitsiProxy().ServeHTTP(rec, httptest.NewRequest("GET", "/jitsi/room", nil))
	body, _ := io.ReadAll(rec.Result().Body)

	if gotPath != "/room" {
		t.Fatalf("upstream path = %q, want /room", gotPath)
	}
	if !strings.Contains(string(body), `<base href="/jitsi/" />`) {
		t.Fatalf("base not rewritten: %s", body)
	}
}