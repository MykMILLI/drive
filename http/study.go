package fbhttp

// Study: Mavae the teacher in Drive (courses, syllabus, lessons, quizzes,
// assignments, grades, report cards and the book library). Mavae's brain lives
// in MILLITOP (server/mavae-study.mjs); Drive passes each request on as the
// signed-in user with a shared key, and keeps a readable copy of the
// syllabus, lessons, graded work and report cards in that user's /Study folder.
//
//   POST /api/study          {action, args, copy?: {course, title}}  -> MILLITOP's answer
//   POST /api/study/upload   raw EPUB/PDF/text body, ?name=&audience=
//   POST /api/study/submit   hand in work as a file: raw body (?name=) or a file in Drive (?path=);
//                            ?assignmentId=&course=&title= -> graded like typed work
//
// Settings: MAVAE_STUDY_URL (or /config/mavae/millitop_url) and the shared key
// MAVAE_STUDY_KEY (or /config/mavae/drive_bridge_key; the same key is
// /run/secrets/drive_bridge_key on the MILLITOP dashboard).

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"github.com/spf13/afero"
)

const studyRoot = "/Study"

// Actions MILLITOP knows, and how long each may take (anything that writes with the model is slow).
var studyActions = map[string]time.Duration{
	"library": 30 * time.Second, "book.add_text": 2 * time.Minute, "course.create": 8 * time.Minute,
	"course.get": 30 * time.Second, "course.rebuild": 30 * time.Second, "lesson.plan": 6 * time.Minute,
	"course.enrol": 30 * time.Second, "lesson.start": 8 * time.Minute,
	"lesson.ask": 3 * time.Minute, "lesson.check": 3 * time.Minute, "quiz.create": 5 * time.Minute,
	"quiz.get": 30 * time.Second, "quiz.submit": 3 * time.Minute, "assignment.create": 3 * time.Minute,
	"assignment.submit": 4 * time.Minute, "grades": 30 * time.Second, "report.card": 4 * time.Minute,
	"story.start": 5 * time.Minute, "story.next": 4 * time.Minute, "story.ask": 2 * time.Minute,
	"story.get": 30 * time.Second, "story.list": 30 * time.Second, "book.read": 2 * time.Minute,
	"story.audio": 30 * time.Second, "audio.prepare": 30 * time.Second, "audio.ready": 30 * time.Second,
	// The live classroom (whiteboard slides, questions, labs and the exit ticket).
	"course.schedule": 30 * time.Second, "class.start": 90 * time.Second, "class.ask": 3 * time.Minute,
	"class.lab": 3 * time.Minute, "class.progress": 30 * time.Second, "class.check": 3 * time.Minute,
	"class.prepare": 30 * time.Second,
	// The school: readings, discussions, midterm/final exams, the quality audit and the certificate.
	// Readings and exams are written by the model (several tries when a draft fails review), so they may take a while.
	"lesson.reading": 8 * time.Minute, "lesson.discussion": 6 * time.Minute, "discussion.post": 3 * time.Minute,
	"exam.create": 8 * time.Minute, "course.audit": 30 * time.Second, "course.certificate": 30 * time.Second,
	"course.upgrade": 30 * time.Second,
	"course.import":  60 * time.Second,
}

const studyMaxUpload = 250 << 20

