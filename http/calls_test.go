package fbhttp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestVideoMeetingTokensAreScopedToOneRoomAndPerson(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DRIVE_JITSI_URL", "https://meet.example.net/")
	t.Setenv("DRIVE_JITSI_SECRET", "meeting-secret")
	t.Setenv("DRIVE_CALLS_DIR", dir)
	now := time.Now().UTC()
	c := &Call{ID: randomToken(12), Title: "Weekly", Host: "mykal@example.com", Room: randomRoom(),
		Invitees: []string{"rachel@example.com"}, Start: now.Add(time.Hour), End: now.Add(2 * time.Hour)}

	if !strings.HasPrefix(c.Room, "mm") || len(c.Room) != 34 {
		t.Fatalf("room names should be long and unguessable, got %q", c.Room)
	}
	if !c.involves("Rachel@Example.com") || c.involves("stranger@example.com") || c.involves("") {
		t.Fatal("only the host and invited people are part of a meeting")
	}

	host, err := joinURL(c, "mykal", "mykal@example.com", true, now)
	if err != nil || !strings.HasPrefix(host, "https://meet.example.net/"+c.Room+"?jwt=") {
		t.Fatalf("host link: %q %v", host, err)
	}
	tok, _ := jwt.Parse(strings.SplitN(host, "jwt=", 2)[1], func(*jwt.Token) (any, error) { return []byte("meeting-secret"), nil })
	claims := tok.Claims.(jwt.MapClaims)
	if claims["room"] != c.Room || claims["aud"] != "millitop-meet" || claims["iss"] != "millitop-drive" || claims["moderator"] != true {
		t.Fatalf("unexpected claims: %v", claims)
	}
	exp := time.Unix(int64(claims["exp"].(float64)), 0)
	if exp.After(c.End.Add(2*time.Hour+time.Minute)) || exp.Before(c.End) {
		t.Fatalf("the token should last the meeting plus a short margin, got %v", exp)
	}

	guest, _ := joinURL(c, "Dana (guest)", "", false, now)
	gt, _ := jwt.Parse(strings.SplitN(guest, "jwt=", 2)[1], func(*jwt.Token) (any, error) { return []byte("meeting-secret"), nil })
	if gt.Claims.(jwt.MapClaims)["moderator"] != false {
		t.Fatal("guests are never moderators")
	}
	if _, err := joinURL(c, "late", "", false, c.End.Add(3*time.Hour)); err == nil {
		t.Fatal("a finished meeting must not hand out tokens")
	}
	t.Setenv("DRIVE_JITSI_SECRET", "")
	if _, err := joinURL(c, "x", "x@example.com", false, now); err == nil {
		t.Fatal("without the shared secret there are no links")
	}
}

func TestGuestLinksExpireAndCannotBeForged(t *testing.T) {
	key := []byte("drive-key")
	now := time.Unix(1_800_000_000, 0)
	link := guestSign(key, guestClaims{Call: "abc", Exp: now.Add(time.Hour).Unix()})
	if got, err := guestVerify(key, link, now); err != nil || got.Call != "abc" {
		t.Fatalf("round trip: %v %v", got, err)
	}
	if _, err := guestVerify([]byte("other"), link, now); err == nil {
		t.Fatal("link signed with another key accepted")
	}
	if _, err := guestVerify(key, link, now.Add(2*time.Hour)); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expired link accepted: %v", err)
	}
	// A guest link isn't an office link and vice versa (different signing purpose).
	if _, err := officeVerify(key, link, now); err == nil {
		t.Fatal("a guest link was accepted as an office link")
	}
}

func TestMeetingStoreKeepsRecordsAndFindsMyMeetings(t *testing.T) {
	dir := t.TempDir()
	s := &callStore{dir: dir}
	now := time.Now().UTC()
	mine := &Call{ID: randomToken(12), Host: "a@example.com", Invitees: []string{"b@example.com"}, Start: now.Add(time.Hour), End: now.Add(2 * time.Hour)}
	old := &Call{ID: randomToken(12), Host: "a@example.com", Start: now.Add(-72 * time.Hour), End: now.Add(-71 * time.Hour)}
	other := &Call{ID: randomToken(12), Host: "c@example.com", Start: now.Add(time.Hour), End: now.Add(2 * time.Hour)}
	for _, c := range []*Call{mine, old, other} {
		if err := s.save(c); err != nil {
			t.Fatal(err)
		}
	}
	got := s.callsFor("B@example.com", now.Add(-24*time.Hour), now.Add(24*time.Hour))
	if len(got) != 1 || got[0].ID != mine.ID {
		t.Fatalf("expected only the meeting b is invited to, got %d", len(got))
	}
	if _, err := s.get("../../etc/passwd"); err == nil {
		t.Fatal("ids must not reach outside the folder")
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o600); err != nil || len(s.all()) != 3 {
		t.Fatal("other files in the folder must be ignored")
	}
	if cleanEmails([]string{"A@x.com", "a@x.com", "bad", "Host@x.com", " b@x.com "}, "host@x.com")[0] != "a@x.com" {
		t.Fatal("invitees should be tidied")
	}
}
