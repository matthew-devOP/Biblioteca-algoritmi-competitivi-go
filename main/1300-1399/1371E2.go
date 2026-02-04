package main

import (
	"bufio"
	. "fmt"
	"io"
	"sort"
)

// github.com/EndlessCheng/codeforces-go
func CF1371E2(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()
	min := func(a, b int) int {
		if a < b {
			return a
		}
		return b
	}
	max := func(a, b int) int {
		if a > b {
			return a
		}
		return b
	}

	var n, p int
	Fscan(in, &n, &p)
	a := make([]int, n)
	for i := range a {
		Fscan(in, &a[i])
	}
	sort.Ints(a)
	mi, mx := 0, int(2e9)
	for i, v := range a {
		// Limita inferioară: x+i>=a[i], adică trebuie să avem x+i bomboane înainte de a învinge un monstru
		mi = max(mi, v-i)
		if i-p+1 >= 0 {
			// Limita superioară: x+i-p+1<a[i], adică pentru fiecare a[i] cu i>=p-1, numărul de bomboane la poziția i-p+1 nu poate fi >=a[i], altfel la poziția i-p+1 putem selecta p monștri
			mx = min(mx, v-(i-p+1))
		}
	}
	Println(mi, mx)
	Fprintln(out, max(mx-mi, 0))
	for i := mi; i < mx; i++ {
		Fprint(out, i, " ")
	}
}

//func main() { CF1371E2(os.Stdin, os.Stdout) }
