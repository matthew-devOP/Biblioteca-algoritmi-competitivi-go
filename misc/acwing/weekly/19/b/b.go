package main

import (
	. "fmt"
	"io"
	"os"
)

// github.com/EndlessCheng/codeforces-go
func run(in io.Reader, out io.Writer) {
	var n, w, v, s, min, max int
	for Fscan(in, &n, &w); n > 0; n-- {
		Fscan(in, &v)
		s += v
		if s < min { // Înregistrează valoarea minimă și maximă a sumei prefixelor
			min = s
		} else if s > max {
			max = s
		}
	}
	// Setează valoarea inițială la x, trebuie să satisfacă x+min>=0 și x+max<=w
	// Obținem x∈[-min, w-max], numărul de soluții este lungimea intervalului
	ans := w - max + min + 1
	if ans < 0 {
		ans = 0
	}
	Fprint(out, ans)
}

func main() { run(os.Stdin, os.Stdout) }
