package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
	"sort"
)

// https://space.bilibili.com/206214
func run(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	var n, r, c, v, ans int
	Fscan(in, &n)
	type pair struct{ r, c int }
	grid := make(map[pair]int, n)
	rowS := map[int]int{}
	colS := map[int]int{}
	for ; n > 0; n-- {
		Fscan(in, &r, &c, &v)
		grid[pair{r, c}] = v
		rowS[r] += v
		colS[c] += v
	}

	type cs struct{ c, s int }
	colList := make([]cs, 0, len(colS))
	for x, s := range colS {
		colList = append(colList, cs{x, s})
	}
	sort.Slice(colList, func(i, j int) bool { return colList[i].s > colList[j].s })

	for r, s := range rowS {
		for _, cs := range colList {
			v, ok := grid[pair{r, cs.c}] // Fiecare punct este vizitat cel mult o data
			if !ok {
				ans = max(ans, s+cs.s)
				break // Cheia pentru a garanta complexitate O(n): colList este sortat descrescator, urmatoarele vor fi doar mai mici, nu e nevoie de parcurgere
			}
			ans = max(ans, s+cs.s-v)
		}
	}
	Fprint(out, ans)
}

func main() { run(os.Stdin, os.Stdout) }
func max(a, b int) int { if b > a { return b }; return a }
