package main

import (
	"bufio"
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF1389D(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()
	min := func(a, b int64) int64 {
		if a < b {
			return a
		}
		return b
	}
	max := func(a, b int64) int64 {
		if a > b {
			return a
		}
		return b
	}

	var T, n, k, l1, r1, l2, r2, ans int64
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &k, &l1, &r1, &l2, &r2)
		if l1 > l2 {
			l1, r1, l2, r2 = l2, r2, l1, r1
		}
		d, D := min(r1, r2)-l2, max(r1, r2)-l1 // d=lungimea suprapusă deja, D=lungimea suprapunerii complete
		if d > 0 {
			k -= n * d
			if k <= 0 {
				Fprintln(out, 0)
				continue
			}
			D -= d
			d = 0
		} else {
			d = -d
		}
		if k <= D {
			ans = d + k // Trebuie să extindem doar o pereche
		} else {
			ans = d + D + (k-D)*2 // Extindem complet o pereche + extindem pe baza acestei perechi
			if k <= n*D {
				ans = min(ans, k/D*(d+D)+min(k%D*2, d+k%D)) // Extindem complet k/D perechi, pentru k rămas, fie extindem pe un interval complet extins, fie folosim o pereche neextinsă
			} else {
				ans = min(ans, n*(d+D)+(k-n*D)*2) // Extindem complet n perechi, k rămas se extinde pe un interval complet extins
			}
		}
		Fprintln(out, ans)
	}
}

//func main() { CF1389D(os.Stdin, os.Stdout) }
