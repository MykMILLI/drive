package fbhttp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata" // calendar feeds name time zones (America/New_York, ...)

	"github.com/gorilla/mux"
)

// The Drive calendar shows, for the signed-in person: their video meetings, their Home Hub
// calendar (linked automatically, through MILLITOP, because it's the same sign-in), and any other
// calendars they add by link (Google, Outlook, iCloud and others publish a private .ics address).

type calFeed struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	URL   string `json:"url"`
	Color string `json:"color"`
}

type calSources struct {
	Hub   bool      `json:"hub"`
	Feeds []calFeed `json:"feeds"`
}

// CalEvent is one thing on the calendar. Start/End are RFC 3339 (with Z or an offset) or, for
// "floating" times that belong to the viewer's own clock, "2006-01-02T15:04:05"; all-day events
// are plain dates.
type CalEvent struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Start    string `json:"start"`
	End      string `json:"end"`
	AllDay   bool   `json:"allDay"`
	Source   string `json:"source"` // calls | hub | own | feed:<id> | dav:<id>
	Color    string `json:"color"`
	Location string `json:"location,omitempty"`
	CallID   string `json:"callId,omitempty"`
	Hosting  bool   `json:"hosting,omitempty"`
}

var calMu sync.Mutex

func calDir() string {
	if v := strings.TrimSpace(os.Getenv("DRIVE_CALENDARS_DIR")); v != "" {
		return v
	}
	return "/config/calendars"
}

func calPath(email string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))
	return filepath.Join(calDir(), hex.EncodeToString(sum[:10])+".json")
}

func loadSources(email string) calSources {
	calMu.Lock()
	defer calMu.Unlock()
	s := calSources{Hub: true}
	if b, err := os.ReadFile(calPath(email)); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

func saveSources(email string, s calSources) error {
	calMu.Lock()
	defer calMu.Unlock()
	if err := os.MkdirAll(calDir(), 0o750); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	tmp := calPath(email) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o640); err != nil {
		return err
	}
	return os.Rename(tmp, calPath(email))
}

// ------------------------------------------------------------------ fetching feeds safely

// publicOnly refuses connections to the server's own network, so a calendar link can't be used to
// reach things inside the house.
func publicOnly(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
		return errors.New("calendar links must point to a public website")
	}
	return nil
}

var feedClient = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		DialContext:         (&net.Dialer{Timeout: 8 * time.Second, Control: publicOnly}).DialContext,
		TLSHandshakeTimeout: 8 * time.Second,
		MaxIdleConns:        4,
	},
	CheckRedirect: func(_ *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("too many redirects")
		}
		return nil
	},
}

func normalizeFeedURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToLower(raw), "webcal://") {
		raw = "https://" + raw[len("webcal://"):]
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(raw) > 2000 {
		return "", errors.New("that doesn't look like a calendar link")
	}
	return u.String(), nil
}

type cachedFeed struct {
	at     time.Time
	events []icsEvent
	err    error
}

var (
	feedMu    sync.Mutex
	feedCache = map[string]cachedFeed{}
)

func fetchFeed(ctx context.Context, link string) ([]icsEvent, error) {
	feedMu.Lock()
	c, ok := feedCache[link]
	feedMu.Unlock()
	if ok && time.Since(c.at) < 5*time.Minute {
		return c.events, c.err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Drive-Calendar/1")
	req.Header.Set("Accept", "text/calendar, */*")
	resp, err := feedClient.Do(req)
	var events []icsEvent
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			err = fmt.Errorf("the calendar answered %d", resp.StatusCode)
		} else {
			var body []byte
			if body, err = io.ReadAll(io.LimitReader(resp.Body, 8<<20)); err == nil {
				events = parseICS(string(body))
			}
		}
	}
	feedMu.Lock()
	feedCache[link] = cachedFeed{at: time.Now(), events: events, err: err}
	feedMu.Unlock()
	return events, err
}

// ------------------------------------------------------------------ iCalendar

type icsEvent struct {
	UID      string
	Title    string
	Location string
	Start    time.Time
	End      time.Time
	AllDay   bool
	Floating bool
	RRule    map[string]string
	Exdates  map[string]bool
}

func unfoldICS(s string) []string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && len(out) > 0 {
			out[len(out)-1] += line[1:]
			continue
		}
		out = append(out, line)
	}
	return out
}

