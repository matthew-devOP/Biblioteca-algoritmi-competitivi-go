package main

import (
	"bufio"
	. "fmt"
	"io"
	"slices"
	"sort"
)

// https://space.bilibili.com/206214
type fenwick163 []int

func (f fenwick163) add(i int) {
	for ; i < len(f); i += i & -i {
		f[i]++
	}
}

func (f fenwick163) pre(i int) (res int) {
	for ; i > 0; i &= i - 1 {
		res += f[i]
	}
	return
}

func (f fenwick163) query(l, r int) int {
	return f.pre(r) - f.pre(l-1)
}

func p2163(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var n, m, x, x1, y1, x2, y2 int
	Fscan(in, &n, &m)
	xMap := map[int][]int{}
	ys := make([]int, n)
	for i := range ys {
		Fscan(in, &x, &ys[i])
		xMap[x] = append(xMap[x], ys[i])
	}

	xs := make([]int, 0, len(xMap))
	for k := range xMap {
		xs = append(xs, k)
	}
	slices.Sort(xs)
	slices.Sort(ys)
	ys = slices.Compact(ys)

	// Interogări offline
	type data struct{ qid, sign, y1, y2 int }
	qs := make([][]data, len(xs))
	for i := 0; i < m; i++ {
		Fscan(in, &x1, &y1, &x2, &y2)
		x1 = sort.SearchInts(xs, x1) // discretizare, index de la 0
		x2 = sort.SearchInts(xs, x2+1) - 1
		if x1 > x2 {
			continue
		}
		y1 = sort.SearchInts(ys, y1)
		y2 = sort.SearchInts(ys, y2+1) - 1
		if y1 > y2 {
			continue
		}
		if x1 > 0 {
			qs[x1-1] = append(qs[x1-1], data{i, -1, y1, y2})
		}
		qs[x2] = append(qs[x2], data{i, 1, y1, y2})
	}

	// Răspundem la interogări
	ans := make([]int, m)
	t := make(fenwick163, len(ys)+1)
	for i, x := range xs { // enumerăm x de la mic la mare
		// Adăugăm toate punctele cu abscisa x în BIT
		for _, y := range xMap[x] {
			t.add(sort.SearchInts(ys, y) + 1) // discretizare, index de la 1
		}
		for _, q := range qs[i] {
			// Interogare: abscisa <= x (deja îndeplinit) și ordonata în [y1,y2]
			ans[q.qid] += q.sign * t.query(q.y1+1, q.y2+1) // index de la 1
		}
	}
	for _, v := range ans {
		Fprintln(out, v)
	}
}

//func main() { p2163(bufio.NewReader(os.Stdin), os.Stdout) }
