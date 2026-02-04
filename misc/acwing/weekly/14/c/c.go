package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
)

/*
Folosind KMP se poate calcula lungimea match a substringurilor care sunt atât prefix cât și sufix al lui s
Calculează valoarea maximă mxM din match[1..n-1]
Dacă t există în mijlocul lui s, atunci în match[n-1], match[match[n-1]-1], ... există neapărat un număr care nu depășește mxM
*/

// github.com/EndlessCheng/codeforces-go
func run(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	var T int
	var s string
o:
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &s)
		n := len(s)
		match := make([]int, n)
		mxM := 0
		for i, c := 1, 0; i < n; i++ {
			b := s[i]
			for c > 0 && s[c] != b {
				c = match[c-1]
			}
			if s[c] == b {
				c++
			}
			match[i] = c
			if i < n-1 && c > mxM {
				mxM = c
			}
		}
		for c := match[n-1]; c > 0; c = match[c-1] {
			if c <= mxM {
				Fprintln(out, s[:c])
				continue o
			}
		}
		Fprintln(out, "not exist")
	}
}

func main() { run(os.Stdin, os.Stdout) }
