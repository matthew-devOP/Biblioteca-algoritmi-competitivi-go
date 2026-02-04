package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://space.bilibili.com/206214
func cf1547G(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var T, n, m int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &m)
		g := make([][]int, n)
		for ; m > 0; m-- {
			var v, w int
			Fscan(in, &v, &w)
			g[v-1] = append(g[v-1], w-1)
		}

		ans := make([]int, n)
		inStack := make([]bool, n)
		var dfs func(int, bool)
		dfs = func(v int, inCycle bool) {
			inStack[v] = true
			if inCycle {
				ans[v] = -1
			} else {
				// prima vizita: ans[v] = 1
				// a doua vizita: ans[v] = 2
				ans[v]++
			}
			for _, w := range g[v] {
				if ans[w] < 0 {
					continue
				}
				if inCycle || inStack[w] { // w este in ciclu, vizitam din nou (w este vizitat cel mult de 3 ori)
					dfs(w, true) // toate nodurile accesibile din w sunt in ciclu
				} else if ans[w] < 2 { // cu exceptia cazului in care descoperim mai tarziu ca w este in ciclu, vizitam w cel mult de 2 ori
					dfs(w, false)
				}
			}
			inStack[v] = false
		}
		dfs(0, false)
		for _, v := range ans {
			Fprint(out, v, " ")
		}
		Fprintln(out)
	}
}

//func main() { cf1547G(os.Stdin, os.Stdout) }
