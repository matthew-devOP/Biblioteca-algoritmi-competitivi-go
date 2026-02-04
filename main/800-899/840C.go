package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf840C(in io.Reader, out io.Writer) {
	const M = 1_000_000_007
	const mx = 301
	C := [mx][mx]int{}
	for i := range C {
		C[i][0] = 1
		for j := 1; j <= i; j++ {
			C[i][j] = (C[i-1][j-1] + C[i-1][j]) % M
		}
	}

	var n, v, s int
	Fscan(in, &n)
	cnt := map[int]int{}
	perm := 1
	for range n {
		Fscan(in, &v)
		for j := 2; j*j <= v; j++ {
			for v%(j*j) == 0 {
				v /= j * j
			}
		}
		cnt[v]++
		perm = perm * cnt[v] % M
	}

	f := make([][]int, n+1)
	for i := range f {
		f[i] = make([]int, n+1)
	}
	f[0][0] = perm

	i := 0
	for _, c := range cnt {
		// In total sunt s+1 spatii libere, dintre care bad spatii libere rele, s+1-bad spatii libere bune
		for bad, dp := range f[i][:s+1] {
			if dp == 0 {
				continue
			}
			for b := 1; b <= c; b++ {
				for j := range min(bad, b) + 1 {
					// Imparte aceste c numere in b blocuri, numarul de modalitati este C[c-1][b-1]
					// Selecteaza j blocuri din ele si insereaza in spatiile libere rele, numarul de modalitati este C[bad][j]
					// Restul b-j blocuri insereaza in spatiile libere bune, numarul de modalitati este C[s+1-bad][b-j]
					// Spatiile libere rele s-au redus cu j, au crescut cu c-b
					f[i+1][bad-j+c-b] = (f[i+1][bad-j+c-b] + dp*C[c-1][b-1]%M*C[bad][j]%M*C[s+1-bad][b-j]) % M
				}
			}
		}
		i++
		s += c
	}
	Fprint(out, f[i][0])
}

//func main() { cf840C(os.Stdin, os.Stdout) }
