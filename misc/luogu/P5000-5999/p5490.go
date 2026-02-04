package main

import (
	. "fmt"
	"io"
	"math/bits"
	"slices"
	"sort"
)

// https://space.bilibili.com/206214
type segRect []struct {
	l, r        int
	minCoverLen int // suma lungimilor bazelor acoperite minim în interval
	minCover    int // numărul minim de acoperiri în interval
	todo        int // creșterea necesară pentru minCover în subarbore, poate fi negativ
}

// Actualizează informația nodului curent pe baza fiilor
func (t segRect) maintain(o int) {
	lo, ro := &t[o<<1], &t[o<<1|1]
	mn := min(lo.minCover, ro.minCover)
	t[o].minCover = mn
	t[o].minCoverLen = 0
	if lo.minCover == mn { // numărăm doar lungimile bazelor cu minCover
		t[o].minCoverLen = lo.minCoverLen
	}
	if ro.minCover == mn {
		t[o].minCoverLen += ro.minCoverLen
	}
}

// Actualizează doar informația nodului, nu propagă lazy tag
func (t segRect) do(o, v int) {
	t[o].minCover += v
	t[o].todo += v
}

// Propagă lazy tag
func (t segRect) spread(o int) {
	v := t[o].todo
	if v != 0 {
		t.do(o<<1, v)
		t.do(o<<1|1, v)
		t[o].todo = 0
	}
}

// Construiește arborele
func (t segRect) build(xs []int, o, l, r int) {
	t[o].l, t[o].r = l, r
	if l == r {
		t[o].minCoverLen = xs[l+1] - xs[l]
		return
	}
	m := (l + r) >> 1
	t.build(xs, o<<1, l, m)
	t.build(xs, o<<1|1, m+1, r)
	t.maintain(o)
}

// Actualizare pe interval
func (t segRect) update(o, l, r, v int) {
	if l <= t[o].l && t[o].r <= r {
		t.do(o, v)
		return
	}
	t.spread(o)
	m := (t[o].l + t[o].r) >> 1
	if l <= m {
		t.update(o<<1, l, r, v)
	}
	if m < r {
		t.update(o<<1|1, l, r, v)
	}
	t.maintain(o)
}

func p5490(in io.Reader, out io.Writer) {
	var n, ans int
	Fscan(in, &n)
	xs := make([]int, 0, n*2)
	type event struct{ y, lx, rx, delta int }
	events := make([]event, 0, n*2)
	for ; n > 0; n-- {
		var lx, ly, rx, ry int
		Fscan(in, &lx, &ly, &rx, &ry)
		xs = append(xs, lx, rx)
		events = append(events, event{ly, lx, rx, 1}, event{ry, lx, rx, -1})
	}
	slices.Sort(xs)
	xs = slices.Compact(xs)

	// Inițializează arborele de segmente
	n = len(xs) - 1 // len(xs) abscise au len(xs)-1 diferențe
	t := make(segRect, 2<<bits.Len(uint(n-1)))
	t.build(xs, 1, 0, n-1)

	// Simulează linia de scanare mișcându-se de jos în sus
	slices.SortFunc(events, func(a, b event) int { return a.y - b.y })
	for i, e := range events[:len(events)-1] {
		l := sort.SearchInts(xs, e.lx)     // discretizare
		r := sort.SearchInts(xs, e.rx) - 1 // notă: r corespunde diferenței xs[r] și xs[r+1]=e.rx
		t.update(1, l, r, e.delta)         // actualizează acoperirea de [e.lx, e.rx]
		sumLen := xs[len(xs)-1] - xs[0]    // lungimea totală a bazei
		if t[1].minCover == 0 {            // eliminăm lungimea neacoperită de dreptunghiuri
			sumLen -= t[1].minCoverLen
		}
		ans += sumLen * (events[i+1].y - e.y) // arie nouă = suma lungimilor bazelor acoperite * înălțime dreptunghi
	}
	Fprint(out, ans)
}

//func main() { p5490(bufio.NewReader(os.Stdin), os.Stdout) }
