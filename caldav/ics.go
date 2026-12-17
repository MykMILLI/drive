// Package caldav is a small CalDAV (RFC 4791) server and client built on the standard library.
//
// The server half serves calendars from a Backend: phone and desktop calendar apps can list,
// read, create, change and delete events. The client half connects to someone else's CalDAV
// server (iCloud, Nextcloud, Fastmail...) and reads events from it.
//
// Only events (VEVENT) are supported. Tasks and free/busy queries are not.
package caldav

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	_ "time/tzdata" // events name time zones (America/New_York, ...)
)

// Errors a Backend returns.
var (
	ErrNotFound = errors.New("caldav: not found")
	ErrReadOnly = errors.New("caldav: this calendar is read-only")
	ErrLimit    = errors.New("caldav: too many events")
	ErrInvalid  = errors.New("caldav: not a calendar event")
)

// Escape makes text safe inside an iCalendar value.
func Escape(s string) string {
	r := strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", `\n`)
	return r.Replace(s)
}

// Fold wraps a content line at 75 bytes, as iCalendar requires, without splitting a character.
func Fold(line string) string {
	if len(line) <= 75 {
		return line
	}
	var b strings.Builder
	n := 0
	for _, r := range line {
		w := utf8.RuneLen(r)
		if n+w > 75 {
			b.WriteString("\r\n ")
			n = 1
		}
		b.WriteRune(r)
		n += w
	}
	return b.String()
}

// Event is something to put on a calendar.
type Event struct {
	UID         string
	Summary     string
	Location    string
	Description string
	URL         string
	Start, End  time.Time
	AllDay      bool
	Stamp       time.Time // when it was last changed; Start if zero
}

// VEvent renders the event as a BEGIN:VEVENT ... END:VEVENT block (CRLF line ends).
func (e Event) VEvent() string {
	stamp := e.Stamp
	if stamp.IsZero() {
		stamp = e.Start
	}
	var lines []string
	add := func(s string) { lines = append(lines, Fold(s)) }
	add("BEGIN:VEVENT")
	add("UID:" + Escape(e.UID))
	add("DTSTAMP:" + stamp.UTC().Format("20060102T150405Z"))
	if e.AllDay {
		end := e.End
		if !end.After(e.Start) {
			end = e.Start.AddDate(0, 0, 1)
		}
		add("DTSTART;VALUE=DATE:" + e.Start.Format("20060102"))
		add("DTEND;VALUE=DATE:" + end.Format("20060102"))
	} else {
		end := e.End
		if end.Before(e.Start) {
			end = e.Start
		}
		add("DTSTART:" + e.Start.UTC().Format("20060102T150405Z"))
		add("DTEND:" + end.UTC().Format("20060102T150405Z"))
	}
	add("SUMMARY:" + Escape(e.Summary))
	if e.Location != "" {
		add("LOCATION:" + Escape(e.Location))
	}
	if e.Description != "" {
		add("DESCRIPTION:" + Escape(e.Description))
	}
	if e.URL != "" {
		add("URL:" + e.URL)
	}
	add("END:VEVENT")
	return strings.Join(lines, "\r\n") + "\r\n"
}

// Wrap puts VEVENT blocks inside a VCALENDAR.
func Wrap(name string, vevents ...string) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Drive//Calendar//EN\r\nCALSCALE:GREGORIAN\r\n")
	if name != "" {
		b.WriteString(Fold("X-WR-CALNAME:"+Escape(name)) + "\r\n")
	}
	for _, v := range vevents {
		b.WriteString(v)
	}
	b.WriteString("END:VCALENDAR\r\n")
	return b.String()
}

// Info is what the server needs to know about a calendar object it was sent.
type Info struct {
	UID       string
	Summary   string
	Start     time.Time
	End       time.Time
	Recurring bool
}

