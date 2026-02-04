package main

import (
	"bufio"
	. "fmt"
	"io"
	"sort"
)

// https://space.bilibili.com/206214
func CF988F(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	min := func(a, b int) int {
		if a > b {
			return b
		}
		return a
	}
	var n, m int
	Fscan(in, &n, &n, &m)
	seg := make([]struct{ l, r int }, n)
	for i := range seg {
		Fscan(in, &seg[i].l, &seg[i].r)
	}
	sort.Slice(seg, func(i, j int) bool { return seg[i].l < seg[j].r })
	type pair struct{ x, w int }
	a := make([]pair, m, m+1)
	for i := range a {
		Fscan(in, &a[i].x, &a[i].w)
	}
	sort.Slice(a, func(i, j int) bool { return a[i].x < a[j].x })
	if a[0].x > seg[0].l {
		Fprint(out, -1)
		return
	}

	a = append(a, pair{seg[n-1].r, 0}) // pentru calculul răspunsului (se poate folosi și dst, dar de fapt nu avem deloc nevoie de această valoare)
	f := make([]int, m+1)
	j := -1
	for i, p := range a {
		x := p.x
		for j+1 < n && seg[j+1].l < x { // caută capătul stâng al intervalului cel mai apropiat din stânga lui x
			j++
		}
		if j < 0 {
			continue
		}
		x = min(x, seg[j].r) // dacă x este în afara intervalului (x coincide cu capătul stâng se consideră), atunci când ajungem la capătul drept al intervalului din stânga ar trebui să aruncăm umbrela
		if a[i-1].x >= x {   // dacă nu avem continue mai sus, atunci aici este sigur că i>0
			f[i] = f[i-1]
			continue
		}
		f[i] = 1e9
		for j, q := range a[:i] {
			f[i] = min(f[i], f[j]+(x-q.x)*q.w)
		}
	}
	Fprint(out, f[m])
}

//func main() { CF988F(os.Stdin, os.Stdout) }
