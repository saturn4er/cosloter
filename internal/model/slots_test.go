package model

import (
	"testing"
	"time"
)

func testEvent() Event {
	return Event{
		Title:           "DnD",
		TZ:              "Europe/Moscow", // UTC+3, no DST
		DateStart:       "2026-06-01",
		DateEnd:         "2026-06-02",
		HourStart:       18,
		HourEnd:         21, // 18:00,19:00,20:00 -> 3 start rows at 60-min step
		StepMinutes:     60,
		DurationMinutes: 240,
	}
}

func TestGrid_DaysAndRows(t *testing.T) {
	days, rows, err := testEvent().Grid()
	if err != nil {
		t.Fatalf("Grid() error: %v", err)
	}
	if len(days) != 2 {
		t.Fatalf("want 2 days, got %d", len(days))
	}
	if want := []string{"18:00", "19:00", "20:00"}; len(rows) != 3 ||
		rows[0] != want[0] || rows[2] != want[2] {
		t.Fatalf("want rows [18:00 19:00 20:00], got %v", rows)
	}
	if days[0].Date != "2026-06-01" || days[1].Date != "2026-06-02" {
		t.Fatalf("unexpected day dates: %v %v", days[0].Date, days[1].Date)
	}
	if len(days[0].Cells) != 3 {
		t.Fatalf("want 3 cells in day 0, got %d", len(days[0].Cells))
	}
}

func TestGrid_CellsAreUTCInstants(t *testing.T) {
	days, _, err := testEvent().Grid()
	if err != nil {
		t.Fatalf("Grid() error: %v", err)
	}
	// 2026-06-01 18:00 Moscow (UTC+3) == 2026-06-01 15:00 UTC.
	first := days[0].Cells[0]
	want := time.Date(2026, 6, 1, 15, 0, 0, 0, time.UTC)
	if !first.Equal(want) {
		t.Fatalf("first cell: want %v, got %v", want, first.UTC())
	}
	if first.Location() != time.UTC {
		t.Fatalf("cells must be in UTC, got %v", first.Location())
	}
}

func TestGrid_SubHourStep(t *testing.T) {
	e := testEvent()
	e.StepMinutes = 30 // 18:00,18:30,...,20:30 -> 6 rows
	days, rows, err := e.Grid()
	if err != nil {
		t.Fatalf("Grid() error: %v", err)
	}
	if len(rows) != 6 {
		t.Fatalf("want 6 rows at 30-min step, got %d (%v)", len(rows), rows)
	}
	if rows[1] != "18:30" {
		t.Fatalf("want second row 18:30, got %q", rows[1])
	}
	if len(days[0].Cells) != 6 {
		t.Fatalf("want 6 cells/day, got %d", len(days[0].Cells))
	}
	// 18:30 Moscow == 15:30 UTC.
	if want := time.Date(2026, 6, 1, 15, 30, 0, 0, time.UTC); !days[0].Cells[1].Equal(want) {
		t.Fatalf("second cell: want %v, got %v", want, days[0].Cells[1].UTC())
	}
}

func TestGrid_StepDefaultsTo60(t *testing.T) {
	e := testEvent()
	e.StepMinutes = 0 // unset -> default 60
	_, rows, err := e.Grid()
	if err != nil {
		t.Fatalf("Grid() error: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("want 3 rows with defaulted 60-min step, got %d", len(rows))
	}
}
