package fbhttp

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/spf13/afero"

	"github.com/filebrowser/filebrowser/v2/settings"
	"github.com/filebrowser/filebrowser/v2/storage"
	"github.com/filebrowser/filebrowser/v2/users"
)

// Word, Excel and PowerPoint in Drive: Collabora Online (LibreOffice) edits the files in the
// browser. Collabora runs as a private container next to Drive (never exposed on its own); Drive
// serves its pages under Drive's own address and hands it short-lived, signed WOPI links to read
// and save one file for one person.

//go:embed office_templates/*
var officeTemplates embed.FS

// officeKinds maps a file extension to what Collabora does with it.
var officeKinds = map[string]string{
	".docx": "writer", ".doc": "writer", ".odt": "writer", ".rtf": "writer", ".dotx": "writer",
	".xlsx": "calc", ".xls": "calc", ".ods": "calc", ".xlsm": "calc",
	".pptx": "impress", ".ppt": "impress", ".odp": "impress", ".ppsx": "impress",
}

// IsOfficeFile reports whether Drive opens this file in the office editor.
func IsOfficeFile(name string) bool {
	_, ok := officeKinds[strings.ToLower(filepath.Ext(name))]
	return ok
}

func officeSetting(env, def string) string {
	if v := strings.TrimSpace(os.Getenv(env)); v != "" {
		return strings.TrimRight(v, "/")
	}
	return def
}

// Where Collabora is (inside Docker's network) and how Collabora reaches Drive back.
func officeURL() string { return officeSetting("DRIVE_OFFICE_URL", "http://millitop-office:9980") }
func wopiBase() string  { return officeSetting("DRIVE_WOPI_BASE", "http://millitop-drive") }

const officeTokenTTL = 10 * time.Hour

type officeClaims struct {
	User  uint   `json:"u"`
	Path  string `json:"p"` // inside the person's scope
	File  string `json:"f"` // file id (the same file is the same id for everyone, so they can co-edit)
	Write bool   `json:"w"`
	Exp   int64  `json:"e"`
}

func officeSign(key []byte, c officeClaims) string {
	body, _ := json.Marshal(c)
	mac := hmac.New(sha256.New, append([]byte("office|"), key...))
	mac.Write(body)
	return base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func officeVerify(key []byte, token string, now time.Time) (officeClaims, error) {
	var c officeClaims
	body64, sig64, ok := strings.Cut(token, ".")
	if !ok {
		return c, errors.New("bad token")
	}
	body, err := base64.RawURLEncoding.DecodeString(body64)
	if err != nil {
		return c, errors.New("bad token")
	}
	sig, err := base64.RawURLEncoding.DecodeString(sig64)
	if err != nil {
		return c, errors.New("bad token")
	}
	mac := hmac.New(sha256.New, append([]byte("office|"), key...))
	mac.Write(body)
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return c, errors.New("bad token")
	}
	if err := json.Unmarshal(body, &c); err != nil || now.Unix() > c.Exp {
		return c, errors.New("expired token")
	}
	return c, nil
}

// officeFileID is the same for everyone who opens the same file (Collabora joins them into one session).
func officeFileID(scope, p string) string {
	full := path.Join("/", scope, p)
	sum := sha256.Sum256([]byte(full))
	return base64.RawURLEncoding.EncodeToString(sum[:18])
}

// ------------------------------------------------------------------ discovery

type wopiDiscovery struct {
	Apps []struct {
		Actions []struct {
			Name   string `xml:"name,attr"`
			Ext    string `xml:"ext,attr"`
			URLSrc string `xml:"urlsrc,attr"`
		} `xml:"action"`
	} `xml:"net-zone>app"`
}

var (
	discoveryMu   sync.Mutex
	discoveryAt   time.Time
	discoveryURLs map[string]string
)

// officeAction is Collabora's editor address for this kind of file.
func officeAction(ext string) (string, error) {
	discoveryMu.Lock()
	defer discoveryMu.Unlock()
	if discoveryURLs == nil || time.Since(discoveryAt) > time.Hour {
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Get(officeURL() + "/hosting/discovery")
		if err != nil {
			return "", fmt.Errorf("the office editor isn't reachable: %w", err)
		}
		defer resp.Body.Close()
		var d wopiDiscovery
		if err := xml.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&d); err != nil {
			return "", fmt.Errorf("the office editor answered oddly: %w", err)
		}
		urls := map[string]string{}
		for _, app := range d.Apps {
			for _, a := range app.Actions {
				if a.Ext == "" || a.URLSrc == "" {
					continue
				}
				// Prefer "edit"; fall back to "view" for read-only formats.
				if _, have := urls[a.Ext]; !have || a.Name == "edit" {
					urls[a.Ext] = a.URLSrc
				}
			}
		}
		discoveryURLs, discoveryAt = urls, time.Now()
	}
	src, ok := discoveryURLs[strings.TrimPrefix(strings.ToLower(ext), ".")]
	if !ok {
		return "", errors.New("the office editor can't open this kind of file")
	}
	return src, nil
}

