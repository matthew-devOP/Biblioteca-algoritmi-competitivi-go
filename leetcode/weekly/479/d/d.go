package main

// https://space.bilibili.com/206214
func maxSubgraphScore1(n int, edges [][]int, good []int) []int {
	g := make([][]int, n)
	for _, e := range edges {
		x, y := e[0], e[1]
		g[x] = append(g[x], y)
		g[y] = append(g[y], x)
	}

	// subScore[x] reprezintă (cu 0 ca rădăcină) scorul maxim al subarborelui care conține x (atenție: subarbore, nu subgraf)
	subScore := make([]int, n)
	// Calculăm subScore[x]
	var dfs func(int, int)
	dfs = func(x, fa int) {
		subScore[x] = good[x]*2 - 1 // subScore[x] conține întotdeauna x
		for _, y := range g[x] {
			if y != fa {
				dfs(y, x)
				// Dacă scorul maxim al subarborelui y > 0, alegem subarborele y, altfel nu îl alegem
				subScore[x] += max(subScore[y], 0)
			}
		}
	}
	dfs(0, -1)

	ans := make([]int, n)
	ans[0] = subScore[0]
	// Pentru fiul y al lui x, calculăm scorul maxim al subgrafului care conține y
	var reroot func(int, int)
	reroot = func(x, fa int) {
		for _, y := range g[x] {
			if y != fa {
				// Eliminăm subarborele y din ans[x]. După schimbarea rădăcinii, această parte devine un subarbore al lui y (notat F)
				scoreF := ans[x] - max(subScore[y], 0)
				// Dacă scorul maxim al subarborelui F > 0, alegem subarborele F, altfel nu îl alegem
				ans[y] = subScore[y] + max(scoreF, 0)
				reroot(y, x)
			}
		}
	}
	reroot(0, -1)
	return ans
}

func maxSubgraphScore(n int, edges [][]int, ans []int) []int {
	g := make([][]int, n)
	for _, e := range edges {
		x, y := e[0], e[1]
		g[x] = append(g[x], y)
		g[y] = append(g[y], x)
	}

	var dfs func(int, int)
	dfs = func(x, fa int) {
		ans[x] = ans[x]*2 - 1
		for _, y := range g[x] {
			if y != fa {
				dfs(y, x)
				// Dacă scorul maxim al subarborelui y > 0, alegem subarborele y, altfel nu îl alegem
				ans[x] += max(ans[y], 0)
			}
		}
	}
	dfs(0, -1)

	// Pentru fiul y al lui x, calculăm scorul maxim al subgrafului care conține y
	var reroot func(int, int)
	reroot = func(x, fa int) {
		for _, y := range g[x] {
			if y != fa {
				// Eliminăm subarborele y din ans[x]. După schimbarea rădăcinii, această parte devine un subarbore al lui y (notat F)
				scoreF := ans[x] - max(ans[y], 0)
				// Dacă scorul maxim al subarborelui F > 0, alegem subarborele F, altfel nu îl alegem
				ans[y] += max(scoreF, 0)
				reroot(y, x)
			}
		}
	}
	reroot(0, -1)
	return ans
}