func icsText(s string) string {
	r := strings.NewReplacer(`\n`, " ", `\N`, " ", `\,`, ",", `\;`, ";", `\\`, `\`)
	return strings.TrimSpace(r.Replace(s))
}

// icsTime reads DTSTART/DTEND values (date, local, UTC or with a TZID).
func icsTime(params map[string]string, value string) (t time.Time, allDay, floating bool, ok bool) {
	value = strings.TrimSpace(value)
	if strings.EqualFold(params["VALUE"], "DATE") || len(value) == 8 {
		d, err := time.Parse("20060102", value[:min(8, len(value))])
		return d, true, false, err == nil
	}
	if strings.HasSuffix(value, "Z") {
		d, err := time.Parse("20060102T150405Z", value)
		return d.UTC(), false, false, err == nil
	}
	loc := time.UTC
	floating = true
	if tz := params["TZID"]; tz != "" {
		if l, err := time.LoadLocation(strings.Trim(tz, `"`)); err == nil {
			loc, floating = l, false
		}
	}
	d, err := time.ParseInLocation("20060102T150405", value, loc)
	return d, false, floating, err == nil
}

func parseICS(text string) []icsEvent {
	var events []icsEvent
	var cur *icsEvent
	for _, line := range unfoldICS(text) {
		switch {
		case strings.EqualFold(line, "BEGIN:VEVENT"):
			cur = &icsEvent{Exdates: map[string]bool{}}
		case strings.EqualFold(line, "END:VEVENT"):
			if cur != nil && !cur.Start.IsZero() {
				if cur.End.IsZero() || cur.End.Before(cur.Start) {
					if cur.AllDay {
						cur.End = cur.Start.AddDate(0, 0, 1)
					} else {
						cur.End = cur.Start.Add(time.Hour)
					}
				}
				if cur.Title == "" {
					cur.Title = "(no title)"
				}
				events = append(events, *cur)
			}
			cur = nil
		case cur != nil:
			name, rest, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			parts := strings.Split(name, ";")
			prop := strings.ToUpper(parts[0])
			params := map[string]string{}
			for _, p := range parts[1:] {
				if k, v, ok := strings.Cut(p, "="); ok {
					params[strings.ToUpper(k)] = v
				}
			}
			switch prop {
			case "UID":
				cur.UID = rest
			case "SUMMARY":
				cur.Title = icsText(rest)
			case "LOCATION":
				cur.Location = icsText(rest)
			case "DTSTART":
				if t, allDay, floating, ok := icsTime(params, rest); ok {
					cur.Start, cur.AllDay, cur.Floating = t, allDay, floating
				}
			case "DTEND":
				if t, _, _, ok := icsTime(params, rest); ok {
					cur.End = t
				}
			case "RRULE":
				cur.RRule = map[string]string{}
				for _, p := range strings.Split(rest, ";") {
					if k, v, ok := strings.Cut(p, "="); ok {
						cur.RRule[strings.ToUpper(k)] = v
					}
				}
			case "EXDATE":
				for _, v := range strings.Split(rest, ",") {
					if t, _, _, ok := icsTime(params, v); ok {
						cur.Exdates[t.Format("20060102T150405")] = true
					}
				}
			}
		}
	}
	return events
}

var weekdayCodes = map[string]time.Weekday{"SU": time.Sunday, "MO": time.Monday, "TU": time.Tuesday, "WE": time.Wednesday, "TH": time.Thursday, "FR": time.Friday, "SA": time.Saturday}
var byDay = regexp.MustCompile(`^[+-]?\d*([A-Z]{2})$`)

