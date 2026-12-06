package fbhttp

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
)

// Video meetings are served under Drive's own address (https://files.millitop.net/jitsi/), so
// everyone reaches them the same way they reach Drive (including from inside the house, where a
// separate public name pointing at the home IP can't be reached). Jitsi itself only lets people in
// with a token Drive signs, so this route being public doesn't open any room.
//
// Jitsi expects to live at the root of a site, so Drive removes the /jitsi prefix before passing a
// request on, and points the page's <base> at /jitsi/ so its files and websockets load from here.
func jitsiProxy() http.Handler {
	upstream := callSetting("DRIVE_JITSI_UPSTREAM", "/config/mavae/jitsi_upstream")
	target, err := url.Parse(upstream)
	if upstream == "" || err != nil || target.Host == "" {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "Video meetings aren't set up yet.", http.StatusServiceUnavailable)
		})
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	director := proxy.Director
	proxy.Director = func(r *http.Request) {
		director(r)
		p := strings.TrimPrefix(r.URL.Path, "/jitsi")
		if p == "" {
			p = "/"
		}
		r.URL.Path, r.URL.RawPath = p, ""
		// Plain text from Jitsi, so the one tag below can be changed (Cloudflare compresses for the browser).
		r.Header.Del("Accept-Encoding")
	}
	proxy.FlushInterval = -1
	proxy.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Del("Content-Security-Policy") // Jitsi's pages bring their own policy elsewhere.
		if !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
			return nil
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if err != nil {
			return err
		}
		body = bytes.Replace(body, []byte(`<base href="/" />`), []byte(`<base href="/jitsi/" />`), 1)
		resp.Body = io.NopCloser(bytes.NewReader(body))
		resp.ContentLength = int64(len(body))
		resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
		return nil
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		log.Printf("jitsi: %v", err)
		http.Error(w, "Video meetings aren't available right now.", http.StatusBadGateway)
	}
	return proxy
}

func isJitsiPath(p string) bool { return strings.HasPrefix(p, "/jitsi/") || p == "/jitsi" }