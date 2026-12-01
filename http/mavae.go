package fbhttp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/filebrowser/filebrowser/v2/storage"
)

// Mavae's Drive API.
//
// Mavae (the MILLITOP assistant, used in MILLITOP TV and Home Hub) links to a
// person's Drive the same way a desktop does: she starts a pairing request,
// the person signs in to Drive and approves it, and she collects a credential
// that belongs to that one Drive user. The credential starts with "mv1." (the
// desktop sync routes only accept "ds1."), is stored with the sync devices so
// it appears in, and can be revoked from, the same device list, and works only
// on the routes below.
//
// Mavae can search, read a text file she is asked about, create notes and
// playlists, make folders, and move or rename. She cannot delete or
// overwrite anything. Every call runs as the linked user, so that user's
// permissions and rules apply.

const (
	desktopPairKindMavae = "mavae"
	mavaeTokenPrefix     = "mv1"
	mavaeDeviceTTL       = 90 * 24 * time.Hour
	mavaeBodyLimit       = 256 << 10
)

func mavaeJSONBody(w http.ResponseWriter, r *http.Request, body any) error {
	if r.Body == nil {
		return errors.New("missing JSON body")
	}
	r.Body = http.MaxBytesReader(w, r.Body, mavaeBodyLimit)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(body); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("invalid trailing JSON")
	}
	return nil
}

// mavaeError sends a JSON error the dashboard can show to the person.
func mavaeError(w http.ResponseWriter, status int, msg string) (int, error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
	return 0, nil
}

// mavaeFail maps a file-operation error to a status and message.
func mavaeFail(w http.ResponseWriter, err error) (int, error) {
	var invalid mavaeInvalid
	switch {
	case errors.As(err, &invalid), errors.Is(err, errMavaePath):
		return mavaeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, errMavaeDenied), errors.Is(err, errMavaeReserved), os.IsPermission(err):
		return mavaeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, errMavaeNotFound), os.IsNotExist(err):
		return mavaeError(w, http.StatusNotFound, "I couldn't find that in Drive.")
	case errors.Is(err, errMavaeExists), errors.Is(err, errMavaeNameTaken):
		return mavaeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, errDriveSyncLink):
		return mavaeError(w, http.StatusForbidden, "That item is a link, and I don't follow links.")
	}
	return http.StatusInternalServerError, err
}

// mavaeBinding is the part of the account binding stored in a stream link, so
// a password or scope change ends every outstanding link.
func mavaeBinding(d *data) string {
	return driveSyncBinding(d)[:16]
}

func mavaeAuthenticate(r *http.Request, d *data) (storage.SyncDevice, int) {
	var none storage.SyncDevice
	auth := r.Header.Get("Authorization")
	if len(auth) > 256 || !strings.HasPrefix(auth, "Bearer ") {
		return none, http.StatusUnauthorized
	}
	token := strings.TrimPrefix(auth, "Bearer ")
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != mavaeTokenPrefix || len(parts[1]) != 32 || len(parts[2]) != 64 {
		return none, http.StatusUnauthorized
	}
	if _, err := hex.DecodeString(parts[1] + parts[2]); err != nil {
		return none, http.StatusUnauthorized
	}
	device, err := d.store.SyncDevices.Get(parts[1])
	if err != nil {
		if errors.Is(err, storage.ErrSyncDeviceMissing) {
			return none, http.StatusUnauthorized
		}
		return none, http.StatusInternalServerError
	}
	if !device.Mavae || !time.Now().Before(device.ExpiresAt) || !driveSyncSame(device.Digest, driveSyncDigest(token)) {
		return none, http.StatusUnauthorized
	}
	user, err := d.store.Users.Get(d.server.Root, d.server.FollowExternalSymlinks, device.UserID)
	if err != nil {
		return none, http.StatusUnauthorized
	}
	d.user = user
	if !d.user.Perm.Download || !driveSyncSame(device.Binding, driveSyncBinding(d)) {
		return none, http.StatusUnauthorized
	}
	return device, http.StatusOK
}

type mavaeHandlerFunc func(w http.ResponseWriter, r *http.Request, d *data, device storage.SyncDevice) (int, error)

// withMavae authenticates a Mavae credential and runs the handler as that user.
func withMavae(fn mavaeHandlerFunc) handleFunc {
	return func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("WWW-Authenticate", "Bearer")
		if d.store.SyncDevices == nil {
			return http.StatusServiceUnavailable, nil
		}
		device, status := mavaeAuthenticate(r, d)
		if status != http.StatusOK {
			return status, nil
		}
		return fn(w, r, d, device)
	}
}

