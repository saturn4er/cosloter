package store

import (
	"testing"
	"time"

	"cosloter/internal/model"
)

func seedEvent(t *testing.T, s *Store) *model.Event {
	t.Helper()
	e := &model.Event{
		Title: "DnD", TZ: "UTC",
		DateStart: "2026-06-01", DateEnd: "2026-06-01",
		HourStart: 18, HourEnd: 20,
		HostToken: "host-" + t.Name(), CreatedAt: time.Now(),
	}
	if err := s.CreateEvent(e, "Alice"); err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	return e
}

func TestAddParticipantAndList(t *testing.T) {
	s := openTest(t)
	e := seedEvent(t, s)

	bob, err := s.AddParticipant(e.ID, "Bob", "bob-token-xxxxxxxxxxxx")
	if err != nil {
		t.Fatalf("AddParticipant: %v", err)
	}
	if bob.ID == 0 || bob.IsHost {
		t.Fatalf("unexpected participant: %+v", bob)
	}

	parts, err := s.ParticipantsByEvent(e.ID)
	if err != nil {
		t.Fatalf("ParticipantsByEvent: %v", err)
	}
	if len(parts) != 2 {
		t.Fatalf("want 2 participants, got %d", len(parts))
	}
	if parts[0].Name != "Alice" || !parts[0].IsHost {
		t.Fatalf("first participant should be host Alice, got %+v", parts[0])
	}
	if parts[1].Name != "Bob" {
		t.Fatalf("second participant should be Bob, got %+v", parts[1])
	}
}
