package main

// https://space.bilibili.com/206214
func isPossibleToCutPath(g [][]int) bool {
	m, n := len(g), len(g[0])
	var dfs func(int, int) bool
	dfs = func(x, y int) bool { // returnează dacă se poate ajunge la destinație
		if x == m-1 && y == n-1 {
			return true
		}
		g[x][y] = 0 // modifică direct
		return x < m-1 && g[x+1][y] > 0 && dfs(x+1, y) ||
			   y < n-1 && g[x][y+1] > 0 && dfs(x, y+1)
	}
	return !dfs(0, 0) || !dfs(0, 0)
}
