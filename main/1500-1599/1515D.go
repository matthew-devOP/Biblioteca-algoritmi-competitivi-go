package main

import (
	"bufio"
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF1515D(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()
	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}

	var T, n, l, r, v int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &l, &r)
		c := make([]int, n+1)
		for i := 0; i < l; i++ {
			Fscan(in, &v)
			c[v]++
		}
		for i := 0; i < r; i++ {
			Fscan(in, &v)
			c[v]--
		}
		ans := 0
		for i := 1; i <= n; i++ {
			for l > r && c[i] > 1 { // sosete stanga in plus, si au aceeasi culoare, stanga devine dreapta, se potrivesc cu ele insele
				l -= 2
				c[i] -= 2
				ans++
			}
			for l < r && c[i] < -1 { // sosete dreapta in plus, si au aceeasi culoare, dreapta devine stanga, se potrivesc cu ele insele
				r -= 2
				c[i] += 2
				ans++
			}
		}
		ans += abs(l-r) / 2 // stanga devine dreapta sau dreapta devine stanga
		left := 0
		for _, c := range c {
			left += abs(c) // schimba culoarea
		}
		Fprintln(out, ans+left/2) // fiecare schimbare de culoare va potrivi doua sosete, deci trebuie impartit la 2
	}
}

//func main() { CF1515D(os.Stdin, os.Stdout) }
