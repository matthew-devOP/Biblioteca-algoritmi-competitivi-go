package main

import (
	"bufio"
	. "fmt"
	"io"
	"strings"
)

// github.com/EndlessCheng/codeforces-go
func CF1545B(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()
	const mod = 998244353
	pow := func(x, n int64) (res int64) {
		res = 1
		for ; n > 0; n >>= 1 {
			if n&1 > 0 {
				res = res * x % mod
			}
			x = x * x % mod
		}
		return
	}

	var T, n int
	var s string
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &s)
		// consideram 11 ca o piesa de sah, poate fi plasata oriunde pe tabla
		// pentru un numar impar consecutiv de 1, cand pozitiile celorlalte 11 sunt determinate, pozitia singurului 1 ramas poate fi de asemenea determinata, deci trebuie considerat doar numarul de 11
		x, y := strings.Count(s, "11"), strings.Count(s, "0")
		x += y
		num, den := int64(1), int64(1)
		for i := 0; i < y; i++ {
			num = num * int64(x-i) % mod
			den = den * int64(i+1) % mod
		}
		Fprintln(out, num*pow(den, mod-2)%mod)
	}
}

//func main() { CF1545B(os.Stdin, os.Stdout) }
