package main

import (
	"bufio"
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF468B(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var n, x, y int
	Fscan(in, &n, &x, &y)
	a := make([]int, n)
	id := map[int]int{}
	for i := range a {
		Fscan(in, &a[i])
		id[a[i]] = i + 1
	}

	m := n * 2
	g := make([][]int, m)
	rg := make([][]int, m)
	add := func(v, w int) {
		g[v] = append(g[v], w)
		rg[w] = append(rg[w], v)
	}

	// Fie „v în mulțimea A" adevărat, „v în mulțimea B" fals
	for i, v := range a {
		if j := id[x-v] - 1; j >= 0 {
			// dacă i este adevărat, atunci j este adevărat
			add(i, j)
			add(j+n, i+n)
		} else {
			// i este fals
			add(i, i+n)
		}
		if j := id[y-v] - 1; j >= 0 {
			// dacă i este fals, atunci j este fals
			add(i+n, j+n)
			add(j, i)
		} else {
			// i este adevărat
			add(i+n, i)
		}
	}
	// Notă: dacă v nu poate fi nici în A, nici în B, adică i este și fals și adevărat, acest lucru va duce la i și i+n în aceeași SCC, vezi codul de mai jos
	// De asemenea, această situație poate fi detectată direct la construirea grafului

	vs := make([]int, 0, m)
	vis := make([]bool, m)
	var dfs func(int)
	dfs = func(v int) {
		vis[v] = true
		for _, w := range g[v] {
			if !vis[w] {
				dfs(w)
			}
		}
		vs = append(vs, v)
	}
	for i, b := range vis {
		if !b {
			dfs(i)
		}
	}
	vis = make([]bool, m)
	sccIDs := make([]int, m)
	sid := 0
	var rdfs func(int)
	rdfs = func(v int) {
		sccIDs[v] = sid
		vis[v] = true
		for _, w := range rg[v] {
			if !vis[w] {
				rdfs(w)
			}
		}
	}
	for i := m - 1; i >= 0; i-- {
		if v := vs[i]; !vis[v] {
			rdfs(v)
			sid++
		}
	}

	ans := make([]interface{}, n)
	for i, id := range sccIDs[:n] {
		if id == sccIDs[i+n] {
			Fprint(out, "NO")
			return
		}
		ans[i] = 0
		if id < sccIDs[i+n] {
			ans[i] = 1
		}
	}
	Fprintln(out, "YES")
	Fprintln(out, ans...)
}

//func main() { CF468B(os.Stdin, os.Stdout) }
