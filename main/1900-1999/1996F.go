package main

import (
	. "fmt"
	"io"
	"sort"
)

func cf1996F(in io.Reader, out io.Writer) {
	var T, n, k, ans int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &k)
		a := make([]struct{ a, b int }, n)
		for i := range a {
			Fscan(in, &a[i].a)
		}
		for i := range a {
			Fscan(in, &a[i].b)
		}
		sort.Search(1e9+1, func(mx int) bool {
			k, s := k, 0
			for _, p := range a {
				if p.a > mx {
					t := (p.a-mx-1)/p.b + 1
					k -= t
					s += (p.a*2 - (t-1)*p.b) * t / 2
				}
			}
			if k < 0 {
				return false
			}
			// După terminarea căutării binare, pentru cele k operații rămase, scorul fiecărei operații va fi exact egal cu mx
			// Prin reducere la absurd: dacă după câteva operații, operațiile ulterioare pot obține doar un scor < mx, atunci rezultatul căutării binare va fi neapărat < mx, contradicție
			ans = s + mx*k
			return true
		})
		Fprintln(out, ans)
	}
}

//func main() { cf1996F(bufio.NewReader(os.Stdin), os.Stdout) }
