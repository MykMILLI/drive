package fbhttp

import (
	"net"
	"strings"
	"testing"
	"time"
)

const sampleICS = "BEGIN:VCALENDAR\r\n" +
	"BEGIN:VEVENT\r\nUID:one\r\nSUMMARY:Team sync\\, weekly\r\nDTSTART;TZID=America/New_York:20261207T140000\r\nDTEND;TZID=America/New_York:20261207T150000\r\n" +
	"RRULE:FREQ=WEEKLY;BYDAY=MO,WE;COUNT=5\r\nEXDATE;TZID=America/New_York:20261209T140000\r\nLOCATION:Room 4\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:two\r\nSUMMARY:Holiday\r\nDTSTART;VALUE=DATE:20261225\r\nDTEND;VALUE=DATE:20261226\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:three\r\nSUMMARY:Folded title that\r\n  goes on\r\nDTSTART:20261210T180000Z\r\nEND:VEVENT\r\n" +
	"END:VCALENDAR\r\n"

func TestICSEventsAreReadWithZonesDatesAndRepeats(t *testing.T) {
	evs := parseICS(sampleICS)
	if len(evs) != 3 {
		t.Fatalf("expected 3 events, got %d", len(evs))
	}
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

	weekly := evs[0].toEvents(from, to, "feed:x", "#000000")
	// Mondays and Wednesdays from Dec 7: five repeats (Dec 7, 9, 14, 16, 21), and Dec 9 is excluded.
	var starts []string
	for _, e := range weekly {
		starts = append(starts, e.Start)
	}
	want := []string{"2026-12-07T19:00:00Z", "2026-12-14T19:00:00Z", "2026-12-16T19:00:00Z", "2026-12-21T19:00:00Z"}
	if strings.Join(starts, ",") != strings.Join(want, ",") {
		t.Fatalf("weekly repeat wrong:\n got %v\nwant %v", starts, want)
	}
	if weekly[0].Title != "Team sync, weekly" || weekly[0].Location != "Room 4" {
		t.Fatalf("text not unescaped: %+v", weekly[0])
	}

	holiday := evs[1].toEvents(from, to, "feed:x", "#000000")
	if len(holiday) != 1 || !holiday[0].AllDay || holiday[0].Start != "2026-12-25" || holiday[0].End != "2026-12-26" {
		t.Fatalf("all-day event wrong: %+v", holiday)
	}

	third := evs[2].toEvents(from, to, "feed:x", "#000000")
	if len(third) != 1 || third[0].Title != "Folded title that goes on" || third[0].End != "2026-12-10T19:00:00Z" {
		t.Fatalf("folded line / default length wrong: %+v", third)
	}
	if got := evs[2].toEvents(time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC), "f", "#000"); len(got) != 0 {
		t.Fatal("events outside the range must not appear")
	}
}

func TestCalendarLinksCannotReachTheHouseNetwork(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "10.0.0.5", "192.168.1.36", "172.17.0.2", "169.254.1.1", "::1", "0.0.0.0"} {
		if err := publicOnly("tcp", net.JoinHostPort(ip, "443"), nil); err == nil {
			t.Fatalf("%s should be refused", ip)
		}
	}
	if err := publicOnly("tcp", "8.8.8.8:443", nil); err != nil {
		t.Fatalf("a public address should be allowed: %v", err)
	}
	if u, err := normalizeFeedURL("webcal://calendar.example.com/a.ics"); err != nil || u != "https://calendar.example.com/a.ics" {
		t.Fatalf("webcal should become https, got %q %v", u, err)
	}
	if _, err := normalizeFeedURL("file:///etc/passwd"); err == nil {
		t.Fatal("only web addresses are calendar links")
	}
}
