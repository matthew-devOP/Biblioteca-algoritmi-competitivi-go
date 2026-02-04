package main

import "math/bits"

type seg []struct{ l, r, min, sum int }

func (t seg) build(o, l, r int) {
	t[o].l, t[o].r = l, r
	if l == r {
		return
	}
	m := (l + r) >> 1
	t.build(o<<1, l, m)
	t.build(o<<1|1, m+1, r)
}

// crește valoarea elementului la indexul i cu val
func (t seg) update(o, i, val int) {
	if t[o].l == t[o].r {
		t[o].min += val
		t[o].sum += val
		return
	}
	m := (t[o].l + t[o].r) >> 1
	if i <= m {
		t.update(o<<1, i, val)
	} else {
		t.update(o<<1|1, i, val)
	}
	lo, ro := t[o<<1], t[o<<1|1]
	t[o].min = min(lo.min, ro.min)
	t[o].sum = lo.sum + ro.sum
}

// returnează suma elementelor din intervalul [l,r]
func (t seg) querySum(o, l, r int) (sum int) {
	if l <= t[o].l && t[o].r <= r {
		return t[o].sum
	}
	m := (t[o].l + t[o].r) >> 1
	if l <= m {
		sum = t.querySum(o<<1, l, r)
	}
	if r > m {
		sum += t.querySum(o<<1|1, l, r)
	}
	return
}

// returnează cea mai din stânga poziție <= val din intervalul [0,r], returnează -1 dacă nu există
func (t seg) findFirst(o, r, val int) int {
	if t[o].min > val {
		return -1 // toate valorile elementelor din întreg intervalul sunt mai mari decât val
	}
	if t[o].l == t[o].r {
		return t[o].l
	}
	m := (t[o].l + t[o].r) / 2
	if t[o*2].min <= val {
		return t.findFirst(o*2, r, val)
	}
	if r > m {
		return t.findFirst(o*2+1, r, val)
	}
	return -1
}

type BookMyShow struct {
	seg
	n, m int
}

func Constructor(n, m int) BookMyShow {
	t := make(seg, 2<<bits.Len(uint(n-1)))
	t.build(1, 0, n-1)
	return BookMyShow{t, n, m}
}

func (t *BookMyShow) Gather(k, maxRow int) []int {
	// găsește primul găleată în care se pot turna k litri de apă
	r := t.findFirst(1, maxRow, t.m-k)
	if r < 0 { // nu există o astfel de găleată
		return nil
	}
	c := t.querySum(1, r, r)
	t.update(1, r, k) // toarnă apa
	return []int{r, c}
}

func (t *BookMyShow) Scatter(k, maxRow int) bool {
	// suma cantității de apă din [0,maxRow]
	s := t.querySum(1, 0, maxRow)
	if s > t.m*(maxRow+1)-k {
		return false // găleata conține deja prea multă apă
	}
	// începe de la prima găleată care nu este plină
	i := t.findFirst(1, maxRow, t.m-1)
	for k > 0 {
		left := min(t.m-t.querySum(1, i, i), k)
		t.update(1, i, left) // toarnă apa
		k -= left
		i++
	}
	return true
}
