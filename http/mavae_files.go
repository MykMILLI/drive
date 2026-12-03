package fbhttp

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/afero"
)

// File operations behind Mavae's Drive API (mavae.go holds the HTTP side).
//
// Everything here works on a user's own afero filesystem and only ever
// creates or moves: nothing in this file deletes or overwrites an existing
// file. Callers pass an `allowed` function (the user's rules, hidden-file
// setting) which is checked for every path touched.

const (
	mavaeSearchBudget  = 20000
	mavaeSearchTimeout = 4 * time.Second
	mavaeMaxResults    = 25
	mavaeMaxCandidates = 400
	mavaeMaxTextBytes  = 64 << 10
	mavaeMaxNoteBytes  = 64 << 10
	mavaeMaxPlaylist   = 500
	mavaeNotesDir      = "/Notes"
	mavaePlaylistsDir  = "/Playlists"
	mavaeStreamTTL     = 6 * time.Hour
)

// mavaeInvalid is a problem with what was asked (a 400), as opposed to a
// failure on the server.
type mavaeInvalid string

func (e mavaeInvalid) Error() string { return string(e) }

var (
	errMavaePath      = errors.New("use an absolute Drive path with no .. or hidden folders")
	errMavaeDenied    = errors.New("that path is not permitted")
	errMavaeNotFound  = errors.New("not found")
	errMavaeExists    = errors.New("something already exists there; Mavae never overwrites")
	errMavaeReserved  = errors.New("that folder is used by Drive features and can't be moved")
	errMavaeNameTaken = errors.New("too many files with that name")
	errMavaeToken     = errors.New("invalid or expired stream link")
	errMavaeStop      = errors.New("stop walking")

	// mavaeMu serialises create/move so the exists-check and the write are
	// atomic with respect to other Mavae requests in this process.
	mavaeMu sync.Mutex

	mavaeReserved = map[string]bool{"/Projects": true, "/Meetings": true, mavaeNotesDir: true, mavaePlaylistsDir: true}
)

var mavaeExtKinds = func() map[string]string {
	out := map[string]string{}
	for kind, exts := range map[string]string{
		"video":    "mp4 mkv avi mov webm m4v mpg mpeg wmv flv",
		"audio":    "mp3 m4a flac wav ogg opus aac wma aiff",
		"image":    "jpg jpeg png gif webp heic bmp tif tiff",
		"text":     "txt md markdown csv tsv json log yaml yml xml ini toml m3u m3u8 srt vtt",
		"document": "pdf doc docx xls xlsx ppt pptx odt ods odp rtf",
	} {
		for _, e := range strings.Fields(exts) {
			out[e] = kind
		}
	}
	return out
}()

// mavaeKind classifies a file by its extension.
func mavaeKind(name string) string {
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
	if k, ok := mavaeExtKinds[ext]; ok {
		return k
	}
	return "other"
}

