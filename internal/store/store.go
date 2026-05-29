package store

import (
	"database/sql"
	_ "embed"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"cosloter/internal/model"
)

//go:embed schema.sql
var schema string

type Store struct{ db *sql.DB }

// Open opens (creating if needed) the SQLite database at path, applies the
// schema, and runs lightweight migrations for databases created by older
// versions.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// migrate adds columns that may be missing in databases created before they
// were introduced. Each ADD COLUMN is idempotent (skipped if already present).
func (s *Store) migrate() error {
	adds := []struct{ col, ddl string }{
		{"step_minutes", "ALTER TABLE events ADD COLUMN step_minutes INTEGER NOT NULL DEFAULT 60"},
		{"duration_minutes", "ALTER TABLE events ADD COLUMN duration_minutes INTEGER NOT NULL DEFAULT 60"},
	}
	for _, a := range adds {
		has, err := s.hasColumn("events", a.col)
		if err != nil {
			return err
		}
		if !has {
			if _, err := s.db.Exec(a.ddl); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) hasColumn(table, col string) (bool, error) {
	rows, err := s.db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return false, err
		}
		if strings.EqualFold(name, col) {
			return true, nil
		}
	}
	return false, rows.Err()
}

func (s *Store) Close() error { return s.db.Close() }

const eventCols = "id, title, tz, date_start, date_end, hour_start, hour_end, step_minutes, duration_minutes, host_token, created_at"

func scanEvent(sc interface{ Scan(...any) error }) (*model.Event, error) {
	var e model.Event
	var created string
	if err := sc.Scan(&e.ID, &e.Title, &e.TZ, &e.DateStart, &e.DateEnd,
		&e.HourStart, &e.HourEnd, &e.StepMinutes, &e.DurationMinutes,
		&e.HostToken, &created); err != nil {
		return nil, err
	}
	e.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return &e, nil
}

// CreateEvent inserts the event and its host participant (token == HostToken)
// in one transaction, setting e.ID on success.
func (s *Store) CreateEvent(e *model.Event, hostName string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`INSERT INTO events(title, tz, date_start, date_end, hour_start, hour_end, step_minutes, duration_minutes, host_token, created_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?)`,
		e.Title, e.TZ, e.DateStart, e.DateEnd, e.HourStart, e.HourEnd,
		e.StepMinutes, e.DurationMinutes, e.HostToken,
		e.CreatedAt.UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}
	e.ID, _ = res.LastInsertId()

	if _, err := tx.Exec(
		`INSERT INTO participants(event_id, name, token, is_host) VALUES(?,?,?,1)`,
		e.ID, hostName, e.HostToken); err != nil {
		return fmt.Errorf("insert host: %w", err)
	}
	return tx.Commit()
}

func (s *Store) EventByHostToken(token string) (*model.Event, error) {
	row := s.db.QueryRow(`SELECT `+eventCols+` FROM events WHERE host_token=?`, token)
	return scanEvent(row)
}

func (s *Store) EventByID(id int64) (*model.Event, error) {
	row := s.db.QueryRow(`SELECT `+eventCols+` FROM events WHERE id=?`, id)
	return scanEvent(row)
}

func (s *Store) ParticipantByToken(token string) (*model.Participant, error) {
	var p model.Participant
	var isHost int
	err := s.db.QueryRow(
		`SELECT id, event_id, name, token, is_host FROM participants WHERE token=?`, token,
	).Scan(&p.ID, &p.EventID, &p.Name, &p.Token, &isHost)
	if err != nil {
		return nil, err
	}
	p.IsHost = isHost == 1
	return &p, nil
}

// AddParticipant inserts a non-host participant and returns it with ID set.
func (s *Store) AddParticipant(eventID int64, name, token string) (*model.Participant, error) {
	res, err := s.db.Exec(
		`INSERT INTO participants(event_id, name, token, is_host) VALUES(?,?,?,0)`,
		eventID, name, token)
	if err != nil {
		return nil, fmt.Errorf("insert participant: %w", err)
	}
	id, _ := res.LastInsertId()
	return &model.Participant{ID: id, EventID: eventID, Name: name, Token: token}, nil
}

// ParticipantsByEvent returns all participants ordered by id (host first).
func (s *Store) ParticipantsByEvent(eventID int64) ([]model.Participant, error) {
	rows, err := s.db.Query(
		`SELECT id, event_id, name, token, is_host FROM participants WHERE event_id=? ORDER BY id`,
		eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Participant
	for rows.Next() {
		var p model.Participant
		var isHost int
		if err := rows.Scan(&p.ID, &p.EventID, &p.Name, &p.Token, &isHost); err != nil {
			return nil, err
		}
		p.IsHost = isHost == 1
		out = append(out, p)
	}
	return out, rows.Err()
}

// SetAvailability replaces a participant's entire set of free slots.
func (s *Store) SetAvailability(participantID int64, slots []int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM availability WHERE participant_id=?`, participantID); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO availability(participant_id, slot_utc) VALUES(?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, slot := range slots {
		if _, err := stmt.Exec(participantID, slot); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) AvailabilityByParticipant(participantID int64) ([]int64, error) {
	rows, err := s.db.Query(`SELECT slot_utc FROM availability WHERE participant_id=?`, participantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var slot int64
		if err := rows.Scan(&slot); err != nil {
			return nil, err
		}
		out = append(out, slot)
	}
	return out, rows.Err()
}

// AvailabilityByEvent returns participant ID -> their free slots, for the event.
func (s *Store) AvailabilityByEvent(eventID int64) (map[int64][]int64, error) {
	rows, err := s.db.Query(
		`SELECT a.participant_id, a.slot_utc
		 FROM availability a JOIN participants p ON p.id = a.participant_id
		 WHERE p.event_id=?`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64][]int64)
	for rows.Next() {
		var pid, slot int64
		if err := rows.Scan(&pid, &slot); err != nil {
			return nil, err
		}
		out[pid] = append(out[pid], slot)
	}
	return out, rows.Err()
}
