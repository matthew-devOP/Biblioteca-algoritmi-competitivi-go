package main

import "math"

// https://space.bilibili.com/206214
func countPaths(n int, roads [][]int) int {
	g := make([][]int, n)
	for i := range g {
		g[i] = make([]int, n)
		for j := range g[i] {
			g[i][j] = math.MaxInt / 2 // prevenire overflow
		}
	}
	for _, r := range roads {
		x, y, d := r[0], r[1], r[2]
		g[x][y] = d
		g[y][x] = d
	}

	dis := make([]int, n)
	for i := 1; i < n; i++ {
		dis[i] = math.MaxInt / 2
	}
	f := make([]int, n)
	f[0] = 1
	done := make([]bool, n)
	for {
		x := -1
		for i, ok := range done {
			if !ok && (x < 0 || dis[i] < dis[x]) {
				x = i
			}
		}
		if x == n-1 {
			// imposibil să găsim un drum mai scurt sau la fel de scurt decât dis[n-1] (toate ponderile muchiilor sunt pozitive)
			return f[n-1]
		}
		done[x] = true
		for y, d := range g[x] {
			newDis := dis[x] + d
			if newDis < dis[y] {
				// până acum, drumul minim trebuie să treacă prin x
				dis[y] = newDis
				f[y] = f[x]
			} else if newDis == dis[y] {
				// la fel de lung ca drumul minim calculat anterior
				f[y] = (f[y] + f[x]) % 1_000_000_007
			}
		}
	}
}
