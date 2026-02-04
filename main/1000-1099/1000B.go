package main

import (
	"bufio"
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF1000B(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	max := func(a, b int) int {
		if b > a {
			return b
		}
		return a
	}

	var n, m, v, prev, maxDiff int
	s := [2]int{}
	Fscan(in, &n, &m)
	for i := 0; i <= n; i++ {
		if i < n {
			Fscan(in, &v)
		} else {
			v = m
		}
		maxDiff = max(maxDiff, s[0]-s[1])
		s[i&1] += v - prev
		prev = v
	}
	// s[1]+maxDiff-1 este echivalent cu s[1] scazand partea s[1] neconvertita de la inceput, in acelasi timp, deoarece aceasta parte neconvertita este legata impreuna cu aceasta parte din s[0], calculam maxDiff in bucla
	Fprint(out, max(s[0], s[1]+maxDiff-1))
}

//func main() { CF1000B(os.Stdin, os.Stdout) }
