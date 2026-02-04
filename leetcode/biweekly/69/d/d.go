package main

// github.com/EndlessCheng/codeforces-go
func possibleToStamp(grid [][]int, stampHeight, stampWidth int) bool {
	m, n := len(grid), len(grid[0])
	sum := make([][]int, m+1)
	sum[0] = make([]int, n+1)
	diff := make([][]int, m+1)
	diff[0] = make([]int, n+1)
	for i, row := range grid {
		sum[i+1] = make([]int, n+1)
		for j, v := range row { // suma de prefixe 2D a grid
			sum[i+1][j+1] = sum[i+1][j] + sum[i][j+1] - sum[i][j] + v
		}
		diff[i+1] = make([]int, n+1)
	}
	for i, row := range grid {
		for j, v := range row {
			if v == 0 {
				x, y := i+stampHeight, j+stampWidth // observă că aceasta este poziția după +1 la coordonatele x și y ale colțului din dreapta jos al dreptunghiului
				if x <= m && y <= n && sum[x][y]-sum[x][j]-sum[i][y]+sum[i][j] == 0 {
					diff[i][j]++
					diff[i][y]--
					diff[x][j]--
					diff[x][y]++ // actualizează diferența 2D
				}
			}
		}
	}

	// restaurează matricea de numărare corespunzătoare matricei de diferențe 2D, aici se folosește array rulant
	cnt := make([]int, n+1)
	pre := make([]int, n+1)
	for i, row := range grid {
		for j, v := range row {
			cnt[j+1] = cnt[j] + pre[j+1] - pre[j] + diff[i][j]
			if v == 0 && cnt[j+1] == 0 {
				return false
			}
		}
		cnt, pre = pre, cnt
	}
	return true
}