func studySetting(env, file string) string {
	if v := strings.TrimSpace(os.Getenv(env)); v != "" {
		return v
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func studyConfig() (base, key string) {
	base = studySetting("MAVAE_STUDY_URL", "/config/mavae/millitop_url")
	if base == "" {
		base = "https://tvadmin.millitop.net"
	}
	return strings.TrimRight(base, "/"), studySetting("MAVAE_STUDY_KEY", "/config/mavae/drive_bridge_key")
}

// studyWho is how MILLITOP knows this person: MILLITOP sign-ins use the email as the username.
func studyWho(d *data) map[string]string {
	name := d.user.Username
	email := strings.ToLower(strings.TrimSpace(name))
	if !strings.Contains(email, "@") {
		email = studyStemEmail(email) + "@drive.invalid"
	}
	display := name
	if at := strings.Index(display, "@"); at > 0 {
		display = display[:at]
	}
	kind := "adult"
	if d.user.Perm.Admin {
		kind = "admin"
	}
	return map[string]string{"email": email, "name": display, "kind": kind}
}

func studyStemEmail(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "drive-user"
	}
	return b.String()
}

func studyFail(w http.ResponseWriter, status int, message string) (int, error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
	return 0, nil
}

var studyClient = &http.Client{}

// studyForward sends a request to MILLITOP and copies its answer (status and JSON) back.
func studyForward(ctx context.Context, w http.ResponseWriter, req *http.Request) ([]byte, int, error) {
	resp, err := studyClient.Do(req.WithContext(ctx))
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, http.StatusGatewayTimeout, errors.New("Mavae is still working on that. Give her a minute and try again.")
		}
		return nil, http.StatusBadGateway, errors.New("I can't reach Mavae right now.")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, http.StatusBadGateway, errors.New("Mavae's answer was cut off. Please try again.")
	}
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(body, &e)
		if e.Error == "" {
			e.Error = "Mavae couldn't finish that. Please try again."
		}
		return nil, resp.StatusCode, errors.New(e.Error)
	}
	return body, http.StatusOK, nil
}

var studyHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	base, key := studyConfig()
	if key == "" {
		return studyFail(w, http.StatusServiceUnavailable, "Study isn't connected to Mavae yet.")
	}
	var in struct {
		Action string          `json:"action"`
		Args   json.RawMessage `json:"args"`
		Copy   struct {
			Course string `json:"course"`
			Title  string `json:"title"`
		} `json:"copy"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&in); err != nil {
		return studyFail(w, http.StatusBadRequest, "That request didn't make sense.")
	}
	timeout, ok := studyActions[in.Action]
	if !ok {
		return studyFail(w, http.StatusBadRequest, "Unknown study action.")
	}
	args := in.Args
	if len(args) == 0 || string(args) == "null" {
		args = json.RawMessage("{}")
	}
	payload, _ := json.Marshal(map[string]any{"user": studyWho(d), "action": in.Action, "args": args})
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	req, err := http.NewRequest(http.MethodPost, base+"/api/drive/mavae/study", bytes.NewReader(payload))
	if err != nil {
		return http.StatusInternalServerError, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-drive-key", key)
	req.Header.Set("User-Agent", "Drive-Study/1")
	body, status, ferr := studyForward(ctx, w, req)
	if ferr != nil {
		return studyFail(w, status, ferr.Error())
	}
	var reply map[string]any
	if err := json.Unmarshal(body, &reply); err != nil {
		return studyFail(w, http.StatusBadGateway, "Mavae sent back something unexpected.")
	}
	if d.user.Perm.Create {
		if saved := studySaveCopy(d.user.Fs, d.Check, in.Action, reply, in.Copy.Course, in.Copy.Title); saved != "" {
			reply["saved"] = saved
		}
	}
	return renderJSON(w, r, reply)
})

// studySpeechHandler voices what Mavae says in class (her MILLITOP voice), returned as MP3.
var studySpeechHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	base, key := studyConfig()
	if key == "" {
		return studyFail(w, http.StatusServiceUnavailable, "Study isn't connected to Mavae yet.")
	}
	var in struct {
		Text string `json:"text"`
		Mood string `json:"mood"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in); err != nil || strings.TrimSpace(in.Text) == "" {
		return studyFail(w, http.StatusBadRequest, "Nothing to say.")
	}
	if len(in.Text) > 4000 {
		in.Text = in.Text[:4000]
	}
	body := map[string]string{"text": in.Text}
	if mood := mavaeOneLine(in.Mood, 40); mood != "" {
		body["mood"] = mood
	}
	payload, _ := json.Marshal(body)
	// Under Cloudflare's 100 s limit; the dashboard falls back to her quicker voice well before this.
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/drive/mavae/speech", bytes.NewReader(payload))
	if err != nil {
		return http.StatusInternalServerError, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-drive-key", key)
	req.Header.Set("User-Agent", "Drive-Study/1")
	resp, err := studyClient.Do(req)
	if err != nil {
		return studyFail(w, http.StatusBadGateway, "Mavae's voice isn't reachable right now.")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent {
		w.WriteHeader(http.StatusNoContent)
		return 0, nil
	}
	if resp.StatusCode != http.StatusOK {
		return studyFail(w, resp.StatusCode, "Mavae's voice is resting right now.")
	}
	audio, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return studyFail(w, http.StatusBadGateway, "Mavae's voice was cut off.")
	}
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, err = w.Write(audio)
	return 0, err
})

