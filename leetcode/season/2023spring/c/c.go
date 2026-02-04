package main

import "sort"

// https://space.bilibili.com/206214
func fieldOfGreatestBlessing(forceField [][]int) (ans int) {
	// 1. contorizează toate coordonatele stânga-jos și dreapta-sus
	var xs, ys []int
	for _, f := range forceField {
		i, j, side := f[0], f[1], f[2]
		xs = append(xs, 2*i-side, 2*i+side)
		ys = append(ys, 2*j-side, 2*j+side)
	}

	// 2. sortare și eliminare duplicate
	f := func(a []int) []int {
		sort.Ints(a)
		k := 0
		for _, x := range a[1:] {
			if a[k] != x {
				k++
				a[k] = x
			}
		}
		return a[:k+1]
	}
	xs = f(xs)
	ys = f(ys)

	// 3. diferențe bidimensionale
	n, m := len(xs), len(ys)
	diff := make([][]int, n+2)
	for i := range diff {
		diff[i] = make([]int, m+2)
	}
	for _, p := range forceField {
		i, j, side := p[0], p[1], p[2]
		r1 := sort.SearchInts(xs, 2*i-side)
		r2 := sort.SearchInts(xs, 2*i+side)
		c1 := sort.SearchInts(ys, 2*j-side)
		c2 := sort.SearchInts(ys, 2*j+side)
		// adaugă x la toate numerele din zona r1<=r<=r2 && c1<=c<=c2
		// +1 suplimentar pentru a facilita restaurarea ulterioară
		diff[r1+1][c1+1]++
		diff[r1+1][c2+2]--
		diff[r2+2][c1+1]--
		diff[r2+2][c2+2]++
	}

	// 4. restaurează direct pe diff, calculează valoarea maximă
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			diff[i][j] += diff[i][j-1] + diff[i-1][j] - diff[i-1][j-1]
			ans = max(ans, diff[i][j])
		}
	}
	return
}

func max(a, b int) int {
	if a < b {
		return b
	}
	return a
}
