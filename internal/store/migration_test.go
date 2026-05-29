package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// TestMigrateAddsColumns simulates a database created before step_minutes and
// duration_minutes existed, then verifies Open adds them with default values.
func TestMigrateAddsColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE events (
			id INTEGER PRIMARY KEY, title TEXT, tz TEXT, date_start TEXT, date_end TEXT,
			hour_start INTEGER, hour_end INTEGER, host_token TEXT UNIQUE, created_at TEXT
		);
		CREATE TABLE participants (
			id INTEGER PRIMARY KEY, event_id INTEGER, name TEXT, token TEXT UNIQUE, is_host INTEGER
		);
		INSERT INTO events(title, tz, date_start, date_end, hour_start, hour_end, host_token, created_at)
		VALUES('Old', 'UTC', '2026-06-01', '2026-06-01', 18, 20, 'oldhosttoken', '2026-06-01T00:00:00Z');`)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open(old db): %v", err)
	}
	defer s.Close()

	e, err := s.EventByHostToken("oldhosttoken")
	if err != nil {
		t.Fatalf("EventByHostToken after migrate: %v", err)
	}
	if e.Title != "Old" {
		t.Fatalf("unexpected event: %+v", e)
	}
	if e.StepMinutes != 60 || e.DurationMinutes != 60 {
		t.Fatalf("migrated defaults want 60/60, got %d/%d", e.StepMinutes, e.DurationMinutes)
	}
}
