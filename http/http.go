package fbhttp

import (
	"io/fs"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/spf13/afero"

	"github.com/filebrowser/filebrowser/v2/files"
	"github.com/filebrowser/filebrowser/v2/settings"
	"github.com/filebrowser/filebrowser/v2/storage"
)

type modifyRequest struct {
	What            string   `json:"what"`             // Answer to: what data type?
	Which           []string `json:"which"`            // Answer to: which fields?
	CurrentPassword string   `json:"current_password"` // Answer to: user logged password
}

func NewHandler(
	imgSvc ImgService,
	fileCache FileCache,
	uploadCache UploadCache,
	store *storage.Storage,
	server *settings.Server,
	assetsFs fs.FS,
) (http.Handler, error) {
	server.Clean()
	server.CaseInsensitiveFs = files.CaseInsensitive(afero.NewOsFs(), server.Root)

	r := mux.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// wasm-unsafe-eval and blob workers/media: Study labs run Python (Pyodide) in a worker; class audio plays from blobs.
			// The office editor (Collabora) brings its own policy for its pages.
			if !isOfficePath(r.URL.Path) {
				w.Header().Set("Content-Security-Policy", `default-src 'self'; style-src 'unsafe-inline'; script-src 'self' 'wasm-unsafe-eval'; worker-src 'self' blob:; media-src 'self' blob:; frame-src 'self';`)
			}
			next.ServeHTTP(w, r)
		})
	})
	index, static := getStaticHandlers(store, server, assetsFs)

	monkey := func(fn handleFunc, prefix string) http.Handler {
		return handle(fn, prefix, store, server)
	}

	r.HandleFunc("/health", healthHandler)
	r.PathPrefix("/static").Handler(static)
	// The office editor (Collabora) under Drive's own address.
	r.PathPrefix("/jitsi/").Handler(jitsiProxy())
	office := officeProxy()
	for _, prefix := range []string{"/browser/", "/hosting/", "/cool/"} {
		r.PathPrefix(prefix).Handler(office)
	}
	r.Handle("/manifest.webmanifest", monkey(manifestHandler, ""))
	// Other apps: files over WebDAV, calendars over CalDAV, and a private subscription link.
	// They sign in with app passwords made in Settings.
	r.Handle("/dav", monkey(webdavHandler, ""))
	r.PathPrefix("/dav/").Handler(monkey(webdavHandler, ""))
	r.Handle("/caldav", monkey(caldavHandler, ""))
	r.PathPrefix("/caldav/").Handler(monkey(caldavHandler, ""))
	r.Handle("/.well-known/caldav", http.RedirectHandler("/caldav/", http.StatusMovedPermanently))
	r.Handle("/cal/{token}.ics", monkey(calFeedHandler, "")).Methods("GET")
	r.NotFoundHandler = index

	api := r.PathPrefix("/api").Subrouter()

	tokenExpirationTime := server.GetTokenExpirationTime(DefaultTokenExpirationTime)
	api.Handle("/login", monkey(loginHandler(tokenExpirationTime), ""))
	api.Handle("/signup", monkey(signupHandler, ""))
	api.Handle("/renew", monkey(renewHandler(tokenExpirationTime), ""))
	api.Handle("/auth/magic-link", monkey(magicLinkHandler, "")).Methods("POST")
	api.Handle("/admin/backups/destinations", monkey(backupDestinationsHandler, "")).Methods("GET", "POST")
	api.Handle("/admin/backups/source-folders", monkey(backupSourceFoldersHandler, "")).Methods("GET")
	api.Handle("/admin/backups/jobs", monkey(backupJobsHandler, "")).Methods("GET", "POST", "DELETE")
	api.Handle("/admin/backups/restores", monkey(backupRestoresHandler, "")).Methods("GET", "POST")
	api.Handle("/admin/backups/catalog", monkey(backupCatalogHandler, "")).Methods("GET")
	api.Handle("/admin/backups/schedules", monkey(backupSchedulesHandler, "")).Methods("GET", "POST")
	api.Handle("/desktop/status", monkey(desktopDownloadStatusHandler, "")).Methods("GET")
	api.Handle("/sync/device/capabilities", monkey(driveSyncCapabilitiesHandler, "")).Methods("GET")
	api.Handle("/sync/device/upload", monkey(driveSyncUploadHandler, "")).Methods("POST")
	api.Handle("/sync/device/mkdir", monkey(driveSyncMkdirHandler, "")).Methods("POST")
	api.Handle("/sync/device/download", monkey(driveSyncDownloadHandler, "")).Methods("GET")
	api.Handle("/desktop/download", monkey(desktopDownloadHandler, "")).Methods("GET")
	api.Handle("/study", monkey(studyHandler, "")).Methods("POST")
	api.Handle("/study/upload", monkey(studyUploadHandler, "")).Methods("POST")
	api.Handle("/study/submit", monkey(studySubmitHandler, "")).Methods("POST")
	api.Handle("/study/speech", monkey(studySpeechHandler, "")).Methods("POST")
	api.Handle("/study/listen", monkey(studyListenHandler, "")).Methods("POST")
	// Calendar: meetings + Home Hub + calendars added by link.
	api.Handle("/calendar/events", monkey(calendarEventsHandler, "")).Methods("GET")
	api.Handle("/calendar/sources", monkey(calendarSourcesHandler, "")).Methods("GET")
	api.Handle("/calendar/hub", monkey(calendarHubToggleHandler, "")).Methods("PUT")
	api.Handle("/calendar/feeds", monkey(calendarAddFeedHandler, "")).Methods("POST")
	api.Handle("/calendar/feeds/{id}", monkey(calendarRemoveFeedHandler, "")).Methods("DELETE")
	// Settings > Connect apps: app passwords, subscription link, linked calendar accounts.
	api.Handle("/connect", monkey(connectGetHandler, "")).Methods("GET")
	api.Handle("/connect/passwords", monkey(connectPasswordCreateHandler, "")).Methods("POST")
	api.Handle("/connect/passwords/{id}", monkey(connectPasswordDeleteHandler, "")).Methods("DELETE")
	api.Handle("/connect/subscription", monkey(connectFeedCreateHandler, "")).Methods("POST")
	api.Handle("/connect/subscription", monkey(connectFeedDeleteHandler, "")).Methods("DELETE")
	api.Handle("/connect/accounts", monkey(connectAccountCreateHandler, "")).Methods("POST")
	api.Handle("/connect/accounts/{id}", monkey(connectAccountDeleteHandler, "")).Methods("DELETE")
	// Video meetings (self-hosted Jitsi, token-only).
	api.Handle("/calls/guest/{token}", monkey(callsGuestPublic, "")).Methods("GET", "POST")
	api.Handle("/calls", monkey(callsListHandler, "")).Methods("GET")
	api.Handle("/calls", monkey(callsCreateHandler, "")).Methods("POST")
	api.Handle("/calls/{id}", monkey(callsDeleteHandler, "")).Methods("DELETE")
	api.Handle("/calls/{id}/join", monkey(callsJoinHandler, "")).Methods("POST")
	api.Handle("/calls/{id}/guest-link", monkey(callsGuestLinkHandler, "")).Methods("POST")
	api.Handle("/office/new", monkey(officeNewHandler, "")).Methods("POST")
	api.Handle("/office/open", monkey(officeOpenHandler, "")).Methods("GET")
	wopiInfo, wopiGet, wopiPut := wopiHandlers(store, server)
	api.HandleFunc("/wopi/files/{id}", wopiInfo).Methods("GET")
	api.HandleFunc("/wopi/files/{id}/contents", wopiGet).Methods("GET")
	api.HandleFunc("/wopi/files/{id}/contents", wopiPut).Methods("POST")
	api.Handle("/mavae/whoami", monkey(mavaeWhoamiHandler, "")).Methods("GET")
	api.Handle("/mavae/search", monkey(mavaeSearchHandler, "")).Methods("GET")
	api.Handle("/mavae/file", monkey(mavaeFileHandler, "")).Methods("GET")
	api.Handle("/mavae/note", monkey(mavaeNoteHandler, "")).Methods("POST")
	api.Handle("/mavae/playlist", monkey(mavaePlaylistHandler, "")).Methods("POST")
	api.Handle("/mavae/folder", monkey(mavaeFolderHandler, "")).Methods("POST")
	api.Handle("/mavae/move", monkey(mavaeMoveHandler, "")).Methods("POST")
	api.Handle("/mavae/stream-url", monkey(mavaeStreamURLHandler, "")).Methods("POST")
	api.Handle("/mavae/stream", monkey(mavaeStreamHandler, "")).Methods("GET")
	api.Handle("/sync/pair/start", monkey(desktopPairStartHandler, "")).Methods("POST")
	api.Handle("/sync/pair/request", monkey(desktopPairInfoHandler, "")).Methods("GET")
	api.Handle("/sync/pair/approve", monkey(desktopPairApproveHandler, "")).Methods("POST")
	api.Handle("/sync/pair/claim", monkey(desktopPairClaimHandler, "")).Methods("POST")

	users := api.PathPrefix("/users").Subrouter()
	users.Handle("", monkey(usersGetHandler, "")).Methods("GET")
	users.Handle("", monkey(userPostHandler, "")).Methods("POST")
	users.Handle("/{id:[0-9]+}", monkey(userPutHandler, "")).Methods("PUT")
	users.Handle("/{id:[0-9]+}", monkey(userGetHandler, "")).Methods("GET")
	users.Handle("/{id:[0-9]+}", monkey(userDeleteHandler, "")).Methods("DELETE")

	api.PathPrefix("/resources/recursive").Handler(monkey(resourceGetRecursiveHandler, "/api/resources/recursive")).Methods("GET")
	api.PathPrefix("/resources").Handler(monkey(resourceGetHandler, "/api/resources")).Methods("GET")
	api.PathPrefix("/resources").Handler(monkey(resourceDeleteHandler(fileCache), "/api/resources")).Methods("DELETE")
	api.PathPrefix("/resources").Handler(monkey(resourcePostHandler(fileCache), "/api/resources")).Methods("POST")
	api.PathPrefix("/resources").Handler(monkey(resourcePutHandler, "/api/resources")).Methods("PUT")
	api.PathPrefix("/resources").Handler(monkey(resourcePatchHandler(fileCache), "/api/resources")).Methods("PATCH")

	api.PathPrefix("/tus").Handler(monkey(tusPostHandler(uploadCache), "/api/tus")).Methods("POST")
	api.PathPrefix("/tus").Handler(monkey(tusHeadHandler(uploadCache), "/api/tus")).Methods("HEAD", "GET")
	api.PathPrefix("/tus").Handler(monkey(tusPatchHandler(uploadCache), "/api/tus")).Methods("PATCH")
	api.PathPrefix("/tus").Handler(monkey(tusDeleteHandler(uploadCache), "/api/tus")).Methods("DELETE")

	api.PathPrefix("/usage").Handler(monkey(diskUsage, "/api/usage")).Methods("GET")

	api.Handle("/shares", monkey(shareListHandler, "")).Methods("GET")
	api.Handle("/share-slug/{slug}", monkey(shareSlugHandler, "")).Methods("GET")

	api.Handle("/starred", monkey(starredGetHandler, "")).Methods("GET")
	api.Handle("/starred", monkey(starredPutHandler, "")).Methods("PUT")
	api.Handle("/recent", monkey(recentHandler, "")).Methods("GET")
	api.Handle("/sync/inventory", monkey(driveSyncInventoryHandler, "")).Methods("GET")
	api.Handle("/sync/devices", monkey(driveSyncDevicesHandler, "")).Methods("GET", "POST", "DELETE")
	api.Handle("/sync/device/inventory", monkey(driveSyncDeviceInventoryHandler, "")).Methods("GET")
	api.Handle("/projects", monkey(projectsListHandler, "")).Methods("GET")
	api.Handle("/projects/{id}", monkey(projectPutHandler, "")).Methods("PUT")
	api.Handle("/projects/{id}", monkey(projectDeleteHandler, "")).Methods("DELETE")
	api.Handle("/projects/{id}/wiki", monkey(wikiListHandler, "")).Methods("GET")
	api.Handle("/projects/{id}/wiki/{page}", monkey(wikiGetHandler, "")).Methods("GET")
	api.Handle("/projects/{id}/wiki/{page}", monkey(wikiPutHandler, "")).Methods("PUT")
	api.Handle("/projects/{id}/wiki/{page}", monkey(wikiDeleteHandler, "")).Methods("DELETE")
	api.Handle("/projects/{id}/wiki/{page}/history", monkey(wikiHistoryHandler, "")).Methods("GET")
	api.Handle("/projects/{id}/wiki/{page}/history/{version}", monkey(wikiRevisionHandler, "")).Methods("GET")
	api.PathPrefix("/share").Handler(monkey(shareGetsHandler, "/api/share")).Methods("GET")
	api.PathPrefix("/share").Handler(monkey(sharePostHandler, "/api/share")).Methods("POST")
	api.PathPrefix("/share").Handler(monkey(shareDeleteHandler, "/api/share")).Methods("DELETE")

	api.Handle("/settings", monkey(settingsGetHandler, "")).Methods("GET")
	api.Handle("/settings", monkey(settingsPutHandler, "")).Methods("PUT")

	api.PathPrefix("/raw").Handler(monkey(rawHandler, "/api/raw")).Methods("GET")
	api.PathPrefix("/preview/{size}/{path:.*}").
		Handler(monkey(previewHandler(imgSvc, fileCache, server.EnableThumbnails, server.ResizePreview), "/api/preview")).Methods("GET")
	api.PathPrefix("/command").Handler(monkey(commandsHandler, "/api/command")).Methods("GET")
	api.PathPrefix("/search").Handler(monkey(searchHandler, "/api/search")).Methods("GET")
	api.PathPrefix("/subtitle").Handler(monkey(subtitleHandler, "/api/subtitle")).Methods("GET")

	public := api.PathPrefix("/public").Subrouter()
	public.PathPrefix("/dl").Handler(monkey(publicDlHandler, "/api/public/dl/")).Methods("GET")
	public.PathPrefix("/share").Handler(monkey(publicShareHandler, "/api/public/share/")).Methods("GET")

	return stripPrefix(server.BaseURL, r), nil
}
