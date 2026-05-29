package web

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"cosloter/internal/model"
	"cosloter/internal/token"
)

func (s *Server) handleCreateForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, "create.html", nil)
}

func (s *Server) handleCreateEvent(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	title := strings.TrimSpace(r.FormValue("title"))
	hostName := strings.TrimSpace(r.FormValue("host_name"))
	tz := r.FormValue("tz")
	dateStart := r.FormValue("date_start")
	dateEnd := r.FormValue("date_end")
	hourStart, errA := strconv.Atoi(r.FormValue("hour_start"))
	hourEnd, errB := strconv.Atoi(r.FormValue("hour_end"))
	stepMinutes, errC := strconv.Atoi(r.FormValue("step_minutes"))
	durationHours, errD := strconv.ParseFloat(r.FormValue("duration_hours"), 64)

	if title == "" || hostName == "" || tz == "" || dateStart == "" || dateEnd == "" ||
		errA != nil || errB != nil || hourStart < 0 || hourEnd <= hourStart || hourEnd > 24 ||
		errC != nil || stepMinutes <= 0 || errD != nil || durationHours <= 0 {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	e := &model.Event{
		Title: title, TZ: tz, DateStart: dateStart, DateEnd: dateEnd,
		HourStart: hourStart, HourEnd: hourEnd,
		StepMinutes:     stepMinutes,
		DurationMinutes: int(durationHours * 60),
		HostToken:       token.New(), CreatedAt: time.Now(),
	}
	if err := s.store.CreateEvent(e, hostName); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/e/"+e.HostToken, http.StatusSeeOther)
}

func (s *Server) handleHost(w http.ResponseWriter, r *http.Request) {
	tok := r.PathValue("token")
	e, err := s.store.EventByHostToken(tok)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	s.renderGrid(w, e, tok, "host.html")
}

func (s *Server) handleAddParticipant(w http.ResponseWriter, r *http.Request) {
	tok := r.PathValue("token")
	e, err := s.store.EventByHostToken(tok)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name != "" {
		if _, err := s.store.AddParticipant(e.ID, name, token.New()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	http.Redirect(w, r, "/e/"+tok, http.StatusSeeOther)
}

func (s *Server) handleParticipant(w http.ResponseWriter, r *http.Request) {
	tok := r.PathValue("token")
	p, err := s.store.ParticipantByToken(tok)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	e, err := s.store.EventByID(p.EventID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	s.renderGrid(w, e, tok, "participant.html")
}

func (s *Server) handleSaveAvailability(w http.ResponseWriter, r *http.Request) {
	tok := r.PathValue("token")
	p, err := s.store.ParticipantByToken(tok)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	_ = r.ParseForm()
	var slots []int64
	for _, v := range r.Form["slot"] {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			slots = append(slots, n)
		}
	}
	if err := s.store.SetAvailability(p.ID, slots); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if p.IsHost {
		http.Redirect(w, r, "/e/"+tok, http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/p/"+tok, http.StatusSeeOther)
	}
}
