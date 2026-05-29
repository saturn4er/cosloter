package store

import (
	"path/filepath"
	"testing"
	"time"

	"cosloter/internal/model"
)

func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestCreateEventAndLookup(t *testing.T) {
	s := openTest(t)
	e := &model.Event{
		Title: "DnD", TZ: "Europe/Moscow",
		DateStart: "2026-06-01", DateEnd: "2026-06-02",
		HourStart: 18, HourEnd: 21,
		HostToken: "hosttoken123456789012", CreatedAt: time.Now(),
	}
	if err := s.CreateEvent(e, "Alice"); err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	if e.ID == 0 {
		t.Fatal("CreateEvent must set e.ID")
	}

	got, err := s.EventByHostToken("hosttoken123456789012")
	if err != nil {
		t.Fatalf("EventByHostToken: %v", err)
	}
	if got.Title != "DnD" || got.HourEnd != 21 || got.TZ != "Europe/Moscow" {
		t.Fatalf("unexpected event: %+v", got)
	}

	host, err := s.ParticipantByToken("hosttoken123456789012")
	if err != nil {
		t.Fatalf("ParticipantByToken(host): %v", err)
	}
	if !host.IsHost || host.Name != "Alice" || host.EventID != e.ID {
		t.Fatalf("unexpected host participant: %+v", host)
	}
}
