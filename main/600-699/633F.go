package main

import (
	. "fmt"
	"io"
)

func cf633F(in io.Reader, out io.Writer) {
	var n, ans int
	Fscan(in, &n)
	a := make([]int, n)
	for i := range a {
		Fscan(in, &a[i])
	}
	g := make([][]int, n)
	for i := 1; i < n; i++ {
		var v, w int
		Fscan(in, &v, &w)
		v--
		w--
		g[v] = append(g[v], w)
		g[w] = append(g[w], v)
	}

	var dfs func(int, int) (int, int, int)
	dfs = func(v, fa int) (int, int, int) {
		val := a[v]
		maxChain := val     // lanț maxim
		maxPathV := val     // drum maxim care conține v
		maxPathW := 0       // drum maxim care nu conține v
		maxChainPath := val // drum-lanț maxim
		for _, w := range g[v] {
			if w == fa {
				continue
			}
			chainW, pathW, chainPathW := dfs(w, v)

			// max(drum maxim cu v, drum maxim fără v) + drum w
			// lanț maxim + drum-lanț w
			// drum-lanț maxim + lanț w
			ans = max(ans, max(maxPathV, maxPathW)+pathW, maxChain+chainPathW, maxChainPath+chainW)

			// atenție, trebuie să fie lanț în sus, nu poate fi drum maxim cu v + lanț w
			// drum-lanț w + a[v]
			// drum maxim fără v + lanț w + a[v]
			// lanț maxim + drum w
			maxChainPath = max(maxChainPath, chainPathW+val, maxPathW+chainW+val, maxChain+pathW)

			maxPathV = max(maxPathV, maxChain+chainW)
			maxPathW = max(maxPathW, pathW)
			maxChain = max(maxChain, chainW+val)
		}
		return maxChain, max(maxPathV, maxPathW), maxChainPath
	}
	dfs(0, -1)
	Fprint(out, ans)
}

//func main() { cf633F(bufio.NewReader(os.Stdin), os.Stdout) }
