package fbhttp

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// Video meetings are served under Drive's own address (https://files.millitop.net/jitsi/), so
// everyone reaches them the same way they reach Drive (including from inside the house, where a
// separate public name pointing at the home IP can't be reached). Jitsi itself only lets people in
// with a token Drive signs, so this route being public doesn't open any room.
func jitsiProxy() http.Handler {
	upstream := callSetting("DRIVE_JITSI_UPSTREAM", "/config/mavae/jitsi_upstream")
	target, err := url.Parse(upstream)
	if upstream == "" || err != nil || target.Host == "" {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "Video meetings aren't set up yet.", http.StatusServiceUnavailable)
		})
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.FlushInterval = -1
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		log.Printf("jitsi: %v", err)
		http.Error(w, "Video meetings aren't available right now.", http.StatusBadGateway)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Jitsi sends its own security policy for its pages.
		w.Header().Del("Content-Security-Policy")
		proxy.ServeHTTP(w, r)
	})
}

func isJitsiPath(p string) bool { return strings.HasPrefix(p, "/jitsi/") || p == "/jitsi" }