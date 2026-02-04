package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1700E(in io.Reader, out io.Writer) {
	var n, m int
	Fscan(in, &n, &m)
	a := make([][]int32, n)
	for i := range a {
		a[i] = make([]int32, m)
		for j := range a[i] {
			Fscan(in, &a[i][j])
		}
	}

	// casuta buna: este 1, sau exista un vecin mai mic decat ea
	ok := func(i, j int) bool {
		return a[i][j] == 1 ||
			j > 0 && a[i][j-1] < a[i][j] ||
			j+1 < m && a[i][j+1] < a[i][j] ||
			i > 0 && a[i-1][j] < a[i][j] ||
			i+1 < n && a[i+1][j] < a[i][j]
	}
	// verifica daca (i,j) si vecinii lui (i,j) sunt toate casute bune
	ok2 := func(i, j int) bool {
		return ok(i, j) &&
			(j == 0 || ok(i, j-1)) &&
			(j+1 == m || ok(i, j+1)) &&
			(i == 0 || ok(i-1, j)) &&
			(i+1 == n || ok(i+1, j))
	}

	// colecteaza casutele proaste
	type pair struct{ i, j int }
	badPos := []pair{}
	for i := range n {
		for j := range m {
			if !ok(i, j) {
				badPos = append(badPos, pair{i, j})
			}
		}
	}
	if len(badPos) == 0 {
		Fprint(out, 0)
		return
	}

	ans := map[pair]struct{}{}
	// pe langa interschimbarea (bi,bj), putem si prin interschimbarea vecinilor lui (bi,bj), sa facem (bi,bj) sa devina o casuta buna
	// trebuie sa verificam cel mult 5 pozitii, deoarece (bi,bj) trebuie sa devina casuta buna
	bi, bj := badPos[0].i, badPos[0].j
	for _, p := range []pair{{bi, bj}, {bi, bj - 1}, {bi, bj + 1}, {bi - 1, bj}, {bi + 1, bj}} {
		if p.i < 0 || p.i == n || p.j < 0 || p.j == m {
			continue
		}
		for i := range n {
			for j := range m {
				// interschimbam toate celelalte puncte
				a[p.i][p.j], a[i][j] = a[i][j], a[p.i][p.j]
				// interschimbarea punctelor departe de casutele proaste este sigur invalida, asa ca verificam mai intai daca exista casute proaste care raman proaste
				for _, q := range badPos {
					if !ok(q.i, q.j) {
						goto o
					}
				}
				// interschimbare valida! verificam in continuare daca cele 10 puncte afectate sunt normale
				if ok2(p.i, p.j) && ok2(i, j) {
					// atentie la eliminarea duplicatelor
					ans[pair{min(p.i*m+p.j, i*m+j), max(p.i*m+p.j, i*m+j)}] = struct{}{}
				}
			o:
				a[p.i][p.j], a[i][j] = a[i][j], a[p.i][p.j]
			}
		}
	}

	if len(ans) > 0 {
		Fprintln(out, 1, len(ans))
	} else {
		Fprint(out, 2)
	}
}

//func main() { cf1700E(bufio.NewReader(os.Stdin), os.Stdout) }
