package model

import (
	"reflect"
	"testing"
)

func TestCounts(t *testing.T) {
	avail := map[int64][]int64{
		1: {100, 200},
		2: {200, 300},
		3: {200},
	}
	got := Counts(avail)
	want := map[int64]int{100: 1, 200: 3, 300: 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Counts: want %v, got %v", want, got)
	}
}

func TestBestSlots(t *testing.T) {
	counts := map[int64]int{100: 1, 200: 3, 300: 2}
	got := BestSlots(counts, 3) // only slot 200 has everyone
	if !reflect.DeepEqual(got, []int64{200}) {
		t.Fatalf("BestSlots: want [200], got %v", got)
	}
	if BestSlots(counts, 0) != nil {
		t.Fatalf("BestSlots with 0 participants must be nil")
	}
}
