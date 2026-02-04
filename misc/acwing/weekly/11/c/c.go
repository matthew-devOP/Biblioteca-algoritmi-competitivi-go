package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
	"sort"
)

/*
Fie ds array-ul cu distanțele de la 1 la fiecare punct, și dt array-ul cu distanțele de la n la fiecare punct

Pentru două puncte speciale v și w, dacă drumul minim format după conectare trece prin v-w, sunt două cazuri:
1---v-w---n
1---w-v---n

Dacă enumerăm toate perechile v și w, complexitatea este O(k^2), inacceptabil

Dacă putem garanta că drumul minim este primul caz, și pe baza aceasta, putem garanta că la enumerarea lui w știm care v are distanța maximă de la 1, atunci putem optimiza enumerarea

Pentru a garanta că drumul minim este primul caz, trebuie să satisfacem ds[v]+1+dt[w] < ds[w]+1+dt[v]
adică ds[v]-dt[v] < dt[v]-dt[w]
Putem sorta punctele speciale pe baza aceasta

Apoi enumerăm w, în același timp menținem valoarea maximă a ds[v], astfel putem calcula valoarea maximă a drumului minim

În final, atenție că valoarea maximă a drumului minim nu poate depăși distanța de la 1 la n
*/

// github.com/EndlessCheng/codeforces-go
func run(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	var n, m, k, v, w int
	Fscan(in, &n, &m, &k)
	sp := make([]int, k)
	for i := range sp {
		Fscan(in, &sp[i])
		sp[i]--
	}
	g := make([][]int, n)
	for ; m > 0; m-- {
		Fscan(in, &v, &w)
		v--
		w--
		g[v] = append(g[v], w)
		g[w] = append(g[w], v)
	}

	bfs := func(st int) []int {
		d := make([]int, n)
		for i := range d {
			d[i] = -1
		}
		d[st] = 0
		q := []int{st}
		for len(q) > 0 {
			v, q = q[0], q[1:]
			for _, w := range g[v] {
				if d[w] == -1 {
					d[w] = d[v] + 1
					q = append(q, w)
				}
			}
		}
		return d
	}
	ds, dt := bfs(0), bfs(n-1)

	sort.Slice(sp, func(i, j int) bool { v, w := sp[i], sp[j]; return ds[v]-dt[v] < dt[v]-dt[w] })

	ans := 0
	maxds := ds[sp[0]]
	for _, v := range sp[1:] {
		ans = max(ans, maxds+1+dt[v])
		maxds = max(maxds, ds[v])
	}
	if ans > dt[0] {
		ans = dt[0]
	}
	Fprint(out, ans)
}

func main() { run(os.Stdin, os.Stdout) }

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
