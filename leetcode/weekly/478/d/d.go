package main

import (
	"runtime/debug"
	"slices"
	"sort"
)

// https://space.bilibili.com/206214
// Pentru probleme cu multe pointere, dezactivarea GC este mai rapidă
func init() { debug.SetGCPercent(-1) }

type node struct {
	lo, ro   *node
	l, r     int
	cnt, sum int
}

func (o *node) maintain() {
	o.cnt = o.lo.cnt + o.ro.cnt
	o.sum = o.lo.sum + o.ro.sum
}

func build(l, r int) *node {
	o := &node{l: l, r: r}
	if l == r {
		return o
	}
	mid := (l + r) / 2
	o.lo = build(l, mid)
	o.ro = build(mid+1, r)
	return o
}

// Adăugăm val la poziția i din arborele de intervale
// Atenție: aici nu transmitem un pointer, vom copia node, ceea ce este exact ceea ce avem nevoie
func (o node) add(i, val int) *node {
	if o.l == o.r {
		o.cnt++
		o.sum += val
		return &o
	}
	mid := (o.l + o.r) / 2
	if i <= mid {
		o.lo = o.lo.add(i, val)
	} else {
		o.ro = o.ro.add(i, val)
	}
	o.maintain()
	return &o
}

// Interogăm al k-lea cel mai mic element din subarray-ul corespunzător între old și o, câte numere sunt mai mici decât al k-lea cel mai mic, și suma acestor numere
func (o *node) query(old *node, k int) (int, int, int) {
	if o.l == o.r {
		return o.l, 0, 0
	}
	cntL := o.lo.cnt - old.lo.cnt
	if k <= cntL {
		return o.lo.query(old.lo, k)
	}
	i, c, s := o.ro.query(old.ro, k-cntL)
	sumL := o.lo.sum - old.lo.sum
	return i, cntL + c, sumL + s
}

func minOperations(nums []int, k int, queries [][]int) []int64 {
	n := len(nums)
	left := make([]int, n)
	for i := 1; i < n; i++ {
		if nums[i]%k != nums[i-1]%k {
			left[i] = i
		} else {
			left[i] = left[i-1]
		}
	}

	// Pregătim discretizarea
	sorted := slices.Clone(nums)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)

	t := make([]*node, n+1)
	t[0] = build(0, len(sorted)-1)
	for i, x := range nums {
		j := sort.SearchInts(sorted, x) // Discretizare
		t[i+1] = t[i].add(j, x)         // Construim arbore de intervale persistent
	}

	ans := make([]int64, len(queries))
	for qi, q := range queries {
		l, r := q[0], q[1]
		if left[r] > l { // Fără soluție
			ans[qi] = -1
			continue
		}

		r++ // Transformăm în stânga închis, dreapta deschis pentru calcul convenabil

		// Calculăm mediana intervalului
		sz := r - l
		i, cntLeft, sumLeft := t[r].query(t[l], sz/2+1)
		median := sorted[i] // Valoarea discretizată -> valoarea originală

		// Calculăm suma distanțelor tuturor elementelor din interval până la mediană
		total := t[r].sum - t[l].sum                 // Suma elementelor din interval
		sum := median*cntLeft - sumLeft              // Aria albastră
		sum += total - sumLeft - median*(sz-cntLeft) // Aria verde
		ans[qi] = int64(sum / k)                     // Număr de operații = suma distanțelor / k
	}
	return ans
}
