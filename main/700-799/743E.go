package main

import (
	"bufio"
	. "fmt"
	"io"
	"math/bits"
	"sort"
)

// github.com/EndlessCheng/codeforces-go
func CF743E(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	min := func(a, b int) int {
		if a < b {
			return a
		}
		return b
	}
	const mx = 8
	const m = 1 << mx

	var n, v int
	Fscan(in, &n)
	pos := [mx][]int{}
	for i := 1; i <= n; i++ {
		Fscan(in, &v)
		pos[v-1] = append(pos[v-1], i)
	}

	minC := n
	for _, ps := range pos {
		minC = min(minC, len(ps))
	}
	// Nota: o abordare mai rapida este cautarea binara pe c
	for c := minC + 1; ; c-- { // Numarul de aparitii al fiecarui numar enumerat curent trebuie sa fie c sau c-1
		// Starea este definita ca valoarea minima a indexului ultimului element sub masca cu elemente consecutive
		// A doua dimensiune reprezinta numarul de aparitii ale lui c-1
		dp := make([][mx]int, m)
		for i := 1; i < m; i++ {
			for j := range dp[i] {
				dp[i][j] = 1e9
			}
		}
		for s, dv := range dp {
			for t, lb := m-1^s, 0; t > 0; t ^= lb {
				lb = t & -t
				ss := s | lb
				ps := pos[bits.TrailingZeros(uint(lb))]
				for k, p := range dv {
					i := sort.SearchInts(ps, p+1) + c - 1 // Pozitia dupa ce se iau c numere
					if i-1 < len(ps) {
						if i < len(ps) {
							dp[ss][k] = min(dp[ss][k], ps[i])
						}
						if k+1 < mx {
							// Pozitia dupa ce se iau c-1 numere, caz special pentru c=1
							if c == 1 {
								dp[ss][k+1] = min(dp[ss][k+1], p)
							} else {
								dp[ss][k+1] = min(dp[ss][k+1], ps[i-1])
							}
						}
					}
				}
			}
		}
		for i, p := range dp[m-1] {
			if p <= n {
				Fprint(out, c*mx-i)
				return
			}
		}
	}
}

//func main() { CF743E(os.Stdin, os.Stdout) }