// studyListenHandler turns what the student said in class (a short recording) into text, on MILLITOP's AI server.
var studyListenHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	base, key := studyConfig()
	if key == "" {
		return studyFail(w, http.StatusServiceUnavailable, "Study isn't connected to Mavae yet.")
	}
	const maxAudio = 12 << 20
	audio, err := io.ReadAll(io.LimitReader(r.Body, maxAudio+1))
	if err != nil || len(audio) == 0 {
		return studyFail(w, http.StatusBadRequest, "No recording was sent.")
	}
	if len(audio) > maxAudio {
		return studyFail(w, http.StatusRequestEntityTooLarge, "That recording is too long.")
	}
	q := url.Values{}
	if prompt := mavaeOneLine(r.URL.Query().Get("prompt"), 400); prompt != "" {
		q.Set("prompt", prompt)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/drive/mavae/listen?"+q.Encode(), bytes.NewReader(audio))
	if err != nil {
		return http.StatusInternalServerError, err
	}
	ct := r.Header.Get("Content-Type")
	if ct == "" || len(ct) > 100 {
		ct = "application/octet-stream"
	}
	req.Header.Set("Content-Type", ct)
	req.Header.Set("x-drive-key", key)
	req.Header.Set("User-Agent", "Drive-Study/1")
	body, status, ferr := studyForward(ctx, w, req)
	if ferr != nil {
		return studyFail(w, status, ferr.Error())
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, err = w.Write(body)
	return 0, err
})

var studyUploadHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	base, key := studyConfig()
	if key == "" {
		return studyFail(w, http.StatusServiceUnavailable, "Study isn't connected to Mavae yet.")
	}
	if r.ContentLength > studyMaxUpload {
		return studyFail(w, http.StatusRequestEntityTooLarge, "That file is too large (250 MB at most).")
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, studyMaxUpload+1))
	if err != nil || len(raw) == 0 {
		return studyFail(w, http.StatusBadRequest, "No file was sent.")
	}
	if len(raw) > studyMaxUpload {
		return studyFail(w, http.StatusRequestEntityTooLarge, "That file is too large (250 MB at most).")
	}
	q := url.Values{}
	q.Set("name", mavaeOneLine(r.URL.Query().Get("name"), 300))
	if a := r.URL.Query().Get("audience"); a == "kids" || a == "adults" {
		q.Set("audience", a)
	}
	who, _ := json.Marshal(studyWho(d))
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Minute)
	defer cancel()
	req, err := http.NewRequest(http.MethodPost, base+"/api/drive/mavae/study/upload?"+q.Encode(), bytes.NewReader(raw))
	if err != nil {
		return http.StatusInternalServerError, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("x-drive-key", key)
	req.Header.Set("x-mavae-member", base64.StdEncoding.EncodeToString(who))
	req.Header.Set("User-Agent", "Drive-Study/1")
	body, status, ferr := studyForward(ctx, w, req)
	if ferr != nil {
		return studyFail(w, status, ferr.Error())
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, err = w.Write(body)
	return 0, err
})

