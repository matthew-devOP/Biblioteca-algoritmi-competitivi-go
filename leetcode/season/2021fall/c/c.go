package main

// Enumerare brută

// Enumerează fiecare spațiu gol, plasează o piesă neagră, numără câte piese albe pot fi întoarse, apoi sunt câteva detalii de implementare, vezi comentariile din cod

// github.com/EndlessCheng/codeforces-go
var dir8 = []struct{ x, y int }{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}

func cntFlip(g [][]byte) (cnt int) {
	n, m := len(g), len(g[0])
	for { // repetă în buclă până când nu mai pot fi întoarse piese albe
		flip := false
		for i, row := range g {
			for j, ch := range row {
				if ch != 'O' {
					continue
				}
				// pentru fiecare piesă albă, verifică dacă există piese negre la ambele capete pe rând, coloană sau diagonală, fără spații goale la mijloc
			outer:
				for k, d := range dir8[:4] {
					// verifică o direcție
					for x, y := i, j; ; x, y = x+d.x, y+d.y {
						if x < 0 || x >= n || y < 0 || y >= m || g[x][y] == '.' {
							continue outer
						}
						if g[x][y] == 'X' {
							break
						}
					}
					// verifică direcția opusă
					d = dir8[k+4]
					for x, y := i, j; ; x, y = x+d.x, y+d.y {
						if x < 0 || x >= n || y < 0 || y >= m || g[x][y] == '.' {
							continue outer
						}
						if g[x][y] == 'X' {
							break
						}
					}
					// întoarce piesa în neagră
					g[i][j] = 'X'
					flip = true
					cnt++
					break
				}
			}
		}
		if !flip {
			return
		}
	}
}

func flipChess(g []string) (ans int) {
	g2 := make([][]byte, len(g))
	for i, row := range g {
		for j, ch := range row {
			if ch == '.' {
				for k, r := range g {
					g2[k] = []byte(r)
				}
				g2[i][j] = 'X' // plasează piesă neagră
				if cnt := cntFlip(g2); cnt > ans {
					ans = cnt
				}
			}
		}
	}
	return
}