// desktopPairKind reports the kind of a pending pairing request ("" for a
// desktop). Unknown or expired requests report "".
func desktopPairKind(d *data, id string) string {
	desktopPairs.Lock()
	defer desktopPairs.Unlock()
	if err := desktopPairCleanup(time.Now()); err != nil {
		return ""
	}
	pending := desktopPairs.Requests[id]
	if pending == nil || pending.Store != d.store {
		return ""
	}
	return pending.Kind
}

// mavaeApprovePairing finishes a pairing request that Mavae started. The
// signed-in person (d.user) is the one being linked; the credential is handed
// to Mavae only when she claims it, never to the browser.
func mavaeApprovePairing(w http.ResponseWriter, r *http.Request, d *data, id string) (int, error) {
	if !d.user.Perm.Download {
		return http.StatusForbidden, nil
	}
	desktopPairs.Lock()
	defer desktopPairs.Unlock()
	if err := desktopPairCleanup(time.Now()); err != nil {
		return http.StatusInternalServerError, err
	}
	pending := desktopPairs.Requests[id]
	if pending == nil || pending.Store != d.store || pending.Kind != desktopPairKindMavae {
		return http.StatusNotFound, nil
	}
	if pending.Token != "" {
		return http.StatusConflict, nil
	}
	var random [48]byte
	if _, err := rand.Read(random[:]); err != nil {
		return http.StatusInternalServerError, err
	}
	deviceID := hex.EncodeToString(random[:16])
	token := mavaeTokenPrefix + "." + deviceID + "." + hex.EncodeToString(random[16:])
	now := time.Now().UTC()
	device := storage.SyncDevice{
		ID: deviceID, UserID: d.user.ID, Name: pending.Name, Root: "/",
		Digest: driveSyncDigest(token), Binding: driveSyncBinding(d),
		CreatedAt: now, ExpiresAt: now.Add(mavaeDeviceTTL), Mavae: true,
	}
	if err := d.store.SyncDevices.Create(device); err != nil {
		if errors.Is(err, storage.ErrSyncDeviceLimit) {
			return http.StatusConflict, err
		}
		return http.StatusInternalServerError, err
	}
	pending.Device = device
	pending.Token = token
	return renderJSON(w, r, map[string]any{"approved": true, "mavae": true})
}

var mavaeWhoamiHandler = withMavae(func(w http.ResponseWriter, r *http.Request, d *data, device storage.SyncDevice) (int, error) {
	return renderJSON(w, r, map[string]any{
		"user":        d.user.Username,
		"canCreate":   d.user.Perm.Create,
		"canOrganize": d.user.Perm.Rename,
		"expiresAt":   device.ExpiresAt,
	})
})

