package main

import (
	. "fmt"
	"io"
)

// Scrierea DFS-ului in afara functiei poate evita MLE

// https://github.com/EndlessCheng
func cf1065F(in io.Reader, out io.Writer) {
	var n, k int
	Fscan(in, &n, &k)
	g := make([][]int, n)
	for w := 1; w < n; w++ {
		var p int
		Fscan(in, &p)
		g[p-1] = append(g[p-1], w)
	}

	// base = numarul de frunze accesibile cand putem reveni la v
	// ex = numarul de frunze suplimentare accesibile fata de base cand nu putem reveni la v
	var dfs func(int, int) (int, int, int)
	dfs = func(v, dep int) (minUpDep, base, ex int) {
		if g[v] == nil {
			return max(dep-k, 0), 1, 0
		}
		minUpDep = n
		for _, w := range g[v] {
			up, b, e := dfs(w, dep+1)
			if up > dep { // Intrand in w nu putem reveni la v
				ex = max(ex, b+e) // ex este totalul din w
			} else { // Intrand in w putem reveni la v
				minUpDep = min(minUpDep, up)
				// Numaram separat b si e
				base += b
				ex = max(ex, e)
			}
		}
		return
	}
	_, base, ex := dfs(0, 0)
	Fprint(out, base+ex)
}

//func main() { cf1065F(bufio.NewReader(os.Stdin), os.Stdout) }
