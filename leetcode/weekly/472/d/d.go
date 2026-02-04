package main

import (
	"math"
	"math/bits"
)

// https://space.bilibili.com/206214
func longestBalanced1(nums []int) (ans int) {
	n := len(nums)
	B := int(math.Sqrt(float64(n+1)))/2 + 1
	sum := make([]int, n+1)

	// === Începutul template-ului de blocare ===
	// Folosim blocarea pentru a menține sum
	type block struct {
		l, r int // [l,r) stânga închisă, dreapta deschisă
		todo int
		pos  map[int]int
	}
	blocks := make([]block, n/B+1)
	calcPos := func(l, r int) map[int]int {
		pos := map[int]int{}
		for j := r - 1; j >= l; j-- {
			pos[sum[j]] = j
		}
		return pos
	}
	for i := 0; i <= n; i += B {
		r := min(i+B, n+1)
		pos := calcPos(i, r)
		blocks[i/B] = block{i, r, 0, pos}
	}

	// Creștem sum[l:r] cu v
	rangeAdd := func(l, r, v int) {
		for i := range blocks {
			b := &blocks[i]
			if b.r <= l {
				continue
			}
			if b.l >= r {
				break
			}
			if l <= b.l && b.r <= r { // Bloc complet
				b.todo += v
			} else { // Bloc parțial, recalculăm direct
				for j := b.l; j < b.r; j++ {
					sum[j] += b.todo
					if l <= j && j < r {
						sum[j] += v
					}
				}
				b.pos = calcPos(b.l, b.r)
				b.todo = 0
			}
		}
	}

	// Returnează indexul primului v din sum[:r]
	// Dacă nu există v, returnează n
	findFirst := func(r, v int) int {
		for i := range blocks {
			b := &blocks[i]
			if b.r <= r { // Bloc complet, căutăm direct în tabelul hash
				if j, ok := b.pos[v-b.todo]; ok {
					return j
				}
			} else { // Bloc parțial, căutare brută
				for j := b.l; j < r; j++ {
					if sum[j] == v-b.todo {
						return j
					}
				}
				break
			}
		}
		return n
	}
	// === Sfârșitul template-ului de blocare ===

	last := map[int]int{} // Poziția ultimei apariții a elementelor din nums
	for i := 1; i <= n; i++ {
		x := nums[i-1]
		v := x%2*2 - 1
		if j := last[x]; j == 0 { // Prima întâlnire cu x
			rangeAdd(i, n+1, v) // Creștem sum[i:] cu v
		} else { // A doua întâlnire cu x
			rangeAdd(j, i, -v) // Anulăm creșterea anterioară pentru sum[j:i]
		}
		last[x] = i

		s := sum[i] + blocks[i/B].todo // Valoarea reală a sum[i]
		ans = max(ans, i-findFirst(i-ans, s))
	}
	return
}

type pair struct{ min, max int }
type lazySeg []struct {
	l, r int
	pair
	todo int
}

func merge(l, r pair) pair {
	return pair{min(l.min, r.min), max(l.max, r.max)}
}

func (t lazySeg) apply(o int, f int) {
	cur := &t[o]
	cur.min += f
	cur.max += f
	cur.todo += f
}

func (t lazySeg) maintain(o int) {
	t[o].pair = merge(t[o<<1].pair, t[o<<1|1].pair)
}

func (t lazySeg) spread(o int) {
	f := t[o].todo
	if f == 0 {
		return
	}
	t.apply(o<<1, f)
	t.apply(o<<1|1, f)
	t[o].todo = 0
}

func (t lazySeg) build(o, l, r int) {
	t[o].l, t[o].r = l, r
	if l == r {
		return
	}
	m := (l + r) >> 1
	t.build(o<<1, l, m)
	t.build(o<<1|1, m+1, r)
}

func (t lazySeg) update(o, l, r int, f int) {
	if l <= t[o].l && t[o].r <= r {
		t.apply(o, f)
		return
	}
	t.spread(o)
	m := (t[o].l + t[o].r) >> 1
	if l <= m {
		t.update(o<<1, l, r, f)
	}
	if m < r {
		t.update(o<<1|1, l, r, f)
	}
	t.maintain(o)
}

// Interogăm indexul primului element egal cu target în [l,r]
func (t lazySeg) findFirst(o, l, r, target int) int {
	if t[o].l > r || t[o].r < l || target < t[o].min || target > t[o].max {
		return -1
	}
	if t[o].l == t[o].r {
		return t[o].l
	}
	t.spread(o)
	idx := t.findFirst(o<<1, l, r, target)
	if idx < 0 {
		// Căutăm în subarborele drept
		idx = t.findFirst(o<<1|1, l, r, target)
	}
	return idx
}

func longestBalanced(nums []int) (ans int) {
	n := len(nums)
	t := make(lazySeg, 2<<bits.Len(uint(n)))
	t.build(1, 0, n)

	last := map[int]int{} // Poziția ultimei apariții a elementelor din nums
	curSum := 0
	for i := 1; i <= n; i++ {
		x := nums[i-1]
		v := x%2*2 - 1
		if j := last[x]; j == 0 { // Prima întâlnire cu x
			curSum += v
			t.update(1, i, n, v) // Creștem sum[i:] cu v
		} else { // A doua întâlnire cu x
			t.update(1, j, i-1, -v) // Anulăm creșterea anterioară pentru sum[j:i]
		}
		last[x] = i

		// Optimizăm i-1 la i-1-ans, deoarece căutarea în indexul > i-1-ans nu are sens, nu va mări răspunsul
		j := t.findFirst(1, 0, i-1-ans, curSum)
		if j >= 0 {
			ans = i - j // Dacă am găsit, răspunsul va crește cu siguranță
		}
	}
	return
}
