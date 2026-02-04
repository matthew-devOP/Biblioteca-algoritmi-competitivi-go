package main

import (
	"math"
	"sort"
)

// https://space.bilibili.com/206214
func maxPower(stations []int, r int, k int) int64 {
	n := len(stations)
	// Fereastră Glisantă
	// calculează mai întâi producția de energie [0, r-1], pregătește pentru prima fereastră
	sum := 0
	for _, x := range stations[:r] {
		sum += x
	}

	// energie inițială
	power := make([]int, n)
	mn := math.MaxInt
	for i := range power {
		// intră din dreapta
		if i+r < n {
			sum += stations[i+r]
		}
		// iese din stânga
		if i-r-1 >= 0 {
			sum -= stations[i-r-1]
		}
		power[i] = sum
		mn = min(mn, sum)
	}

	// căutare binară pentru răspuns
	left := mn + k/n
	right := mn + k
	ans := left + sort.Search(right-left, func(low int) bool {
		// aici +1 pentru căutare binară pe cel mai mic low care nu satisface cerința (conform funcției din librărie), astfel încât valoarea returnată final să fie cel mai mare low care satisface cerința
		low += left + 1
		diff := make([]int, n+1) // array de diferențe
		sumD, built := 0, 0
		for i, p := range power {
			sumD += diff[i] // acumulează valorile diferențelor
			m := low - (p + sumD)
			if m <= 0 {
				continue
			}
			// trebuie să construim m stații suplimentare de energie la i+r
			built += m
			if built > k { // nu satisface cerința
				return true
			}
			// adaugă 1 la intervalul [i, i+2r]
			sumD += m // deoarece diff[i] nu va mai fi accesat ulterior, îl adăugăm direct în sumD
			diff[min(i+r*2+1, n)] -= m
		}
		return false
	})
	return int64(ans)
}
