package main

import (
	"bufio"
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF1716C(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()
	min := func(a, b int) int {
		if a > b {
			return b
		}
		return a
	}
	max := func(a, b int) int {
		if b > a {
			return b
		}
		return a
	}

	var T, m int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &m)
		a := make([][2]int, m)
		for j := 0; j < 2; j++ {
			for i := 0; i < m; i++ {
				Fscan(in, &a[i][j])
			}
		}
		// evaluarea mea este o problema usoara de gandit dar grea de scris
		// pentru usurinta descrierii, coordonatele de mai jos au (0,0) in coltul stanga-sus
		// trucul: consideram punctul de start ca fiind (0,-1), astfel trebuie sa setam a[0][0] la -1 pentru a fi consistent cu problema originala
		a[0][0] = -1
		// suf[i][0] reprezinta timpul minim pentru a merge "fara oprire" de la (0,i) in forma de C inversat la (1,i), inainte de a intra in (0,i)
		// suf[i][1] reprezinta timpul minim pentru a merge "fara oprire" de la (1,i) in forma de C inversat la (0,i), inainte de a intra in (1,i)
		suf := make([][2]int, m+1)
		for i := m - 1; i >= 0; i-- {
			suf[i][0] = max(suf[i+1][0]-1, max(a[i][0], a[i][1]-(m-i)*2+1))
			suf[i][1] = max(suf[i+1][1]-1, max(a[i][1], a[i][0]-(m-i)*2+1))
		}
		// casutele din coloana i si anterioare merg in zig-zag, casutele din coloana i+1 si posterioare merg in C inversat
		// se poate simula
		ans, t := suf[0][0]+m*2, -1
		for i, col := range a[:m-1] {
			t = max(t, col[i&1]) + 1
			t = max(t, col[i&1^1]) + 1
			ans = min(ans, max(t, suf[i+1][i&1^1])+(m-1-i)*2)
		}
		Fprintln(out, ans)
	}
}

//func main() { CF1716C(os.Stdin, os.Stdout) }
