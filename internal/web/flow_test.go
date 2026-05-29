package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cosloter/internal/model"
	"cosloter/internal/token"
)

func createEvent(t *testing.T, srv *Server) string {
	t.Helper()
	e := &model.Event{
		Title: "DnD", TZ: "UTC",
		DateStart: "2026-06-01", DateEnd: "2026-06-01",
		HourStart: 18, HourEnd: 20,
		HostToken: token.New(),
	}
	if err := srv.store.CreateEvent(e, "Alice"); err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	return e.HostToken
}

func TestAddParticipantShowsOnHostPage(t *testing.T) {
	srv, _ := newTestServer(t)
	host := createEvent(t, srv)

	form := url.Values{"name": {"Bob"}}
	req := httptest.NewRequest("POST", "/e/"+host+"/participants", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("want 303, got %d", rr.Code)
	}

	rr2 := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr2, httptest.NewRequest("GET", "/e/"+host, nil))
	body := rr2.Body.String()
	if !strings.Contains(body, "P:Bob:") {
		t.Fatalf("Bob not listed on host page: %q", body)
	}
	if !strings.Contains(body, "TOTAL:2") {
		t.Fatalf("want TOTAL:2 (host+Bob): %q", body)
	}
}

func TestSaveAvailabilityRoundTrip(t *testing.T) {
	srv, st := newTestServer(t)
	host := createEvent(t, srv)
	bob, _ := st.AddParticipant(mustEventID(t, st, host), "Bob", token.New())

	form := url.Values{"slot": {"100", "200"}}
	req := httptest.NewRequest("POST", "/p/"+bob.Token+"/availability", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/p/"+bob.Token {
		t.Fatalf("save: code=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}

	rr2 := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr2, httptest.NewRequest("GET", "/p/"+bob.Token, nil))
	body := rr2.Body.String()
	if !strings.Contains(body, "MINE:100") || !strings.Contains(body, "MINE:200") {
		t.Fatalf("saved slots not reflected: %q", body)
	}
}

func mustEventID(t *testing.T, st interface {
	EventByHostToken(string) (*model.Event, error)
}, host string) int64 {
	t.Helper()
	e, err := st.EventByHostToken(host)
	if err != nil {
		t.Fatalf("EventByHostToken: %v", err)
	}
	return e.ID
}
