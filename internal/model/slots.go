package model

import (
	"fmt"
	"time"
)

// Grid returns the schedule as day columns plus the list of start-time row
// labels ("HH:MM" in the event TZ). Each cell is the absolute UTC instant of a
// candidate session start time, stepping by StepMinutes from HourStart up to
// (but not including) HourEnd.
func (e Event) Grid() (days []GridDay, rows []string, err error) {
	loc, err := time.LoadLocation(e.TZ)
	if err != nil {
		return nil, nil, fmt.Errorf("load tz %q: %w", e.TZ, err)
	}
	start, err := time.ParseInLocation("2006-01-02", e.DateStart, loc)
	if err != nil {
		return nil, nil, fmt.Errorf("parse date_start: %w", err)
	}
	end, err := time.ParseInLocation("2006-01-02", e.DateEnd, loc)
	if err != nil {
		return nil, nil, fmt.Errorf("parse date_end: %w", err)
	}

	step := e.StepMinutes
	if step <= 0 {
		step = 60
	}
	startMin := e.HourStart * 60
	endMin := e.HourEnd * 60

	for m := startMin; m < endMin; m += step {
		rows = append(rows, fmt.Sprintf("%02d:%02d", m/60, m%60))
	}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		gd := GridDay{Date: d.Format("2006-01-02")}
		for m := startMin; m < endMin; m += step {
			// hour=0, minute=m: time.Date normalizes minutes into the right
			// hour and applies the zone's offset (incl. DST) for that instant.
			t := time.Date(d.Year(), d.Month(), d.Day(), 0, m, 0, 0, loc)
			gd.Cells = append(gd.Cells, t.UTC())
		}
		days = append(days, gd)
	}
	return days, rows, nil
}

// Slots returns every cell as a flat ordered list of UTC instants.
func (e Event) Slots() ([]time.Time, error) {
	days, _, err := e.Grid()
	if err != nil {
		return nil, err
	}
	var out []time.Time
	for _, d := range days {
		out = append(out, d.Cells...)
	}
	return out, nil
}
