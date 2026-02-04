package main

import (
	"index/suffixarray"
	"math/bits"
	"slices"
	"unsafe"
)

// https://space.bilibili.com/206214
func lexSmallest1(s string) string {
	n := len(s)
	ans := s // când k = 1, operația nu modifică s
	for k := 2; k <= n; k++ {
		t := []byte(s[:k])
		slices.Reverse(t)
		ans = min(ans, string(t)+s[k:])

		t = []byte(s[n-k:])
		slices.Reverse(t)
		ans = min(ans, s[:n-k]+string(t))
	}
	return ans
}

//

type sparseTable[T any] struct {
	st [][]T
	op func(T, T) T
}

func newSparseTable[T any](nums []T, op func(T, T) T) sparseTable[T] {
	n := len(nums)
	w := bits.Len(uint(n))
	st := make([][]T, w)
	for i := range st {
		st[i] = make([]T, n)
	}
	copy(st[0], nums)
	for i := 1; i < w; i++ {
		for j := range n - 1<<i + 1 {
			st[i][j] = op(st[i-1][j], st[i-1][j+1<<(i-1)])
		}
	}
	return sparseTable[T]{st, op}
}

// [l, r) indexare de la 0
func (s sparseTable[T]) query(l, r int) T {
	k := bits.Len(uint(r-l)) - 1
	return s.op(s.st[k][l], s.st[k][r-1<<k])
}

func lexSmallest(s string) string {
	n := len(s)
	t := []byte(s)
	slices.Reverse(t)
	t = append(t, '#')
	t = append(t, s...)

	// === Început șablon array de sufixe ===

	// Array de sufixe sa (ordinea sufixelor)
	// sa[i] reprezintă poziția în s a celui de-al i-lea șir (prima literă) în ordinea lexicografică a sufixelor
	// în special, sufixul s[sa[0]:] este cel mai mic lexicografic, sufixul s[sa[n-1]:] este cel mai mare lexicografic
	sa := (*struct {
		_  []byte
		sa []int32
	})(unsafe.Pointer(suffixarray.New(t))).sa

	// calculare array de ranguri pentru sufixe
	// sufixul s[i:] se află la rangul rank[i] în ordinea lexicografică a sufixelor
	// în special, rank[0] este rangul lui s în ordinea lexicografică a sufixelor, rank[n-1] este rangul lui s[n-1:] în ordinea lexicografică
	// echivalent cu funcția inversă a lui sa, adică rank[sa[i]] = i
	rank := make([]int, len(sa))
	for i, p := range sa {
		rank[p] = i
	}

	// calculare array de înălțimi (numit și array LCP)
	// height[0] = 0 (santinelă)
	// height[i] = LCP(s[sa[i]:], s[sa[i-1]:])   (i > 0)
	height := make([]int, len(sa))
	h := 0
	// calculare LCP dintre s și s[sa[rank[0]-1]:] (notat LCP0)
	// calculare LCP dintre s[1:] și s[sa[rank[1]-1]:] (notat LCP1)
	// calculare LCP dintre s[2:] și s[sa[rank[2]-1]:]
	// ...
	// calculare LCP dintre s[n-1:] și s[sa[rank[n-1]-1]:]
	// de la LCP0 la LCP1, eliminăm doar caracterele s[0] și s[sa[rank[0]-1]]
	// deci LCP1 >= LCP0 - 1
	// astfel putem accelera calculul LCP (similar cu fereastra glisantă)
	// notă: de fapt, calculăm doar n-1 perechi LCP, pentru că sărim peste cazul rank[i] = 0
	for i, rk := range rank {
		if h > 0 {
			h--
		}
		if rk > 0 {
			for j := int(sa[rk-1]); i+h < len(t) && j+h < len(t) && t[i+h] == t[j+h]; h++ {
			}
		}
		height[rk] = h
	}

	st := newSparseTable(height, func(a int, b int) int { return min(a, b) })
	// returnează LCP(s[i:], s[j:]), adică cel mai lung prefix comun al celor două sufixe
	lcp := func(i, j int) int {
		if i == j {
			return len(sa) - i
		}
		// mapează s[i:] și s[j:] la indecși în height prin array-ul rank
		ri, rj := rank[i], rank[j]
		if ri > rj {
			ri, rj = rj, ri
		}
		// ri+1 pentru că definiția height este sa[i] și sa[i-1]
		// rj+1 pentru că query este închis-deschis la stânga-dreapta
		return st.query(ri+1, rj+1)
	}

	// compară două subșiruri, returnează strings.Compare(s[l1:r1], s[l2:r2])
	compareSubstring := func(l1, r1, l2, r2 int) int {
		len1, len2 := r1-l1, r2-l2
		l := lcp(l1, l2)
		if l >= min(len1, len2) {
			// unul este prefix al celuilalt, sau sunt complet egale
			return len1 - len2
		}
		// în acest caz cele două subșiruri sunt cu siguranță diferite
		return rank[l1] - rank[l2] // poate fi scris și int(s[l1+l]) - int(s[l2+l])
	}

	// === Sfârșit șablon array de sufixe ===

	// inversare prefix
	ansK := 1
	for k := 2; k <= n; k++ {
		c := compareSubstring(n-k, n-k+ansK, n-ansK, n)
		if c < 0 || c == 0 && compareSubstring(n-k+ansK, n, n+1+ansK, n+1+k) < 0 {
			ansK = k
		}
	}
	pre := []byte(s[:ansK])
	slices.Reverse(pre)
	ans := string(pre) + s[ansK:]

	// inversare sufix propriu
	// optimizare: dacă s[0] > ans[0], atunci inversarea sufixului propriu nu este optimă
	if s[0] == ans[0] {
		ansK = 1
		for k := 2; k < n; k++ {
			c := compareSubstring(0, k-ansK, n*2+1-k, n*2+1-ansK)
			if c < 0 || c == 0 && compareSubstring(k-ansK, k, 0, ansK) < 0 {
				ansK = k
			}
		}
		suf := []byte(s[n-ansK:])
		slices.Reverse(suf)
		ans = min(ans, s[:n-ansK]+string(suf))
	}
	return ans
}
