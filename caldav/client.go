package caldav

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client reads calendars from someone else's CalDAV server.
type Client struct {
	// HTTP must not follow redirects by itself (a redirected PROPFIND would turn into a GET);
	// use NewHTTPClient or set CheckRedirect to return http.ErrUseLastResponse.
	HTTP     *http.Client
	Username string
	Password string
	// Insecure allows plain http. Leave it off: the password would cross the network in the clear.
	Insecure bool
}

// RemoteCalendar is one calendar found on a server.
type RemoteCalendar struct {
	URL   string `json:"url"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

// NewHTTPClient wraps a transport the way Client needs it.
func NewHTTPClient(rt http.RoundTripper, timeout time.Duration) *http.Client {
	return &http.Client{
		Transport:     rt,
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

const maxReply = 16 << 20

func sameSite(a, b *url.URL) bool {
	if strings.EqualFold(a.Hostname(), b.Hostname()) {
		return true
	}
	// iCloud sends you from caldav.icloud.com to a numbered server in the same domain.
	la := strings.Split(strings.ToLower(a.Hostname()), ".")
	lb := strings.Split(strings.ToLower(b.Hostname()), ".")
	if len(la) < 2 || len(lb) < 2 {
		return false
	}
	return la[len(la)-1] == lb[len(lb)-1] && la[len(la)-2] == lb[len(lb)-2]
}

// do sends a request and follows up to five redirects, keeping the method and body, and sending
// the sign-in only to the same site.
func (c *Client) do(ctx context.Context, method, rawURL string, depth string, body string) (*http.Response, []byte, *url.URL, error) {
	origin, err := url.Parse(rawURL)
	if err != nil || (origin.Scheme != "https" && origin.Scheme != "http") || origin.Host == "" {
		return nil, nil, nil, errors.New("that doesn't look like a calendar server address")
	}
	cur := origin
	for hops := 0; hops < 6; hops++ {
		req, err := http.NewRequestWithContext(ctx, method, cur.String(), strings.NewReader(body))
		if err != nil {
			return nil, nil, nil, err
		}
		req.Header.Set("User-Agent", "Drive-Calendar/1")
		if body != "" {
			req.Header.Set("Content-Type", "application/xml; charset=utf-8")
		}
		if depth != "" {
			req.Header.Set("Depth", depth)
		}
		if cur.Scheme != "https" && !c.Insecure {
			return nil, nil, nil, errors.New("the server tried to move to an address that isn't https")
		}
		if sameSite(origin, cur) {
			req.SetBasicAuth(c.Username, c.Password)
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return nil, nil, nil, err
		}
		data, rerr := io.ReadAll(io.LimitReader(resp.Body, maxReply))
		resp.Body.Close()
		if rerr != nil {
			return nil, nil, nil, rerr
		}
		switch resp.StatusCode {
		case 301, 302, 303, 307, 308:
			loc, err := resp.Location()
			if err != nil {
				return nil, nil, nil, errors.New("the server sent us somewhere we couldn't follow")
			}
			cur = loc
			continue
		}
		return resp, data, cur, nil
	}
	return nil, nil, nil, errors.New("the server redirected too many times")
}

// ------------------------------------------------------------------ reply parsing

type rProp struct {
	DisplayName  string `xml:"displayname"`
	ResourceType struct {
		Items []anyEl `xml:",any"`
	} `xml:"resourcetype"`
	Principal struct {
		Href string `xml:"href"`
	} `xml:"current-user-principal"`
	Home struct {
		Hrefs []string `xml:"href"`
	} `xml:"calendar-home-set"`
	Color string `xml:"calendar-color"`
	Comps struct {
		Comp []struct {
			Name string `xml:"name,attr"`
		} `xml:"comp"`
	} `xml:"supported-calendar-component-set"`
	CalData string `xml:"calendar-data"`
}

type rPropstat struct {
	Status string `xml:"status"`
	Prop   rProp  `xml:"prop"`
}

type rResponse struct {
	Href      string      `xml:"href"`
	Status    string      `xml:"status"`
	Propstats []rPropstat `xml:"propstat"`
}

type rMulti struct {
	Responses []rResponse `xml:"response"`
}

func parseMulti(data []byte) ([]rResponse, error) {
	var m rMulti
	if err := xml.Unmarshal(data, &m); err != nil {
		return nil, errors.New("the server's answer wasn't a calendar listing")
	}
	return m.Responses, nil
}

// okProp merges the properties the server did report (status 200).
func okProp(r rResponse) rProp {
	var out rProp
	for _, ps := range r.Propstats {
		if !strings.Contains(ps.Status, " 200") {
			continue
		}
		p := ps.Prop
		if p.DisplayName != "" {
			out.DisplayName = p.DisplayName
		}
		if len(p.ResourceType.Items) > 0 {
			out.ResourceType = p.ResourceType
		}
		if p.Principal.Href != "" {
			out.Principal = p.Principal
		}
		if len(p.Home.Hrefs) > 0 {
			out.Home = p.Home
		}
		if p.Color != "" {
			out.Color = p.Color
		}
		if len(p.Comps.Comp) > 0 {
			out.Comps = p.Comps
		}
		if p.CalData != "" {
			out.CalData = p.CalData
		}
	}
	return out
}

func (p rProp) isCalendar() bool {
	for _, it := range p.ResourceType.Items {
		if it.XMLName.Local == "calendar" {
			return true
		}
	}
	return false
}

func (p rProp) holdsEvents() bool {
	if len(p.Comps.Comp) == 0 {
		return true
	}
	for _, c := range p.Comps.Comp {
		if strings.EqualFold(c.Name, "VEVENT") {
			return true
		}
	}
	return false
}

func resolve(base *url.URL, href string) (string, error) {
	h, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return "", err
	}
	return base.ResolveReference(h).String(), nil
}

func statusError(resp *http.Response) error {
	switch resp.StatusCode {
	case 401, 403:
		return errors.New("the server refused that username and password (iCloud and Fastmail need an app-specific password)")
	case 404:
		return errors.New("the server doesn't have a calendar service at that address")
	}
	return fmt.Errorf("the server answered %d", resp.StatusCode)
}

const propfindBody = `<?xml version="1.0" encoding="utf-8"?>
<d:propfind xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav" xmlns:a="http://apple.com/ns/ical/">
<d:prop><d:displayname/><d:resourcetype/><d:current-user-principal/><c:calendar-home-set/><a:calendar-color/><c:supported-calendar-component-set/></d:prop>
</d:propfind>`

func (c *Client) propfind(ctx context.Context, u, depth string) ([]rResponse, *url.URL, error) {
	resp, data, final, err := c.do(ctx, "PROPFIND", u, depth, propfindBody)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusMultiStatus {
		return nil, nil, statusError(resp)
	}
	rs, err := parseMulti(data)
	return rs, final, err
}

// Discover finds the event calendars of the account at serverURL. The address can be the
// server's front door (https://caldav.icloud.com), a principal, a calendar home, or one calendar.
func (c *Client) Discover(ctx context.Context, serverURL string) ([]RemoteCalendar, error) {
	serverURL = strings.TrimSpace(serverURL)
	if strings.HasPrefix(strings.ToLower(serverURL), "caldav://") {
		serverURL = "https://" + serverURL[len("caldav://"):]
	}
	rs, base, err := c.propfind(ctx, serverURL, "0")
	if err != nil {
		// Many servers answer at /.well-known/caldav.
		if u, perr := url.Parse(serverURL); perr == nil && (u.Path == "" || u.Path == "/") {
			var err2 error
			rs, base, err2 = c.propfind(ctx, u.Scheme+"://"+u.Host+"/.well-known/caldav", "0")
			if err2 != nil {
				return nil, err
			}
			err = nil
		}
		if err != nil {
			return nil, err
		}
	}
	if len(rs) == 0 {
		return nil, errors.New("the server returned nothing")
	}
	first := okProp(rs[0])
	if first.isCalendar() {
		if !first.holdsEvents() {
			return nil, errors.New("that is a task list, not an event calendar")
		}
		return []RemoteCalendar{{URL: base.String(), Name: nameOr(first.DisplayName, "Calendar"), Color: cleanColor(first.Color)}}, nil
	}

	home := ""
	if len(first.Home.Hrefs) > 0 {
		home, err = resolve(base, first.Home.Hrefs[0])
	} else if first.Principal.Href != "" {
		var prs []rResponse
		var pbase *url.URL
		pu, rerr := resolve(base, first.Principal.Href)
		if rerr != nil {
			return nil, rerr
		}
		prs, pbase, err = c.propfind(ctx, pu, "0")
		if err != nil {
			return nil, err
		}
		if len(prs) > 0 {
			pp := okProp(prs[0])
			if len(pp.Home.Hrefs) > 0 {
				home, err = resolve(pbase, pp.Home.Hrefs[0])
			}
		}
	}
	if err != nil {
		return nil, err
	}
	if home == "" {
		// The address may already be the calendar home.
		home = base.String()
	}

	hrs, hbase, err := c.propfind(ctx, home, "1")
	if err != nil {
		return nil, err
	}
	var out []RemoteCalendar
	for _, r := range hrs {
		p := okProp(r)
		if !p.isCalendar() || !p.holdsEvents() {
			continue
		}
		u, err := resolve(hbase, r.Href)
		if err != nil {
			continue
		}
		out = append(out, RemoteCalendar{URL: u, Name: nameOr(p.DisplayName, "Calendar"), Color: cleanColor(p.Color)})
	}
	if len(out) == 0 {
		return nil, errors.New("no event calendars were found on that account")
	}
	return out, nil
}

func nameOr(s, def string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

// cleanColor turns #RRGGBBAA into #rrggbb, or "" if it isn't a color.
func cleanColor(s string) string {
	s = strings.TrimSpace(s)
	if len(s) == 9 && s[0] == '#' {
		s = s[:7]
	}
	if len(s) != 7 || s[0] != '#' {
		return ""
	}
	for _, ch := range s[1:] {
		if !(ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f' || ch >= 'A' && ch <= 'F') {
			return ""
		}
	}
	return strings.ToLower(s)
}

// Events returns the iCalendar text of every event in one calendar that touches [from, to).
func (c *Client) Events(ctx context.Context, calURL string, from, to time.Time) ([]string, error) {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, `<?xml version="1.0" encoding="utf-8"?>
<c:calendar-query xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav">
<d:prop><d:getetag/><c:calendar-data/></d:prop>
<c:filter><c:comp-filter name="VCALENDAR"><c:comp-filter name="VEVENT"><c:time-range start="%s" end="%s"/></c:comp-filter></c:comp-filter></c:filter>
</c:calendar-query>`, from.UTC().Format("20060102T150405Z"), to.UTC().Format("20060102T150405Z"))
	resp, data, _, err := c.do(ctx, "REPORT", calURL, "1", buf.String())
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusMultiStatus {
		return nil, statusError(resp)
	}
	rs, err := parseMulti(data)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range rs {
		if d := okProp(r).CalData; strings.TrimSpace(d) != "" {
			out = append(out, d)
		}
	}
	return out, nil
}
