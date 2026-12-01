package fbhttp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/afero"
)

func mavaeTestFs(t *testing.T) (afero.Fs, string) {
	t.Helper()
	dir := t.TempDir()
	return afero.NewBasePathFs(afero.NewOsFs(), dir), dir
}

func mavaeTestWrite(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
}

func mavaeTestRead(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mavaeAllowAll(string) bool { return true }

func mavaePaths(hits []mavaeHit) []string {
	out := make([]string, 0, len(hits))
	for _, h := range hits {
		out = append(out, h.Path)
	}
	return out
}

func TestMavaeCleanPath(t *testing.T) {
	good := map[string]string{
		"/":                 "/",
		"/Music/a.mp3":      "/Music/a.mp3",
		"/Music//a.mp3":     "/Music/a.mp3",
		"/Music/sub/":       "/Music/sub",
		"/My Files/résumé":  "/My Files/résumé",
		"/Projects/p1/x.md": "/Projects/p1/x.md",
	}
	for in, want := range good {
		got, err := mavaeCleanPath(in)
		if err != nil || got != want {
			t.Errorf("mavaeCleanPath(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{
		"", "relative/path", "/a/../b", "/a/./b", "/..", "/.hidden", "/a/.hidden/b",
		"/Projects/p/.project.json", "/a\\b", "/a\x00b", "/a\nb", "/" + strings.Repeat("x", 5000),
	} {
		if _, err := mavaeCleanPath(bad); !errors.Is(err, errMavaePath) {
			t.Errorf("mavaeCleanPath(%q) should be rejected, got %v", bad, err)
		}
	}
}

func TestMavaeKind(t *testing.T) {
	cases := map[string]string{
		"movie.MKV": "video", "song.mp3": "audio", "pic.JPG": "image",
		"notes.md": "text", "list.m3u8": "text", "report.pdf": "document", "report.docx": "document",
		"archive.zip": "other", "noext": "other", "script.ts": "other",
	}
	for name, want := range cases {
		if got := mavaeKind(name); got != want {
			t.Errorf("mavaeKind(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestMavaeSearch(t *testing.T) {
	fs, dir := mavaeTestFs(t)
	mavaeTestWrite(t, dir, "Documents/Taxes/2025 tax return.pdf", "pdf")
	mavaeTestWrite(t, dir, "Documents/Return policy/tax notes.txt", "n")
	mavaeTestWrite(t, dir, "Documents/Taxes/readme.txt", "r")
	mavaeTestWrite(t, dir, ".secret/tax return.txt", "hidden folder")
	mavaeTestWrite(t, dir, "Documents/.hidden tax return.txt", "hidden file")
	mavaeTestWrite(t, dir, "Documents/tax return.txt.tmp", "tmp")
	mavaeTestWrite(t, dir, "private/tax return.txt", "denied by rules")
	mavaeTestWrite(t, dir, "Music/Road Song.mp3", "a")
	mavaeTestWrite(t, dir, "Music/song lyrics.txt", "t")
	if err := os.Symlink(filepath.Join(dir, "Documents/Taxes/2025 tax return.pdf"), filepath.Join(dir, "link tax return.pdf")); err != nil {
		t.Logf("symlinks unavailable (%v); skipping the link check", err)
	}
	allowed := func(p string) bool { return !strings.HasPrefix(p, "/private") }
	ctx := context.Background()

	hits, truncated, err := mavaeSearch(ctx, fs, allowed, "tax return", "", 0)
	if err != nil || truncated {
		t.Fatalf("search failed: %v truncated=%v", err, truncated)
	}
	paths := mavaePaths(hits)
	if len(paths) != 2 || paths[0] != "/Documents/Taxes/2025 tax return.pdf" || paths[1] != "/Documents/Return policy/tax notes.txt" {
		t.Fatalf("a name match should outrank a folder-only match; got %v", paths)
	}
	for _, p := range paths {
		if strings.Contains(p, ".secret") || strings.Contains(p, ".hidden") || strings.HasSuffix(p, ".tmp") ||
			strings.HasPrefix(p, "/private") || strings.Contains(p, "link tax") {
			t.Errorf("search returned something it should skip: %s", p)
		}
	}
	if hits[0].Kind != "document" || hits[0].Dir {
		t.Errorf("unexpected hit details: %+v", hits[0])
	}

	audio, _, err := mavaeSearch(ctx, fs, allowed, "song", "audio", 0)
	if err != nil || len(audio) != 1 || audio[0].Path != "/Music/Road Song.mp3" {
		t.Fatalf("kind filter: %v %v", mavaePaths(audio), err)
	}
	folders, _, _ := mavaeSearch(ctx, fs, allowed, "taxes", "folder", 0)
	if len(folders) != 1 || !folders[0].Dir || folders[0].Path != "/Documents/Taxes" {
		t.Fatalf("folder filter: %v", mavaePaths(folders))
	}
	none, _, err := mavaeSearch(ctx, fs, allowed, "zzzz", "", 0)
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("no match should be an empty (non-nil) list: %#v %v", none, err)
	}

	var invalid mavaeInvalid
	if _, _, err := mavaeSearch(ctx, fs, allowed, "  ?! ", "", 0); !errors.As(err, &invalid) {
		t.Fatalf("an empty query should be an invalid request, got %v", err)
	}
}

func TestMavaeSearchLimitAndTimeout(t *testing.T) {
	fs, dir := mavaeTestFs(t)
	for i := 0; i < 40; i++ {
		mavaeTestWrite(t, dir, fmt.Sprintf("Photos/photo %02d.jpg", i), "x")
	}
	hits, _, err := mavaeSearch(context.Background(), fs, mavaeAllowAll, "photo", "image", 5)
	if err != nil || len(hits) != 5 {
		t.Fatalf("limit 5: got %d, %v", len(hits), err)
	}
	hits, _, _ = mavaeSearch(context.Background(), fs, mavaeAllowAll, "photo", "image", 1000)
	if len(hits) != mavaeMaxResults {
		t.Fatalf("limit should be capped at %d, got %d", mavaeMaxResults, len(hits))
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, truncated, err := mavaeSearch(ctx, fs, mavaeAllowAll, "photo", "", 0); err != nil || !truncated {
		t.Fatalf("a cancelled search should report a partial result, got truncated=%v err=%v", truncated, err)
	}
}

func TestMavaeDescribe(t *testing.T) {
	fs, dir := mavaeTestFs(t)
	mavaeTestWrite(t, dir, "Notes/a.md", "hello there")
	mavaeTestWrite(t, dir, "big.txt", strings.Repeat("x", mavaeMaxTextBytes+500))
	mavaeTestWrite(t, dir, "bin.txt", "abc\x00def")
	mavaeTestWrite(t, dir, "doc.pdf", "%PDF")
	mavaeTestWrite(t, dir, "private/x.txt", "no")
	if err := os.MkdirAll(filepath.Join(dir, "folder"), 0o750); err != nil {
		t.Fatal(err)
	}
	allowed := func(p string) bool { return !strings.HasPrefix(p, "/private") }

	f, err := mavaeDescribe(fs, allowed, "/Notes/a.md")
	if err != nil || !f.Readable || f.Text != "hello there" || f.Kind != "text" || f.Size != 11 {
		t.Fatalf("text file: %+v %v", f, err)
	}
	f, err = mavaeDescribe(fs, allowed, "/big.txt")
	if err != nil || !f.Readable || !f.Truncated || len(f.Text) != mavaeMaxTextBytes {
		t.Fatalf("large file should be cut at %d bytes: readable=%v truncated=%v len=%d err=%v", mavaeMaxTextBytes, f.Readable, f.Truncated, len(f.Text), err)
	}
	if f, _ = mavaeDescribe(fs, allowed, "/bin.txt"); f.Readable || !strings.Contains(f.Reason, "binary") {
		t.Fatalf("binary data should not be read: %+v", f)
	}
	if f, _ = mavaeDescribe(fs, allowed, "/doc.pdf"); f.Readable || f.Text != "" || !strings.Contains(f.Reason, "plain text") || f.Kind != "document" {
		t.Fatalf("a pdf should be described but not read: %+v", f)
	}
	if f, _ = mavaeDescribe(fs, allowed, "/folder"); !f.Dir || f.Readable || f.Kind != "folder" {
		t.Fatalf("folder: %+v", f)
	}
	if _, err = mavaeDescribe(fs, allowed, "/missing.txt"); !errors.Is(err, errMavaeNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err = mavaeDescribe(fs, allowed, "/.project.json"); !errors.Is(err, errMavaePath) {
		t.Fatalf("hidden: %v", err)
	}
	if _, err = mavaeDescribe(fs, allowed, "/private/x.txt"); !errors.Is(err, errMavaeDenied) {
		t.Fatalf("denied: %v", err)
	}
	if err := os.Symlink(filepath.Join(dir, "Notes/a.md"), filepath.Join(dir, "link.md")); err == nil {
		if _, err = mavaeDescribe(fs, allowed, "/link.md"); err == nil {
			t.Fatal("a symlink must not be followed")
		}
	}
}

func TestMavaeCreateNote(t *testing.T) {
	fs, dir := mavaeTestFs(t)

	p, err := mavaeCreateNote(fs, mavaeAllowAll, "Grocery run", "milk\r\neggs\r\n")
	if err != nil || p != "/Notes/Grocery run.md" {
		t.Fatalf("first note: %q %v", p, err)
	}
	if got := mavaeTestRead(t, dir, p); got != "# Grocery run\n\nmilk\neggs\n" {
		t.Fatalf("note content: %q", got)
	}
	p2, err := mavaeCreateNote(fs, mavaeAllowAll, "Grocery run", "different")
	if err != nil || p2 != "/Notes/Grocery run (2).md" {
		t.Fatalf("same title must get a new name: %q %v", p2, err)
	}
	if mavaeTestRead(t, dir, p) != "# Grocery run\n\nmilk\neggs\n" {
		t.Fatal("the first note was changed")
	}

	mavaeTestWrite(t, dir, "Notes/Keep.md", "original")
	if p, err = mavaeCreateNote(fs, mavaeAllowAll, "Keep", "new"); err != nil || p != "/Notes/Keep (2).md" {
		t.Fatalf("existing file: %q %v", p, err)
	}
	if mavaeTestRead(t, dir, "Notes/Keep.md") != "original" {
		t.Fatal("an existing file was overwritten")
	}

	// A hostile title can't leave /Notes or hide itself.
	for _, title := range []string{"../../etc/passwd", "/abs/path", `..\..\win`, ".hidden", "a\nb"} {
		got, err := mavaeCreateNote(fs, mavaeAllowAll, title, "x")
		if err != nil || !strings.HasPrefix(got, "/Notes/") || strings.Contains(got[len("/Notes/"):], "/") || strings.HasPrefix(mavaePathBase(got), ".") {
			t.Errorf("title %q gave %q (%v)", title, got, err)
		}
	}

	var invalid mavaeInvalid
	for _, title := range []string{"", "   ", strings.Repeat("x", 121)} {
		if _, err := mavaeCreateNote(fs, mavaeAllowAll, title, ""); !errors.As(err, &invalid) {
			t.Errorf("title %q should be invalid, got %v", title, err)
		}
	}
	if _, err := mavaeCreateNote(fs, mavaeAllowAll, "Big", strings.Repeat("x", mavaeMaxNoteBytes+1)); !errors.As(err, &invalid) {
		t.Errorf("an oversize note should be invalid, got %v", err)
	}
	if _, err := mavaeCreateNote(fs, func(p string) bool { return !strings.HasPrefix(p, "/Notes") }, "Blocked", ""); !errors.Is(err, errMavaeDenied) {
		t.Errorf("rules that deny /Notes must apply, got %v", err)
	}
}

func mavaePathBase(p string) string { return p[strings.LastIndex(p, "/")+1:] }

func TestMavaeCreateNoteWhenNotesIsAFile(t *testing.T) {
	fs, dir := mavaeTestFs(t)
	mavaeTestWrite(t, dir, "Notes", "i am a file")
	if _, err := mavaeCreateNote(fs, mavaeAllowAll, "x", ""); !errors.Is(err, errMavaeExists) {
		t.Fatalf("got %v", err)
	}
}

func TestMavaeSavePlaylist(t *testing.T) {
	fs, dir := mavaeTestFs(t)
	p, err := mavaeSavePlaylist(fs, mavaeAllowAll, "Road trip", []mavaePlaylistItem{
		{Title: "Song A", Ref: "/Music/a.mp3"},
		{Title: "Live\nEvil #EXTINF:-1,injected", Ref: "https://example.com/live.m3u8"},
		{Title: "", Ref: "/Movies/film.mkv"},
	})
	if err != nil || p != "/Playlists/Road trip.m3u8" {
		t.Fatalf("playlist: %q %v", p, err)
	}
	want := "#EXTM3U\n#PLAYLIST:Road trip\n" +
		"#EXTINF:-1,Song A\n/Music/a.mp3\n" +
		"#EXTINF:-1,Live Evil #EXTINF:-1,injected\nhttps://example.com/live.m3u8\n" +
		"#EXTINF:-1,film.mkv\n/Movies/film.mkv\n"
	if got := mavaeTestRead(t, dir, p); got != want {
		t.Fatalf("playlist content:\n%q\nwant\n%q", got, want)
	}
	if p2, err := mavaeSavePlaylist(fs, mavaeAllowAll, "Road trip", []mavaePlaylistItem{{Ref: "/a.mp3"}}); err != nil || p2 != "/Playlists/Road trip (2).m3u8" {
		t.Fatalf("a second playlist with the same name must not replace the first: %q %v", p2, err)
	}

	var invalid mavaeInvalid
	for _, ref := range []string{"javascript:alert(1)", "millitop:movie/src/id with space", "millitop:../x/y", "millitop:movie//id", "millitop:movie/a", "ftp://x/a", "file:///etc/passwd", "/../etc/passwd", "/a/.hidden", "relative/a.mp3", "http://x/a b", "", "http://"} {
		if _, err := mavaeSavePlaylist(fs, mavaeAllowAll, "Bad", []mavaePlaylistItem{{Ref: ref}}); err == nil {
			t.Errorf("ref %q should be rejected", ref)
		}
	}
	if _, err := mavaeSavePlaylist(fs, mavaeAllowAll, "Empty", nil); !errors.As(err, &invalid) {
		t.Errorf("empty playlist: %v", err)
	}
	if _, err := mavaeSavePlaylist(fs, mavaeAllowAll, "  ", []mavaePlaylistItem{{Ref: "/a.mp3"}}); !errors.As(err, &invalid) {
		t.Errorf("unnamed playlist: %v", err)
	}
	many := make([]mavaePlaylistItem, mavaeMaxPlaylist+1)
	for i := range many {
		many[i] = mavaePlaylistItem{Ref: "/a.mp3"}
	}
	if _, err := mavaeSavePlaylist(fs, mavaeAllowAll, "Huge", many); !errors.As(err, &invalid) {
		t.Errorf("oversize playlist: %v", err)
	}
}

func TestMavaeMove(t *testing.T) {
	fs, dir := mavaeTestFs(t)
	mavaeTestWrite(t, dir, "Inbox/report.docx", "report")
	mavaeTestWrite(t, dir, "Inbox/other.docx", "other")
	mavaeTestWrite(t, dir, "Work/report.docx", "existing")
	mavaeTestWrite(t, dir, "a/file.txt", "f")
	mavaeTestWrite(t, dir, "private/x.txt", "p")
	mavaeTestWrite(t, dir, "Projects/p1/.project.json", "{}")
	allowed := func(p string) bool { return !strings.HasPrefix(p, "/private") }

	// Moves into a folder that doesn't exist yet; the source goes away.
	got, err := mavaeMove(fs, allowed, "/Inbox/report.docx", "/Work/2026/report.docx")
	if err != nil || got != "/Work/2026/report.docx" {
		t.Fatalf("move: %q %v", got, err)
	}
	if mavaeTestRead(t, dir, "Work/2026/report.docx") != "report" {
		t.Fatal("moved content is wrong")
	}
	if _, err := os.Stat(filepath.Join(dir, "Inbox/report.docx")); !os.IsNotExist(err) {
		t.Fatal("source should be gone after a move")
	}

	// Never replaces anything.
	if _, err := mavaeMove(fs, allowed, "/Inbox/other.docx", "/Work/report.docx"); !errors.Is(err, errMavaeExists) {
		t.Fatalf("overwrite must be refused, got %v", err)
	}
	if mavaeTestRead(t, dir, "Work/report.docx") != "existing" || mavaeTestRead(t, dir, "Inbox/other.docx") != "other" {
		t.Fatal("a refused move changed files")
	}

	// Renames in place.
	if got, err = mavaeMove(fs, allowed, "/Inbox/other.docx", "/Inbox/renamed.docx"); err != nil || got != "/Inbox/renamed.docx" {
		t.Fatalf("rename: %q %v", got, err)
	}

	cases := []struct {
		from, to string
		want     error
	}{
		{"/missing.txt", "/x.txt", errMavaeNotFound},
		{"/a", "/a/b", errMavaePath},
		{"/a", "/a", errMavaePath},
		{"/", "/x", errMavaePath},
		{"/a/file.txt", "/", errMavaePath},
		{"/a/file.txt", "/.hid", errMavaePath},
		{"/a/file.txt", "/b/../c", errMavaePath},
		{"/Projects", "/Archive", errMavaeReserved},
		{"/a", "/Notes", errMavaeReserved},
		{"/a", "/Playlists", errMavaeReserved},
		{"/a/file.txt", "/private/y.txt", errMavaeDenied},
		{"/private/x.txt", "/y.txt", errMavaeDenied},
	}
	for _, c := range cases {
		if _, err := mavaeMove(fs, allowed, c.from, c.to); !errors.Is(err, c.want) {
			t.Errorf("move %q -> %q: got %v, want %v", c.from, c.to, err, c.want)
		}
	}
	if mavaeTestRead(t, dir, "Projects/p1/.project.json") != "{}" {
		t.Fatal("project data changed")
	}
}

func TestMavaeMkdir(t *testing.T) {
	fs, dir := mavaeTestFs(t)
	if p, err := mavaeMkdir(fs, mavaeAllowAll, "/Music/Road Trip"); err != nil || p != "/Music/Road Trip" {
		t.Fatalf("mkdir: %q %v", p, err)
	}
	if info, err := os.Stat(filepath.Join(dir, "Music/Road Trip")); err != nil || !info.IsDir() {
		t.Fatalf("folder missing: %v", err)
	}
	if _, err := mavaeMkdir(fs, mavaeAllowAll, "/Music/Road Trip"); err != nil {
		t.Fatalf("an existing folder is fine: %v", err)
	}
	mavaeTestWrite(t, dir, "afile", "x")
	if _, err := mavaeMkdir(fs, mavaeAllowAll, "/afile"); !errors.Is(err, errMavaeExists) {
		t.Fatalf("a file in the way: %v", err)
	}
	for _, bad := range []string{"/", "", "/a/../b", "/.x"} {
		if _, err := mavaeMkdir(fs, mavaeAllowAll, bad); !errors.Is(err, errMavaePath) {
			t.Errorf("mkdir %q: %v", bad, err)
		}
	}
	if _, err := mavaeMkdir(fs, func(string) bool { return false }, "/x"); !errors.Is(err, errMavaeDenied) {
		t.Fatalf("denied: %v", err)
	}
}

func TestMavaeStreamToken(t *testing.T) {
	key := []byte("server-key")
	now := time.Unix(1_800_000_000, 0)
	claims := mavaeStreamClaims{User: 7, Path: "/Movies/film.mkv", Expires: now.Add(time.Hour).Unix(), Binding: "abcd"}
	token := mavaeSignStream(key, claims)

	got, err := mavaeVerifyStream(key, token, now)
	if err != nil || got != claims {
		t.Fatalf("valid token: %+v %v", got, err)
	}
	if _, err := mavaeVerifyStream(key, token, now.Add(2*time.Hour)); err == nil {
		t.Error("an expired token must be rejected")
	}
	if _, err := mavaeVerifyStream([]byte("other-key"), token, now); err == nil {
		t.Error("a token signed with another key must be rejected")
	}
	parts := strings.Split(token, ".")
	forged := mavaeSignStream(key, mavaeStreamClaims{User: 8, Path: "/secret.mkv", Expires: claims.Expires, Binding: "abcd"})
	if _, err := mavaeVerifyStream(key, strings.Split(forged, ".")[0]+"."+parts[1], now); err == nil {
		t.Error("swapping the payload under an old signature must be rejected")
	}
	for _, junk := range []string{"", "x", "a.b", "a.b.c", strings.Repeat("x", 3000), parts[0] + "." + strings.Repeat("0", 64)} {
		if _, err := mavaeVerifyStream(key, junk, now); err == nil {
			t.Errorf("junk token %q accepted", junk)
		}
	}
}

func TestMavaeTVItemRefs(t *testing.T) {
	dir := t.TempDir()
	fs := afero.NewBasePathFs(afero.NewOsFs(), dir)
	got, err := mavaeSavePlaylist(fs, mavaeAllowAll, "Road trip", []mavaePlaylistItem{
		{Title: "Up", Ref: "millitop:movie/src-1/abc%20123"},
		{Title: "Song", Ref: "millitop:song/lib.2/9"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data := mavaeTestRead(t, dir, got)
	if !strings.Contains(data, "#EXTINF:-1,Up\nmillitop:movie/src-1/abc%20123\n") {
		t.Errorf("playlist missing TV item: %q", data)
	}
}
