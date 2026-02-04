package main

// github.com/EndlessCheng/codeforces-go
func sumOfDistancesInTree(n int, edges [][]int) []int {
	g := make([][]int, n)
	for _, e := range edges {
		v, w := e[0], e[1]
		g[v] = append(g[v], w)
		g[w] = append(g[w], v)
	}

	sz := make([]int, n)
	var f func(int, int) int
	f = func(v, fa int) (sum int) { // sum reprezintă suma distanțelor de la nodurile din subarborele v (cu rădăcina în 0) până la v
		sz[v] = 1
		for _, w := range g[v] {
			if w != fa {
				sum += f(w, v) + sz[w] // fiecare nod din subarborele w trece prin muchia w-v, deci contribuția muchiei la sum este sz[w]
				sz[v] += sz[w]
			}
		}
		return
	}
	sum0 := f(0, -1)

	ans := make([]int, n)
	var reroot func(v, fa, sum int)
	reroot = func(v, fa, sum int) {
		ans[v] = sum
		for _, w := range g[v] {
			if w != fa {
				// toate nodurile din subarborele w sunt mai aproape cu 1, iar cele din afara subarborelui w sunt mai departe cu 1
				// deci scădem sz[w] și adăugăm n-sz[w]
				reroot(w, v, sum+n-sz[w]*2)
			}
		}
	}
	reroot(0, -1, sum0)
	return ans
}
