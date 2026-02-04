package main

import (
	"bufio"
	. "fmt"
	"io"
	"sort"
)

// github.com/EndlessCheng/codeforces-go
func CF1168A(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	var n, m int
	Fscan(in, &n, &m)
	a := make([]int, n)
	for i := range a {
		Fscan(in, &a[i])
	}
	Fprint(out, sort.Search(m, func(lim int) bool {
		pre := 0
		for _, v := range a {
			// (pre-v+m)%m reprezinta numarul de operatii necesare pentru a schimba v in pre
			if (pre-v+m)%m > lim { // Nu se poate modifica in pre
				if v < pre { // Nu se poate garanta monotonie nedescrescatoare
					return false
				}
				pre = v // Doar v poate ramane neschimbat
			}
		}
		return true
	}))
}

//func main() { CF1168A(os.Stdin, os.Stdout) }
