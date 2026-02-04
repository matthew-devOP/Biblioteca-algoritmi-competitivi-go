package main

import "sort"

// github.com/EndlessCheng/codeforces-go
func minInterval(intervals [][]int, queries []int) []int {
	// sortăm după lungimea intervalului crescător, astfel de fiecare dată când răspundem folosim intervalul cu lungimea minimă
	sort.Slice(intervals, func(i, j int) bool { a, b := intervals[i], intervals[j]; return a[1]-a[0] < b[1]-b[0] })

	m := len(queries)
	type pair struct{ pos, i int }
	qs := make([]pair, m)
	for i, q := range queries {
		qs[i] = pair{q, i}
	}
	// offline: sortăm după poziția query-ului
	sort.Slice(qs, func(i, j int) bool { return qs[i].pos < qs[j].pos })

	// inițializăm Union-Find
	fa := make([]int, m+1)
	for i := range fa {
		fa[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if fa[x] != x {
			fa[x] = find(fa[x])
		}
		return fa[x]
	}

	ans := make([]int, m)
	for i := range ans {
		ans[i] = -1
	}
	// pentru fiecare interval, răspundem la toate întrebările din intervalul [l,r]
	// deoarece după fiecare răspuns la întrebare, o redirecționăm către următoarea întrebare
	// deci dacă i = find(i) satisface condiția i < m && qs[i].pos <= r, atunci este neapărat o întrebare din [l,r] care nu a primit încă răspuns
	for _, p := range intervals {
		l, r := p[0], p[1]
		length := r - l + 1
		// căutare binară pentru poziția capătului stâng l al intervalului în întrebări
		i := sort.Search(m, func(i int) bool { return qs[i].pos >= l })
		// răspundem la toate întrebările din [l,r] care nu au primit încă răspuns
		for i = find(i); i < m && qs[i].pos <= r; i = find(i + 1) {
			ans[qs[i].i] = length
			fa[i] = i + 1
		}
	}
	return ans
}
