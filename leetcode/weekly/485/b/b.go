package main

import (
	"slices"
	"sort"
)

// https://space.bilibili.com/206214
func maxCapacity1(costs, capacity []int, budget int) (ans int) {
	// Legăm costs[i] și capacity[i] împreună pentru sortare
	type pair struct{ cost, cap int }
	a := make([]pair, 0, len(costs))
	for i, cost := range costs {
		if cost < budget { // Ignorăm direct mașinile prea scumpe
			a = append(a, pair{cost, capacity[i]})
		}
	}
	slices.SortFunc(a, func(a, b pair) int { return a.cost - b.cost })

	preMax := make([]int, len(a)+1)
	for i, p := range a {
		// Căutare binară pentru prima mașină cu preț >= budget-p.cost, indexul minus unu este ultima mașină cu preț < budget-p.cost
		j := sort.Search(i, func(j int) bool { return a[j].cost >= budget-p.cost })
		// (j - 1) + 1 == j
		ans = max(ans, p.cap+preMax[j]) // Cazul j=0 corespunde alegerii unei singure mașini
		preMax[i+1] = max(preMax[i], p.cap)
	}
	return
}

func maxCapacity(costs, capacity []int, budget int) (ans int) {
	type pair struct{ cost, cap int }
	a := make([]pair, 0, len(costs))
	for i, cost := range costs {
		if cost < budget {
			a = append(a, pair{cost, capacity[i]})
		}
	}
	slices.SortFunc(a, func(a, b pair) int { return a.cost - b.cost })

	n := len(a)
	preMax := make([]int, n+1)
	l := 0
	// Enumerăm cumpărarea mașinii r
	for r := n - 1; r >= 0; r-- {
		for l < r && a[l].cost+a[r].cost < budget {
			preMax[l+1] = max(preMax[l], a[l].cap)
			l++
		}
		// După bucla, toate mașinile cu index în intervalul [0, min(l-1, r-1)] pot fi cumpărate
		ans = max(ans, preMax[min(l, r)]+a[r].cap)
	}
	return
}

func maxCapacity3(costs, capacity []int, budget int) (ans int) {
	type pair struct{ cost, cap int }
	a := make([]pair, 0, len(costs))
	for i, cost := range costs {
		if cost < budget {
			a = append(a, pair{cost, capacity[i]})
		}
	}
	slices.SortFunc(a, func(a, b pair) int { return a.cost - b.cost })

	st := []pair{{}} // Adăugăm o santinelă la baza stivei
	for _, p := range a {
		for p.cost+st[len(st)-1].cost >= budget {
			st = st[:len(st)-1]
		}
		ans = max(ans, p.cap+st[len(st)-1].cap)
		if p.cap > st[len(st)-1].cap {
			st = append(st, p)
		}
	}
	return
}
