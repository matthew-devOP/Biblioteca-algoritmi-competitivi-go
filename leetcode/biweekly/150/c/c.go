package main

import (
	"math/bits"
	"slices"
	"sort"
)

// https://space.bilibili.com/206214

// fiecare nod al arborelui de segment menține un interval de abscise [lx, rx]
type seg []struct {
	l, r        int
	minCoverLen int // suma lungimilor bazei acoperite de cel mai puțin dreptunghiuri în interval
	minCover    int // numărul minim de dreptunghiuri care acoperă în interval
	todo        int // cantitatea cu care trebuie crescut minCover pentru toate nodurile din subarbore, poate fi negativ
}

// actualizează informațiile nodului curent pe baza informațiilor copiilor stânga și dreapta
func (t seg) maintain(o int) {
	lo, ro := &t[o<<1], &t[o<<1|1]
	mn := min(lo.minCover, ro.minCover)
	t[o].minCover = mn
	t[o].minCoverLen = 0
	if lo.minCover == mn { // numără doar suma lungimilor bazei egale cu minCover
		t[o].minCoverLen = lo.minCoverLen
	}
	if ro.minCover == mn {
		t[o].minCoverLen += ro.minCoverLen
	}
}

// actualizează doar informațiile nodului, nu propagă marcajul lazy todo
func (t seg) do(o, v int) {
	t[o].minCover += v
	t[o].todo += v
}

// propagă marcajul lazy todo
func (t seg) spread(o int) {
	v := t[o].todo
	if v != 0 {
		t.do(o<<1, v)
		t.do(o<<1|1, v)
		t[o].todo = 0
	}
}

// construire arbore
func (t seg) build(xs []int, o, l, r int) {
	t[o].l, t[o].r = l, r
	t[o].todo = 0
	if l == r {
		t[o].minCover = 0
		t[o].minCoverLen = xs[l+1] - xs[l]
		return
	}
	m := (l + r) >> 1
	t.build(xs, o<<1, l, m)
	t.build(xs, o<<1|1, m+1, r)
	t.maintain(o)
}

// actualizare interval
func (t seg) update(o, l, r, v int) {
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

// logica codului similar cu 850. Rectangle Area II, adăugând un array records pentru a înregistra date cheie
func separateSquares(squares [][]int) float64 {
	m := len(squares) * 2
	xs := make([]int, 0, m)
	type event struct{ y, lx, rx, delta int }
	events := make([]event, 0, m)
	for _, sq := range squares {
		lx, y, l := sq[0], sq[1], sq[2]
		rx := lx + l
		xs = append(xs, lx, rx)
		events = append(events, event{y, lx, rx, 1}, event{y + l, lx, rx, -1})
	}

	// sortare și eliminare duplicate, facilitează discretizarea
	slices.Sort(xs)
	xs = slices.Compact(xs)

	// inițializare arbore de segment
	n := len(xs) - 1 // len(xs) abscise au len(xs)-1 diferențe
	t := make(seg, 2<<bits.Len(uint(n-1)))
	t.build(xs, 1, 0, n-1)

	// simulare linie de scanare mișcându-se de jos în sus
	slices.SortFunc(events, func(a, b event) int { return a.y - b.y })
	type pair struct{ area, sumLen int }
	records := make([]pair, m-1)
	totArea := 0
	for i, e := range events[:m-1] {
		l := sort.SearchInts(xs, e.lx)
		r := sort.SearchInts(xs, e.rx) - 1 // atenție: r corespunde diferenței dintre xs[r] și xs[r+1]=e.rx
		t.update(1, l, r, e.delta)         // actualizează numărul de acoperiri de [e.lx, e.rx]
		sumLen := xs[len(xs)-1] - xs[0]    // lungimea totală a bazei
		if t[1].minCover == 0 {            // trebuie să eliminăm lungimea neacoperită de dreptunghiuri
			sumLen -= t[1].minCoverLen
		}
		records[i] = pair{totArea, sumLen} // înregistrează date cheie
		totArea += sumLen * (events[i+1].y - e.y) // arie nouă = suma lungimilor bazei acoperite de cel puțin un dreptunghi * înălțimea dreptunghiului
	}

	// căutare binară pentru ultima arie < totArea / 2
	i := sort.Search(m-1, func(i int) bool { return records[i].area*2 >= totArea }) - 1
	return float64(events[i].y) + float64(totArea-records[i].area*2)/float64(records[i].sumLen*2)
}