type mavaeHit struct {
	Path     string    `json:"path"`
	Name     string    `json:"name"`
	Kind     string    `json:"kind"`
	Dir      bool      `json:"dir"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}

// mavaeCleanPath validates a Drive path coming from outside. Hidden
// (dot-prefixed) components are refused so Mavae can't touch things like
// project documents or temporary files.
func mavaeCleanPath(raw string) (string, error) {
	if raw == "" || len(raw) > 4096 || !strings.HasPrefix(raw, "/") || strings.ContainsAny(raw, "\\\x00") {
		return "", errMavaePath
	}
	for _, r := range raw {
		if r < 32 || r == 127 {
			return "", errMavaePath
		}
	}
	for _, part := range strings.Split(raw, "/") {
		if part == "." || part == ".." || strings.HasPrefix(part, ".") {
			return "", errMavaePath
		}
	}
	return path.Clean(raw), nil
}

// mavaeTokens splits a query into lower-case words (at most 8).
func mavaeTokens(q string) []string {
	words := strings.FieldsFunc(strings.ToLower(q), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(words) > 8 {
		words = words[:8]
	}
	return words
}

// mavaeSearch finds files and folders whose path contains every word of the
// query. Hidden entries, symlinks and anything the user's rules deny are
// skipped. It returns the best matches and whether the scan was cut short.
func mavaeSearch(ctx context.Context, fs afero.Fs, allowed func(string) bool, query, kind string, limit int) ([]mavaeHit, bool, error) {
	words := mavaeTokens(query)
	if len(words) == 0 {
		return nil, false, mavaeInvalid("search for something")
	}
	if limit <= 0 || limit > mavaeMaxResults {
		limit = mavaeMaxResults
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind == "" {
		kind = "any"
	}

	type scored struct {
		hit   mavaeHit
		score int
	}
	var found []scored
	visited := 0
	truncated := false

	err := afero.Walk(fs, "/", func(name string, info os.FileInfo, walkErr error) error {
		if err := ctx.Err(); err != nil {
			truncated = true
			return errMavaeStop
		}
		if walkErr != nil {
			if name == "/" {
				return walkErr
			}
			return nil // unreadable entry: skip it, keep searching
		}
		visited++
		if visited > mavaeSearchBudget {
			truncated = true
			return errMavaeStop
		}
		base := info.Name()
		if name != "/" && (strings.HasPrefix(base, ".") || strings.HasSuffix(base, ".tmp")) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		virtual := filepath.ToSlash(name)
		if virtual == "/" {
			return nil
		}
		if !allowed(virtual) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		fileKind := "folder"
		if !info.IsDir() {
			if !info.Mode().IsRegular() {
				return nil
			}
			fileKind = mavaeKind(base)
		}
		if kind != "any" && kind != fileKind {
			return nil
		}

		lowerPath := strings.ToLower(virtual)
		lowerName := strings.ToLower(base)
		score := 1
		for _, w := range words {
			if !strings.Contains(lowerPath, w) {
				return nil
			}
			if strings.Contains(lowerName, w) {
				score += 3
			}
		}
		if strings.Contains(lowerName, strings.Join(words, " ")) || strings.Contains(lowerName, strings.Join(words, "")) {
			score += 5
		}
		found = append(found, scored{
			hit: mavaeHit{
				Path: virtual, Name: base, Kind: fileKind, Dir: info.IsDir(),
				Size: info.Size(), Modified: info.ModTime().UTC(),
			},
			score: score,
		})
		if len(found) >= mavaeMaxCandidates {
			truncated = true
			return errMavaeStop
		}
		return nil
	})
	if err != nil && !errors.Is(err, errMavaeStop) {
		return nil, false, err
	}

	sort.SliceStable(found, func(i, j int) bool {
		if found[i].score != found[j].score {
			return found[i].score > found[j].score
		}
		return found[i].hit.Modified.After(found[j].hit.Modified)
	})
	if len(found) > limit {
		found = found[:limit]
	}
	out := make([]mavaeHit, 0, len(found))
	for _, f := range found {
		out = append(out, f.hit)
	}
	return out, truncated, nil
}

type mavaeFile struct {
	mavaeHit
	Readable  bool   `json:"readable"`
	Reason    string `json:"reason,omitempty"`
	Text      string `json:"text,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

// mavaeLstat refuses symlinks so a link can't point outside what was checked.
func mavaeLstat(fs afero.Fs, name string) (os.FileInfo, error) {
	return driveSyncLstat(fs, name)
}

// mavaeDescribe returns a file's details and, for plain-text files, the
// first part of its contents. Mavae only reads a file when asked about it.
func mavaeDescribe(fs afero.Fs, allowed func(string) bool, raw string) (mavaeFile, error) {
	p, err := mavaeCleanPath(raw)
	if err != nil {
		return mavaeFile{}, err
	}
	if !allowed(p) {
		return mavaeFile{}, errMavaeDenied
	}
	info, err := mavaeLstat(fs, p)
	if err != nil {
		if os.IsNotExist(err) {
			return mavaeFile{}, errMavaeNotFound
		}
		return mavaeFile{}, err
	}
	out := mavaeFile{mavaeHit: mavaeHit{
		Path: p, Name: info.Name(), Kind: "folder", Dir: info.IsDir(),
		Size: info.Size(), Modified: info.ModTime().UTC(),
	}}
	if info.IsDir() {
		out.Reason = "That's a folder."
		return out, nil
	}
	if !info.Mode().IsRegular() {
		return mavaeFile{}, errMavaeDenied
	}
	out.Kind = mavaeKind(info.Name())
	if out.Kind != "text" {
		out.Reason = "I can only read plain text files (like .txt, .md or .csv) for now."
		return out, nil
	}
	f, err := fs.Open(p)
	if err != nil {
		return mavaeFile{}, err
	}
	defer f.Close()
	buf, err := io.ReadAll(io.LimitReader(f, mavaeMaxTextBytes+1))
	if err != nil {
		return mavaeFile{}, err
	}
	probe := buf
	if len(probe) > 4096 {
		probe = probe[:4096]
	}
	if strings.IndexByte(string(probe), 0) >= 0 {
		out.Reason = "That file looks like binary data, not text."
		return out, nil
	}
	if len(buf) > mavaeMaxTextBytes {
		buf = buf[:mavaeMaxTextBytes]
		out.Truncated = true
	}
	out.Text = strings.ToValidUTF8(string(buf), "�")
	out.Readable = true
	return out, nil
}

// mavaeStem turns a title into a friendly, safe file name (no extension).
func mavaeStem(title string) string {
	var b strings.Builder
	space := false
	for _, r := range title {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '(' || r == ')' || r == '\'':
			b.WriteRune(r)
			space = false
		case unicode.IsSpace(r) || r == '.' || r == ',' || r == ':' || r == '/' || r == '\\':
			if !space && b.Len() > 0 {
				b.WriteRune(' ')
			}
			space = true
		}
	}
	stem := strings.TrimSpace(b.String())
	stem = strings.TrimLeft(stem, "-_")
	if utf8.RuneCountInString(stem) > 80 {
		stem = string([]rune(stem)[:80])
	}
	stem = strings.TrimSpace(stem)
	if stem == "" {
		return "Untitled"
	}
	return stem
}

