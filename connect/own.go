package connect

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/filebrowser/filebrowser/v2/caldav"
)

const (
	maxOwnEvents = 5000
	maxOwnBytes  = 16 << 20
)

type ownEvent struct {
	Data      string    `json:"data"`
	ETag      string    `json:"etag"`
	Start     time.Time `json:"start"`
	End       time.Time `json:"end"`
	Recurring bool      `json:"recurring,omitempty"`
}

type ownFile struct {
	Events map[string]ownEvent `json:"events"`
}

func etagOf(data string) string {
	sum := sha256.Sum256([]byte(data))
	return `"` + hex.EncodeToString(sum[:8]) + `"`
}

func (h *Hub) loadOwn(email string) ownFile {
	f := ownFile{Events: map[string]ownEvent{}}
	if b, err := os.ReadFile(h.path(Key(email), "own")); err == nil {
		_ = json.Unmarshal(b, &f)
	}
	if f.Events == nil {
		f.Events = map[string]ownEvent{}
	}
	return f
}

func toObject(name string, e ownEvent) caldav.Object {
	return caldav.Object{Name: name, ETag: e.ETag, Data: e.Data, Start: e.Start, End: e.End, Recurring: e.Recurring}
}

// OwnObjects lists the events calendar apps have saved in the Drive calendar.
func (h *Hub) OwnObjects(email string) []caldav.Object {
	h.mu.Lock()
	f := h.loadOwn(email)
	h.mu.Unlock()
	out := make([]caldav.Object, 0, len(f.Events))
	for n, e := range f.Events {
		out = append(out, toObject(n, e))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// OwnICS returns the saved events as iCalendar text, for showing in the Drive calendar.
func (h *Hub) OwnICS(email string) []string {
	objs := h.OwnObjects(email)
	out := make([]string, 0, len(objs))
	for _, o := range objs {
		out = append(out, o.Data)
	}
	return out
}

// OwnPut saves an event. created is true when the name was new.
func (h *Hub) OwnPut(email, name, data string) (*caldav.Object, bool, error) {
	info, err := caldav.Parse(data)
	if err != nil {
		return nil, false, err
	}
	if !caldav.ValidObjectName(name) {
		return nil, false, caldav.ErrInvalid
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	f := h.loadOwn(email)
	_, existed := f.Events[name]
	if !existed && len(f.Events) >= maxOwnEvents {
		return nil, false, caldav.ErrLimit
	}
	total := len(data)
	for n, e := range f.Events {
		if n != name {
			total += len(e.Data)
		}
	}
	if total > maxOwnBytes {
		return nil, false, caldav.ErrLimit
	}
	e := ownEvent{Data: data, ETag: etagOf(data), Start: info.Start, End: info.End, Recurring: info.Recurring}
	f.Events[name] = e
	if err := writeJSON(h.path(Key(email), "own"), f); err != nil {
		return nil, false, err
	}
	o := toObject(name, e)
	return &o, !existed, nil
}

// OwnDelete removes an event.
func (h *Hub) OwnDelete(email, name string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	f := h.loadOwn(email)
	if _, ok := f.Events[name]; !ok {
		return caldav.ErrNotFound
	}
	delete(f.Events, name)
	return writeJSON(h.path(Key(email), "own"), f)
}

// ------------------------------------------------------------------ the CalDAV backend

// Calendar addresses.
const (
	CalEvents   = "events"
	CalMeetings = "meetings"
)

// Backend serves one person's two calendars to calendar apps: "Drive" (read and write; events
// the apps create are kept here) and "Drive meetings and projects" (read only, always current).
type Backend struct {
	hub      *Hub
	email    string
	meetings func() []caldav.Event
	memo     []caldav.Object
	memoDone bool
}

// Backend makes the CalDAV backend for one person. meetings is called at most once per
// request, and should return their meetings and project dates.
func (h *Hub) Backend(email string, meetings func() []caldav.Event) *Backend {
	return &Backend{hub: h, email: strings.ToLower(strings.TrimSpace(email)), meetings: meetings}
}

// Calendars implements caldav.Backend.
func (b *Backend) Calendars() []caldav.Calendar {
	return []caldav.Calendar{
		{ID: CalEvents, Name: "Drive", Color: "#0b6bcb"},
		{ID: CalMeetings, Name: "Drive meetings and projects", Color: "#5e35b1", ReadOnly: true},
	}
}

func safeName(uid string) string {
	var sb strings.Builder
	for _, r := range uid {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '@', r == '.':
			sb.WriteRune(r)
		default:
			sb.WriteByte('-')
		}
	}
	s := sb.String()
	if len(s) > 100 || s != uid {
		sum := sha256.Sum256([]byte(uid))
		if len(s) > 80 {
			s = s[:80]
		}
		s += "-" + hex.EncodeToString(sum[:4])
	}
	return strings.TrimLeft(s, ".") + ".ics"
}

func (b *Backend) generated() []caldav.Object {
	if b.memoDone {
		return b.memo
	}
	b.memoDone = true
	if b.meetings == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, e := range b.meetings() {
		name := safeName(e.UID)
		if seen[name] {
			continue
		}
		seen[name] = true
		data := caldav.Wrap("Drive", e.VEvent())
		end := e.End
		if end.Before(e.Start) {
			end = e.Start
		}
		b.memo = append(b.memo, caldav.Object{Name: name, ETag: etagOf(data), Data: data, Start: e.Start, End: end})
	}
	sort.Slice(b.memo, func(i, j int) bool { return b.memo[i].Name < b.memo[j].Name })
	return b.memo
}

// Objects implements caldav.Backend.
func (b *Backend) Objects(calID string) ([]caldav.Object, error) {
	switch calID {
	case CalEvents:
		return b.hub.OwnObjects(b.email), nil
	case CalMeetings:
		return b.generated(), nil
	}
	return nil, caldav.ErrNotFound
}

// CTag implements caldav.Backend.
func (b *Backend) CTag(calID string) string {
	objs, _ := b.Objects(calID)
	h := sha256.New()
	for _, o := range objs {
		h.Write([]byte(o.Name + o.ETag + ";"))
	}
	return hex.EncodeToString(h.Sum(nil)[:10])
}

// Object implements caldav.Backend.
func (b *Backend) Object(calID, name string) (*caldav.Object, error) {
	objs, err := b.Objects(calID)
	if err != nil {
		return nil, err
	}
	for i := range objs {
		if objs[i].Name == name {
			o := objs[i]
			return &o, nil
		}
	}
	return nil, caldav.ErrNotFound
}

// Put implements caldav.Backend.
func (b *Backend) Put(calID, name, data string) (*caldav.Object, bool, error) {
	if calID != CalEvents {
		return nil, false, caldav.ErrReadOnly
	}
	return b.hub.OwnPut(b.email, name, data)
}

// Delete implements caldav.Backend.
func (b *Backend) Delete(calID, name string) error {
	if calID != CalEvents {
		return caldav.ErrReadOnly
	}
	return b.hub.OwnDelete(b.email, name)
}
