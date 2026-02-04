package main

import (
	"math/bits"
	"slices"
)

// https://space.bilibili.com/206214
func interactionCosts1(n int, edges [][]int, group []int) (ans int64) {
	g := make([][]int, n)
	for _, e := range edges {
		x, y := e[0], e[1]
		g[x] = append(g[x], y)
		g[y] = append(g[y], x)
	}

	mx := slices.Max(group)
	total := make([]int, mx+1)
	for _, x := range group {
		total[x]++
	}

	var dfs func(int, int) []int
	dfs = func(x, fa int) []int {
		cntX := make([]int, mx+1)
		cntX[group[x]] = 1
		for _, y := range g[x] {
			if y == fa {
				continue
			}
			cntY := dfs(y, x)
			for i, c := range cntY {
				ans += int64(c) * int64(total[i]-c)
				cntX[i] += c
			}
		}
		return cntX
	}
	dfs(0, -1)
	return
}

func interactionCosts(n int, edges [][]int, group []int) (ans int64) {
	g := make([][]int, n)
	for _, e := range edges {
		x, y := e[0], e[1]
		g[x] = append(g[x], y)
		g[y] = append(g[y], x)
	}

	mx := slices.Max(group)
	total := make([]int, mx+1)
	for _, x := range group {
		total[x]++
	}

	for target, tot := range total {
		if tot == 0 {
			continue
		}
		var dfs func(int, int) int
		dfs = func(x, fa int) (cntX int) {
			if group[x] == target {
				cntX = 1
			}
			for _, y := range g[x] {
				if y == fa {
					continue
				}
				cntY := dfs(y, x)
				ans += int64(cntY) * int64(tot-cntY)
				cntX += cntY
			}
			return
		}
		dfs(0, -1)
	}
	return
}

func interactionCosts3(n int, edges [][]int, group []int) (ans int64) {
	g := make([][]int, n)
	for _, e := range edges {
		v, w := e[0], e[1]
		g[v] = append(g[v], w)
		g[w] = append(g[w], v)
	}

	dfn := make([]int, n)
	ts := 0
	pa := make([][17]int, n)
	dep := make([]int, n)
	var build func(int, int)
	build = func(v, p int) {
		dfn[v] = ts
		ts++
		pa[v][0] = p
		for _, w := range g[v] {
			if w != p {
				dep[w] = dep[v] + 1
				build(w, v)
			}
		}
	}
	build(0, -1)
	mx := bits.Len(uint(n))
	for i := range mx - 1 {
		for v := range pa {
			p := pa[v][i]
			if p != -1 {
				pa[v][i+1] = pa[p][i]
			} else {
				pa[v][i+1] = -1
			}
		}
	}
	uptoDep := func(v, d int) int {
		for k := uint32(dep[v] - d); k > 0; k &= k - 1 {
			v = pa[v][bits.TrailingZeros32(k)]
		}
		return v
	}
	getLCA := func(v, w int) int {
		if dep[v] > dep[w] {
			v, w = w, v
		}
		w = uptoDep(w, dep[v])
		if w == v {
			return v
		}
		for i := mx - 1; i >= 0; i-- {
			pv, pw := pa[v][i], pa[w][i]
			if pv != pw {
				v, w = pv, pw
			}
		}
		return pa[v][0]
	}

	nodesMap := map[int][]int{}
	for i, x := range group {
		nodesMap[x] = append(nodesMap[x], i)
	}

	vt := make([][]int, n)   // Arbore virtual
	isNode := make([]int, n) // Folosit pentru a distinge între noduri cheie și LCA
	for i := range isNode {
		isNode[i] = -1
	}
	addVtEdge := func(v, w int) {
		vt[v] = append(vt[v], w) // Adăugăm o muchie direcționată în arborele virtual
	}
	const root = 0
	st := []int{root} // Folosim nodul rădăcină ca santinelă la baza stivei

	for val, nodes := range nodesMap {
		// Pentru acest grup de noduri cheie cu aceeași valoare nodes, construim arborele virtual
		slices.SortFunc(nodes, func(a, b int) int { return dfn[a] - dfn[b] })
		vt[root] = vt[root][:0] // Resetăm arborele virtual
		st = st[:1]
		for _, v := range nodes {
			isNode[v] = val
			if v == root {
				continue
			}
			vt[v] = vt[v][:0]
			lca := getLCA(st[len(st)-1], v) // Punctul de cotitură al căii (LCA) este și adăugat în arborele virtual
			// Backtracking, adăugăm muchii
			for len(st) > 1 && dfn[lca] <= dfn[st[len(st)-2]] {
				addVtEdge(st[len(st)-2], st[len(st)-1])
				st = st[:len(st)-1]
			}
			if lca != st[len(st)-1] { // lca nu este în stivă (prima întâlnire)
				vt[lca] = vt[lca][:0]
				addVtEdge(lca, st[len(st)-1])
				st[len(st)-1] = lca // Adăugăm în stivă
			}
			st = append(st, v)
		}
		// Ultimul backtracking, adăugăm muchii
		for i := 1; i < len(st); i++ {
			addVtEdge(st[i-1], st[i])
		}

		var dfs func(int) int
		dfs = func(v int) (size int) {
			// Dacă isNode[v] != t, atunci v este doar un "punct de cotitură" pe calea dintre nodurile cheie
			if isNode[v] == val {
				size = 1
			}
			for _, w := range vt[v] {
				sz := dfs(w)
				wt := dep[w] - dep[v] // Greutatea muchiei în arborele virtual
				// Metoda contribuției
				ans += int64(wt) * int64(sz) * int64(len(nodes)-sz)
				size += sz
			}
			return
		}

		rt := root
		if isNode[rt] != val && len(vt[rt]) == 1 {
			// Atenție: root este doar o santinelă, nu neapărat în arborele virtual, trebuie să începem de la nodul rădăcină real
			rt = vt[rt][0]
		}
		dfs(rt)
	}

	return
}
