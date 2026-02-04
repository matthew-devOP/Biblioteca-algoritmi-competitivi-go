package main

import (
	"bufio"
	. "fmt"
	"io"
	"math"
)

// https://space.bilibili.com/206214
func cf914E(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	var n int
	var s string
	Fscan(in, &n)
	g := make([][]int, n)
	for i := 1; i < n; i++ {
		var v, w int
		Fscan(in, &v, &w)
		v--
		w--
		g[v] = append(g[v], w)
		g[w] = append(g[w], v)
	}
	Fscan(in, &s)

	deleted := make([]bool, n)
	size := make([]int, n)
	var findCentroid func(int, int, int) (int, int, int)
	findCentroid = func(v, fa, compSize int) (minSize, ct, faCt int) {
		minSize = math.MaxInt
		maxSubSize := 0
		size[v] = 1
		for _, w := range g[v] {
			if w != fa && !deleted[w] {
				minSizeW, ctW, faCtW := findCentroid(w, v, compSize)
				if minSizeW < minSize {
					minSize, ct, faCt = minSizeW, ctW, faCtW
				}
				maxSubSize = max(maxSubSize, size[w])
				size[v] += size[w]
			}
		}
		maxSubSize = max(maxSubSize, compSize-size[v])
		if maxSubSize < minSize {
			minSize, ct, faCt = maxSubSize, v, fa
		}
		return
	}

	ans := make([]int, n)
	cnt := [1 << 20]int{}

	// actualizează informațiile componentei conexe (subarbore)
	var updateCC func(int, int, int, int)
	updateCC = func(v, fa, delta, mask int) {
		mask ^= 1 << (s[v] - 'a')
		cnt[mask] += delta
		for _, w := range g[v] {
			if w != fa && !deleted[w] {
				updateCC(w, v, delta, mask)
			}
		}
	}

	// calculează informațiile căii "prin v în sus, viraj la centroid, către alt subarbore"
	var calc func(int, int, int) int
	calc = func(v, fa, mask int) int {
		mask ^= 1 << (s[v] - 'a')
		// calculează separat: informațiile căii care pornește din v
		res := cnt[mask]
		for i := 1; i < len(cnt); i <<= 1 {
			res += cnt[mask^i]
		}
		// adaugă și ce este sub v, astfel rezultatul final este informațiile căii care trece prin v
		for _, w := range g[v] {
			if w != fa && !deleted[w] {
				res += calc(w, v, mask)
			}
		}
		ans[v] += res
		return res
	}

	var dfs func(int, int, int)
	dfs = func(v, fa, compSize int) {
		_, ct, faCt := findCentroid(v, fa, compSize)

		updateCC(ct, -1, 1, 0)
		// calculează separat: informațiile căii care pornește din ct
		res := cnt[0]
		for i := 1; i < len(cnt); i <<= 1 {
			res += cnt[i]
		}
		// apoi adaugă informațiile căii care trec prin ct
		for _, w := range g[ct] {
			if deleted[w] {
				continue
			}
			// calculează după excluderea subarborelui w
			updateCC(w, ct, -1, 1<<(s[ct]-'a'))
			res += calc(w, ct, 0)
			updateCC(w, ct, 1, 1<<(s[ct]-'a'))
		}
		ans[ct] += res / 2 // v->w și w->v au fost numărate de două ori
		updateCC(ct, -1, -1, 0)

		deleted[ct] = true
		for _, w := range g[ct] {
			if !deleted[w] {
				if w != faCt {
					dfs(w, ct, size[w])
				} else {
					dfs(w, ct, compSize-size[ct])
				}
			}
		}
	}
	dfs(0, -1, n)
	for _, v := range ans {
		Fprint(out, v+1, " ")
	}
}

//func main() { cf914E(os.Stdin, os.Stdout) }
