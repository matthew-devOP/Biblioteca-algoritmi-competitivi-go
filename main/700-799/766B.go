package main

import (
	"bufio"
	. "fmt"
	"io"
	"sort"
)

// github.com/EndlessCheng/codeforces-go
func CF766B(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	var n int
	Fscan(in, &n)
	// A doua solutie din editorialul oficial https://codeforces.com/blog/entry/50294
	// Cand viteza de crestere a sirului nu este mai mica decat sirul Fibonacci, nu se poate forma un triunghi. Deoarece limita superioara a sirului este 1e9, sirul Fibonacci are maxim 44 de termeni
	if n > 44 {
		Fprint(out, "YES")
		return
	}
	a := make([]int, n)
	for i := range a {
		Fscan(in, &a[i])
	}
	sort.Ints(a)
	for i, v := range a[2:] {
		if a[i]+a[i+1] > v {
			Fprint(out, "YES")
			return
		}
	}
	Fprint(out, "NO")
}

//func main() { CF766B(os.Stdin, os.Stdout) }
