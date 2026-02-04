package main

import "sort"

// https://space.bilibili.com/206214/dynamic
func latestTimeCatchTheBus(buses, passengers []int, capacity int) (ans int) {
	sort.Ints(buses)
	sort.Ints(passengers)
	j, c := 0, 0
	for _, t := range buses {
		for c = capacity; c > 0 && j < len(passengers) && passengers[j] <= t; j++ {
			c--
		}
	}
	if c > 0 {
		ans = buses[len(buses)-1] // ultimul autobuz mai are locuri libere, ajunge când pleacă
	} else {
		ans = passengers[j-1] // pasagerul anterior care a urcat
	}
	for j--; j >= 0 && passengers[j] == ans; j-- { // caută înapoi o poziție unde se poate înfila
		ans--
	}
	return
}
