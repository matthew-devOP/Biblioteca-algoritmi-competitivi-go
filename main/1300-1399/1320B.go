package main

import (
	"bufio"
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF1320B(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	var n, m, v, w, k, min, extra int
	Fscan(in, &n, &m)
	g := make([][]int, n)
	rg := make([][]int, n)
	for ; m > 0; m-- {
		Fscan(in, &v, &w)
		v--
		w--
		g[v] = append(g[v], w)
		rg[w] = append(rg[w], v)
	}
	Fscan(in, &k)
	path := make([]int, k)
	for i := range path {
		Fscan(in, &path[i])
		path[i]--
	}

	// Rulăm BFS pe graful inversat rg, pentru a obține distanța cea mai scurtă dis de la fiecare nod la destinație
	// Astfel putem ști dacă a urmat navigația
	dis := make([]int, n)
	vis := make([]bool, n)
	vis[path[k-1]] = true
	q := []int{path[k-1]}
	for len(q) > 0 {
		v, q = q[0], q[1:]
		for _, w := range rg[v] {
			if !vis[w] {
				vis[w] = true
				dis[w] = dis[v] + 1
				q = append(q, w)
			}
		}
	}

	for i, cur := range path[:k-1] {
		next := path[i+1]
		if dis[next] >= dis[cur] { // A deviat, următoarea stație nu este mai aproape de destinație (nu a urmat navigația)
			min++ // Navigația va actualiza sigur ruta recomandată
			continue
		}
		for _, other := range g[cur] {
			if other != next && dis[other] == dis[next] { // Există o altă cale cea mai scurtă
				extra++
				break
			}
		}
	}
	Fprint(out, min, min+extra)
}

//func main() { CF1320B(os.Stdin, os.Stdout) }