// Unfold joins continuation lines.
func Unfold(s string) []string {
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

func unescapeText(s string) string {
	r := strings.NewReplacer(`\n`, " ", `\N`, " ", `\,`, ",", `\;`, ";", `\\`, `\`)
	return strings.TrimSpace(r.Replace(s))
}

func splitProp(line string) (name string, params map[string]string, value string, ok bool) {
	head, value, found := strings.Cut(line, ":")
	if !found {
		return "", nil, "", false
	}
	parts := strings.Split(head, ";")
	params = map[string]string{}
	for _, p := range parts[1:] {
		if k, v, f := strings.Cut(p, "="); f {
			params[strings.ToUpper(k)] = strings.Trim(v, `"`)
		}
	}
	return strings.ToUpper(parts[0]), params, value, true
}

func parseTime(params map[string]string, value string) (t time.Time, allDay, ok bool) {
	value = strings.TrimSpace(value)
	if strings.EqualFold(params["VALUE"], "DATE") || len(value) == 8 {
		if len(value) < 8 {
			return t, false, false
		}
		d, err := time.Parse("20060102", value[:8])
		return d, true, err == nil
	}
	if strings.HasSuffix(value, "Z") {
		d, err := time.Parse("20060102T150405Z", value)
		return d.UTC(), false, err == nil
	}
	loc := time.UTC
	if tz := params["TZID"]; tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		}
	}
	d, err := time.ParseInLocation("20060102T150405", value, loc)
	return d, false, err == nil
}

var durRe = regexp.MustCompile(`^([+-])?P(?:(\d+)W)?(?:(\d+)D)?(?:T(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?)?$`)

func parseDuration(s string) (time.Duration, bool) {
	m := durRe.FindStringSubmatch(strings.TrimSpace(strings.ToUpper(s)))
	if m == nil {
		return 0, false
	}
	n := func(i int) time.Duration {
		if m[i] == "" {
			return 0
		}
		v := 0
		for _, c := range m[i] {
			v = v*10 + int(c-'0')
		}
		return time.Duration(v)
	}
	d := n(2)*7*24*time.Hour + n(3)*24*time.Hour + n(4)*time.Hour + n(5)*time.Minute + n(6)*time.Second
	if m[1] == "-" {
		d = -d
	}
	return d, true
}

// Parse checks that data is an iCalendar with at least one event and no other kind of
// component the server could not keep (tasks, journals), and returns what it knows.
func Parse(data string) (Info, error) {
	var info Info
	if !strings.Contains(strings.ToUpper(data), "BEGIN:VCALENDAR") {
		return info, ErrInvalid
	}
	depth, events := 0, 0
	inEvent := false
	var dur time.Duration
	var haveDur, allDay bool
	for _, line := range Unfold(data) {
		up := strings.ToUpper(strings.TrimSpace(line))
		switch {
		case up == "BEGIN:VEVENT":
			events++
			inEvent = events == 1
			depth++
		case up == "END:VEVENT":
			inEvent = false
			depth--
		case up == "BEGIN:VTODO" || up == "BEGIN:VJOURNAL" || up == "BEGIN:VFREEBUSY":
			return info, ErrInvalid
		case inEvent && strings.HasPrefix(up, "BEGIN:"):
			depth++ // a nested component (an alarm)
		case inEvent && strings.HasPrefix(up, "END:"):
			depth--
		case inEvent && depth == 1:
			name, params, value, ok := splitProp(line)
			if !ok {
				continue
			}
			switch name {
			case "UID":
				info.UID = strings.TrimSpace(value)
			case "SUMMARY":
				info.Summary = unescapeText(value)
			case "DTSTART":
				info.Start, allDay, _ = parseTime(params, value)
			case "DTEND":
				info.End, _, _ = parseTime(params, value)
			case "DURATION":
				dur, haveDur = parseDuration(value)
			case "RRULE", "RDATE":
				info.Recurring = true
			}
		}
	}
	if events == 0 || info.Start.IsZero() {
		return info, ErrInvalid
	}
	if info.End.IsZero() || info.End.Before(info.Start) {
		switch {
		case haveDur && dur >= 0:
			info.End = info.Start.Add(dur)
		case allDay:
			info.End = info.Start.AddDate(0, 0, 1)
		default:
			info.End = info.Start
		}
	}
	return info, nil
}
