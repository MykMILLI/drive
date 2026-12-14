package fbhttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spf13/afero"

	"github.com/filebrowser/filebrowser/v2/users"
)

func TestStudyKeepsReadableCopiesInTheStudyFolder(t *testing.T) {
	fs := afero.NewMemMapFs()
	allow := func(string) bool { return true }

	p := studySaveCopy(fs, allow, "course.create", map[string]any{
		"course":        map[string]any{"title": "Fractions: Halves & Quarters"},
		"syllabus_text": "Week 1: halves",
	}, "", "")
	if p != "/Study/Fractions Halves Quarters/Syllabus.md" {
		t.Fatalf("syllabus path = %q", p)
	}
	b, _ := afero.ReadFile(fs, p)
	if !strings.Contains(string(b), "Week 1: halves") {
		t.Fatalf("syllabus = %q", b)
	}

	p = studySaveCopy(fs, allow, "lesson.start", map[string]any{
		"course": map[string]any{"title": "Fractions: Halves & Quarters"},
		"lesson": map[string]any{"position": float64(2), "title": "What is a half?", "objectives": []any{"Name a half"}},
		"content": map[string]any{
			"hook":     "Imagine a cookie.",
			"sections": []any{map[string]any{"heading": "Two equal parts", "body": "A half is one of two equal parts."}},
			"check":    []any{map[string]any{"prompt": "How many halves make a whole?", "choices": []any{"1", "2"}}},
		},
	}, "", "")
	b, _ = afero.ReadFile(fs, p)
	if p != "/Study/Fractions Halves Quarters/Lessons/02 What is a half.md" || !strings.Contains(string(b), "## Two equal parts") || strings.Contains(string(b), "answer") {
		t.Fatalf("lesson %q = %q", p, b)
	}

	// Graded work and report cards need to know the course they belong to.
	if p := studySaveCopy(fs, allow, "report.card", map[string]any{"report_card": map[string]any{"grade": "A"}}, "", ""); p != "" {
		t.Fatalf("report card without a course was saved at %q", p)
	}
	p = studySaveCopy(fs, allow, "assignment.submit", map[string]any{"submission": map[string]any{
		"score": float64(90), "max": float64(100),
		"feedback": map[string]any{"overall": "Lovely work.", "strengths": []any{"Detail"}},
	}}, "Fractions: Halves & Quarters", "Draw a half")
	b, _ = afero.ReadFile(fs, p)
	if p != "/Study/Fractions Halves Quarters/Graded work/Draw a half - graded.md" || !strings.Contains(string(b), "**Score:** 90 / 100") {
		t.Fatalf("graded %q = %q", p, b)
	}

	if p := studySaveCopy(fs, func(string) bool { return false }, "course.get", map[string]any{"course": map[string]any{"title": "X"}}, "", ""); p != "" {
		t.Fatalf("saved despite rules: %q", p)
	}
}

func TestStudyTellsMillitopWhoIsAsking(t *testing.T) {
	d := &data{user: &users.User{Username: "Rachel@Example.com"}}
	who := studyWho(d)
	if who["email"] != "rachel@example.com" || who["name"] != "Rachel" || who["kind"] != "adult" {
		t.Fatalf("who = %v", who)
	}
	d.user.Username = "kid one"
	d.user.Perm.Admin = true
	who = studyWho(d)
	if who["email"] != "kidone@drive.invalid" || who["kind"] != "admin" {
		t.Fatalf("who = %v", who)
	}
}

func TestStudyPassesMillitopErrorsOnReadably(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-drive-key") != "k" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"That book isn't one for kids."}`))
	}))
	defer srv.Close()
	req, _ := http.NewRequest(http.MethodPost, srv.URL, strings.NewReader("{}"))
	req.Header.Set("x-drive-key", "k")
	_, status, err := studyForward(context.Background(), httptest.NewRecorder(), req)
	if status != http.StatusForbidden || err == nil || err.Error() != "That book isn't one for kids." {
		t.Fatalf("status %d err %v", status, err)
	}
}

func TestStudyKeepsReadingsAndCertificates(t *testing.T) {
	fs := afero.NewMemMapFs()
	allow := func(string) bool { return true }
	reading := map[string]any{
		"lesson":  map[string]any{"position": float64(0), "title": "Zones & policies"},
		"reading": map[string]any{"title": "Zones", "text": "A zone groups interfaces.", "key_terms": []any{"zone"}, "references": []any{"FortiOS Administration Guide"}},
	}
	if p := studySaveCopy(fs, allow, "lesson.reading", reading, "", ""); p != "" {
		t.Fatalf("reading without a course was saved at %q", p)
	}
	p := studySaveCopy(fs, allow, "lesson.reading", reading, "FortiGate 40F", "")
	b, _ := afero.ReadFile(fs, p)
	if p != "/Study/FortiGate 40F/Readings/01 Zones policies.md" || !strings.Contains(string(b), "A zone groups interfaces.") || !strings.Contains(string(b), "## Key terms") {
		t.Fatalf("reading %q = %q", p, b)
	}
	p = studySaveCopy(fs, allow, "course.certificate", map[string]any{"certificate": map[string]any{"text": "# Certificate of Completion"}}, "FortiGate 40F", "")
	if p != "/Study/FortiGate 40F/Certificate.md" {
		t.Fatalf("certificate path = %q", p)
	}
	if p := studySaveCopy(fs, allow, "course.certificate", map[string]any{"certificate": nil}, "FortiGate 40F", ""); p != "" {
		t.Fatalf("saved a certificate that was not earned: %q", p)
	}
	for _, a := range []string{"lesson.reading", "lesson.discussion", "discussion.post", "exam.create", "course.audit", "course.certificate", "course.upgrade"} {
		if _, ok := studyActions[a]; !ok {
			t.Fatalf("action %s is not allowed through the proxy", a)
		}
	}
}
