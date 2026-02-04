package copypasta

import (
	"fmt"
	"math/bits"
)

/* Sparse Table (Tabel Rar)
st[i][j] corespunde intervalului [i, i+2^j)
https://oi-wiki.org/ds/sparse-table/
https://codeforces.com/blog/entry/66643
Extensie: Tarjan RMQ https://codeforces.com/blog/entry/48994
Comparații de performanță pentru RMQ https://codeforces.com/blog/entry/78931
Algoritm rapid pentru RMQ și moda pe interval https://zhuanlan.zhihu.com/p/79423299
Optimizare LCA, RMQ, LA la complexitate teoretic optimă https://www.luogu.com.cn/blog/ICANTAKIOI/yi-shang-shou-ke-ji-jiang-lcarmqla-you-hua-zhi-zui-you-fu-za-du
Algoritm standard RMQ și Union-Find liniar pe arbore https://ljt12138.blog.uoj.ac/blog/4874
RMQ aleatoriu https://www.luogu.com.cn/problem/P3793
todo O(n)-O(1) lca/rmq, nu metoda celor 4 ruși https://codeforces.com/blog/entry/125371
todo O(n)-O(1) RMQ https://atcoder.jp/contests/arc165/submissions/45673031

Problemă șablon https://www.luogu.com.cn/problem/P3865
Problemă șablon https://www.luogu.com.cn/problem/P2880
Problemă șablon https://www.luogu.com.cn/problem/P1816
https://codeforces.com/problemset/problem/1709/D 1700
https://codeforces.com/problemset/problem/2050/F 1700 GCD
https://codeforces.com/problemset/problem/1548/B 1800 GCD
https://codeforces.com/problemset/problem/689/D 2100 căutare binară/trei pointeri
https://codeforces.com/problemset/problem/1107/G 2500
https://www.jisuanke.com/contest/11346/challenges lungime variabilă/tipuri
todo https://ac.nowcoder.com/acm/problem/240870 https://ac.nowcoder.com/acm/contest/view-submission?submissionId=53616019

Listă de probleme https://cp-algorithms.com/data_structures/sparse-table.html#toc-tgt-5
*/

type sparseTable[T any] struct {
	st [][]T
	op func(T, T) T
}

// Complexitate temporală O(n * log n)
func newSparseTable[T any](a []T, op func(T, T) T) sparseTable[T] {
	n := len(a)
	w := bits.Len(uint(n))
	st := make([][]T, w)
	for i := range st {
		st[i] = make([]T, n)
	}
	copy(st[0], a)
	for i := 1; i < w; i++ {
		for j := range n - 1<<i + 1 {
			st[i][j] = op(st[i-1][j], st[i-1][j+1<<(i-1)])
		}
	}
	return sparseTable[T]{st, op}
}

// [l,r) închis la stânga, deschis la dreapta, indexare de la 0
// Returnează op(nums[l:r])
// Complexitate temporală O(1)
func (s sparseTable[T]) query(l, r int) T {
	k := bits.Len(uint(r-l)) - 1
	return s.op(s.st[k][l], s.st[k][r-1<<k])
}

// Exemplu de utilizare
func sparseTableExample() {
	nums := []int{3, 1, 4, 1, 5, 9, 2, 6}
	st := newSparseTable(nums, func(a, b int) int { return max(a, b) })
	fmt.Println(st.query(0, 5)) // 5
	fmt.Println(st.query(1, 1)) // eroare: trebuie să garantăm că l < r
}

//

// Versiune cu indici, interogarea returnează indexul valorii extreme din interval
// https://codeforces.com/problemset/problem/675/E
// - O altă abordare pentru această problemă este stiva monotonă + căutare binară, vezi https://www.luogu.com.cn/problem/solution/CF675E
type stPair struct{ v, i int }
type sparseTableWithIndex [][]stPair

func newSparseTableWithIndex(a []int) sparseTableWithIndex {
	n := len(a)
	sz := bits.Len(uint(n))
	st := make(sparseTableWithIndex, n)
	for i, v := range a {
		st[i] = make([]stPair, sz)
		st[i][0] = stPair{v, i}
	}
	for j := 1; 1<<j <= n; j++ {
		for i := 0; i+1<<j <= n; i++ {
			if a, b := st[i][j-1], st[i+1<<(j-1)][j-1]; a.v <= b.v { // valoarea minimă, la egalitate ia indexul din stânga
				st[i][j] = a
			} else {
				st[i][j] = b
			}
		}
	}
	return st
}

// Interogare interval [l,r), atenție l și r încep de la 0
func (st sparseTableWithIndex) query(l, r int) int {
	k := bits.Len32(uint32(r-l)) - 1
	a, b := st[l][k], st[r-1<<k][k]
	if a.v <= b.v { // valoarea minimă, la egalitate ia indexul din stânga
		return a.i
	}
	return b.i
}

//

// Tabel Sparse Disjunct (Disjoint Sparse Table, DST)
// Algoritm similar: Fereastră glisantă cu două stive
// https://codeforces.com/edu/course/3/lesson/18/3
// https://codeforces.com/edu/course/3/lesson/18/3/practice/contest/619579/problem/A
type disjointSparseTable[T any] struct {
	st [][]T
	op func(T, T) T
}

func newDisjointSparseTable[T any](a []T, op func(T, T) T) disjointSparseTable[T] {
	n := len(a)
	w := bits.Len(uint(n))
	st := make([][]T, w)
	for i := range st {
		st[i] = make([]T, n)
	}
	copy(st[0], a)
	for k := 1; k < w; k++ {
		B := 1 << (k + 1)
		for m := 0; m < n; m += B {
			mid := min(m+1<<k, n)

			// Jumătatea stângă calculează sufixul op
			st[k][mid-1] = a[mid-1]
			for i := mid - 2; i >= m; i-- {
				st[k][i] = op(a[i], st[k][i+1])
			}

			// Jumătatea dreaptă calculează prefixul op
			if mid < n {
				end := min(m+B, n)
				st[k][mid] = a[mid]
				for i := mid + 1; i < end; i++ {
					st[k][i] = op(st[k][i-1], a[i])
				}
			}
		}
	}
	return disjointSparseTable[T]{st, op}
}

// [l,r] interval închis, indexare de la 0
func (s disjointSparseTable[T]) query(l, r int) T {
	if l > r {
		panic("parametru invalid: l > r")
	}
	if l == r {
		return s.st[0][l] // % mod
	}
	k := bits.Len(uint(l^r)) - 1
	return s.op(s.st[k][l], s.st[k][r])
}

//

// Tabel ST bidimensional
// Varianta 1 - Garantează că interogarea este pentru o regiune pătrată
// https://blog.csdn.net/weixin_41162823/article/details/98471161
// https://www.luogu.com.cn/problem/P2216

// Varianta 2 - Interogare pentru lungime și lățime arbitrară
// https://blog.nowcoder.net/n/3eccd1386a8846398d3bee62b485309b
// https://codeforces.com/problemset/problem/1301/E 2500