const studyMaxSubmission = 25 << 20

// studySubmitHandler hands in work as a file: one uploaded now, or one already in the person's
// Drive (read as them, under their rules). Mavae reads the text out of it and grades it.
var studySubmitHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	base, key := studyConfig()
	if key == "" {
		return studyFail(w, http.StatusServiceUnavailable, "Study isn't connected to Mavae yet.")
	}
	q := r.URL.Query()
	assignment := strings.TrimSpace(q.Get("assignmentId"))
	if assignment == "" || len(assignment) > 64 {
		return studyFail(w, http.StatusBadRequest, "Which assignment is this for?")
	}
	name := mavaeOneLine(q.Get("name"), 300)
	var raw []byte
	if p := q.Get("path"); p != "" {
		p = path.Clean("/" + p)
		if !d.user.Perm.Download || !d.Check(p) {
			return studyFail(w, http.StatusForbidden, "You can't hand in that file.")
		}
		info, err := d.user.Fs.Stat(p)
		if err != nil || info.IsDir() {
			return studyFail(w, http.StatusNotFound, "I couldn't find that file in your Drive.")
		}
		if info.Size() > studyMaxSubmission {
			return studyFail(w, http.StatusRequestEntityTooLarge, "That file is too large to hand in (25 MB at most).")
		}
		f, err := d.user.Fs.Open(p)
		if err != nil {
			return studyFail(w, http.StatusNotFound, "I couldn't open that file.")
		}
		raw, err = io.ReadAll(io.LimitReader(f, studyMaxSubmission+1))
		_ = f.Close()
		if err != nil {
			return studyFail(w, http.StatusInternalServerError, "I couldn't read that file.")
		}
		name = path.Base(p)
	} else {
		if r.ContentLength > studyMaxSubmission {
			return studyFail(w, http.StatusRequestEntityTooLarge, "That file is too large to hand in (25 MB at most).")
		}
		var err error
		raw, err = io.ReadAll(io.LimitReader(r.Body, studyMaxSubmission+1))
		if err != nil {
			return studyFail(w, http.StatusBadRequest, "The file didn't arrive. Please try again.")
		}
	}
	if len(raw) == 0 {
		return studyFail(w, http.StatusBadRequest, "That file is empty.")
	}
	if len(raw) > studyMaxSubmission {
		return studyFail(w, http.StatusRequestEntityTooLarge, "That file is too large to hand in (25 MB at most).")
	}
	if name == "" {
		name = "work"
	}
	fq := url.Values{}
	fq.Set("assignmentId", assignment)
	fq.Set("name", name)
	who, _ := json.Marshal(studyWho(d))
	ctx, cancel := context.WithTimeout(r.Context(), studyActions["assignment.submit"])
	defer cancel()
	req, err := http.NewRequest(http.MethodPost, base+"/api/drive/mavae/study/submit?"+fq.Encode(), bytes.NewReader(raw))
	if err != nil {
		return http.StatusInternalServerError, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("x-drive-key", key)
	req.Header.Set("x-mavae-member", base64.StdEncoding.EncodeToString(who))
	req.Header.Set("User-Agent", "Drive-Study/1")
	body, status, ferr := studyForward(ctx, w, req)
	if ferr != nil {
		return studyFail(w, status, ferr.Error())
	}
	var reply map[string]any
	if err := json.Unmarshal(body, &reply); err != nil {
		return studyFail(w, http.StatusBadGateway, "Mavae sent back something unexpected.")
	}
	if d.user.Perm.Create {
		if saved := studySaveCopy(d.user.Fs, d.Check, "assignment.submit", reply, mavaeOneLine(q.Get("course"), 200), mavaeOneLine(q.Get("title"), 200)); saved != "" {
			reply["saved"] = saved
		}
	}
	return renderJSON(w, r, reply)
})

