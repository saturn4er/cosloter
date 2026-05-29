package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestCreateEventPersistsStepAndDuration(t *testing.T) {
	srv, st := newTestServer(t)
	form := url.Values{
		"title": {"DnD"}, "host_name": {"Alice"}, "tz": {"UTC"},
		"date_start": {"2026-06-01"}, "date_end": {"2026-06-01"},
		"hour_start": {"18"}, "hour_end": {"21"},
		"step_minutes": {"30"}, "duration_hours": {"4"},
	}
	req := httptest.NewRequest("POST", "/events", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("want 303, got %d (%s)", rr.Code, rr.Body.String())
	}
	tok := strings.TrimPrefix(rr.Header().Get("Location"), "/e/")

	e, err := st.EventByHostToken(tok)
	if err != nil {
		t.Fatalf("EventByHostToken: %v", err)
	}
	if e.StepMinutes != 30 {
		t.Fatalf("want StepMinutes 30, got %d", e.StepMinutes)
	}
	if e.DurationMinutes != 240 {
		t.Fatalf("want DurationMinutes 240, got %d", e.DurationMinutes)
	}
}

func TestCreateEventRejectsMissingDuration(t *testing.T) {
	srv, _ := newTestServer(t)
	form := url.Values{
		"title": {"DnD"}, "host_name": {"Alice"}, "tz": {"UTC"},
		"date_start": {"2026-06-01"}, "date_end": {"2026-06-01"},
		"hour_start": {"18"}, "hour_end": {"21"},
		"step_minutes": {"60"}, // duration_hours omitted
	}
	req := httptest.NewRequest("POST", "/events", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for missing duration, got %d", rr.Code)
	}
}
