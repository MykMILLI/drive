package fbhttp

import (
	"strings"
	"testing"
	"time"
)

func TestOfficeLinksAreSignedPerPersonAndFile(t *testing.T) {
	key := []byte("drive-signing-key")
	now := time.Unix(1_800_000_000, 0)
	c := officeClaims{User: 2, Path: "/Reports/Q4.docx", File: officeFileID("/users/rachel", "/Reports/Q4.docx"), Write: true, Exp: now.Add(time.Hour).Unix()}
	token := officeSign(key, c)

	got, err := officeVerify(key, token, now)
	if err != nil || got != c {
		t.Fatalf("round trip failed: %+v %v", got, err)
	}
	if _, err := officeVerify([]byte("other-key"), token, now); err == nil {
		t.Fatal("a link signed with another key was accepted")
	}
	body, sig, _ := strings.Cut(token, ".")
	if _, err := officeVerify(key, body[:len(body)-2]+"xx."+sig, now); err == nil {
		t.Fatal("a changed link was accepted")
	}
	if _, err := officeVerify(key, token, now.Add(2*time.Hour)); err == nil {
		t.Fatal("an expired link was accepted")
	}

	// The same file is one editing session for everyone; different files and people's folders differ.
	if officeFileID("/", "/users/rachel/Reports/Q4.docx") != c.File {
		t.Fatal("the same file should have the same id whoever opens it")
	}
	if officeFileID("/users/melody", "/Reports/Q4.docx") == c.File {
		t.Fatal("files in different people's folders must not share an id")
	}
	if !IsOfficeFile("Budget.XLSX") || !IsOfficeFile("deck.pptx") || IsOfficeFile("notes.txt") {
		t.Fatal("office file detection is wrong")
	}
}
