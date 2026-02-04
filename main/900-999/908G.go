package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf908G(in io.Reader, out io.Writer) {
	const mod = 1_000_000_007
	var s string
	Fscan(in, &s)
	n := len(s)
	ans := 0
	type pair struct{ f, g int }
	memo := make([]pair, n)
	for tar := 1; tar < 10; tar++ {
		for i := range memo {
			memo[i].f = -1
		}
		var f func(int, bool) pair
		f = func(i int, isLimit bool) (res pair) {
			if i == n {
				return pair{0, 1}
			}
			if !isLimit {
				p := &memo[i]
				if p.f >= 0 {
					return *p
				}
				defer func() { *p = res }()
			}

			up := 9
			if isLimit {
				up = int(s[i] - '0')
			}

			for d := range up + 1 {
				p := f(i+1, isLimit && d == up)
				if d < tar {
					res.f += p.f
					res.g += p.g
				} else if d == tar {
					// de exemplu s="23", tar=1
					// p.f*10 înseamnă că prima poziție umplută cu 1 va transforma 1 umplut pe a doua poziție (după sortare) în 10
					// p.g înseamnă că dacă prima poziție este umplută cu 1, atunci impactul (coeficientul produsului) pentru a doua poziție umplută cu 0~9 asupra primului 1 este 1,1,10,10,...,10, în total 82, acesta este p.g
					res.f += p.f*10 + p.g
					res.g += p.g
				} else {
					res.f += p.f * 10
					res.g += p.g * 10
				}
			}
			res.f %= mod
			res.g %= mod
			return
		}
		ans += f(0, true).f * tar
	}
	Fprint(out, ans%mod)
}

//func main() { cf908G(bufio.NewReader(os.Stdin), os.Stdout) }
