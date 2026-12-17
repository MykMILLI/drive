package caldav

import (
	"encoding/xml"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Calendar is one calendar a person has.
type Calendar struct {
	ID       string // used in the address; letters, digits, dashes
	Name     string
	Color    string // #rrggbb, optional
	ReadOnly bool
}

// Object is one event stored in a calendar.
type Object struct {
	Name      string // file name, ends in .ics
	ETag      string // including the quotes
	Data      string // the iCalendar text
	Start     time.Time
	End       time.Time
	Recurring bool
}

// Backend is where a Handler gets its calendars from. It is made for one signed-in person.
type Backend interface {
	Calendars() []Calendar
	// CTag changes whenever anything in the calendar changes.
	CTag(calID string) string
	Objects(calID string) ([]Object, error)
	// Object returns ErrNotFound when there is no such event.
	Object(calID, name string) (*Object, error)
	// Put stores an event. created is true when it did not exist before.
	Put(calID, name, data string) (obj *Object, created bool, err error)
	Delete(calID, name string) error
}

// Handler speaks CalDAV for one signed-in person. Mount it at Prefix (for example "/caldav").
// The person is always called "me" in addresses, because the sign-in already says who they are.
type Handler struct {
	Prefix      string
	Backend     Backend
	DisplayName string // shown in calendar apps as the account name
	MaxBody     int64  // largest event accepted; 1 MiB if zero
}

const (
	nsDAV   = "DAV:"
	nsCal   = "urn:ietf:params:xml:ns:caldav"
	nsCS    = "http://calendarserver.org/ns/"
	nsApple = "http://apple.com/ns/ical/"
)

var objectName = regexp.MustCompile(`^[A-Za-z0-9._@=+-]{1,128}\.ics$`)

// ValidObjectName reports whether name is an acceptable event file name.
func ValidObjectName(name string) bool {
	return objectName.MatchString(name) && !strings.HasPrefix(name, ".")
}

type kind int

const (
	kRoot kind = iota
	kPrincipal
	kHome
	kCalendar
	kObject
	kUnknown
)

type target struct {
	kind kind
	cal  string
	name string
}

func (h *Handler) prefix() string { return strings.TrimRight(h.Prefix, "/") }

func (h *Handler) rootHref() string      { return h.prefix() + "/" }
func (h *Handler) principalHref() string { return h.prefix() + "/me/" }
func (h *Handler) homeHref() string      { return h.prefix() + "/me/calendars/" }
func (h *Handler) calHref(id string) string {
	return h.homeHref() + url.PathEscape(id) + "/"
}
func (h *Handler) objHref(id, name string) string { return h.calHref(id) + url.PathEscape(name) }

func (h *Handler) resolve(p string) target {
	rest := strings.TrimPrefix(path.Clean("/"+p), h.prefix())
	rest = strings.Trim(rest, "/")
	if rest == "" {
		return target{kind: kRoot}
	}
	seg := strings.Split(rest, "/")
	for i := range seg {
		if u, err := url.PathUnescape(seg[i]); err == nil {
			seg[i] = u
		}
	}
	switch {
	case len(seg) == 1 && seg[0] == "me":
		return target{kind: kPrincipal}
	case len(seg) == 2 && seg[0] == "me" && seg[1] == "calendars":
		return target{kind: kHome}
	case len(seg) == 3 && seg[0] == "me" && seg[1] == "calendars":
		return target{kind: kCalendar, cal: seg[2]}
	case len(seg) == 4 && seg[0] == "me" && seg[1] == "calendars":
		return target{kind: kObject, cal: seg[2], name: seg[3]}
	}
	return target{kind: kUnknown}
}

func (h *Handler) calendar(id string) (Calendar, bool) {
	for _, c := range h.Backend.Calendars() {
		if c.ID == id {
			return c, true
		}
	}
	return Calendar{}, false
}

// ServeHTTP answers one request. The caller has already signed the person in.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == "MKCALENDAR" || r.Method == "MKCOL" {
		http.Error(w, "Calendars are managed in Drive.", http.StatusForbidden)
		return
	}
	t := h.resolve(r.URL.Path)
	if t.kind == kUnknown {
		http.NotFound(w, r)
		return
	}
	if t.kind == kCalendar || t.kind == kObject {
		if _, ok := h.calendar(t.cal); !ok {
			http.NotFound(w, r)
			return
		}
	}
	switch r.Method {
	case http.MethodOptions:
		w.Header().Set("DAV", "1, 3, calendar-access")
		w.Header().Set("Allow", "OPTIONS, GET, HEAD, PUT, DELETE, PROPFIND, PROPPATCH, REPORT")
		w.WriteHeader(http.StatusOK)
	case "PROPFIND":
		h.propfind(w, r, t)
	case "PROPPATCH":
		h.proppatch(w, r, t)
	case "REPORT":
		h.report(w, r, t)
	case http.MethodGet, http.MethodHead:
		h.get(w, r, t)
	case http.MethodPut:
		h.put(w, r, t)
	case http.MethodDelete:
		h.del(w, r, t)
	default:
		w.Header().Set("Allow", "OPTIONS, GET, HEAD, PUT, DELETE, PROPFIND, PROPPATCH, REPORT")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// ------------------------------------------------------------------ request bodies

type anyEl struct {
	XMLName xml.Name
}

type propList struct {
	Items []anyEl `xml:",any"`
}

type propfindReq struct {
	XMLName  xml.Name
	Prop     *propList `xml:"prop"`
	AllProp  *struct{} `xml:"allprop"`
	PropName *struct{} `xml:"propname"`
}

type timeRange struct {
	Start string `xml:"start,attr"`
	End   string `xml:"end,attr"`
}

type compFilter struct {
	Name      string       `xml:"name,attr"`
	Comps     []compFilter `xml:"comp-filter"`
	TimeRange *timeRange   `xml:"time-range"`
}

type reportReq struct {
	XMLName xml.Name
	Prop    *propList   `xml:"prop"`
	Hrefs   []string    `xml:"href"`
	Filter  *compFilter `xml:"filter>comp-filter"`
}

func readXML(r *http.Request, v any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return io.EOF
	}
	return xml.Unmarshal(body, v)
}