// mavaeCreateExclusive writes data to a new file in dir, picking "name",
// "name (2)", "name (3)" ... so an existing file is never touched.
func mavaeCreateExclusive(fs afero.Fs, allowed func(string) bool, dir, stem, ext string, data []byte) (string, error) {
	if !allowed(dir) {
		return "", errMavaeDenied
	}
	if info, err := mavaeLstat(fs, dir); err == nil {
		if !info.IsDir() {
			return "", errMavaeExists
		}
	} else if os.IsNotExist(err) {
		if err := fs.MkdirAll(dir, 0o750); err != nil {
			return "", err
		}
	} else {
		return "", err
	}
	for i := 1; i <= 50; i++ {
		name := stem + ext
		if i > 1 {
			name = fmt.Sprintf("%s (%d)%s", stem, i, ext)
		}
		p := path.Join(dir, name)
		if !allowed(p) {
			return "", errMavaeDenied
		}
		f, err := fs.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
		if err != nil {
			if os.IsExist(err) {
				continue
			}
			return "", err
		}
		_, werr := f.Write(data)
		cerr := f.Close()
		if werr != nil || cerr != nil {
			_ = fs.Remove(p) // our own half-written file
			if werr != nil {
				return "", werr
			}
			return "", cerr
		}
		return p, nil
	}
	return "", errMavaeNameTaken
}

// mavaeCreateNote saves a Markdown note under /Notes.
func mavaeCreateNote(fs afero.Fs, allowed func(string) bool, title, body string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 120 {
		return "", mavaeInvalid("give the note a title (up to 120 characters)")
	}
	if len(body) > mavaeMaxNoteBytes {
		return "", mavaeInvalid("that note is too long")
	}
	title = strings.NewReplacer("\r", " ", "\n", " ").Replace(title)
	content := "# " + title + "\n"
	if strings.TrimSpace(body) != "" {
		content += "\n" + strings.TrimRight(strings.ReplaceAll(body, "\r\n", "\n"), "\n") + "\n"
	}
	mavaeMu.Lock()
	defer mavaeMu.Unlock()
	return mavaeCreateExclusive(fs, allowed, mavaeNotesDir, mavaeStem(title), ".md", []byte(content))
}

type mavaePlaylistItem struct {
	Title string `json:"title"`
	Ref   string `json:"ref"`
}

