package main

import (
	"bufio"
	"container/heap"
	. "fmt"
	"io"
	"sort"
)

// github.com/EndlessCheng/codeforces-go
type hp51 struct{ sort.IntSlice }

func (h *hp51) Push(v interface{}) { h.IntSlice = append(h.IntSlice, v.(int)) }
func (h *hp51) Pop() interface{}   { a := h.IntSlice; v := a[len(a)-1]; h.IntSlice = a[:len(a)-1]; return v }

func CF1251E2(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		a := make([]struct{ m, p int }, n)
		for i := range a {
			Fscan(in, &a[i].m, &a[i].p)
		}
		// Sortam dupa (mi,pi), apoi desenam (i,mi) in sistemul de coordonate cartezian
		// Initial, punctele sub linia y=x pot fi considerate "gratuite", daca exista puncte care nu pot fi gratuite, ar trebui sa consideram cel mai mic pi din segment de la ultimul punct negratuit pana la sfarsit, apoi ridicam linia y=x la y=x+1 si continuam comparatia
		// Mentinerea celui mai mic pi se poate face cu un min-heap
		sort.Slice(a, func(i, j int) bool { a, b := a[i], a[j]; return a.m < b.m || a.m == b.m && a.p < b.p })
		ans := int64(0)
		for i, buy, h := n-1, 0, new(hp51); i >= 0; i-- {
			heap.Push(h, a[i].p)
			if a[i].m > i+buy {
				buy++
				ans += int64(heap.Pop(h).(int))
			}
		}
		Fprintln(out, ans)
	}
}

//func main() { CF1251E2(os.Stdin, os.Stdout) }