// ------------------------------------------------------------------ properties

func esc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func hrefEl(h string) string { return "<D:href>" + esc(h) + "</D:href>" }

type resource struct {
	href  string
	kind  kind
	cal   Calendar
	obj   *Object
	props map[xml.Name]string
}

var (
	pDisplay   = xml.Name{Space: nsDAV, Local: "displayname"}
	pResType   = xml.Name{Space: nsDAV, Local: "resourcetype"}
	pPrincipal = xml.Name{Space: nsDAV, Local: "current-user-principal"}
	pPrincURL  = xml.Name{Space: nsDAV, Local: "principal-URL"}
	pOwner     = xml.Name{Space: nsDAV, Local: "owner"}
	pPrivs     = xml.Name{Space: nsDAV, Local: "current-user-privilege-set"}
	pReports   = xml.Name{Space: nsDAV, Local: "supported-report-set"}
	pETag      = xml.Name{Space: nsDAV, Local: "getetag"}
	pCType     = xml.Name{Space: nsDAV, Local: "getcontenttype"}
	pCLen      = xml.Name{Space: nsDAV, Local: "getcontentlength"}
	pHome      = xml.Name{Space: nsCal, Local: "calendar-home-set"}
	pComps     = xml.Name{Space: nsCal, Local: "supported-calendar-component-set"}
	pData      = xml.Name{Space: nsCal, Local: "calendar-data"}
	pCTag      = xml.Name{Space: nsCS, Local: "getctag"}
	pColor     = xml.Name{Space: nsApple, Local: "calendar-color"}
)

