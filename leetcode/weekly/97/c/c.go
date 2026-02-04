package main

// https://space.bilibili.com/206214

// 785. 判断二分图
func isBipartite(graph [][]int) bool {
	// colors[i] = 0  reprezintă nodul i nevizitat
	// colors[i] = 1  reprezintă nodul i colorat în roșu
	// colors[i] = -1 reprezintă nodul i colorat în albastru
	colors := make([]int8, len(graph))

	var dfs func(int, int8) bool
	dfs = func(x int, c int8) bool {
		colors[x] = c // colorăm nodul x cu culoarea c
		for _, y := range graph[x] {
			// vecinul y are aceeași culoare ca x, deci nu e graf bipartit, returnăm false
			// sau continuăm recursiv și descoperim că nu e graf bipartit, returnăm false
			if colors[y] == c ||
				colors[y] == 0 && !dfs(y, -c) { // inversăm semnul pentru colorare alternantă
				return false
			}
		}
		return true
	}

	// pot exista mai multe componente conexe
	for i, c := range colors {
		if c == 0 && !dfs(i, 1) {
			// pornim recursiv de la nodul i și descoperim că componenta conexă care conține i nu e graf bipartit
			return false
		}
	}
	return true
}

func possibleBipartition(n int, dislikes [][]int) bool {
	g := make([][]int, n)
	for _, e := range dislikes {
		x, y := e[0]-1, e[1]-1 // schimbăm numerotarea nodurilor să înceapă de la 0
		g[x] = append(g[x], y)
		g[y] = append(g[y], x)
	}
	return isBipartite(g)
}