// ------------------------------------------------------------------ handlers for people

func officePathArg(r *http.Request) string {
	p := r.URL.Query().Get("path")
	if p == "" {
		return ""
	}
	return path.Clean("/" + p)
}

// officeNewHandler makes a blank Word, Excel or PowerPoint file where the person is.
var officeNewHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	if !d.user.Perm.Create {
		return http.StatusForbidden, nil
	}
	p := officePathArg(r)
	kind := strings.ToLower(r.URL.Query().Get("kind"))
	if kind != "docx" && kind != "xlsx" && kind != "pptx" {
		return http.StatusBadRequest, nil
	}
	if p == "" || p == "/" || !d.Check(p) {
		return http.StatusForbidden, nil
	}
	if !strings.EqualFold(filepath.Ext(p), "."+kind) {
		p += "." + kind
	}
	if _, err := d.user.Fs.Stat(p); err == nil {
		return http.StatusConflict, nil
	}
	blank, err := officeTemplates.ReadFile("office_templates/blank." + kind)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if err := afero.WriteFile(d.user.Fs, p, blank, 0o640); err != nil {
		return errToStatus(err), err
	}
	return renderJSON(w, r, map[string]string{"path": p})
})

// officeOpenHandler gives the browser what it needs to open a file in the editor.
var officeOpenHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	p := officePathArg(r)
	if p == "" || !d.Check(p) || !IsOfficeFile(p) {
		return http.StatusBadRequest, nil
	}
	info, err := d.user.Fs.Stat(p)
	if err != nil || info.IsDir() {
		return http.StatusNotFound, nil
	}
	action, err := officeAction(filepath.Ext(p))
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return 0, nil
	}
	id := officeFileID(d.user.Scope, p)
	exp := time.Now().Add(officeTokenTTL)
	token := officeSign(d.settings.Key, officeClaims{User: d.user.ID, Path: p, File: id, Write: d.user.Perm.Modify, Exp: exp.Unix()})
	src := wopiBase() + "/api/wopi/files/" + id
	sep := "?"
	if strings.Contains(action, "?") {
		sep = "&"
		if strings.HasSuffix(action, "?") || strings.HasSuffix(action, "&") {
			sep = ""
		}
	}
	editor := action + sep + "WOPISrc=" + url.QueryEscape(src) + "&lang=en-US&closebutton=1"
	// The editor runs under Drive's own address (see officeProxy), whatever host Collabora thinks it has.
	if u, err := url.Parse(editor); err == nil {
		editor = u.RequestURI()
	}
	return renderJSON(w, r, map[string]any{
		"url": editor, "access_token": token, "access_token_ttl": exp.UnixMilli(),
		"can_write": d.user.Perm.Modify, "name": path.Base(p),
	})
})

// ------------------------------------------------------------------ WOPI (Collabora -> Drive)

func wopiUser(r *http.Request, store *storage.Storage, server *settings.Server, s *settings.Settings) (*users.User, officeClaims, int) {
	c, err := officeVerify(s.Key, r.URL.Query().Get("access_token"), time.Now())
	if err != nil {
		return nil, c, http.StatusUnauthorized
	}
	if mux.Vars(r)["id"] != c.File {
		return nil, c, http.StatusUnauthorized
	}
	u, err := store.Users.Get(server.Root, server.FollowExternalSymlinks, c.User)
	if err != nil {
		return nil, c, http.StatusUnauthorized
	}
	// The person may have been moved or lost access since the link was made.
	if officeFileID(u.Scope, c.Path) != c.File {
		return nil, c, http.StatusUnauthorized
	}
	return u, c, 0
}

