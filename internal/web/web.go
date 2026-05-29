package web

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"

	"cosloter/internal/model"
	"cosloter/internal/store"
)

type Server struct {
	store  *store.Store
	tmpl   *template.Template
	static fs.FS
}

// New parses templates from tmplFS ("templates/*.html") and prepares static
// file serving from staticFS (files under "static/").
func New(st *store.Store, tmplFS, staticFS fs.FS) (*Server, error) {
	t, err := template.ParseFS(tmplFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}
	return &Server{store: st, tmpl: t, static: sub}, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleCreateForm)
	mux.HandleFunc("POST /events", s.handleCreateEvent)
	mux.HandleFunc("GET /e/{token}", s.handleHost)
	mux.HandleFunc("POST /e/{token}/participants", s.handleAddParticipant)
	mux.HandleFunc("GET /p/{token}", s.handleParticipant)
	mux.HandleFunc("POST /p/{token}/availability", s.handleSaveAvailability)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(s.static)))
	return mux
}

func (s *Server) render(w http.ResponseWriter, name string, data any) {
	var buf bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}

// gridView is the data passed to the host.html and participant.html templates.
// A cell is a candidate session START time; Rows are "HH:MM" start labels.
type gridView struct {
	Event         *model.Event
	Days          []model.GridDay
	Rows          []string
	Counts        map[int64]int  // slot unix -> available count
	Total         int            // number of participants
	Mine          map[int64]bool // this viewer's selected start times
	Participants  []model.Participant
	Best          []int64
	SelfToken     string
	SelfName      string
	IsHost        bool
	DurationLabel string // human-readable session length, e.g. "4 h 30 min"
}

// durationLabel formats a minute count as a short human-readable label.
func durationLabel(min int) string {
	h, m := min/60, min%60
	switch {
	case h == 0:
		return fmt.Sprintf("%d min", m)
	case m == 0:
		return fmt.Sprintf("%d h", h)
	default:
		return fmt.Sprintf("%d h %d min", h, m)
	}
}

// renderGrid loads everything needed for a schedule page and renders it.
func (s *Server) renderGrid(w http.ResponseWriter, e *model.Event, selfToken, tmplName string) {
	days, rows, err := e.Grid()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	parts, err := s.store.ParticipantsByEvent(e.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	availAll, err := s.store.AvailabilityByEvent(e.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	self, err := s.store.ParticipantByToken(selfToken)
	if err != nil {
		http.Error(w, "participant not found", http.StatusNotFound)
		return
	}
	mine := make(map[int64]bool)
	for _, u := range availAll[self.ID] {
		mine[u] = true
	}
	counts := model.Counts(availAll)
	s.render(w, tmplName, gridView{
		Event: e, Days: days, Rows: rows,
		Counts: counts, Total: len(parts),
		Mine: mine, Participants: parts,
		Best:      model.BestSlots(counts, len(parts)),
		SelfToken: selfToken, SelfName: self.Name, IsHost: self.IsHost,
		DurationLabel: durationLabel(e.DurationMinutes),
	})
}
