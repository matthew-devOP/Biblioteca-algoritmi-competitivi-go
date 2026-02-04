package main

import (
	"strings"
)

// https://space.bilibili.com/206214
// a doua dimensiune reprezintă culoarea piesei: 0 înseamnă adăugare B la sfârșit, 1 înseamnă adăugare R la sfârșit
var trans = [7][2]int{
	{1, 2},  // gol
	{3, 6},  // doar un B
	{5, 4},  // doar un R
	{3, -1}, // mai multe B consecutive
	{-1, 4}, // mai multe R consecutive
	{-1, 6}, // alternare BR, se termină cu B
	{5, -1}, // alternare BR, se termină cu R
}

func getSchemeCount(_,_ int, g []string) int64 {
	n, m := len(g), len(g[0])
	a := make([][]byte, n)
	for i, row := range g {
		a[i] = []byte(row)
	}
	if n < m {
		a = rotate(a) // asigură că n >= m
		n, m = m, n
	}

	memo := make([][]int, n)
	for i := range memo {
		memo[i] = make([]int, 1<<(m*3))
		for j := range memo[i] {
			memo[i][j] = -1
		}
	}
	var DFS func(int, int) int
	DFS = func(r, mask int) int {
		if r == n { // găsit 1 schemă validă
			return 1
		}
		ptr := &memo[r][mask]
		if *ptr != -1 {
			return *ptr
		}

		row := a[r]
		// caută tranziții valide pentru acest rând
		var dfs func(int, int, int) int
		dfs = func(c, rowMask, colMask int) (res int) {
			if c == m {
				return DFS(r+1, colMask) // enumerează următorul rând
			}
			// calculează următoarea stare pentru acest rând
			next := func(color int) int {
				rm := trans[rowMask][color] // noul rowMask
				if rm < 0 { // invalid
					return 0
				}
				c3 := c * 3
				cm := trans[colMask>>c3&7][color] // noua coloană c din colMask
				if cm < 0 { // invalid
					return 0
				}
				return dfs(c+1, rm, colMask&^(7<<c3)|cm<<c3) // modifică coloana c din colMask
			}
			switch row[c] {
			case 'B': // completează B
				return next(0)
			case 'R': // completează R
				return next(1)
			case '?': // lasă gol / completează B / completează R
				return dfs(c+1, rowMask, colMask) + next(0) + next(1)
			default: // lasă gol
				return dfs(c+1, rowMask, colMask)
			}
		}
		*ptr = dfs(0, 0, mask)
		return *ptr
	}
	return int64(DFS(0, 0))
}

func rotate(a [][]byte) [][]byte {
	n, m := len(a), len(a[0])
	b := make([][]byte, m)
	for i := range b {
		b[i] = make([]byte, n)
	}
	for i, r := range a {
		for j, v := range r {
			b[j][n-1-i] = v
		}
	}
	return b
}

func main() {
	a := []string{}
	for i := 0; i < 6; i++ {
		a = append(a, strings.Repeat("?", 5))
	}
	getSchemeCount(0,0,a)
}