// ------------------------------------------------------------------ readable copies

// studySaveCopy writes the part of an answer worth keeping into /Study/<Course>/ as Markdown.
// Returns the path written, or "" when nothing is kept for this action (or saving failed:
// the answer still goes back to the person).
func studySaveCopy(fs afero.Fs, allowed func(string) bool, action string, reply map[string]any, courseHint, titleHint string) string {
	str := func(m map[string]any, k string) string { s, _ := m[k].(string); return strings.TrimSpace(s) }
	obj := func(m map[string]any, k string) map[string]any { o, _ := m[k].(map[string]any); return o }
	list := func(m map[string]any, k string) []any { l, _ := m[k].([]any); return l }
	courseDir := func(title string) string {
		if title == "" {
			title = courseHint
		}
		return path.Join(studyRoot, mavaeStem(title))
	}
	var p, text string
	switch action {
	case "course.create", "course.get":
		c := obj(reply, "course")
		if c == nil {
			return ""
		}
		p = path.Join(courseDir(str(c, "title")), "Syllabus.md")
		text = fmt.Sprintf("# %s\n\n%s\n", str(c, "title"), str(reply, "syllabus_text"))
	case "lesson.start":
		c, l, content := obj(reply, "course"), obj(reply, "lesson"), obj(reply, "content")
		if c == nil || l == nil || content == nil {
			return ""
		}
		pos, _ := l["position"].(float64)
		p = path.Join(courseDir(str(c, "title")), "Lessons", fmt.Sprintf("%02d %s.md", int(pos), mavaeStem(str(l, "title"))))
		var b strings.Builder
		fmt.Fprintf(&b, "# Lesson %d: %s\n\n", int(pos), str(l, "title"))
		if objs := list(l, "objectives"); len(objs) > 0 {
			b.WriteString("**You will be able to:**\n\n")
			for _, o := range objs {
				fmt.Fprintf(&b, "- %v\n", o)
			}
			b.WriteString("\n")
		}
		if h := str(content, "hook"); h != "" {
			fmt.Fprintf(&b, "%s\n\n", h)
		}
		for _, s := range list(content, "sections") {
			if sec, ok := s.(map[string]any); ok {
				fmt.Fprintf(&b, "## %s\n\n%s\n\n", str(sec, "heading"), str(sec, "body"))
				if ex := str(sec, "example"); ex != "" {
					fmt.Fprintf(&b, "> Example: %s\n\n", ex)
				}
			}
		}
		if a := str(content, "activity"); a != "" {
			fmt.Fprintf(&b, "## Try this\n\n%s\n\n", a)
		}
		if s := str(content, "summary"); s != "" {
			fmt.Fprintf(&b, "## Remember\n\n%s\n\n", s)
		}
		if qs := list(content, "check"); len(qs) > 0 {
			b.WriteString("## Check what you learned\n\n")
			for i, q := range qs {
				if qm, ok := q.(map[string]any); ok {
					fmt.Fprintf(&b, "%d. %s\n", i+1, str(qm, "prompt"))
					for _, ch := range list(qm, "choices") {
						fmt.Fprintf(&b, "   - %v\n", ch)
					}
				}
			}
		}
		text = b.String()
	case "lesson.plan":
		c, l := obj(reply, "course"), obj(reply, "lesson")
		if c == nil || l == nil || str(reply, "plan_text") == "" {
			return ""
		}
		pos, _ := l["position"].(float64)
		p = path.Join(courseDir(str(c, "title")), "Lesson plans", fmt.Sprintf("%02d %s.md", int(pos)+1, mavaeStem(str(l, "title"))))
		text = str(reply, "plan_text") + "\n"
	case "assignment.submit":
		s := obj(reply, "submission")
		fb := obj(s, "feedback")
		if s == nil || fb == nil {
			return ""
		}
		title := titleHint
		if title == "" {
			title = "Assignment"
		}
		p = path.Join(courseDir(""), "Graded work", mavaeStem(title)+" - graded.md")
		var b strings.Builder
		fmt.Fprintf(&b, "# %s (graded)\n\n**Score:** %v / %v\n\n", title, s["score"], s["max"])
		if o := str(fb, "overall"); o != "" {
			fmt.Fprintf(&b, "%s\n\n", o)
		}
		for _, c := range list(fb, "criteria") {
			if cm, ok := c.(map[string]any); ok {
				fmt.Fprintf(&b, "- **%s**: %v. %s\n", str(cm, "criterion"), cm["score"], str(cm, "comment"))
			}
		}
		studyBullets(&b, "Strengths", list(fb, "strengths"))
		studyBullets(&b, "Next steps", list(fb, "next_steps"))
		text = b.String()
	case "report.card":
		rc := obj(reply, "report_card")
		if rc == nil {
			return ""
		}
		p = path.Join(courseDir(""), "Report cards", "Report card "+time.Now().Format("2006-01-02")+".md")
		var b strings.Builder
		fmt.Fprintf(&b, "# Report card: %s\n\n", courseHint)
		if g := str(rc, "grade"); g != "" {
			fmt.Fprintf(&b, "**Grade:** %s\n\n", g)
		}
		if c := str(rc, "comment"); c != "" {
			fmt.Fprintf(&b, "%s\n\n", c)
		}
		studyBullets(&b, "Strengths", list(rc, "strengths"))
		studyBullets(&b, "Focus next", list(rc, "focus"))
		text = b.String()
	case "lesson.reading":
		l, rd := obj(reply, "lesson"), obj(reply, "reading")
		if l == nil || rd == nil || str(rd, "text") == "" {
			return ""
		}
		pos, _ := l["position"].(float64)
		p = path.Join(courseDir(""), "Readings", fmt.Sprintf("%02d %s.md", int(pos)+1, mavaeStem(str(l, "title"))))
		var b strings.Builder
		fmt.Fprintf(&b, "# Reading %d: %s\n\n%s\n", int(pos)+1, str(rd, "title"), str(rd, "text"))
		studyBullets(&b, "Key terms", list(rd, "key_terms"))
		studyBullets(&b, "References", list(rd, "references"))
		text = b.String()
	case "course.certificate":
		cert := obj(reply, "certificate")
		if cert == nil || str(cert, "text") == "" {
			return ""
		}
		p = path.Join(courseDir(""), "Certificate.md")
		text = str(cert, "text") + "\n"
	default:
		return ""
	}
	if (action == "assignment.submit" || action == "report.card" || action == "lesson.reading" || action == "course.certificate") && strings.TrimSpace(courseHint) == "" {
		return ""
	}
	if err := studyWrite(fs, allowed, p, []byte(text)); err != nil {
		return ""
	}
	return p
}

func studyBullets(b *strings.Builder, title string, items []any) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(b, "\n## %s\n\n", title)
	for _, it := range items {
		fmt.Fprintf(b, "- %v\n", it)
	}
}

// studyWrite replaces a file Mavae keeps in /Study (written to a temp file, then renamed).
func studyWrite(fs afero.Fs, allowed func(string) bool, p string, data []byte) error {
	if !strings.HasPrefix(p, studyRoot+"/") || !allowed(p) || !allowed(path.Dir(p)) {
		return errMavaeDenied
	}
	if err := fs.MkdirAll(path.Dir(p), 0o750); err != nil {
		return err
	}
	tmp := path.Join(path.Dir(p), ".study-"+fmt.Sprint(time.Now().UnixNano())+".tmp")
	if err := afero.WriteFile(fs, tmp, data, 0o640); err != nil {
		return err
	}
	if err := fs.Rename(tmp, p); err != nil {
		_ = fs.Remove(tmp)
		return err
	}
	return nil
}