func wopiHandlers(store *storage.Storage, server *settings.Server) (info, get, put http.HandlerFunc) {
	load := func(w http.ResponseWriter, r *http.Request) (*users.User, officeClaims, os.FileInfo, bool) {
		s, err := store.Settings.Get()
		if err != nil {
			http.Error(w, "", http.StatusInternalServerError)
			return nil, officeClaims{}, nil, false
		}
		u, c, code := wopiUser(r, store, server, s)
		if code != 0 {
			http.Error(w, "", code)
			return nil, c, nil, false
		}
		fi, err := u.Fs.Stat(c.Path)
		if err != nil || fi.IsDir() {
			http.Error(w, "", http.StatusNotFound)
			return nil, c, nil, false
		}
		return u, c, fi, true
	}
	info = func(w http.ResponseWriter, r *http.Request) {
		u, c, fi, ok := load(w, r)
		if !ok {
			return
		}
		name := u.Username
		if at := strings.Index(name, "@"); at > 0 {
			name = name[:at]
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"BaseFileName":            path.Base(c.Path),
			"Size":                    fi.Size(),
			"Version":                 fmt.Sprintf("%d", fi.ModTime().UnixNano()),
			"LastModifiedTime":        fi.ModTime().UTC().Format(time.RFC3339Nano),
			"OwnerId":                 c.File,
			"UserId":                  fmt.Sprintf("drive-%d", u.ID),
			"UserFriendlyName":        name,
			"UserCanWrite":            c.Write && u.Perm.Modify,
			"UserCanNotWriteRelative": true,
			"SupportsUpdate":          true,
			"SupportsLocks":           false,
			"DisablePrint":            false,
			"HideExportOption":        false,
			"EnableShare":             false,
		})
	}
	get = func(w http.ResponseWriter, r *http.Request) {
		u, c, _, ok := load(w, r)
		if !ok {
			return
		}
		f, err := u.Fs.Open(c.Path)
		if err != nil {
			http.Error(w, "", http.StatusNotFound)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.Copy(w, f)
	}
	put = func(w http.ResponseWriter, r *http.Request) {
		u, c, fi, ok := load(w, r)
		if !ok {
			return
		}
		if !c.Write || !u.Perm.Modify {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}
		// Someone else saved since this person opened it: Collabora asks them what to do.
		if ts := r.Header.Get("X-COOL-WOPI-Timestamp"); ts != "" {
			if when, err := time.Parse(time.RFC3339Nano, ts); err == nil && !when.Equal(fi.ModTime().UTC()) && fi.ModTime().UTC().Sub(when) > time.Second {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"COOLStatusCode":1010}`))
				return
			}
		}
		body := io.LimitReader(r.Body, 512<<20)
		tmp := c.Path + ".saving~"
		f, err := u.Fs.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
		if err != nil {
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
		if _, err := io.Copy(f, body); err != nil {
			f.Close()
			_ = u.Fs.Remove(tmp)
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
		f.Close()
		if err := u.Fs.Rename(tmp, c.Path); err != nil {
			_ = u.Fs.Remove(tmp)
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
		now, _ := u.Fs.Stat(c.Path)
		modified := time.Now().UTC()
		if now != nil {
			modified = now.ModTime().UTC()
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"LastModifiedTime": modified.Format(time.RFC3339Nano)})
	}
	return info, get, put
}

var officeFrameAncestors = regexp.MustCompile(`frame-ancestors[^;]*`)

var officeSocketHost = regexp.MustCompile(`(host\s*=\s*"wss?://)[^"/]+`)

// officeProxy serves Collabora's pages and its live connection under Drive's own address.
func officeProxy() http.Handler {
	target, err := url.Parse(officeURL())
	if err != nil {
		log.Printf("office: bad DRIVE_OFFICE_URL: %v", err)
		return http.NotFoundHandler()
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.FlushInterval = -1
	director := proxy.Director
	proxy.Director = func(r *http.Request) {
		director(r)
		r.Header.Del("Accept-Encoding") // plain text, so the page below can be adjusted
	}
	proxy.ModifyResponse = func(resp *http.Response) error {
		// Collabora only lets the address it was set up with embed its editor. Drive shows it on
		// whichever Drive address the person used (files. or drive.millitop.net), always its own page.
		if csp := resp.Header.Get("Content-Security-Policy"); csp != "" {
			resp.Header.Set("Content-Security-Policy", officeFrameAncestors.ReplaceAllString(csp, "frame-ancestors 'self'"))
		}
		if !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") || resp.Request.Host == "" {
			return nil
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if err != nil {
			return err
		}
		// Collabora writes the address it was set up with into its page for the live connection.
		// Use the one this person is on, so files.millitop.net and drive.millitop.net both work.
		body = officeSocketHost.ReplaceAll(body, []byte("${1}"+resp.Request.Host))
		resp.Body = io.NopCloser(bytes.NewReader(body))
		resp.ContentLength = int64(len(body))
		resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
		return nil
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		log.Printf("office: %v", err)
		http.Error(w, "The office editor isn't available right now.", http.StatusBadGateway)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Its admin console is never reachable from outside.
		if strings.Contains(strings.ToLower(r.URL.Path), "admin") {
			http.NotFound(w, r)
			return
		}
		// Collabora sends its own security policy for its pages; Drive's would block the editor.
		w.Header().Del("Content-Security-Policy")
		proxy.ServeHTTP(w, r)
	})
}

// isOfficePath is true for the pages and live connection that belong to the office editor.
func isOfficePath(p string) bool {
	for _, prefix := range []string{"/browser/", "/hosting/", "/cool/"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return isJitsiPath(p)
}
