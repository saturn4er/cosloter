package model

import "time"

// Event is a scheduling poll. A grid cell is a candidate session START time;
// every session lasts DurationMinutes. Cells are derived from the definition.
type Event struct {
	ID              int64
	Title           string
	TZ              string // IANA name, e.g. "Europe/Moscow"
	DateStart       string // "YYYY-MM-DD" in event TZ
	DateEnd         string // "YYYY-MM-DD" in event TZ, inclusive
	HourStart       int    // 0..23, earliest start hour (inclusive)
	HourEnd         int    // 1..24, latest start window end (exclusive)
	StepMinutes     int    // spacing between candidate start times (e.g. 30/60/120)
	DurationMinutes int    // session length, for display of start-end ranges
	HostToken       string
	CreatedAt       time.Time
}

// Participant belongs to an Event. The host is a Participant with IsHost=true
// whose Token equals the Event.HostToken.
type Participant struct {
	ID      int64
	EventID int64
	Name    string
	Token   string
	IsHost  bool
}

// GridDay is one calendar day (column) of the schedule grid. Cells holds one
// UTC instant per start-time row, ordered earliest to latest within the day.
type GridDay struct {
	Date  string // "YYYY-MM-DD" in event TZ
	Cells []time.Time
}