func (h *Handler) describe(t target, c Calendar, o *Object, href string) *resource {
	res := &resource{href: href, kind: t.kind, cal: c, obj: o, props: map[xml.Name]string{}}
	p := res.props
	p[pOwner] = hrefEl(h.principalHref())
	switch t.kind {
	case kRoot:
		p[pResType] = "<D:collection/>"
		p[pDisplay] = esc("Drive")
		p[pPrincipal] = hrefEl(h.principalHref())
		p[pPrincURL] = hrefEl(h.principalHref())
		p[pPrivs] = "<D:privilege><D:read/></D:privilege>"
	case kPrincipal:
		p[pResType] = "<D:collection/><D:principal/>"
		name := h.DisplayName
		if name == "" {
			name = "Drive"
		}
		p[pDisplay] = esc(name)
		p[pPrincipal] = hrefEl(h.principalHref())
		p[pPrincURL] = hrefEl(h.principalHref())
		p[pHome] = hrefEl(h.homeHref())
		p[pPrivs] = "<D:privilege><D:read/></D:privilege>"
	case kHome:
		p[pResType] = "<D:collection/>"
		p[pDisplay] = esc("Calendars")
		p[pPrincipal] = hrefEl(h.principalHref())
		p[pPrivs] = "<D:privilege><D:read/></D:privilege>"
	case kCalendar:
		p[pResType] = "<D:collection/><C:calendar/>"
		p[pDisplay] = esc(c.Name)
		p[pComps] = `<C:comp name="VEVENT"/>`
		p[pCTag] = esc(h.Backend.CTag(c.ID))
		p[pPrincipal] = hrefEl(h.principalHref())
		if c.Color != "" {
			p[pColor] = esc(c.Color)
		}
		if c.ReadOnly {
			p[pPrivs] = "<D:privilege><D:read/></D:privilege>"
		} else {
			p[pPrivs] = "<D:privilege><D:read/></D:privilege><D:privilege><D:write/></D:privilege><D:privilege><D:write-content/></D:privilege><D:privilege><D:bind/></D:privilege><D:privilege><D:unbind/></D:privilege>"
		}
		p[pReports] = "<D:supported-report><D:report><C:calendar-multiget/></D:report></D:supported-report><D:supported-report><D:report><C:calendar-query/></D:report></D:supported-report>"
	case kObject:
		p[pResType] = ""
		p[pETag] = esc(o.ETag)
		p[pCType] = "text/calendar; charset=utf-8; component=vevent"
		p[pCLen] = strconv.Itoa(len(o.Data))
		p[pData] = esc(o.Data)
		if c.ReadOnly {
			p[pPrivs] = "<D:privilege><D:read/></D:privilege>"
		} else {
			p[pPrivs] = "<D:privilege><D:read/></D:privilege><D:privilege><D:write/></D:privilege><D:privilege><D:write-content/></D:privilege><D:privilege><D:unbind/></D:privilege>"
		}
	}
	return res
}

// "All properties" does not include the event text, which can be large.
func defaultProps(res *resource) []xml.Name {
	var out []xml.Name
	for n := range res.props {
		if n != pData {
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Local < out[j].Local })
	return out
}

func prefixFor(space string) string {
	switch space {
	case nsDAV:
		return "D"
	case nsCal:
		return "C"
	case nsCS:
		return "CS"
	case nsApple:
		return "IC"
	}
	return ""
}

func propEl(n xml.Name, inner string) string {
	pre := prefixFor(n.Space)
	if pre == "" {
		return "<" + esc(n.Local) + ` xmlns="` + esc(n.Space) + `"/>`
	}
	if inner == "" {
		return "<" + pre + ":" + n.Local + "/>"
	}
	return "<" + pre + ":" + n.Local + ">" + inner + "</" + pre + ":" + n.Local + ">"
}

