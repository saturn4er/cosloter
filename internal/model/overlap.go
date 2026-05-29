package model

import "sort"

// Counts maps each slot (UTC unix) to how many participants are available.
// avail is keyed by participant ID -> the unix slots they marked free.
func Counts(avail map[int64][]int64) map[int64]int {
	counts := make(map[int64]int)
	for _, slots := range avail {
		for _, s := range slots {
			counts[s]++
		}
	}
	return counts
}

// BestSlots returns the slots where every participant is free, ascending.
func BestSlots(counts map[int64]int, total int) []int64 {
	if total == 0 {
		return nil
	}
	var best []int64
	for s, c := range counts {
		if c == total {
			best = append(best, s)
		}
	}
	sort.Slice(best, func(i, j int) bool { return best[i] < best[j] })
	return best
}