func mavaeOneLine(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

// mavaeTVRef is an opaque MILLITOP TV item (type/source/id, percent-encoded).
// It carries no address, so a playlist saved from the TV never holds the
// credentials that provider stream links can contain.
var mavaeTVRef = regexp.MustCompile(`^millitop:[a-z]{3,10}/[A-Za-z0-9._~%-]{1,200}/[A-Za-z0-9._~%-]{1,400}$`)

// mavaeRef accepts a Drive path, a MILLITOP TV item or an http(s) address for a playlist entry.
func mavaeRef(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "/") {
		return mavaeCleanPath(raw)
	}
	if strings.HasPrefix(raw, "millitop:") {
		if !mavaeTVRef.MatchString(raw) {
			return "", mavaeInvalid("that MILLITOP TV item isn't valid")
		}
		return raw, nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || len(raw) > 2000 ||
		strings.ContainsAny(raw, " \t\r\n\x00") {
		return "", mavaeInvalid("each playlist entry needs a Drive path or an http(s) link")
	}
	return raw, nil
}

// mavaeSavePlaylist writes an extended M3U playlist under /Playlists.
func mavaeSavePlaylist(fs afero.Fs, allowed func(string) bool, name string, items []mavaePlaylistItem) (string, error) {
	name = mavaeOneLine(name, 120)
	if name == "" {
		return "", mavaeInvalid("give the playlist a name")
	}
	if len(items) == 0 || len(items) > mavaeMaxPlaylist {
		return "", mavaeInvalid(fmt.Sprintf("a playlist needs between 1 and %d entries", mavaeMaxPlaylist))
	}
	var b strings.Builder
	b.WriteString("#EXTM3U\n#PLAYLIST:" + name + "\n")
	for _, it := range items {
		ref, err := mavaeRef(it.Ref)
		if err != nil {
			return "", err
		}
		title := mavaeOneLine(it.Title, 200)
		if title == "" {
			title = path.Base(ref)
		}
		b.WriteString("#EXTINF:-1," + title + "\n" + ref + "\n")
	}
	mavaeMu.Lock()
	defer mavaeMu.Unlock()
	return mavaeCreateExclusive(fs, allowed, mavaePlaylistsDir, mavaeStem(name), ".m3u8", []byte(b.String()))
}

// mavaeMkdir creates a folder (and parents). An existing folder is fine.
func mavaeMkdir(fs afero.Fs, allowed func(string) bool, raw string) (string, error) {
	p, err := mavaeCleanPath(raw)
	if err != nil || p == "/" {
		return "", errMavaePath
	}
	if !allowed(p) {
		return "", errMavaeDenied
	}
	mavaeMu.Lock()
	defer mavaeMu.Unlock()
	if info, err := mavaeLstat(fs, p); err == nil {
		if info.IsDir() {
			return p, nil
		}
		return "", errMavaeExists
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if err := fs.MkdirAll(p, 0o750); err != nil {
		return "", err
	}
	return p, nil
}

// mavaeMove renames or moves a file or folder. It refuses to replace anything
// and won't move the folders Drive features rely on.
func mavaeMove(fs afero.Fs, allowed func(string) bool, rawFrom, rawTo string) (string, error) {
	from, err := mavaeCleanPath(rawFrom)
	if err != nil {
		return "", err
	}
	to, err := mavaeCleanPath(rawTo)
	if err != nil {
		return "", err
	}
	if from == "/" || to == "/" || from == to || strings.HasPrefix(to, from+"/") {
		return "", errMavaePath
	}
	if mavaeReserved[from] || mavaeReserved[to] {
		return "", errMavaeReserved
	}
	if !allowed(from) || !allowed(to) || !allowed(path.Dir(to)) {
		return "", errMavaeDenied
	}
	mavaeMu.Lock()
	defer mavaeMu.Unlock()
	if _, err := mavaeLstat(fs, from); err != nil {
		if os.IsNotExist(err) {
			return "", errMavaeNotFound
		}
		return "", err
	}
	if _, err := mavaeLstat(fs, to); err == nil {
		return "", errMavaeExists
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if parent := path.Dir(to); parent != "/" {
		if info, err := mavaeLstat(fs, parent); err == nil {
			if !info.IsDir() {
				return "", errMavaeExists
			}
		} else if os.IsNotExist(err) {
			if err := fs.MkdirAll(parent, 0o750); err != nil {
				return "", err
			}
		} else {
			return "", err
		}
	}
	if err := fs.Rename(from, to); err != nil {
		return "", err
	}
	return to, nil
}

// ---- short-lived stream links ----------------------------------------------

type mavaeStreamClaims struct {
	User    uint   `json:"u"`
	Path    string `json:"p"`
	Expires int64  `json:"e"`
	Binding string `json:"b"`
}

func mavaeSignStream(key []byte, c mavaeStreamClaims) string {
	payload, _ := json.Marshal(c)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("mavae-stream\x00"))
	mac.Write(payload)
	return base64.RawURLEncoding.EncodeToString(payload) + "." + hex.EncodeToString(mac.Sum(nil))
}

func mavaeVerifyStream(key []byte, token string, now time.Time) (mavaeStreamClaims, error) {
	var c mavaeStreamClaims
	parts := strings.Split(token, ".")
	if len(token) > 2048 || len(parts) != 2 {
		return c, errMavaeToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return c, errMavaeToken
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("mavae-stream\x00"))
	mac.Write(payload)
	if !hmac.Equal([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(parts[1])) {
		return c, errMavaeToken
	}
	if err := json.Unmarshal(payload, &c); err != nil || now.Unix() >= c.Expires {
		return mavaeStreamClaims{}, errMavaeToken
	}
	return c, nil
}