var mavaeSearchHandler = withMavae(func(w http.ResponseWriter, r *http.Request, d *data, _ storage.SyncDevice) (int, error) {
	q := r.URL.Query().Get("q")
	if strings.TrimSpace(q) == "" || len(q) > 200 {
		return mavaeError(w, http.StatusBadRequest, "search for something (up to 200 characters)")
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	ctx, cancel := context.WithTimeout(r.Context(), mavaeSearchTimeout)
	defer cancel()
	hits, truncated, err := mavaeSearch(ctx, d.user.Fs, d.Check, q, r.URL.Query().Get("kind"), limit)
	if err != nil {
		return mavaeFail(w, err)
	}
	return renderJSON(w, r, map[string]any{"results": hits, "truncated": truncated})
})

var mavaeFileHandler = withMavae(func(w http.ResponseWriter, r *http.Request, d *data, _ storage.SyncDevice) (int, error) {
	file, err := mavaeDescribe(d.user.Fs, d.Check, r.URL.Query().Get("path"))
	if err != nil {
		return mavaeFail(w, err)
	}
	return renderJSON(w, r, file)
})

var mavaeNoteHandler = withMavae(func(w http.ResponseWriter, r *http.Request, d *data, _ storage.SyncDevice) (int, error) {
	if !d.user.Perm.Create {
		return mavaeError(w, http.StatusForbidden, "Your Drive account can't create files.")
	}
	var body struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := mavaeJSONBody(w, r, &body); err != nil {
		return mavaeError(w, http.StatusBadRequest, "that request wasn't understood")
	}
	p, err := mavaeCreateNote(d.user.Fs, d.Check, body.Title, body.Body)
	if err != nil {
		return mavaeFail(w, err)
	}
	return renderJSON(w, r, map[string]any{"path": p})
})

var mavaePlaylistHandler = withMavae(func(w http.ResponseWriter, r *http.Request, d *data, _ storage.SyncDevice) (int, error) {
	if !d.user.Perm.Create {
		return mavaeError(w, http.StatusForbidden, "Your Drive account can't create files.")
	}
	var body struct {
		Name  string              `json:"name"`
		Items []mavaePlaylistItem `json:"items"`
	}
	if err := mavaeJSONBody(w, r, &body); err != nil {
		return mavaeError(w, http.StatusBadRequest, "that request wasn't understood")
	}
	p, err := mavaeSavePlaylist(d.user.Fs, d.Check, body.Name, body.Items)
	if err != nil {
		return mavaeFail(w, err)
	}
	return renderJSON(w, r, map[string]any{"path": p, "entries": len(body.Items)})
})

var mavaeFolderHandler = withMavae(func(w http.ResponseWriter, r *http.Request, d *data, _ storage.SyncDevice) (int, error) {
	if !d.user.Perm.Create {
		return mavaeError(w, http.StatusForbidden, "Your Drive account can't create folders.")
	}
	var body struct {
		Path string `json:"path"`
	}
	if err := mavaeJSONBody(w, r, &body); err != nil {
		return mavaeError(w, http.StatusBadRequest, "that request wasn't understood")
	}
	p, err := mavaeMkdir(d.user.Fs, d.Check, body.Path)
	if err != nil {
		return mavaeFail(w, err)
	}
	return renderJSON(w, r, map[string]any{"path": p})
})

var mavaeMoveHandler = withMavae(func(w http.ResponseWriter, r *http.Request, d *data, _ storage.SyncDevice) (int, error) {
	if !d.user.Perm.Rename {
		return mavaeError(w, http.StatusForbidden, "Your Drive account can't move or rename files.")
	}
	var body struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if err := mavaeJSONBody(w, r, &body); err != nil {
		return mavaeError(w, http.StatusBadRequest, "that request wasn't understood")
	}
	p, err := mavaeMove(d.user.Fs, d.Check, body.From, body.To)
	if err != nil {
		return mavaeFail(w, err)
	}
	return renderJSON(w, r, map[string]any{"path": p})
})

// mavaeStreamURLHandler hands out a short-lived link a TV can play directly.
var mavaeStreamURLHandler = withMavae(func(w http.ResponseWriter, r *http.Request, d *data, _ storage.SyncDevice) (int, error) {
	var body struct {
		Path string `json:"path"`
	}
	if err := mavaeJSONBody(w, r, &body); err != nil {
		return mavaeError(w, http.StatusBadRequest, "that request wasn't understood")
	}
	file, err := mavaeDescribe(d.user.Fs, d.Check, body.Path)
	if err != nil {
		return mavaeFail(w, err)
	}
	if file.Dir || (file.Kind != "video" && file.Kind != "audio" && file.Kind != "image") {
		return mavaeError(w, http.StatusUnsupportedMediaType, "I can only play video, music and pictures.")
	}
	expires := time.Now().Add(mavaeStreamTTL)
	token := mavaeSignStream(d.settings.Key, mavaeStreamClaims{
		User: d.user.ID, Path: file.Path, Expires: expires.Unix(), Binding: mavaeBinding(d),
	})
	return renderJSON(w, r, map[string]any{
		"url":       "/api/mavae/stream?t=" + url.QueryEscape(token),
		"name":      file.Name,
		"kind":      file.Kind,
		"size":      file.Size,
		"path":      file.Path,
		"expiresAt": expires.UTC(),
	})
})

// mavaeStreamHandler serves a file for a link from mavaeStreamURLHandler. The
// link itself is the credential, so it carries an expiry and is tied to the
// account's current password and scope.
var mavaeStreamHandler = func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	w.Header().Set("Cache-Control", "no-store")
	claims, err := mavaeVerifyStream(d.settings.Key, r.URL.Query().Get("t"), time.Now())
	if err != nil {
		return http.StatusUnauthorized, nil
	}
	user, err := d.store.Users.Get(d.server.Root, d.server.FollowExternalSymlinks, claims.User)
	if err != nil {
		return http.StatusUnauthorized, nil
	}
	d.user = user
	if !d.user.Perm.Download || !driveSyncSame(claims.Binding, mavaeBinding(d)) {
		return http.StatusUnauthorized, nil
	}
	if !d.Check(claims.Path) {
		return http.StatusForbidden, nil
	}
	info, err := driveSyncLstat(d.user.Fs, claims.Path)
	if err != nil {
		return errToStatus(err), nil
	}
	if !info.Mode().IsRegular() {
		return http.StatusNotFound, nil
	}
	if k := mavaeKind(info.Name()); k != "video" && k != "audio" && k != "image" {
		return http.StatusForbidden, nil
	}
	f, err := d.user.Fs.Open(claims.Path)
	if err != nil {
		return errToStatus(err), nil
	}
	defer f.Close()
	// Media only, never rendered as a page on Drive's origin.
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
	return 0, nil
}
