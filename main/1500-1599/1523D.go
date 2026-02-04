package main

import (
	"bufio"
	. "fmt"
	"io"
	"math/bits"
	"math/rand"
	"time"
)

// github.com/EndlessCheng/codeforces-go
func CF1523D(_r io.Reader, out io.Writer) {
	t0 := time.Now()
	rand.Seed(t0.UnixNano())
	in := bufio.NewReader(_r)
	var n, m, p, mx int
	var ans uint64
	Fscanln(in, &n, &m, &p)
	low := (n + 1) / 2
	a := make([]uint64, n)
	for i := range a {
		Fscanf(in, "%b\n", &a[i])
	}
	for time.Since(t0) < 2*time.Second {
		// deoarece raspunsul este o submultime a unui element, si aceasta submultime apare in cel putin jumatate din elemente, putem lua oricare element ca mask
		// dupa k iteratii, probabilitatea ca raspunsul sa nu fie in mask este 0.5^k, foarte mica
		// apoi numaram aparitiile tuturor submultimilor lui mask in a
		// trucul aici este sa numaram aparitiile lui a[i]&mask, apoi sa numaram aparitiile submultimilor lui a[i]&mask pe baza acestui numar
		mask := a[rand.Intn(n)]
		if bits.OnesCount64(mask) <= mx {
			continue
		}
		cnt := map[uint64]int{}
		for _, v := range a {
			cnt[v&mask]++
		}
		cnt2 := map[uint64]int{}
		for v, c := range cnt {
			for s := v; s > 0; s = (s - 1) & v {
				cnt2[s] += c
			}
		}
		for v, c := range cnt2 {
			if c >= low {
				if o := bits.OnesCount64(v); o > mx {
					ans, mx = v, o
				}
			}
		}
	}
	Fprintf(out, "%0*b", m, ans)
}

//func main() { CF1523D(os.Stdin, os.Stdout) }
