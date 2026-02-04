package main

/*
la început am gândit prea complex, am calculat componente conexe pentru fiecare insulă din $\textit{grid1}$, am scris mult cod.

de fapt, observăm că dacă o insulă din $\textit{grid2}$ nu are apă la pozițiile corespunzătoare din $\textit{grid1}$, atunci ea e sub-insulă.
*/

// github.com/EndlessCheng/codeforces-go
var dir4 = []struct{ x, y int }{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
var ok bool

func countSubIslands(grid1, grid2 [][]int) (ans int) {
	n, m := len(grid2), len(grid2[0])
	var dfs func(int, int)
	dfs = func(x, y int) {
		grid2[x][y] = 0
		if grid1[x][y] == 0 { // am găsit apă
			ok = false
		}
		for _, d := range dir4 {
			if x, y := x+d.x, y+d.y; 0 <= x && x < n && 0 <= y && y < m && grid2[x][y] > 0 {
				dfs(x, y)
			}
		}
	}
	for i, row := range grid2 {
		for j, v := range row {
			if v > 0 {
				ok = true
				dfs(i, j)
				if ok {
					ans++
				}
			}
		}
	}
	return
}
