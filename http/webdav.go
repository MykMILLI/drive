package fbhttp

import (
	"context"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"

	"github.com/spf13/afero"
	"golang.org/x/net/webdav"

	"github.com/filebrowser/filebrowser/v2/connect"
)

// WebDAV: the signed-in person's own files as a network drive. Everything goes through the
// same checks as the Drive web app (permissions, rules, hidden files), and an app password
// with files access is the only way in.

const davMaxUpload = 2 << 30 // 2 GiB per file

// Locks (macOS Finder and Office need them) are kept per person, so two people's identical
// file names never collide.
var davLocks sync.Map

func davLockSystem(email string) webdav.LockSystem {
	if v, ok := davLocks.Load(email); ok {
		return v.(webdav.LockSystem)
	}
	v, _ := davLocks.LoadOrStore(email, webdav.NewMemLS())
	return v.(webdav.LockSystem)
}

var webdavHandler = func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	if s := davSignIn(w, r, d, connect.ScopeFiles); s != 0 {
		return s, nil
	}
	r.Body = http.MaxBytesReader(w, r.Body, davMaxUpload)
	h := &webdav.Handler{
		Prefix:     "/dav",
		FileSystem: &davFS{d: d},
		LockSystem: davLockSystem(strings.ToLower(d.user.Username)),
	}
	h.ServeHTTP(w, r)
	return 0, nil
}

// davFS adapts the person's Drive filesystem to WebDAV.
type davFS struct{ d *data }

func davClean(name string) string { return path.Clean("/" + name) }

func (f *davFS) Mkdir(_ context.Context, name string, _ os.FileMode) error {
	name = davClean(name)
	if !f.d.user.Perm.Create || !f.d.Check(name) {
		return os.ErrPermission
	}
	return f.d.user.Fs.Mkdir(name, f.d.settings.DirMode)
}

func (f *davFS) OpenFile(_ context.Context, name string, flag int, _ os.FileMode) (webdav.File, error) {
	name = davClean(name)
	if !f.d.Check(name) {
		return nil, os.ErrPermission
	}
	writing := flag&(os.O_WRONLY|os.O_RDWR|os.O_CREATE|os.O_TRUNC|os.O_APPEND) != 0
	if writing {
		if name == "/" {
			return nil, os.ErrPermission
		}
		_, err := f.d.user.Fs.Stat(name)
		if err == nil && !f.d.user.Perm.Modify {
			return nil, os.ErrPermission
		}
		if err != nil && !f.d.user.Perm.Create {
			return nil, os.ErrPermission
		}
	}
	file, err := f.d.user.Fs.OpenFile(name, flag, f.d.settings.FileMode)
	if err != nil {
		return nil, err
	}
	if !writing {
		if info, serr := file.Stat(); serr == nil && !info.IsDir() && !f.d.user.Perm.Download {
			_ = file.Close()
			return nil, os.ErrPermission
		}
	}
	return &davFile{File: file, d: f.d, dir: name}, nil
}

func (f *davFS) RemoveAll(_ context.Context, name string) error {
	name = davClean(name)
	if name == "/" || !f.d.user.Perm.Delete || !f.d.Check(name) {
		return os.ErrPermission
	}
	return f.d.user.Fs.RemoveAll(name)
}

func (f *davFS) Rename(_ context.Context, oldName, newName string) error {
	oldName, newName = davClean(oldName), davClean(newName)
	if oldName == "/" || newName == "/" || !f.d.user.Perm.Rename || !f.d.Check(oldName) || !f.d.Check(newName) {
		return os.ErrPermission
	}
	return f.d.user.Fs.Rename(oldName, newName)
}

func (f *davFS) Stat(_ context.Context, name string) (os.FileInfo, error) {
	name = davClean(name)
	if !f.d.Check(name) {
		return nil, os.ErrNotExist // hidden things don't exist as far as the app can tell
	}
	return f.d.user.Fs.Stat(name)
}

// davFile hides the entries a person's rules don't let them see.
type davFile struct {
	afero.File
	d   *data
	dir string
}

func (f *davFile) Readdir(count int) ([]fs.FileInfo, error) {
	infos, err := f.File.Readdir(count)
	out := infos[:0]
	for _, info := range infos {
		if f.d.Check(path.Join(f.dir, info.Name())) {
			out = append(out, info)
		}
	}
	return out, err
}
