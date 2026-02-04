package main

import (
	. "fmt"
	"io"
)

// Zombiul de la poziția r va ghici corect dacă și numai dacă suma totală S a tuturor numerelor reale modulo n este exact egală cu poziția r a acelui zombi.

// https://github.com/EndlessCheng
func cf690A3(in io.Reader, out io.Writer) {
	var T, n, r, x int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &r)
		s := 0
		for range n - 1 {
			Fscan(in, &x)
			s += x
		}
		Fprintln(out, (r-s%n+n)%n+1)
	}
}

//func main() { cf690A3(bufio.NewReader(os.Stdin), os.Stdout) }
