package main

import (
	"bufio"
	"container/heap"
	. "fmt"
	"io"
	"sort"
)

// solutie O(n): daca v necesita w, conectam v->w, daca w este dupa v (w>v), atunci ponderea muchiei este 1, altfel ponderea este 0, raspunsul este cel mai lung drum pornind din 0

// github.com/EndlessCheng/codeforces-go
type hp72 struct{ sort.IntSlice }
func (h *hp72) Push(v interface{}) { h.IntSlice = append(h.IntSlice, v.(int)) }
func (h *hp72) Pop() interface{}   { a := h.IntSlice; v := a[len(a)-1]; h.IntSlice = a[:len(a)-1]; return v }

func CF1572A(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var T, n, v int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		g := make([][]int, n)
		d := make([]int, n)
		h := hp72{}
		for w := range d {
			Fscan(in, &d[w])
			for i := 0; i < d[w]; i++ {
				Fscan(in, &v)
				g[v-1] = append(g[v-1], w)
			}
			if d[w] == 0 {
				h.IntSlice = append(h.IntSlice, w)
			}
		}
		ans, c := 0, 0
		for nxt := []int{}; h.Len() > 0; nxt = nil {
			for h.Len() > 0 {
				c++
				v := heap.Pop(&h).(int)
				for _, w := range g[v] {
					if d[w]--; d[w] == 0 {
						if w > v {
							heap.Push(&h, w)
						} else {
							nxt = append(nxt, w)
						}
					}
				}
			}
			h.IntSlice = nxt
			heap.Init(&h)
			ans++
		}
		if c < n {
			ans = -1
		}
		Fprintln(out, ans)
	}
}

//func main() { CF1572A(os.Stdin, os.Stdout) }