const multiHead = `<?xml version="1.0" encoding="utf-8"?>` + "\n" +
	`<D:multistatus xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav" xmlns:CS="http://calendarserver.org/ns/" xmlns:IC="http://apple.com/ns/ical/">`

func respond(res *resource, wanted []xml.Name, namesOnly bool) string {
	var found, missing strings.Builder
	for _, n := range wanted {
		inner, ok := res.props[n]
		if !ok {
			missing.WriteString(propEl(n, ""))
			continue
		}
		if namesOnly {
			inner = ""
		}
		found.WriteString(propEl(n, inner))
	}
	var b strings.Builder
	b.WriteString("<D:response>" + hrefEl(res.href))
	if found.Len() > 0 {
		b.WriteString("<D:propstat><D:prop>" + found.String() + "</D:prop><D:status>HTTP/1.1 200 OK</D:status></D:propstat>")
	}
	if missing.Len() > 0 {
		b.WriteString("<D:propstat><D:prop>" + missing.String() + "</D:prop><D:status>HTTP/1.1 404 Not Found</D:status></D:propstat>")
	}
	b.WriteString("</D:response>")
	return b.String()
}

func writeMulti(w http.ResponseWriter, parts []string) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusMultiStatus)
	_, _ = io.WriteString(w, multiHead+strings.Join(parts, "")+"</D:multistatus>")
}

func wantedProps(l *propList) []xml.Name {
	var out []xml.Name
	if l == nil {
		return out
	}
	for _, it := range l.Items {
		out = append(out, it.XMLName)
	}
	return out
}

// ------------------------------------------------------------------ PROPFIND

