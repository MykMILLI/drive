package auth

import (
	"path/filepath"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/filebrowser/filebrowser/v2/settings"
	"github.com/filebrowser/filebrowser/v2/users"
)

// fakeGoTrue emulates the subset of the Supabase Auth API we call.
func fakeGoTrue(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("apikey") != "anon" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.URL.Path == "/auth/v1/token" && r.URL.Query().Get("grant_type") == "password":
			var b map[string]string
			_ = json.NewDecoder(r.Body).Decode(&b)
			if b["email"] == "unconfirmed@example.com" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"code":400,"error_code":"email_not_confirmed","msg":"Email not confirmed"}`))
				return
			}
			if b["password"] != "correct-horse" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "tok",
				"user":         map[string]any{"id": "u1", "email": b["email"], "app_metadata": map[string]any{}},
			})
		case r.URL.Path == "/auth/v1/verify":
			var b map[string]string
			_ = json.NewDecoder(r.Body).Decode(&b)
			if b["type"] != "magiclink" || b["token_hash"] != "goodtokenhash1234567890" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error_code":"otp_expired"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "tok",
				"user":         map[string]any{"id": "u4", "email": "Mykal.Mills@Millitop.net", "app_metadata": map[string]any{}},
			})
		case r.URL.Path == "/auth/v1/user":
			switch r.Header.Get("Authorization") {
			case "Bearer good":
				_, _ = w.Write([]byte(`{"id":"u2","email":"Oauth@Example.com","app_metadata":{}}`))
			case "Bearer admin":
				_, _ = w.Write([]byte(`{"id":"u3","email":"boss@example.com","app_metadata":{"drive_admin":true}}`))
			default:
				w.WriteHeader(http.StatusUnauthorized)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func supabaseReq(body string) *http.Request {
	r, _ := http.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	return r
}

func newSupabaseFixture(t *testing.T) (*SupabaseAuth, *mockUserStore, *settings.Settings, *settings.Server) {
	srvGo := fakeGoTrue(t)
	t.Cleanup(srvGo.Close)
	a := &SupabaseAuth{URL: srvGo.URL + "/", AnonKey: "anon", Admins: []string{"admin@example.com"}}
	store := &mockUserStore{users: map[string]*users.User{}}
	// Everyone may use Drive unless a test says otherwise (MILLITOP's answer is faked).
	setAccess(t, func(string) (DriveAccess, error) { return DriveAccess{Known: true, Level: "user"}, nil })
	stg := &settings.Settings{
		MinimumPasswordLength: settings.DefaultMinimumPasswordLength,
		Defaults: settings.UserDefaults{
			Scope: ".",
			Perm:  users.Permissions{Execute: true, Create: true, Share: true, Download: true},
		},
	}
	return a, store, stg, &settings.Server{Root: t.TempDir()}
}

func TestSupabasePasswordLoginProvisionsUser(t *testing.T) {
	a, store, stg, srv := newSupabaseFixture(t)

	u, err := a.Auth(supabaseReq(`{"username":"Alice@Example.com","password":"correct-horse"}`), store, stg, srv)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if u.Username != "alice@example.com" {
		t.Fatalf("expected lowercased email username, got %q", u.Username)
	}
	if u.Perm.Admin || u.Perm.Execute || !u.LockPassword {
		t.Fatalf("provisioned user has unsafe defaults: %+v", u.Perm)
	}
	if !u.Perm.Share {
		t.Fatalf("expected defaults to apply")
	}
}

func TestSupabaseWrongPasswordIsPermissionError(t *testing.T) {
	a, store, stg, srv := newSupabaseFixture(t)
	_, err := a.Auth(supabaseReq(`{"username":"alice@example.com","password":"nope"}`), store, stg, srv)
	if !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected ErrPermission, got %v", err)
	}
}

func TestSupabaseAccessTokenAndAdmin(t *testing.T) {
	a, store, stg, srv := newSupabaseFixture(t)

	u, err := a.Auth(supabaseReq(`{"accessToken":"good"}`), store, stg, srv)
	if err != nil || u.Username != "oauth@example.com" || u.Perm.Admin {
		t.Fatalf("unexpected result %+v %v", u, err)
	}

	u, err = a.Auth(supabaseReq(`{"accessToken":"admin"}`), store, stg, srv)
	if err != nil || !u.Perm.Admin {
		t.Fatalf("expected app_metadata.drive_admin to grant admin, got %+v %v", u, err)
	}

	if _, err := a.Auth(supabaseReq(`{"accessToken":"forged"}`), store, stg, srv); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected forged token to be rejected, got %v", err)
	}
}

func TestSupabaseAdminList(t *testing.T) {
	a, store, stg, srv := newSupabaseFixture(t)
	u, err := a.Auth(supabaseReq(`{"username":"ADMIN@example.com","password":"correct-horse"}`), store, stg, srv)
	if err != nil || !u.Perm.Admin {
		t.Fatalf("expected admin from list, got %+v %v", u, err)
	}
}

func TestSupabaseAllowedDomains(t *testing.T) {
	a, store, stg, srv := newSupabaseFixture(t)
	a.AllowedDomains = []string{"corp.com"}
	if _, err := a.Auth(supabaseReq(`{"username":"alice@example.com","password":"correct-horse"}`), store, stg, srv); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected domain restriction, got %v", err)
	}
}

func TestSupabaseLocalFallback(t *testing.T) {
	a, store, stg, srv := newSupabaseFixture(t)
	hash, _ := users.ValidateAndHashPwd("localpassword1", 12)
	store.users["admin"] = &users.User{Username: "admin", Password: hash}

	if _, err := a.Auth(supabaseReq(`{"username":"admin","password":"localpassword1"}`), store, stg, srv); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("local login must be refused unless AllowLocal, got %v", err)
	}
	a.AllowLocal = true
	u, err := a.Auth(supabaseReq(`{"username":"admin","password":"localpassword1"}`), store, stg, srv)
	if err != nil || u.Username != "admin" {
		t.Fatalf("expected local fallback, got %+v %v", u, err)
	}
	if _, err := a.Auth(supabaseReq(`{"username":"admin","password":"wrong"}`), store, stg, srv); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected wrong local password to fail, got %v", err)
	}
}

func TestSupabaseOneTimeLinkSignsIn(t *testing.T) {
	a, store, stg, srv := newSupabaseFixture(t)
	u, err := a.Auth(supabaseReq(`{"tokenHash":"goodtokenhash1234567890"}`), store, stg, srv)
	if err != nil || u.Username != "mykal.mills@millitop.net" {
		t.Fatalf("expected single sign-on, got %+v %v", u, err)
	}
	// A used, expired or malformed link is refused, with a reason for the first two.
	var se *SignInError
	if _, err := a.Auth(supabaseReq(`{"tokenHash":"expiredtokenhash123456"}`), store, stg, srv); !errors.As(err, &se) || !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected a SignInError, got %v", err)
	}
	if _, err := a.Auth(supabaseReq(`{"tokenHash":"../etc"}`), store, stg, srv); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected malformed token to be refused, got %v", err)
	}
}

func TestSupabaseUnconfirmedEmailSaysWhy(t *testing.T) {
	a, store, stg, srv := newSupabaseFixture(t)
	_, err := a.Auth(supabaseReq(`{"username":" Unconfirmed@Example.com ","password":"x"}`), store, stg, srv)
	var se *SignInError
	if !errors.As(err, &se) || !strings.Contains(se.Reason, "not been confirmed") {
		t.Fatalf("expected an email-not-confirmed reason, got %v", err)
	}
}

func TestSupabaseDomainRefusalSaysWhy(t *testing.T) {
	a, store, stg, srv := newSupabaseFixture(t)
	a.AllowedDomains = []string{"corp.com"}
	_, err := a.Auth(supabaseReq(`{"username":"alice@example.com","password":"correct-horse"}`), store, stg, srv)
	var se *SignInError
	if !errors.As(err, &se) || !strings.Contains(se.Reason, "domain") {
		t.Fatalf("expected a domain reason, got %v", err)
	}
}

func setAccess(t *testing.T, f func(email string) (DriveAccess, error)) {
	t.Helper()
	prev := AccessChecker
	AccessChecker = func(_ context.Context, email string) (DriveAccess, error) { return f(email) }
	t.Cleanup(func() { AccessChecker = prev })
}

func TestSupabaseDriveAccessComesFromMillitop(t *testing.T) {
	a, store, stg, srv := newSupabaseFixture(t)
	levels := map[string]string{"alice@example.com": "user", "oauth@example.com": ""}
	down := false
	setAccess(t, func(email string) (DriveAccess, error) {
		if down {
			return DriveAccess{}, ErrAccessUnavailable
		}
		return DriveAccess{Known: true, Level: levels[email]}, nil
	})

	// Not switched on in MILLITOP: refused, with a reason they can act on.
	_, err := a.Auth(supabaseReq(`{"accessToken":"good"}`), store, stg, srv)
	var refusal *SignInError
	if !errors.As(err, &refusal) || !strings.Contains(refusal.Reason, "isn't switched on") {
		t.Fatalf("expected a refusal, got %v", err)
	}

	// Switched on: their own private folder, never the whole Drive (the default scope here is ".").
	u, err := a.Auth(supabaseReq(`{"username":"alice@example.com","password":"correct-horse"}`), store, stg, srv)
	if err != nil || u.Scope != "/users/alice@example.com" || u.Perm.Admin {
		t.Fatalf("expected a private home, got %+v %v", u, err)
	}
	if _, statErr := os.Stat(filepath.Join(srv.Root, "users", "alice@example.com")); statErr != nil {
		t.Fatalf("home folder not created: %v", statErr)
	}

	// Made a Drive admin in MILLITOP, then back to a regular user.
	levels["alice@example.com"] = "admin"
	if u, _ = a.Auth(supabaseReq(`{"username":"alice@example.com","password":"correct-horse"}`), store, stg, srv); !u.Perm.Admin {
		t.Fatal("expected Drive admin")
	}
	levels["alice@example.com"] = "user"
	if u, _ = a.Auth(supabaseReq(`{"username":"alice@example.com","password":"correct-horse"}`), store, stg, srv); u.Perm.Admin || u.Perm.Execute {
		t.Fatalf("expected admin to be taken away, got %+v", u.Perm)
	}

	// Someone who used to see the whole Drive is moved into their own folder.
	store.users["alice@example.com"].Scope = "/"
	if u, _ = a.Auth(supabaseReq(`{"username":"alice@example.com","password":"correct-horse"}`), store, stg, srv); u.Scope != "/users/alice@example.com" {
		t.Fatalf("expected the private folder, got %q", u.Scope)
	}

	// MILLITOP unreachable: existing users keep their access, new people wait.
	down = true
	if _, err := a.Auth(supabaseReq(`{"username":"alice@example.com","password":"correct-horse"}`), store, stg, srv); err != nil {
		t.Fatalf("existing user locked out while MILLITOP was down: %v", err)
	}
	if _, err := a.Auth(supabaseReq(`{"username":"bob@example.com","password":"correct-horse"}`), store, stg, srv); !errors.As(err, &refusal) {
		t.Fatalf("expected new users to wait while access can't be checked, got %v", err)
	}
	// The owner (admin list) is never locked out.
	if u, err := a.Auth(supabaseReq(`{"username":"admin@example.com","password":"correct-horse"}`), store, stg, srv); err != nil || !u.Perm.Admin {
		t.Fatalf("owner locked out: %+v %v", u, err)
	}
}
