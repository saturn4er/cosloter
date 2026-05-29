package store

import (
	"reflect"
	"sort"
	"testing"
)

func TestSetAndReadAvailability(t *testing.T) {
	s := openTest(t)
	e := seedEvent(t, s)
	bob, _ := s.AddParticipant(e.ID, "Bob", "bob-tok-availability-1")

	if err := s.SetAvailability(bob.ID, []int64{100, 200, 300}); err != nil {
		t.Fatalf("SetAvailability: %v", err)
	}
	if err := s.SetAvailability(bob.ID, []int64{200, 400}); err != nil {
		t.Fatalf("SetAvailability replace: %v", err)
	}

	got, err := s.AvailabilityByParticipant(bob.ID)
	if err != nil {
		t.Fatalf("AvailabilityByParticipant: %v", err)
	}
	sort.Slice(got, func(i, j int) bool { return got[i] < got[j] })
	if !reflect.DeepEqual(got, []int64{200, 400}) {
		t.Fatalf("want [200 400], got %v", got)
	}
}

func TestAvailabilityByEvent(t *testing.T) {
	s := openTest(t)
	e := seedEvent(t, s)
	host, _ := s.ParticipantByToken(e.HostToken)
	bob, _ := s.AddParticipant(e.ID, "Bob", "bob-tok-byevent-1")

	_ = s.SetAvailability(host.ID, []int64{100, 200})
	_ = s.SetAvailability(bob.ID, []int64{200})

	m, err := s.AvailabilityByEvent(e.ID)
	if err != nil {
		t.Fatalf("AvailabilityByEvent: %v", err)
	}
	if len(m[host.ID]) != 2 || len(m[bob.ID]) != 1 {
		t.Fatalf("unexpected availability map: %v", m)
	}
}