func (h *Handler) propfind(w http.ResponseWriter, r *http.Request, t target) {
	var req propfindReq
	if err := readXML(r, &req); err != nil && err != io.EOF {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	depth1 := r.Header.Get("Depth") != "0"

	var list []*resource
	switch t.kind {
	case kRoot:
		list = append(list, h.describe(t, Calendar{}, nil, h.rootHref()))
		if depth1 {
			list = append(list, h.describe(target{kind: kPrincipal}, Calendar{}, nil, h.principalHref()))
		}
	case kPrincipal:
		list = append(list, h.describe(t, Calendar{}, nil, h.principalHref()))
		if depth1 {
			list = append(list, h.describe(target{kind: kHome}, Calendar{}, nil, h.homeHref()))
		}
	case kHome:
		list = append(list, h.describe(t, Calendar{}, nil, h.homeHref()))
		if depth1 {
			for _, c := range h.Backend.Calendars() {
				list = append(list, h.describe(target{kind: kCalendar, cal: c.ID}, c, nil, h.calHref(c.ID)))
			}
		}
	case kCalendar:
		c, _ := h.calendar(t.cal)
		list = append(list, h.describe(t, c, nil, h.calHref(c.ID)))
		if depth1 {
			objs, err := h.Backend.Objects(c.ID)
			if err != nil {
				http.Error(w, "could not read the calendar", http.StatusInternalServerError)
				return
			}
			for i := range objs {
				o := objs[i]
				list = append(list, h.describe(target{kind: kObject, cal: c.ID, name: o.Name}, c, &o, h.objHref(c.ID, o.Name)))
			}
		}
	case kObject:
		c, _ := h.calendar(t.cal)
		o, err := h.Backend.Object(c.ID, t.name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		list = append(list, h.describe(t, c, o, h.objHref(c.ID, o.Name)))
	}

	parts := make([]string, 0, len(list))
	for _, res := range list {
		var wanted []xml.Name
		if req.Prop != nil {
			wanted = wantedProps(req.Prop)
		} else {
			wanted = defaultProps(res)
		}
		parts = append(parts, respond(res, wanted, req.PropName != nil))
	}
	writeMulti(w, parts)
}

// Calendar apps try to rename and recolor calendars; here those are set in Drive.
func (h *Handler) proppatch(w http.ResponseWriter, r *http.Request, t target) {
	var doc struct {
		XMLName xml.Name
		Set     []propList `xml:"set>prop"`
		Remove  []propList `xml:"remove>prop"`
	}
	_ = readXML(r, &doc)
	var props strings.Builder
	for _, l := range append(doc.Set, doc.Remove...) {
		for _, it := range l.Items {
			props.WriteString(propEl(it.XMLName, ""))
		}
	}
	href := r.URL.Path
	body := "<D:response>" + hrefEl(href) + "<D:propstat><D:prop>" + props.String() + "</D:prop><D:status>HTTP/1.1 403 Forbidden</D:status></D:propstat></D:response>"
	writeMulti(w, []string{body})
}

// ------------------------------------------------------------------ REPORT

func parseRangeTime(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.Parse("20060102T150405Z", s)
	return t, err == nil
}

func findTimeRange(f *compFilter) *timeRange {
	if f == nil {
		return nil
	}
	if f.TimeRange != nil {
		return f.TimeRange
	}
	for i := range f.Comps {
		if tr := findTimeRange(&f.Comps[i]); tr != nil {
			return tr
		}
	}
	return nil
}

// asksForEvents is false when the filter wants some other kind of component (tasks).
func asksForEvents(f *compFilter) bool {
	if f == nil {
		return true
	}
	for _, c := range f.Comps {
		if strings.EqualFold(c.Name, "VEVENT") {
			return true
		}
	}
	return len(f.Comps) == 0
}

func overlaps(o Object, from, to time.Time, hasFrom, hasTo bool) bool {
	if o.Recurring {
		// A repeating event may have an occurrence anywhere after it starts.
		return !hasTo || o.Start.Before(to)
	}
	if hasTo && !o.Start.Before(to) {
		return false
	}
	end := o.End
	if end.Before(o.Start) || end.Equal(o.Start) {
		end = o.Start.Add(time.Second)
	}
	if hasFrom && !end.After(from) {
		return false
	}
	return true
}

func (h *Handler) report(w http.ResponseWriter, r *http.Request, t target) {
	if t.kind != kCalendar {
		http.Error(w, "reports run on a calendar", http.StatusForbidden)
		return
	}
	var req reportReq
	if err := readXML(r, &req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	c, _ := h.calendar(t.cal)
	wanted := wantedProps(req.Prop)
	if len(wanted) == 0 {
		wanted = []xml.Name{pETag}
	}
	var parts []string
	emit := func(o Object) {
		oo := o
		res := h.describe(target{kind: kObject, cal: c.ID, name: o.Name}, c, &oo, h.objHref(c.ID, o.Name))
		parts = append(parts, respond(res, wanted, false))
	}

	switch req.XMLName.Local {
	case "calendar-multiget":
		for _, raw := range req.Hrefs {
			p := raw
			if u, err := url.Parse(raw); err == nil {
				p = u.Path
			}
			tt := h.resolve(p)
			if tt.kind != kObject || tt.cal != c.ID {
				parts = append(parts, "<D:response>"+hrefEl(raw)+"<D:status>HTTP/1.1 404 Not Found</D:status></D:response>")
				continue
			}
			o, err := h.Backend.Object(c.ID, tt.name)
			if err != nil {
				parts = append(parts, "<D:response>"+hrefEl(raw)+"<D:status>HTTP/1.1 404 Not Found</D:status></D:response>")
				continue
			}
			emit(*o)
		}
	case "calendar-query":
		if asksForEvents(req.Filter) {
			from, hasFrom, to, hasTo := time.Time{}, false, time.Time{}, false
			if tr := findTimeRange(req.Filter); tr != nil {
				from, hasFrom = parseRangeTime(tr.Start)
				to, hasTo = parseRangeTime(tr.End)
			}
			objs, err := h.Backend.Objects(c.ID)
			if err != nil {
				http.Error(w, "could not read the calendar", http.StatusInternalServerError)
				return
			}
			for _, o := range objs {
				if overlaps(o, from, to, hasFrom, hasTo) {
					emit(o)
				}
			}
		}
	default:
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `<?xml version="1.0" encoding="utf-8"?><D:error xmlns:D="DAV:"><D:supported-report/></D:error>`)
		return
	}
	writeMulti(w, parts)
}

// ------------------------------------------------------------------ GET / PUT / DELETE

func (h *Handler) get(w http.ResponseWriter, r *http.Request, t target) {
	if t.kind != kObject {
		http.Error(w, "open an event, not a calendar", http.StatusMethodNotAllowed)
		return
	}
	o, err := h.Backend.Object(t.cal, t.name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("ETag", o.ETag)
	w.Header().Set("Content-Length", strconv.Itoa(len(o.Data)))
	if r.Method == http.MethodHead {
		return
	}
	_, _ = io.WriteString(w, o.Data)
}

func etagMatches(header, etag string) bool {
	for _, part := range strings.Split(header, ",") {
		p := strings.TrimSpace(part)
		p = strings.TrimPrefix(p, "W/")
		if p == "*" || p == etag {
			return true
		}
	}
	return false
}

func (h *Handler) put(w http.ResponseWriter, r *http.Request, t target) {
	if t.kind != kObject {
		http.Error(w, "put events inside a calendar", http.StatusMethodNotAllowed)
		return
	}
	c, _ := h.calendar(t.cal)
	if c.ReadOnly {
		http.Error(w, "This calendar is read-only.", http.StatusForbidden)
		return
	}
	if !ValidObjectName(t.name) {
		http.Error(w, "that event name is not allowed", http.StatusBadRequest)
		return
	}
	max := h.MaxBody
	if max <= 0 {
		max = 1 << 20
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, max))
	if err != nil {
		http.Error(w, "event too large", http.StatusRequestEntityTooLarge)
		return
	}
	existing, err := h.Backend.Object(c.ID, t.name)
	if err != nil && err != ErrNotFound {
		http.Error(w, "could not read the calendar", http.StatusInternalServerError)
		return
	}
	exists := err == nil
	if inm := r.Header.Get("If-None-Match"); inm != "" && exists && etagMatches(inm, existing.ETag) {
		http.Error(w, "that event already exists", http.StatusPreconditionFailed)
		return
	}
	if im := r.Header.Get("If-Match"); im != "" && (!exists || !etagMatches(im, existing.ETag)) {
		http.Error(w, "the event changed since you read it", http.StatusPreconditionFailed)
		return
	}
	obj, created, err := h.Backend.Put(c.ID, t.name, string(body))
	switch err {
	case nil:
	case ErrInvalid:
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `<?xml version="1.0" encoding="utf-8"?><D:error xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav"><C:supported-calendar-component/></D:error>`)
		return
	case ErrReadOnly:
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	case ErrLimit:
		http.Error(w, err.Error(), http.StatusInsufficientStorage)
		return
	default:
		http.Error(w, "could not save the event", http.StatusInternalServerError)
		return
	}
	w.Header().Set("ETag", obj.ETag)
	if created {
		w.WriteHeader(http.StatusCreated)
	} else {
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *Handler) del(w http.ResponseWriter, r *http.Request, t target) {
	if t.kind != kObject {
		http.Error(w, "delete events, not calendars", http.StatusForbidden)
		return
	}
	c, _ := h.calendar(t.cal)
	if c.ReadOnly {
		http.Error(w, "This calendar is read-only.", http.StatusForbidden)
		return
	}
	existing, err := h.Backend.Object(c.ID, t.name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if im := r.Header.Get("If-Match"); im != "" && !etagMatches(im, existing.ETag) {
		http.Error(w, "the event changed since you read it", http.StatusPreconditionFailed)
		return
	}
	if err := h.Backend.Delete(c.ID, t.name); err != nil {
		http.Error(w, "could not delete the event", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
