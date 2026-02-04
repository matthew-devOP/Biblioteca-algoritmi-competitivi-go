package main

import "slices"

// https://space.bilibili.com/206214

// șablon sursă https://leetcode.cn/circle/discuss/mOr1u6/
type unionFind struct {
	fa  []int // element reprezentant
	odd []int // numărul de indecși impari din mulțime
}

func newUnionFind(n int) unionFind {
	fa := make([]int, n)
	odd := make([]int, n)
	// inițial avem n mulțimi {0}, {1}, ..., {n-1}
	// elementul reprezentant al mulțimii i este ea însăși
	for i := range fa {
		fa[i] = i
		odd[i] = i % 2
	}
	return unionFind{fa, odd}
}

// returnează elementul reprezentant al mulțimii care conține x
// în același timp face compresie de cale, adică schimbă fa pentru toate elementele din mulțimea care conține x în elementul reprezentant
func (u unionFind) find(x int) int {
	// dacă fa[x] == x, atunci x este elementul reprezentant
	if u.fa[x] != x {
		u.fa[x] = u.find(u.fa[x]) // schimbă fa în elementul reprezentant
	}
	return u.fa[x]
}

// îmbină mulțimea care conține from în mulțimea care conține to
func (u *unionFind) merge(from, to int) {
	x, y := u.find(from), u.find(to)
	if x == y { // from și to sunt în aceeași mulțime, nu se face îmbinare
		return
	}
	u.fa[x] = y          // îmbină mulțimile
	u.odd[y] += u.odd[x] // actualizează numărul de indecși impari din mulțime
}

func maxAlternatingSum(nums []int, swaps [][]int) (ans int64) {
	n := len(nums)
	uf := newUnionFind(n)
	for _, p := range swaps {
		uf.merge(p[0], p[1])
	}

	g := make([][]int, n)
	for i, x := range nums {
		f := uf.find(i)
		g[f] = append(g[f], x) // elementele din aceeași mulțime sunt grupate împreună
	}

	for i, a := range g {
		if a == nil {
			continue
		}
		slices.Sort(a)
		odd := uf.odd[i]
		// cele mici primesc semn negativ, cele mari primesc semn pozitiv
		for j, x := range a {
			if j < odd {
				ans -= int64(x)
			} else {
				ans += int64(x)
			}
		}
	}
	return
}
