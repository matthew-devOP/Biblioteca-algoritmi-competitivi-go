package main

import (
	"math"
	"sort"
)

// https://space.bilibili.com/206214
type pair struct{ x, y int }

var dirs = []pair{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func challengeOfTheKeeper(maze []string) int {
	m, n := len(maze), len(maze[0])

	// 1. găsește coordonatele punctului de plecare și destinație
	var sx, sy, tx, ty int
	for i, row := range maze {
		for j, c := range row {
			if c == 'S' {
				sx, sy = i, j
			} else if c == 'T' {
				tx, ty = i, j
			}
		}
	}

	// 2. BFS calculează distanța minimă de la destinație la celelalte puncte
	disFromT := make([][]int, m)
	for i := range disFromT {
		disFromT[i] = make([]int, n)
		for j := range disFromT[i] {
			disFromT[i][j] = math.MaxInt
		}
	}
	disFromT[tx][ty] = 0
	q := []pair{{tx, ty}}
	for step := 1; len(q) > 0; step++ {
		tmp := q
		q = nil
		for _, p := range tmp {
			for _, d := range dirs {
				x, y := p.x+d.x, p.y+d.y
				if 0 <= x && x < m && 0 <= y && y < n && maze[x][y] != '#' && disFromT[x][y] == math.MaxInt {
					disFromT[x][y] = step
					q = append(q, pair{x, y})
				}
			}
		}
	}

	// 3. optimizare: dacă S nu poate ajunge la T, returnează -1 direct
	if disFromT[sx][sy] == math.MaxInt {
		return -1
	}

	// 4. căutare binară pentru răspuns
	vis := make([][]int, m)
	for i := range vis {
		vis[i] = make([]int, n)
	}
	ans := sort.Search(m*n+1, func(maxDis int) bool {
		// DFS, verifică dacă se poate ajunge la destinație în cel mult maxDis pași în condiții cu "efecte negative adăugate"
		var dfs func(int, int) bool
		dfs = func(i, j int) bool {
			if i < 0 || i >= m || j < 0 || j >= n || vis[i][j] == maxDis+1 || maze[i][j] == '#' {
				return false
			}
			if maze[i][j] == 'T' { // ajuns la destinație
				return true
			}
			vis[i][j] = maxDis + 1 // evită recrearea repetată a vis, folosește un număr diferit pentru fiecare căutare binară pentru marcare
			if maze[i][j] == '.' {
				// paznicul folosește un pergament pentru a teleporta jucătorul, dacă jucătorul nu poate ajunge la destinație în maxDis pași, returnează false
				if x, y := i, n-1-j; maze[x][y] != '#' && disFromT[x][y] > maxDis {
					return false
				}
				if x, y := m-1-i, j; maze[x][y] != '#' && disFromT[x][y] > maxDis {
					return false
				}
			}
			// enumerează cele patru direcții
			for _, d := range dirs {
				if dfs(i+d.x, j+d.y) { // ajuns la destinație
					return true
				}
			}
			return false // nu se poate ajunge la destinație
		}
		return dfs(sx, sy)
	})
	if ans > m*n { // paznicul folosește pergamentul pentru a teleporta jucătorul, poate teleporta jucătorul într-o poziție de unde nu se poate ajunge la destinație
		return -1
	}
	return ans
}
