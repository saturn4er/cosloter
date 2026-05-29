package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"cosloter/internal/store"
)

func stubTemplates() fstest.MapFS {
	return fstest.MapFS{
		"templates/create.html":      {Data: []byte(`<form action="/events">CREATE</form>`)},
		"templates/host.html":        {Data: []byte(`HOST TITLE:{{.Event.Title}} TOTAL:{{.Total}} SELF:{{.SelfToken}} {{range .Participants}}P:{{.Name}}:{{.Token}} {{end}}{{range .Best}}BEST:{{.}} {{end}}`)},
		"templates/participant.html": {Data: []byte(`PART TITLE:{{.Event.Title}} NAME:{{.SelfName}} {{range $u, $on := .Mine}}MINE:{{$u}} {{end}}`)},
	}
}

func newTestServer(t *testing.T) (*Server, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	staticFS := fstest.MapFS{"static/app.js": {Data: []byte("// js")}}
	srv, err := New(st, stubTemplates(), staticFS)
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}
	return srv, st
}

func TestGetCreateForm(t *testing.T) {
	srv, _ := newTestServer(t)
	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("want 200, got %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "CREATE") {
		t.Fatalf("create form not rendered: %q", rr.Body.String())
	}
}

func TestCreateEventRedirectsToHost(t *testing.T) {
	srv, _ := newTestServer(t)
	form := url.Values{
		"title": {"DnD"}, "host_name": {"Alice"}, "tz": {"UTC"},
		"date_start": {"2026-06-01"}, "date_end": {"2026-06-02"},
		"hour_start": {"18"}, "hour_end": {"21"},
		"step_minutes": {"60"}, "duration_hours": {"4"},
	}
	req := httptest.NewRequest("POST", "/events", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Fatalf("want 303, got %d", rr.Code)
	}
	loc := rr.Header().Get("Location")
	if !strings.HasPrefix(loc, "/e/") {
		t.Fatalf("want redirect to /e/..., got %q", loc)
	}

	req2 := httptest.NewRequest("GET", loc, nil)
	rr2 := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr2, req2)
	if rr2.Code != 200 || !strings.Contains(rr2.Body.String(), "HOST TITLE:DnD") {
		t.Fatalf("host page: code=%d body=%q", rr2.Code, rr2.Body.String())
	}
}
