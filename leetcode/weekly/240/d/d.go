package main

// github.com/EndlessCheng/codeforces-go
func largestPathValue(colors string, edges [][]int) (ans int) {
	n := len(colors)
	g := make([][]int, n)
	deg := make([]int, n)
	for _, e := range edges {
		x, y := e[0], e[1]
		if x == y { // buclă
			return -1
		}
		g[x] = append(g[x], y)
		deg[y]++
	}

	q := make([]int, 0, n)
	for i, d := range deg {
		if d == 0 {
			q = append(q, i) // nodurile cu grad de intrare 0 intră în coadă
		}
	}

	f := make([][26]int, n)
	for len(q) > 0 {
		x := q[0] // toate sursele de tranziție pentru x au fost calculate și actualizate în f[x]
		q = q[1:]
		ch := colors[x] - 'a'
		f[x][ch]++
		ans = max(ans, f[x][ch])
		for _, y := range g[x] {
			for i, cnt := range f[x] {
				f[y][i] = max(f[y][i], cnt) // metoda "push DP", actualizăm valoarea maximă a vecinilor
			}
			deg[y]--
			if deg[y] == 0 {
				q = append(q, y)
			}
		}
	}

	if cap(q) > 0 { // există noduri care nu au intrat în coadă, deci există ciclu
		return -1
	}
	return
}

func largestPathValue1(colors string, edges [][]int) (ans int) {
	n := len(colors)
	g := make([][]int, n)
	for _, e := range edges {
		x, y := e[0], e[1]
		if x == y { // buclă
			return -1
		}
		g[x] = append(g[x], y)
	}

	memo := make([][]int, n)
	var dfs func(int) []int
	dfs = func(x int) []int {
		if memo[x] != nil { // x este în calcul sau a fost calculat
			return memo[x] // dacă memo[x] e listă vidă, returnăm listă vidă, indică ciclu
		}
		memo[x] = []int{} // folosim listă vidă pentru a indica "în calcul"
		res := make([]int, 26)
		for _, y := range g[x] {
			cy := dfs(y)
			if len(cy) == 0 { // există ciclu
				return cy
			}
			for i, c := range cy {
				res[i] = max(res[i], c)
			}
		}
		res[colors[x]-'a']++
		memo[x] = res // memorizare, și totodată indică că x a fost calculat
		return res
	}

	for x, ch := range colors {
		res := dfs(x)
		if len(res) == 0 { // există ciclu
			return -1
		}
		ans = max(ans, res[ch-'a'])
	}
	return
}