// occurrences lists when an event happens inside [from, to), expanding simple repeats
// (daily, weekly with days, monthly, yearly; INTERVAL, COUNT, UNTIL, EXDATE).
func (e icsEvent) occurrences(from, to time.Time) []time.Time {
	dur := e.End.Sub(e.Start)
	if e.RRule == nil {
		if e.End.After(from) && e.Start.Before(to) {
			return []time.Time{e.Start}
		}
		return nil
	}
	interval := 1
	if v, err := strconv.Atoi(e.RRule["INTERVAL"]); err == nil && v > 0 {
		interval = v
	}
	count := 0
	if v, err := strconv.Atoi(e.RRule["COUNT"]); err == nil && v > 0 {
		count = v
	}
	var until time.Time
	if u := e.RRule["UNTIL"]; u != "" {
		if t, _, _, ok := icsTime(map[string]string{}, u); ok {
			until = t
		}
	}
	var days []time.Weekday
	for _, d := range strings.Split(e.RRule["BYDAY"], ",") {
		if m := byDay.FindStringSubmatch(strings.TrimSpace(d)); m != nil {
			if wd, ok := weekdayCodes[m[1]]; ok {
				days = append(days, wd)
			}
		}
	}
	var out []time.Time
	emitted := 0
	add := func(t time.Time) bool {
		if !until.IsZero() && t.After(until) {
			return false
		}
		emitted++
		if count > 0 && emitted > count {
			return false
		}
		if !e.Exdates[t.Format("20060102T150405")] && t.Add(dur).After(from) && t.Before(to) {
			out = append(out, t)
		}
		return true
	}
	cur := e.Start
	for i := 0; i < 5000 && cur.Before(to); i++ {
		switch e.RRule["FREQ"] {
		case "DAILY":
			if !add(cur) {
				return out
			}
			cur = cur.AddDate(0, 0, interval)
		case "WEEKLY":
			if len(days) == 0 {
				if !add(cur) {
					return out
				}
			} else {
				weekStart := cur.AddDate(0, 0, -int(cur.Weekday()))
				for _, wd := range days {
					t := weekStart.AddDate(0, 0, int(wd))
					t = time.Date(t.Year(), t.Month(), t.Day(), e.Start.Hour(), e.Start.Minute(), e.Start.Second(), 0, e.Start.Location())
					if t.Before(e.Start) {
						continue
					}
					if !add(t) {
						return out
					}
				}
			}
			cur = cur.AddDate(0, 0, 7*interval)
		case "MONTHLY":
			if !add(cur) {
				return out
			}
			cur = cur.AddDate(0, interval, 0)
		case "YEARLY":
			if !add(cur) {
				return out
			}
			cur = cur.AddDate(interval, 0, 0)
		default:
			return out
		}
	}
	return out
}

func (e icsEvent) toEvents(from, to time.Time, source, color string) []CalEvent {
	var out []CalEvent
	dur := e.End.Sub(e.Start)
	for _, at := range e.occurrences(from, to) {
		ev := CalEvent{ID: source + ":" + e.UID + ":" + at.Format("20060102T1504"), Title: e.Title, Source: source, Color: color, Location: e.Location, AllDay: e.AllDay}
		end := at.Add(dur)
		switch {
		case e.AllDay:
			ev.Start, ev.End = at.Format("2006-01-02"), end.Format("2006-01-02")
		case e.Floating:
			ev.Start, ev.End = at.Format("2006-01-02T15:04:05"), end.Format("2006-01-02T15:04:05")
		default:
			ev.Start, ev.End = at.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339)
		}
		out = append(out, ev)
	}
	return out
}

// ------------------------------------------------------------------ Home Hub (through MILLITOP)

type hubEvent struct {
	ID        any    `json:"id"`
	Title     string `json:"title"`
	Color     string `json:"color"`
	StartDate string `json:"occurrence_start"`
	EndDate   string `json:"occurrence_end"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	AllDay    bool   `json:"is_all_day"`
}

func hubEvents(ctx context.Context, email string, from, to time.Time) ([]CalEvent, bool) {
	base, key := studyConfig()
	if key == "" {
		return nil, false
	}
	body, _ := json.Marshal(map[string]string{"email": email, "start": from.Format("2006-01-02"), "end": to.Format("2006-01-02")})
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/drive/calendar/hub/events", bytes.NewReader(body))
	if err != nil {
		return nil, false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-drive-key", key)
	resp, err := studyClient.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	var out struct {
		Events      []hubEvent `json:"events"`
		Unavailable bool       `json:"unavailable"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out) != nil {
		return nil, false
	}
	var events []CalEvent
	for _, h := range out.Events {
		color := h.Color
		if color == "" {
			color = "#3b82f6"
		}
		ev := CalEvent{ID: fmt.Sprintf("hub:%v:%s", h.ID, h.StartDate), Title: h.Title, Source: "hub", Color: color, AllDay: h.AllDay || h.StartTime == ""}
		endDate := h.EndDate
		if endDate == "" {
			endDate = h.StartDate
		}
		if ev.AllDay {
			// Home Hub's end date is the last day shown; calendars use the day after.
			if t, err := time.Parse("2006-01-02", endDate); err == nil {
				endDate = t.AddDate(0, 0, 1).Format("2006-01-02")
			}
			ev.Start, ev.End = h.StartDate, endDate
		} else {
			endTime := h.EndTime
			if endTime == "" {
				endTime = h.StartTime
			}
			ev.Start, ev.End = h.StartDate+"T"+h.StartTime+":00", endDate+"T"+endTime+":00"
		}
		events = append(events, ev)
	}
	return events, !out.Unavailable
}

// ------------------------------------------------------------------ handlers

func parseRange(r *http.Request) (time.Time, time.Time, bool) {
	from, err1 := time.Parse("2006-01-02", r.URL.Query().Get("start"))
	to, err2 := time.Parse("2006-01-02", r.URL.Query().Get("end"))
	if err1 != nil || err2 != nil || to.Before(from) {
		return from, to, false
	}
	if to.Sub(from) > 100*24*time.Hour {
		to = from.Add(100 * 24 * time.Hour)
	}
	return from, to.AddDate(0, 0, 1), true
}

var calendarEventsHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	from, to, ok := parseRange(r)
	if !ok {
		return http.StatusBadRequest, nil
	}
	email := strings.ToLower(d.user.Username)
	src := loadSources(email)
	events := []CalEvent{}
	notes := []string{}

	// Video meetings (including the calendar's own copy of every scheduled one).
	pad := 36 * time.Hour // the viewer's clock may differ from UTC
	for _, c := range calls.callsFor(email, from.Add(-pad), to.Add(pad)) {
		events = append(events, CalEvent{
			ID: "call:" + c.ID, Title: "🎥 " + c.Title, Start: c.Start.Format(time.RFC3339), End: c.End.Format(time.RFC3339),
			Source: "calls", Color: "#5e35b1", CallID: c.ID, Hosting: strings.EqualFold(c.Host, email),
		})
	}

	// Events that phone and desktop calendar apps saved into the Drive calendar.
	events = append(events, ownCalendarEvents(email, from, to)...)

	var wg sync.WaitGroup
	var mu sync.Mutex
	// Other CalDAV accounts (iCloud, Nextcloud, Fastmail...) the person connected.
	if len(connectHub.Load(email).Accounts) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, more := linkedAccountEvents(r.Context(), d, email, from, to)
			mu.Lock()
			defer mu.Unlock()
			events = append(events, got...)
			notes = append(notes, more...)
		}()
	}
	if src.Hub && strings.Contains(email, "@") {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, up := hubEvents(r.Context(), email, from, to)
			mu.Lock()
			defer mu.Unlock()
			events = append(events, got...)
			if !up {
				notes = append(notes, "Home Hub's calendar isn't reachable right now.")
			}
		}()
	}
	for _, f := range src.Feeds {
		f := f
		wg.Add(1)
		go func() {
			defer wg.Done()
			list, err := fetchFeed(r.Context(), f.URL)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				notes = append(notes, f.Name+" couldn't be loaded.")
				return
			}
			color := f.Color
			if color == "" {
				color = "#2e7d32"
			}
			for _, e := range list {
				events = append(events, e.toEvents(from, to, "feed:"+f.ID, color)...)
			}
		}()
	}
	wg.Wait()
	sort.SliceStable(events, func(i, j int) bool { return events[i].Start < events[j].Start })
	return renderJSON(w, r, map[string]any{"events": events, "notes": notes})
})

var calendarSourcesHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	return renderJSON(w, r, loadSources(d.user.Username))
})

var calendarHubToggleHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	var in struct {
		Hub bool `json:"hub"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in) != nil {
		return http.StatusBadRequest, nil
	}
	s := loadSources(d.user.Username)
	s.Hub = in.Hub
	if err := saveSources(d.user.Username, s); err != nil {
		return http.StatusInternalServerError, err
	}
	return renderJSON(w, r, s)
})

var calendarAddFeedHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	var in calFeed
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&in) != nil {
		return http.StatusBadRequest, nil
	}
	link, err := normalizeFeedURL(in.URL)
	if err != nil {
		return renderJSON(w, r, map[string]string{"error": err.Error()})
	}
	// Try it once, so a wrong link is caught now rather than showing an empty calendar.
	if _, err := fetchFeed(r.Context(), link); err != nil {
		return renderJSON(w, r, map[string]string{"error": "That calendar couldn't be loaded: " + err.Error()})
	}
	s := loadSources(d.user.Username)
	if len(s.Feeds) >= 20 {
		return renderJSON(w, r, map[string]string{"error": "That's the most calendars you can add (20)."})
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "Calendar"
	}
	if len(name) > 60 {
		name = name[:60]
	}
	color := in.Color
	if !regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(color) {
		color = "#2e7d32"
	}
	s.Feeds = append(s.Feeds, calFeed{ID: randomToken(6), Name: name, URL: link, Color: color})
	if err := saveSources(d.user.Username, s); err != nil {
		return http.StatusInternalServerError, err
	}
	return renderJSON(w, r, s)
})

var calendarRemoveFeedHandler = withUser(func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	id := mux.Vars(r)["id"]
	s := loadSources(d.user.Username)
	kept := s.Feeds[:0]
	for _, f := range s.Feeds {
		if f.ID != id {
			kept = append(kept, f)
		}
	}
	s.Feeds = kept
	if err := saveSources(d.user.Username, s); err != nil {
		return http.StatusInternalServerError, err
	}
	return renderJSON(w, r, s)
})
