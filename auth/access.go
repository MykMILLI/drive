package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Drive asks MILLITOP (tvadmin) whether a person may use Drive, and at what level, every time they
// sign in. Access is decided per person in tvadmin's "App access" page; being able to sign in to
// MILLITOP does not by itself give Drive.

// DriveAccess is what MILLITOP says about one person.
type DriveAccess struct {
	// Known is false when MILLITOP has no account for this address.
	Known bool
	// Level is "", "user" (own private folder) or "admin" (all of Drive).
	Level string
}

// ErrAccessUnavailable means MILLITOP could not be asked (not set up, or not reachable).
var ErrAccessUnavailable = errors.New("drive access could not be checked")

// AccessChecker looks up a person's Drive access. Tests replace it.
var AccessChecker = millitopAccess

func accessSetting(env, file string) string {
	if v := strings.TrimSpace(os.Getenv(env)); v != "" {
		return v
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

var accessClient = &http.Client{Timeout: 8 * time.Second}

func millitopAccess(ctx context.Context, email string) (DriveAccess, error) {
	base := accessSetting("MAVAE_STUDY_URL", "/config/mavae/millitop_url")
	if base == "" {
		base = "https://tvadmin.millitop.net"
	}
	key := accessSetting("MAVAE_STUDY_KEY", "/config/mavae/drive_bridge_key")
	if key == "" {
		return DriveAccess{}, ErrAccessUnavailable
	}
	body, _ := json.Marshal(map[string]string{"email": email})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(base, "/")+"/api/drive/access", bytes.NewReader(body))
	if err != nil {
		return DriveAccess{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-drive-key", key)
	req.Header.Set("User-Agent", "Drive-Access/1")
	resp, err := accessClient.Do(req)
	if err != nil {
		return DriveAccess{}, fmt.Errorf("%w: %v", ErrAccessUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return DriveAccess{}, fmt.Errorf("%w: MILLITOP answered %d", ErrAccessUnavailable, resp.StatusCode)
	}
	var out struct {
		Known bool `json:"known"`
		Apps  struct {
			Drive any `json:"drive"`
		} `json:"apps"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return DriveAccess{}, fmt.Errorf("%w: %v", ErrAccessUnavailable, err)
	}
	level := ""
	switch v := out.Apps.Drive.(type) {
	case string:
		if v == "admin" || v == "user" {
			level = v
		}
	case bool:
		if v {
			level = "user"
		}
	}
	return DriveAccess{Known: out.Known, Level: level}, nil
}
