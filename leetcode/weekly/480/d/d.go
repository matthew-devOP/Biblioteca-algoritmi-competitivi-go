package main

import "math/bits"

// https://space.bilibili.com/206214
type data struct {
	lc  byte // Litera de la capătul stâng al intervalului
	rc  byte // Litera de la capătul drept al intervalului
	del int  // Numărul de ștergeri în interval
}

// Arborele de intervale are doi indecși, unul pentru nodurile arborelui și unul pentru intervalele menținute
// Indexul nodului: începe de la 1, dacă vrei să înceapă de la 0, trebuie să schimbi indexul fiilor stâng și drept în node*2+1 și node*2+2
// Indexul intervalului: începe de la 0
type seg []data

// Îmbină informațiile subarborilor stâng și drept
func merge(l, r data) data {
	ans := l.del + r.del
	if l.rc == r.lc {
		ans++ // Ștergem încă o literă
	}
	return data{l.lc, r.rc, ans}
}

func newSegmentTree(a string) seg {
	n := len(a)
	t := make(seg, 2<<bits.Len(uint(n-1)))
	t.build(a, 1, 0, n-1)
	return t
}

// Îmbină informațiile fiilor stâng și drept în nodul curent
func (t seg) maintain(node int) {
	t[node] = merge(t[node*2], t[node*2+1])
}

// Inițializează arborele de intervale cu a
func (t seg) build(a string, node, l, r int) {
	if l == r { // Frunză
		t[node].lc = a[l] - 'A'
		t[node].rc = t[node].lc
		return
	}
	m := (l + r) / 2
	t.build(a, node*2, l, m)     // Inițializează subarborele stâng
	t.build(a, node*2+1, m+1, r) // Inițializează subarborele drept
	t.maintain(node)
}

func (t seg) flip(node, l, r, i int) {
	if l == r { // Frunză (am ajuns la țintă)
		t[node].lc ^= 1
		t[node].rc ^= 1
		return
	}
	m := (l + r) / 2
	if i <= m { // i este în subarborele stâng
		t.flip(node*2, l, m, i)
	} else { // i este în subarborele drept
		t.flip(node*2+1, m+1, r, i)
	}
	t.maintain(node)
}

func (t seg) query(node, l, r, ql, qr int) data {
	if ql <= l && r <= qr { // Subarborele curent este complet în [ql, qr]
		return t[node]
	}
	m := (l + r) / 2
	if qr <= m { // [ql, qr] este în subarborele stâng
		return t.query(node*2, l, m, ql, qr)
	}
	if ql > m { // [ql, qr] este în subarborele drept
		return t.query(node*2+1, m+1, r, ql, qr)
	}
	return merge(t.query(node*2, l, m, ql, qr), t.query(node*2+1, m+1, r, ql, qr))
}

func minDeletions1(s string, queries [][]int) (ans []int) {
	n := len(s)
	t := newSegmentTree(s)
	for _, q := range queries {
		if q[0] == 1 {
			t.flip(1, 0, n-1, q[1])
		} else {
			ans = append(ans, t.query(1, 0, n-1, q[1], q[2]).del)
		}
	}
	return
}

//

type fenwick []int

func newFenwickTree(n int) fenwick {
	return make(fenwick, n+1) // Folosim indexul de la 1 la n
}

// Creștem a[i] cu val
// 1 <= i <= n
// Complexitate O(log n)
func (f fenwick) update(i int, val int) {
	for ; i < len(f); i += i & -i {
		f[i] += val
	}
}

// Calculăm suma prefix a[1] + ... + a[i]
// 1 <= i <= n
// Complexitate O(log n)
func (f fenwick) pre(i int) (res int) {
	for ; i > 0; i &= i - 1 {
		res += f[i]
	}
	return
}

// Calculăm suma interval a[l] + ... + a[r]
// 1 <= l <= r <= n
// Complexitate O(log n)
func (f fenwick) query(l, r int) int {
	if r < l {
		return 0
	}
	return f.pre(r) - f.pre(l-1)
}

func minDeletions(s string, queries [][]int) (ans []int) {
	n := len(s)
	t := newFenwickTree(n - 1)
	for i := 1; i < n; i++ {
		if s[i-1] == s[i] { // Ștergem i
			t.update(i, 1)
		}
	}

	bs := []byte(s)
	for _, q := range queries {
		if q[0] == 2 {
			ans = append(ans, t.query(q[1]+1, q[2]))
			continue
		}

		i := q[1]

		if i > 0 {
			val := 1
			if bs[i-1] == bs[i] {
				val = -1
			}
			t.update(i, val)
		}

		if i < n-1 {
			val := 1
			if bs[i] == bs[i+1] {
				val = -1
			}
			t.update(i+1, val)
		}

		bs[i] ^= 'A' ^ 'B' // A devine B, B devine A
	}
	return
}
