package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://space.bilibili.com/206214
func CF1647D(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()
	isPrime := func(n int) bool {
		for i := 2; i*i <= n; i++ {
			if n%i == 0 {
				return false
			}
		}
		return true
	}

	var T, x, d int
	f := func() bool {
		k := 0
		for ; x%d == 0; x /= d {
			k++
		}
		return k > 1 && // daca k = 1, atunci exista o singura solutie, x insusi, nu corespunde cerintei
			   (!isPrime(x) || // x este numar compus, are multiple descompuneri
				// acum x este 1 sau prim
				// trebuie sa luam un d afara, descompunere pentru x * 1 * 1 * ...
				// atunci d trebuie sa fie compus, si k >= 3
				// in special, daca k = 3, atunci d nu poate fi descompus in x^2 (atentie x este prim), altfel x dat lui x obtine x^2=d, nu corespunde cerintei
				!(k == 2 || k == 3 && int64(d) == int64(x)*int64(x) || isPrime(d)))
	}
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &x, &d)
		if f() {
			Fprintln(out, "YES")
		} else {
			Fprintln(out, "NO")
		}
	}
}

//func main() { CF1647D(os.Stdin, os.Stdout) }
