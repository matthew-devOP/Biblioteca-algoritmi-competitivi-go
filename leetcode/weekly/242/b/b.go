package main

import (
	"math"
	"slices"
	"sort"
)

// https://space.bilibili.com/206214
func minSpeedOnTime(dist []int, hour float64) int {
	n := len(dist)
	h100 := int(math.Round(hour * 100)) // mai jos nu vom folosi niciun număr în virgulă mobilă
	delta := h100 - (n-1)*100
	if delta <= 0 { // nu putem ajunge la destinație
		return -1
	}

	maxDist := slices.Max(dist)
	if h100 <= n*100 { // caz special
		// vezi formula din soluție
		return max(maxDist, (dist[n-1]*100-1)/delta+1)
	}

	sumDist := 0
	for _, d := range dist {
		sumDist += d
	}
	left := (sumDist*100-1)/h100 + 1 // se poate inițializa și cu 0 (abordare simplă)
	h := h100 / (n * 100)
	right := (maxDist-1)/h + 1 // se poate inițializa și cu maxDist (abordare simplă)
	return left + sort.Search(right-left, func(v int) bool {
		v += left
		t := 0
		for _, d := range dist[:n-1] {
			t += (d-1)/v + 1
		}
		return (t*v+dist[n-1])*100 <= h100*v
	})
}
