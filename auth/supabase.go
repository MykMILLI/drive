package auth

import (
	"context"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	fberrors "github.com/filebrowser/filebrowser/v2/errors"
	"github.com/filebrowser/filebrowser/v2/settings"
	"github.com/filebrowser/filebrowser/v2/users"
)

// MethodSupabaseAuth is used to identify Supabase (GoTrue) auth.
const MethodSupabaseAuth settings.AuthMethod = "supabase"

// supabaseHTTPTimeout bounds every call made to the Supabase Auth server.
const supabaseHTTPTimeout = 10 * time.Second

// SupabaseAuth authenticates users against a (self-hosted) Supabase Auth
// server. Users sign in with email + password, a magic link or an OAuth
// provider configured in Supabase; on first sign-in a matching File Browser
// user is provisioned automatically, keyed by email address.
type SupabaseAuth struct {
	// URL is the public base URL of the Supabase gateway, e.g.
	// https://base.example.com (without /auth/v1).
	URL string `json:"url" yaml:"url"`
	// AnonKey is the Supabase anon (public) API key. It is only ever used
	// server-side, but it is not a secret.
	AnonKey string `json:"anonKey" yaml:"anonKey"`
	// Admins lists email addresses that are granted admin permissions.
	Admins []string `json:"admins" yaml:"admins"`
	// AllowedDomains, when not empty, restricts sign-in to email addresses
	// in these domains.
	AllowedDomains []string `json:"allowedDomains" yaml:"allowedDomains"`
	// Providers lists OAuth providers (google, github, azure, ...) to offer
	// on the login page. They must be enabled in Supabase as well.
	Providers []string `json:"providers" yaml:"providers"`
	// MagicLink enables passwordless sign-in links sent by Supabase.
	MagicLink bool `json:"magicLink" yaml:"magicLink"`
	// AllowLocal keeps local File Browser accounts working (e.g. the
	// original "admin" account) as a break-glass fallback.
	AllowLocal bool `json:"allowLocal" yaml:"allowLocal"`

	// client is overridable for tests.
	client *http.Client
}

type supabaseCred struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	AccessToken string `json:"accessToken"`
	// TokenHash is a one-time Supabase sign-in token handed over by Home Hub
	// or MILLITOP TV so a person who is already signed in there is signed in
	// to Drive too (single sign-on). It works once and expires quickly.
	TokenHash string `json:"tokenHash"`
}

// SignInError is a refusal with a reason that is safe to show the person
// (it never reveals anything they did not already prove they know). It still
// counts as os.ErrPermission, so callers answer 403.
type SignInError struct{ Reason string }

func (e *SignInError) Error() string { return e.Reason }

// Is makes errors.Is(err, os.ErrPermission) true.
func (e *SignInError) Is(target error) bool { return target == os.ErrPermission }

