package main

import "math"

// https://space.bilibili.com/206214
// evaluare: problemă de citire. problemă foarte standard de DFS pe arbore, după ce înțelegi, e doar simularea a două parcurgeri DFS.
func mostProfitablePath(edges [][]int, bob int, amount []int) int {
	n := len(edges) + 1
	g := make([][]int, n)
	for _, e := range edges {
		x, y := e[0], e[1]
		g[x] = append(g[x], y)
		g[y] = append(g[y], x) // construiește arborele
	}

	bobTime := make([]int, n) // bobTime[x] reprezintă timpul când bob vizitează nodul x
	for i := range bobTime {
		bobTime[i] = n // poate fi inițializat și cu inf
	}
	var dfsBob func(int, int, int) bool
	dfsBob = func(x, fa, t int) bool {
		if x == 0 {
			bobTime[x] = t
			return true
		}
		for _, y := range g[x] {
			if y != fa && dfsBob(y, x, t+1) {
				bobTime[x] = t // marchează timpul de vizită doar dacă se poate ajunge la 0
				return true
			}
		}
		return false
	}
	dfsBob(bob, -1, 0)

	g[0] = append(g[0], -1) // previne considerarea rădăcinii ca frunză
	ans := math.MinInt32
	var dfsAlice func(int, int, int, int)
	dfsAlice = func(x, fa, aliceTime, sum int) {
		if aliceTime < bobTime[x] {
			sum += amount[x]
		} else if aliceTime == bobTime[x] {
			sum += amount[x] / 2
		}
		if len(g[x]) == 1 { // frunză
			ans = max(ans, sum) // actualizează răspunsul
			return
		}
		for _, y := range g[x] {
			if y != fa {
				dfsAlice(y, x, aliceTime+1, sum)
			}
		}
	}
	dfsAlice(0, -1, 0, 0)
	return ans
}

func max(a, b int) int { if b > a { return b }; return a }
