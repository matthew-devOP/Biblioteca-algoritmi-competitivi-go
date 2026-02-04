package main

// github.com/EndlessCheng/codeforces-go
var dirs = []struct{ x, y int }{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} // 左右上下

func countUnguarded(m int, n int, guards [][]int, walls [][]int) (ans int) {
	guarded := make([][]int8, m)
	for i := range guarded {
		guarded[i] = make([]int8, n)
	}

	// marchează celulele cu gardă și pereți
	for _, g := range guards {
		guarded[g[0]][g[1]] = -1
	}
	for _, w := range walls {
		guarded[w[0]][w[1]] = -1
	}

	// parcurge gărzile
	for _, g := range guards {
		// parcurge liniile de vedere
		for _, d := range dirs {
			// unde ajunge linia de vedere, este păzit
			x, y := g[0]+d.x, g[1]+d.y
			for 0 <= x && x < m && 0 <= y && y < n && guarded[x][y] != -1 {
				guarded[x][y] = 1 // păzit
				x += d.x
				y += d.y
			}
		}
	}

	// numără celulele nepăzite
	for _, row := range guarded {
		for _, x := range row {
			if x == 0 { // nepăzit
				ans++
			}
		}
	}
	return
}