// tokenHashPattern is what a Supabase one-time token hash looks like.
var tokenHashPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{16,200}$`)

// gotrueError is the error body GoTrue sends back.
type gotrueError struct {
	Code    interface{} `json:"code"`
	ErrCode string      `json:"error_code"`
	Err     string      `json:"error"`
	Desc    string      `json:"error_description"`
	Msg     string      `json:"msg"`
	Message string      `json:"message"`
}

// reason reduces a GoTrue error body to a short machine word for the log,
// e.g. invalid_credentials, email_not_confirmed, user_banned.
func (g gotrueError) reason() string {
	for _, v := range []string{g.ErrCode, g.Err} {
		if v != "" {
			return v
		}
	}
	for _, v := range []string{g.Msg, g.Message, g.Desc} {
		if v != "" {
			return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(v), " ", "_"))
		}
	}
	return "unknown"
}

// signInRefusal turns a GoTrue refusal into what the person is told. Wrong
// password and unknown email stay the same answer on purpose.
func signInRefusal(reason string) error {
	switch {
	case strings.Contains(reason, "email_not_confirmed"):
		return &SignInError{Reason: "Your email address has not been confirmed yet. Open the confirmation email, or ask an admin to confirm it."}
	case strings.Contains(reason, "user_banned"):
		return &SignInError{Reason: "This account is disabled."}
	case strings.Contains(reason, "over_request_rate_limit") || strings.Contains(reason, "rate_limit"):
		return &SignInError{Reason: "Too many tries. Wait a minute and try again."}
	}
	return os.ErrPermission
}

// SupabaseUser is the subset of the GoTrue user object we rely on.
type SupabaseUser struct {
	ID           string                 `json:"id"`
	Email        string                 `json:"email"`
	AppMetadata  map[string]interface{} `json:"app_metadata"`
	UserMetadata map[string]interface{} `json:"user_metadata"`
}

type supabaseTokenResponse struct {
	AccessToken string       `json:"access_token"`
	User        SupabaseUser `json:"user"`
}

func (a *SupabaseAuth) httpClient() *http.Client {
	if a.client != nil {
		return a.client
	}
	return &http.Client{Timeout: supabaseHTTPTimeout}
}

// SetHTTPClient overrides the HTTP client used to reach Supabase.
func (a *SupabaseAuth) SetHTTPClient(c *http.Client) { a.client = c }

func (a *SupabaseAuth) endpoint(path string) string {
	return strings.TrimRight(a.URL, "/") + "/auth/v1" + path
}

// Auth implements Auther.
func (a *SupabaseAuth) Auth(r *http.Request, usr users.Store, stg *settings.Settings, srv *settings.Server) (*users.User, error) {
	if r.Body == nil {
		return nil, os.ErrPermission
	}

	var cred supabaseCred
	if err := json.NewDecoder(r.Body).Decode(&cred); err != nil {
		return nil, os.ErrPermission
	}

	if a.URL == "" || a.AnonKey == "" {
		return nil, errors.New("supabase auth is not configured: url and anonKey are required")
	}

	var (
		sbUser *SupabaseUser
		err    error
	)

	switch {
	case cred.TokenHash != "":
		sbUser, err = a.verifyTokenHash(cred.TokenHash)
	case cred.AccessToken != "":
		sbUser, err = a.GetUser(cred.AccessToken)
	case cred.Username != "" && cred.Password != "":
		if strings.Contains(cred.Username, "@") {
			sbUser, err = a.passwordGrant(strings.ToLower(strings.TrimSpace(cred.Username)), cred.Password)
		} else {
			err = os.ErrPermission
		}
		// Break-glass: fall back to local accounts when allowed.
		// A refusal that carries a reason (email not confirmed, ...) is shown
		// as is; only a plain wrong-password falls through to local accounts.
		var refusal *SignInError
		if errors.Is(err, os.ErrPermission) && !errors.As(err, &refusal) && a.AllowLocal {
			return localAuth(usr, srv, cred.Username, cred.Password)
		}
	default:
		return nil, os.ErrPermission
	}

	if err != nil {
		return nil, err
	}

	return a.provision(sbUser, usr, stg, srv)
}

func localAuth(usr users.Store, srv *settings.Server, username, password string) (*users.User, error) {
	u, err := usr.Get(srv.Root, srv.FollowExternalSymlinks, username)
	hash := dummyHash
	if err == nil {
		hash = u.Password
	}
	if !users.CheckPwd(password, hash) || err != nil {
		return nil, os.ErrPermission
	}
	return u, nil
}

func (a *SupabaseAuth) passwordGrant(email, password string) (*SupabaseUser, error) {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req, err := http.NewRequest(http.MethodPost, a.endpoint("/token?grant_type=password"), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", a.AnonKey)

	resp, err := a.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("supabase: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized ||
		resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnprocessableEntity ||
		resp.StatusCode == http.StatusTooManyRequests {
		var ge gotrueError
		_ = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&ge)
		// The reason (never the password) goes to the server log, so "my login
		// doesn't work" can be traced instead of guessed at.
		log.Printf("drive: supabase refused sign-in for %s: HTTP %d %s", email, resp.StatusCode, ge.reason())
		return nil, signInRefusal(ge.reason())
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("supabase: unexpected status %d: %s", resp.StatusCode, string(b))
	}

	var tr supabaseTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return nil, fmt.Errorf("supabase: decoding token response: %w", err)
	}
	if tr.User.Email == "" {
		return nil, os.ErrPermission
	}
	return &tr.User, nil
}

// verifyTokenHash redeems a one-time Supabase sign-in token (made by Home Hub
// or MILLITOP TV for a person who is already signed in there).
func (a *SupabaseAuth) verifyTokenHash(hash string) (*SupabaseUser, error) {
	hash = strings.TrimSpace(hash)
	if !tokenHashPattern.MatchString(hash) {
		return nil, os.ErrPermission
	}
	body, _ := json.Marshal(map[string]string{"type": "magiclink", "token_hash": hash})
	req, err := http.NewRequest(http.MethodPost, a.endpoint("/verify"), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", a.AnonKey)

	resp, err := a.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("supabase: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity:
		log.Printf("drive: supabase refused a one-time sign-in link: HTTP %d", resp.StatusCode)
		return nil, &SignInError{Reason: "That sign-in link has expired or was already used. Sign in with your email and password."}
	default:
		return nil, fmt.Errorf("supabase: unexpected status %d", resp.StatusCode)
	}

	var tr supabaseTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return nil, fmt.Errorf("supabase: decoding token response: %w", err)
	}
	if tr.User.Email == "" && tr.AccessToken != "" {
		return a.GetUser(tr.AccessToken)
	}
	if tr.User.Email == "" {
		return nil, os.ErrPermission
	}
	return &tr.User, nil
}

// GetUser validates a Supabase access token by asking the Auth server who it
// belongs to. This avoids having to share the JWT secret with File Browser.
func (a *SupabaseAuth) GetUser(accessToken string) (*SupabaseUser, error) {
	req, err := http.NewRequest(http.MethodGet, a.endpoint("/user"), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("apikey", a.AnonKey)

	resp, err := a.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("supabase: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden ||
		resp.StatusCode == http.StatusBadRequest {
		return nil, os.ErrPermission
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("supabase: unexpected status %d", resp.StatusCode)
	}

	var u SupabaseUser
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return nil, fmt.Errorf("supabase: decoding user: %w", err)
	}
	if u.Email == "" {
		return nil, os.ErrPermission
	}
	return &u, nil
}

// SendMagicLink asks Supabase to email a sign-in link. redirectTo must be in
// the Supabase "Redirect URLs" allow list. Existing users only.
func (a *SupabaseAuth) SendMagicLink(email, redirectTo string) error {
	if !a.MagicLink {
		return os.ErrPermission
	}
	if !a.emailAllowed(email) {
		// Pretend success so the endpoint can't be used to probe the policy.
		return nil
	}
	body, _ := json.Marshal(map[string]interface{}{"email": email, "create_user": false})
	u := a.endpoint("/otp")
	if redirectTo != "" {
		u += "?redirect_to=" + url.QueryEscape(redirectTo)
	}
	req, err := http.NewRequest(http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", a.AnonKey)

	resp, err := a.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("supabase: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return fberrors.ErrPermissionDenied
	}
	// Any other status is swallowed so unknown addresses are not revealed.
	return nil
}

func (a *SupabaseAuth) emailAllowed(email string) bool {
	if len(a.AllowedDomains) == 0 {
		return true
	}
	at := strings.LastIndex(email, "@")
	if at < 0 {
		return false
	}
	domain := strings.ToLower(email[at+1:])
	for _, d := range a.AllowedDomains {
		if strings.EqualFold(strings.TrimSpace(d), domain) {
			return true
		}
	}
	return false
}

func (a *SupabaseAuth) isAdmin(u *SupabaseUser) bool {
	for _, e := range a.Admins {
		if strings.EqualFold(strings.TrimSpace(e), u.Email) {
			return true
		}
	}
	// app_metadata can only be written with the service role key, so it is
	// safe to trust for authorization decisions.
	if v, ok := u.AppMetadata["drive_admin"].(bool); ok && v {
		return true
	}
	return false
}

func (a *SupabaseAuth) provision(sb *SupabaseUser, usr users.Store, stg *settings.Settings, srv *settings.Server) (*users.User, error) {
	email := strings.ToLower(strings.TrimSpace(sb.Email))
	if !a.emailAllowed(email) {
		// They already proved who they are, so saying why is not a leak.
		log.Printf("drive: %s signed in to Supabase but its domain is not in auth.supabaseAllowedDomains", email)
		return nil, &SignInError{Reason: "Your email domain is not allowed on this Drive. Ask an admin to add it."}
	}

	user, err := usr.Get(srv.Root, srv.FollowExternalSymlinks, email)
	exists := err == nil
	if err != nil && !errors.Is(err, fberrors.ErrNotExist) {
		return nil, err
	}

	// MILLITOP decides who may use Drive (tvadmin > App access). Addresses on the admin list
	// (the owner) always get in, so Drive can never lock its owner out.
	listed := a.isAdmin(sb)
	access, aerr := AccessChecker(context.Background(), email)
	switch {
	case aerr == nil && access.Level == "" && !listed:
		log.Printf("drive: %s signed in but Drive is not switched on for them in MILLITOP", email)
		return nil, &SignInError{Reason: "Drive isn't switched on for your account. Ask your household admin to turn it on in MILLITOP."}
	case aerr != nil && !exists && !listed:
		log.Printf("drive: could not check Drive access for new user %s: %v", email, aerr)
		return nil, &SignInError{Reason: "Drive can't check your access right now. Please try again in a minute."}
	case aerr != nil:
		// MILLITOP is unreachable: people who already use Drive keep what they had.
		log.Printf("drive: could not check Drive access for %s (keeping their current access): %v", email, aerr)
	}

	admin := listed || access.Level == "admin"
	if aerr != nil && exists && !listed {
		admin = user.Perm.Admin
	}
	if !exists {
		return a.createUser(usr, stg, srv, email, admin)
	}

	changed := []string{}
	if user.Perm.Admin != admin {
		user.Perm.Admin = admin
		if !admin {
			user.Perm.Execute = false
			user.Commands = []string{}
		}
		changed = append(changed, "Perm", "Commands")
	}
	// Only Drive admins see all of Drive; everyone else works in their own folder.
	if !admin && wholeDrive(user.Scope) {
		home, herr := privateHome(stg, srv, email)
		if herr != nil {
			return nil, herr
		}
		user.Scope = home
		changed = append(changed, "Scope")
	}
	if len(changed) > 0 {
		if err := usr.Update(user, changed...); err != nil {
			return nil, err
		}
	}
	return user, nil
}

// wholeDrive reports whether a scope is the whole of Drive's storage.
func wholeDrive(scope string) bool {
	s := strings.Trim(strings.TrimSpace(scope), "/")
	return s == "" || s == "."
}

func privateHome(stg *settings.Settings, srv *settings.Server, email string) (string, error) {
	home, err := stg.PrivateHome(email)
	if err != nil {
		return "", err
	}
	return stg.MakeUserDir(email, home, srv.Root)
}

func (a *SupabaseAuth) createUser(usr users.Store, setting *settings.Settings, srv *settings.Server, username string, admin bool) (*users.User, error) {
	const randomPasswordLength = settings.DefaultMinimumPasswordLength + 10
	pwd, err := users.RandomPwd(randomPasswordLength)
	if err != nil {
		return nil, err
	}

	hashed, err := users.ValidateAndHashPwd(pwd, setting.MinimumPasswordLength)
	if err != nil {
		return nil, err
	}

	user := &users.User{
		Username:     username,
		Password:     hashed,
		LockPassword: true,
	}
	setting.Defaults.Apply(user)
	user.Perm.Admin = admin
	if admin {
		derivedScope, err := setting.CreateUserHome(user, srv.Root, false)
		if err != nil {
			return nil, err
		}
		if err := usr.SaveProvisioned(user, derivedScope); err != nil {
			return nil, err
		}
		return user, nil
	}

	user.Perm.Execute = false
	user.Commands = []string{}
	// Everyone who isn't a Drive admin gets a private folder of their own, never the whole Drive.
	home, err := privateHome(setting, srv, username)
	if err != nil {
		return nil, err
	}
	user.Scope = home
	if err := usr.SaveProvisioned(user, true); err != nil {
		return nil, err
	}
	return user, nil
}
// LoginPage tells that Supabase auth requires a login page.
func (a *SupabaseAuth) LoginPage() bool {
	return true
}
