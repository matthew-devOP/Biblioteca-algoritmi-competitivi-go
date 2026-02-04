package copypasta

import (
	. "fmt"
	"io"
	"slices"
)

/* Union-Find (Păduri de Mulțimi Disjuncte)
Union-Find doar cu compresie de cale are complexitatea O(nlogn), aceasta fiind soluția implementată în majoritatea cazurilor
Union-Find doar cu uniune euristică (uniune după adâncime) are de asemenea complexitatea O(nlogn), potrivit pentru scenarii persistente

Un Union-Find doar cu compresie de cale poate construi un arbore binomial (binomial tree)
Explicație combinată cu imagine https://upload.wikimedia.org/wikipedia/commons/c/cf/Binomial_Trees.svg (https://en.wikipedia.org/wiki/Binomial_heap)
De fiecare dată când conectăm rădăcina arborelui binomial la un nou nod izolat, apoi apelăm find pe nodul cel mai adânc
Astfel obținem un arbore aproape identic (singura diferență fiind că rădăcina are un fiu în plus)
Așadar, repetând procesul de mai sus, putem face ca fiecare find să fie de nivel O(logn)

Demonstrația detaliată a complexității temporale vezi în "Introduction to Algorithms"
https://zhuanlan.zhihu.com/p/553192435

Complexitatea temporală sub uniune aleatoare https://www.cis.upenn.edu/~sanjeev/papers/soda14_disjoint_set_union.pdf

Tarjan, a linear-time algorithm for a special case of disjoint set union
https://par.cse.nsysu.edu.tw/resource/paper/2024/240730/A%20Linear-Time%20Algorithm%20for%20a%20Special%20Case%20of%20Disjoint%20Set%20Union.pdf
*/

// Union-Find standard
// Vizualizare https://visualgo.net/zh/ufds
// https://oi-wiki.org/ds/dsu/
// https://cp-algorithms.com/data_structures/disjoint_set_union.html
// Demonstrație complexitate temporală Union-Find https://oi-wiki.org/ds/dsu-complexity/
// Algoritmul RMQ standard și Union-Find liniar pe arbore https://ljt12138.blog.uoj.ac/blog/4874
//
// Vezi și MST în graph.go
//
// https://www.luogu.com.cn/problem/P1111
// https://www.luogu.com.cn/problem/P3367
// https://www.luogu.com.cn/problem/P1967 uniune euristică
// https://codeforces.com/problemset/problem/755/C 1300
// https://codeforces.com/problemset/problem/1167/C 1400
// https://codeforces.com/problemset/problem/2060/E 1500
// https://codeforces.com/problemset/problem/1209/D 1700
// https://codeforces.com/problemset/problem/1411/C 1700
// https://codeforces.com/problemset/problem/371/D 1800
// https://codeforces.com/problemset/problem/2117/G 1900 enumerăm pe cei mari, menținem pe cei mici
// https://codeforces.com/problemset/problem/1726/D 2000 procesare cicluri în graf
// https://codeforces.com/problemset/problem/1851/G 2000 offline
// https://codeforces.com/problemset/problem/87/D 2300
// https://codeforces.com/problemset/problem/593/D 2400 modificare pe o singură muchie, afișează floor(val / produsul ponderilor muchiilor pe cale)
// https://codeforces.com/problemset/problem/990/G 2400
// https://codeforces.com/problemset/problem/1132/G 2400
// https://codeforces.com/problemset/problem/1166/F 2400
// https://codeforces.com/problemset/problem/60/D 2500
// https://codeforces.com/problemset/problem/1253/F 2500 uniune euristică
// https://codeforces.com/problemset/problem/1559/D2 2500 construcție
// https://codeforces.com/problemset/problem/1876/D 2500
// https://codeforces.com/problemset/problem/444/E 2700 maximizare min_{cale} valoarea maximă a ponderilor muchiilor pe cale
// - Dacă se cere "toate muchiile pe cale să fie >= M", atunci păstrăm muchiile >= M, ștergem muchiile < M, astfel calea poate fi doar în aceeași componentă conexă
// - Dacă se cere "să existe o muchie pe cale >= M", atunci păstrăm muchiile < M, ștergem muchiile >= M, astfel capetele căii trebuie să fie în componente conexe diferite, făcând ca calea să treacă prin muchii >= M
// https://atcoder.jp/contests/abc304/tasks/abc304_e transformare
// https://atcoder.jp/contests/abc238/tasks/abc238_e transformare
// https://atcoder.jp/contests/abc279/tasks/abc279_f după merge, from mai este util 
// https://atcoder.jp/contests/abc383/tasks/abc383_e
// https://atcoder.jp/contests/abc392/tasks/abc392_e
// https://atcoder.jp/contests/arc097/tasks/arc097_b
// Union-Find+permutare LC2459 https://leetcode.cn/problems/sort-array-by-moving-items-to-empty-space/
// Graf dual LC3235 https://leetcode.cn/problems/check-if-the-rectangle-corner-is-reachable/
//
// Union-Find cu factori primi, Union-Find pentru GCD>1
// Preprocesare factori primi (vezi primeDivisorsAll în math.go)
// Enumerăm factorii primi p ai lui a[i], folosim pre[p] pentru a înregistra indicele precedent al factorului prim (inițializat la -1), apoi merge(i, pre[p]) dacă pre[p] > 0
// - [2709. Traversare cel mai mare divizor comun](https://leetcode.cn/problems/greatest-common-divisor-traversal/) 2172
// - [1627. Conectivitate graf cu prag](https://leetcode.cn/problems/graph-connectivity-with-threshold/) 2221
// - [952. Dimensiunea maximă a componentei după factor comun](https://leetcode.cn/problems/largest-component-size-by-common-factor/) 2272
//       distanța dintre indici are limită superioară https://codeforces.com/contest/1978/problem/F
// - [1998. Sortare array după cel mai mare divizor comun](https://leetcode.cn/problems/gcd-sort-of-an-array/) 2429
//
// Folosit pentru a găsi cel mai mare element rămas <= x
// https://codeforces.com/problemset/problem/2101/C 2200
//
// Marcare array/uniune de intervale
// - Modelul clasic este colorarea prin acoperire a intervalului unidimensional, rezolvat prin inversare+Union-Find
// - Suplimentar pentru cazul bidimensional (fără Union-Find): LC2718 https://leetcode.cn/problems/sum-of-matrix-after-queries/
// https://codeforces.com/problemset/problem/1791/F 1500
// https://codeforces.com/problemset/problem/1041/C 1600
// https://codeforces.com/problemset/problem/827/A 1700
// https://codeforces.com/problemset/problem/1157/E 1700
// https://codeforces.com/problemset/problem/724/D 1900
// https://codeforces.com/problemset/problem/899/E 2000 se poate folosi și listă dublu înlănțuită
// https://codeforces.com/problemset/problem/2018/D 2200
// https://codeforces.com/problemset/problem/1132/G 2400
// https://codeforces.com/problemset/problem/827/D 2700
// https://atcoder.jp/contests/abc380/tasks/abc380_e 1230
// https://www.codechef.com/problems/REMSUBARR
//
// Arbore+ordine ponderi noduri/muchii
// LC2421 https://leetcode.cn/problems/number-of-good-paths/
// https://codeforces.com/problemset/problem/87/D 2300
// Metoda contribuției https://codeforces.com/problemset/problem/915/F
// Metoda contribuției https://atcoder.jp/contests/abc214/tasks/abc214_d
//
// Problema colectării apei https://codeforces.com/problemset/problem/371/D
// LC407 colectare apă de ploaie 3D https://leetcode.cn/problems/trapping-rain-water-ii/
// - https://www.luogu.com.cn/problem/P5930 
// Numărul minim de muchii care trebuie șterse pentru ca anumite noduri să nu fie în ciclu https://ac.nowcoder.com/acm/contest/7780/C
// todo https://codeforces.com/problemset/problem/292/D
// Uniune arbitrară+uniune de intervale https://codeforces.com/problemset/problem/566/D
// Adăugare dinamică de noduri https://codeforces.com/contest/1494/problem/D
// Transformare de gândire https://nanti.jisuanke.com/t/43488
//         https://codeforces.com/problemset/problem/1012/B
//         https://codeforces.com/problemset/problem/1466/F
// https://codeforces.com/problemset/problem/455/C 2100
// Sumă prefix, sumă sufix https://codeforces.com/problemset/problem/292/D
// Menținere arbore sau arbore cu ciclu de bază https://codeforces.com/problemset/problem/859/E
// Calculare rank matrice https://codeforces.com/problemset/problem/650/C LC1632 https://leetcode.cn/problems/rank-transform-of-a-matrix/submissions/
// Tehnică de sortare pe grupuri LC1998 https://leetcode.cn/problems/gcd-sort-of-an-array/
// Set de probleme https://blog.csdn.net/weixin_43914593/article/details/104108049 Analiză tematică competiții de algoritmi (3): Union-Find
// Transformare https://codeforces.com/problemset/problem/1253/D
// Discret + patru direcții Kick Start 2019 Round C Wiggle Walk https://codingcompetitions.withgoogle.com/kickstart/round/0000000000050ff2/0000000000150aac#analysis
// Conservarea abilității+offline https://codeforces.com/contest/1851/problem/G
// todo https://codeforces.com/contest/884/problem/E
// https://codeforces.com/problemset/problem/1416/D 2600 arbore de reconstrucție DSU

// Șablon ușor
// Folosește implementare non-recursivă, mai eficientă
// Notă: atât non-recursiv cât și recursiv sunt două traversări
func _(n int) {
	fa := make([]int, n)
	for i := range fa {
		fa[i] = i
	}
	find := func(x int) int {
		rt := x
		for fa[rt] != rt {
			rt = fa[rt]
		}
		for fa[x] != rt {
			fa[x], x = rt, fa[x]
		}
		return rt
	}
	merge := func(from, to int) { fa[find(from)] = find(to) }

	_ = merge
}

// Implementare cu marcaj temporal, potrivită pentru scenarii care necesită inițializare frecventă a Union-Find mic
// https://codeforces.com/problemset/problem/990/G
func _(n int) {
	time := make([]int, n)
	var now int // nu poate fi egal cu 0
	fa := make([]int, n)
	size := make([]int, n)
	find := func(x int) int {
		rt := x
		for {
			if time[rt] != now {
				time[rt] = now
				fa[rt] = rt
				size[rt] = 1
			}
			if fa[rt] == rt {
				break
			}
			rt = fa[rt]
		}
		for fa[x] != rt {
			fa[x], x = rt, fa[x]
		}
		return rt
	}
	_ = find
}

type unionFind struct {
	fa     []int
	groups int // numărul de componente conexe
}

func newUnionFind(n int) unionFind {
	fa := make([]int, n) // n+1
	for i := range fa {
		fa[i] = i
	}
	return unionFind{fa, n}
}

// Versiune non-recursivă
func (u unionFind) find(x int) int {
	root := x
	for u.fa[root] != root {
		root = u.fa[root]
	}
	for u.fa[x] != root {
		u.fa[x], x = root, u.fa[x]
	}
	return root
}

// Versiune recursivă
func (u unionFind) findR(x int) int {
	if u.fa[x] != x {
		u.fa[x] = u.findR(u.fa[x])
	}
	return u.fa[x]
}

// newRoot = -1 indică că nu a avut loc uniunea
func (u *unionFind) merge(from, to int) (newRoot int) {
	x, y := u.find(from), u.find(to)
	if x == y {
		return -1
	}
	u.fa[x] = y
	u.groups--
	return y
}

func (u unionFind) same(x, y int) bool {
	return u.find(x) == u.find(y)
}

// Codul de mai jos poate fi copiat în competiții

func _(n int) {
	fa := make([]int, n) // n+1
	for i := range fa {
		fa[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if fa[x] != x {
			fa[x] = find(fa[x])
		}
		return fa[x]
	}
	merge := func(from, to int) { fa[find(from)] = find(to) }
	same := func(x, y int) bool { return find(x) == find(y) }

	// Mereu unire în arborele cu reprezentant mai mare
	mergeBig := func(from, to int) int {
		ff, ft := find(from), find(to)
		if ff > ft {
			ff, ft = ft, ff
		}
		fa[ff] = ft
		return ft
	}

	{
		// Union-Find cu tabelă de dispersie
		// https://www.luogu.com.cn/problem/P1955
		// LC947 https://leetcode.cn/problems/most-stones-removed-with-same-row-or-column/
		// https://codeforces.com/problemset/problem/506/D 2400
		// Implementare similară vezi https://codeforces.com/problemset/submission/506/247878263
		fa := map[int]int{}
		groups := 0
		var find func(int) int
		find = func(x int) int {
			fx, ok := fa[x]
			if !ok {
				fa[x] = x
				fx = x
				groups++
			}
			if fx != x {
				fa[x] = find(fx)
				return fa[x]
			}
			return x
		}

		// merge, și returnează noul root
		merge := func(from, to int) int {
			x, y := find(from), find(to)
			if x == y {
				return -2e9
			}
			fa[x] = y
			groups--
			return y
		}

		_ = merge
	}

	// Union-Find pentru intervale / Union-Find pentru colorare / Union-Find pentru vopsire pereți
	// LC1851 https://leetcode.cn/problems/minimum-interval-to-include-each-query/ 2286
	// - Variantă: trimite suplimentar array-ul nums, calculează cel mai scurt intervals[i] care conține elemente cu valoarea queries[i]
	// LC2158 https://leetcode.cn/problems/amount-of-new-area-painted-each-day/
	// https://codeforces.com/problemset/problem/371/D 1800 problemă clasică
	// https://codeforces.com/problemset/problem/2020/D 1800
	// https://codeforces.com/problemset/problem/724/D 1900
	// https://codeforces.com/problemset/problem/1687/C 2500 BFS
	// https://codeforces.com/problemset/problem/827/D 2700
	markRange := func(l, r int) {
		// interval închis [l,r]
		// uf necesită spațiu n+1 (sau n+2, dacă indicii încep de la 1)
		// Atenție, punctul de start trebuie neapărat i := find(l)
		to := find(r + 1)
		for i := find(l); i <= r; i = find(i + 1) {
			// marchează i ...
			fa[i] = to
		}
	}

	//rangeFullMerged := func() bool { return find(0) == n }

	// Numărul de componente conexe
	// countRoots > 1 înseamnă că întregul graf nu este conex
	countRoots := func(st int) (cnt int) {
		for i := st; i < len(fa); i++ {
			if find(i) == i {
				cnt++
			}
		}
		return
	}

	// Toți reprezentanții
	getRoots := func() (roots []int) {
		for i := range fa {
			if find(i) == i {
				roots = append(roots, i)
			}
		}
		return
	}

	// Componente conexe
	getComps := func() (comps map[int][]int) {
		comps = map[int][]int{}
		for i := range fa {
			f := find(i)
			comps[f] = append(comps[f], i)
		}
		return
	}

	// Sortare numerelor din aceeași componentă conexă în ordine crescătoare
	// https://codeforces.com/contest/1971/problem/G
	sortCC := func(a []int) {
		n := len(a)
		comps := make([][]int, n)
		for i := 0; i < n; i++ {
			rt := find(i)
			comps[rt] = append(comps[rt], i)
		}
		for _, cc := range comps {
			if cc == nil {
				continue
			}
			// Atenție, cc este deja sortat
			// Colectăm elementele din componenta conexă, sortăm, apoi reumplutăm
			b := make([]int, len(cc))
			for ci, i := range cc {
				b[ci] = a[i]
			}
			slices.Sort(b)
			for ci, i := range cc {
				a[i] = b[ci]
			}
		}
	}

	{
		// Uniune după rang
		rank := make([]int, n)
		merge := func(x, y int) {
			x, y = find(x), find(y)
			if x == y {
				return
			}
			if rank[x] > rank[y] {
				x, y = y, x
			}
			fa[x] = y
			if rank[x] == rank[y] {
				rank[y]++
			}
		}
		_ = merge
	}

	_ = []interface{}{merge, same, mergeBig, markRange, getRoots, countRoots, getComps, sortCC}
}

// Implementare cu Union-Find a ștergerii, găsirii predecesorului și găsirii succesorului în mulțimi ordonate
// Nu se poate construi un arbore binomial, complexitatea amortizată per operație este O(1)
// LC https://leetcode.cn/problems/block-placement-queries/
type delUf struct {
	left  []int
	right []int
}

func newDelUf(n int) delUf {
	// Folosim 0 și n+1 ca santinele
	// Dacă există ștergere a lui 0, gândește-te dacă există cazuri speciale
	left := make([]int, n+2)
	right := make([]int, n+2)
	for i := range left {
		left[i] = i
		right[i] = i
	}
	return delUf{left, right}
}

func (f delUf) _find(fa []int, x int) int {
	if fa[x] != x {
		fa[x] = f._find(fa, fa[x])
	}
	return fa[x]
}

// Șterge x
func (f delUf) delete(x int) {
	if f._find(f.left, x) != x { // x a fost deja șters
		return
	}
	f.left[x] = x - 1
	f.right[x] = x + 1
}

// Găsire predecesor: returnează cel mai mare element strict mai mic decât x
func (f delUf) prev(x int) int {
	if x <= 0 {
		panic("x must be positive")
	}
	return f._find(f.left, x-1)
}

// Găsire succesor: returnează cel mai mic element strict mai mare decât x
func (f delUf) next(x int) int {
	return f._find(f.right, x+1)
}

//

// Union-Find bidimensional
type ufPoint struct{ x, y int } // int32
type uf2d map[ufPoint]ufPoint

func (u uf2d) find(x ufPoint) ufPoint {
	if f, ok := u[x]; ok && f != x {
		u[x] = u.find(f)
		return u[x]
	}
	return x
}
func (u uf2d) merge(from, to ufPoint) { u[u.find(from)] = u.find(to) }

// Kick Start 2019C - Wiggle Walk https://codingcompetitions.withgoogle.com/kickstart/round/0000000000050ff2/0000000000150aac
func moveRobot(start ufPoint, command string) ufPoint {
	p := start
	w, n, e, s := uf2d{}, uf2d{}, uf2d{}, uf2d{}
	for _, c := range command {
		// Atenție, aici este matrice
		w.merge(p, ufPoint{p.x, p.y - 1})
		n.merge(p, ufPoint{p.x - 1, p.y})
		e.merge(p, ufPoint{p.x, p.y + 1})
		s.merge(p, ufPoint{p.x + 1, p.y})
		switch c {
		case 'W':
			p = w.find(p)
		case 'N':
			p = n.find(p)
		case 'E':
			p = e.find(p)
		default:
			p = s.find(p)
		}
	}
	return p
}

// Union-Find cu ponderi pe noduri
// Poate menține dimensiunea mulțimii, valori extreme, XOR, GCD etc.
// https://codeforces.com/edu/course/2/lesson/7/1/practice/contest/289390/problem/B
// https://codeforces.com/problemset/problem/1609/D
// LC1562 https://leetcode.cn/problems/find-latest-group-of-size-m/
// Implementare cu tabelă de dispersie https://leetcode.cn/problems/groups-of-strings/
// https://atcoder.jp/contests/arc107/tasks/arc107_c
// https://atcoder.jp/contests/abc372/tasks/abc372_e
func _(n int) {
	groups := n
	maxSize := 1
	fa := make([]int, n) // n+1
	sz := make([]int, len(fa))
	for i := range fa {
		fa[i] = i
		sz[i] = 1
	}
	var find func(int) int
	find = func(x int) int {
		if fa[x] != x {
			fa[x] = find(fa[x])
		}
		return fa[x]
	}
	// newRoot = -1 indică că nu a avut loc uniunea
	merge := func(from, to int) (newRoot int) {
		from, to = find(from), find(to)
		if from == to {
			return -1
		}
		fa[from] = to
		sz[to] += sz[from]
		//sz[from] = 0 // Unele probleme necesită să garanteze că suma totală sz rămâne constantă (de ex. CF1609D)
		if sz[to] > maxSize {
			maxSize = sz[to]
		}
		groups--
		return to
	}
	same := func(x, y int) bool { return find(x) == find(y) }
	size := func(x int) int { return sz[find(x)] }

	_ = []interface{}{merge, same, size}
}

// Union-Find cu ponderi pe muchii (Union-Find pentru tipuri)
// Esența constă în:
//    2 ------ 4
//   /        /
//  1 ------ 3
// Dacă știm distanța 1->2 și distanța 3->4, acum ți se dă distanța 1->3
// Deoarece distanțele 1->3->4 și 1->2->4 sunt egale (echivalent cu două căi de la 1 la 4)
// Atunci se poate deduce că distanța 2->4 este (1->3) + (3->4) - (1->2)
//
// https://www.bilibili.com/video/av68342657?p=2
// https://cp-algorithms.com/data_structures/disjoint_set_union.html#toc-tgt-11
// https://cp-algorithms.com/data_structures/disjoint_set_union.html#toc-tgt-12
// https://oi-wiki.org/ds/dsu/#_9
//
// Problemă șablon https://codeforces.com/problemset/problem/1850/H 1700
//                https://codeforces.com/problemset/problem/1074/D 2400? 1700!
//                https://atcoder.jp/contests/arc015/tasks/arc015_3
//                https://codeforces.com/edu/course/2/lesson/7/2/practice/contest/289391/problem/D
// https://www.luogu.com.cn/problem/P2024 [NOI2001] Lanț alimentar
// https://www.luogu.com.cn/problem/P1955 [NOI2015] Analiză automată program
// https://www.luogu.com.cn/problem/P5937
// https://codeforces.com/edu/course/2/lesson/7/2/practice/contest/289391/problem/J Union-Find pentru tipuri: prima muchie care nu poate forma graf bipartit 
// https://codeforces.com/problemset/problem/1594/D 1700 Union-Find pentru tipuri
// https://codeforces.com/problemset/problem/766/D 2000 Union-Find pentru tipuri
// https://codeforces.com/problemset/problem/1615/D 2200
// https://codeforces.com/problemset/problem/1147/D 2400 Union-Find pentru tipuri
// https://codeforces.com/problemset/problem/1290/C 2400 Union-Find pentru tipuri + menținere dimensiune mulțime 
// https://codeforces.com/problemset/problem/1713/E 2400 transformare
// Ponderi pe muchii: https://codeforces.com/edu/course/2/lesson/7/1/practice/contest/289390/problem/C
// Ponderi pe muchii: LC399 evaluare diviziune https://leetcode.cn/problems/evaluate-division/
//      LC2307 https://leetcode.cn/problems/check-for-contradictions-in-equations/ se poate și cu DFS
// https://codeforces.com/problemset/problem/1788/F 2500
// https://atcoder.jp/contests/abc396/tasks/abc396_e XOR
func _(n int) {
	// Notă: când kinds este 2 se poate folosi XOR în loc de adunare/scădere
	const kinds = 3
	fa := make([]int, n) // n+1
	for i := range fa {
		fa[i] = i
	}
	dis := make([]int, len(fa)) // dis[i] reprezintă distanța de la i la rădăcina mulțimii sale (reprezentant)
	var find func(int) int
	find = func(x int) int {
		if fa[x] != x {
			rt := find(fa[x])
			dis[x] += dis[fa[x]] // **modifică în funcție de problemă**
			fa[x] = rt
		}
		return fa[x]
	}
	same := func(x, y int) bool { return find(x) == find(y) }
	delta := func(x, y int) int {
		if !same(x, y) { // dacă problema garantează same, poate fi eliminat
			return -1
		}
		find(x)
		find(y)
		return ((dis[x]-dis[y])%kinds + kinds) % kinds
	}
	merge := func(from, to int, d int) bool { // returnează dacă există contradicție cu condițiile cunoscute
		if fFrom, fTo := find(from), find(to); fFrom != fTo {
			dis[fFrom] = d + dis[to] - dis[from]
			fa[fFrom] = fTo
			return true
		}
		return delta(from, to) == d
	}

	// Numărarea fiecărui tip în fiecare mulțime
	cnt := make([][kinds]int, len(fa))
	for i := range fa {
		cnt[find(i)][dis[i]%kinds]++
	}

	// Versiune discretizată
	faMap, disMap := map[int]int{}, map[int]int{}
	find = func(x int) int {
		if fx, ok := faMap[x]; ok && fx != x {
			ffx := find(fx)
			disMap[x] += disMap[fx]
			faMap[x] = ffx
			return ffx
		}
		return x
	}

	_ = []interface{}{merge, same, delta}
}

// Union-Find persistentă
// Necesită dezactivare GC: func init() { debug.SetGCPercent(-1) }
// Problemă șablon https://www.luogu.com.cn/problem/P3402
type pufNode struct {
	lo, ro  *pufNode
	l, r    int
	fa, dep int
}

// t := make([]*pufNode, 1, maxVersion+1)
// t[0] = buildPUF(1, n)
func buildPUF(l, r int) *pufNode {
	o := &pufNode{l: l, r: r}
	if l == r {
		o.fa = l
		return o
	}
	m := (l + r) >> 1
	o.lo = buildPUF(l, m)
	o.ro = buildPUF(m+1, r)
	return o
}

func (o *pufNode) _find(x int) *pufNode {
	if o.l == o.r {
		return o
	}
	if m := o.lo.r; x <= m {
		return o.lo._find(x)
	}
	return o.ro._find(x)
}

func (o *pufNode) find(x int) *pufNode {
	f := o._find(x)
	if f.fa == x {
		return f
	}
	return o.find(f.fa)
}

// Atenție, pentru a copia un pufNode, receptorul aici nu este pointer
func (o pufNode) setFa(from, to int) *pufNode {
	if o.l == o.r {
		o.fa = to
		return &o
	}
	if m := o.lo.r; from <= m {
		o.lo = o.lo.setFa(from, to)
	} else {
		o.ro = o.ro.setFa(from, to)
	}
	return &o
}

func (o *pufNode) addDep(x int) {
	if o.l == o.r {
		o.dep++
		return
	}
	if m := o.lo.r; x <= m {
		o.lo.addDep(x)
	} else {
		o.ro.addDep(x)
	}
}

// Uniune euristică: unim arborele cu adâncime mai mică în cel cu adâncime mai mare. Dacă adâncimile sunt egale, adâncimea după uniune crește cu unu
func (o *pufNode) merge(x, y int) *pufNode {
	from, to := o.find(x), o.find(y)
	if from.fa == to.fa {
		return o
	}
	if from.dep > to.dep {
		from, to = to, from
	}
	p := o.setFa(from.fa, to.fa)
	if from.dep == to.dep {
		p.addDep(to.fa)
	}
	return p
}

// Union-Find revocabilă, Union-Find cu rollback
// https://en.wikipedia.org/wiki/Dynamic_connectivity
// https://codeforces.com/gym/100551/problem/A
// https://codeforces.com/edu/course/2/lesson/7/3/practice/contest/289392/problem/C
// https://loj.ac/p/121
// https://atcoder.jp/contests/abc302/tasks/abc302_h (bazat pe https://atcoder.jp/contests/arc111/tasks/arc111_b)
// https://www.luogu.com.cn/problem/P5631
// https://codeforces.com/contest/891/problem/C
// https://codeforces.com/problemset/problem/1217/F
// https://codeforces.com/contest/1681/problem/F
// Dynamic connectivity contest https://codeforces.com/gym/100551
// Aplicații: conectivitate dinamică în graf offline (calculare număr CC sau verificare dacă v și w sunt conectați)
// todo https://codeforces.com/contest/2069/problem/F
func dynamicConnectivity(in io.Reader, n, q int) (ans []int) {
	if q == 0 {
		return
	}

	type edge struct{ v, w int }
	type query struct {
		e edge
		t int
		// fie i indicele query în qs
		// t > i înseamnă că operația de adăugare muchie la momentul i corespunde timpului de ștergere muchie t
		// t < i înseamnă că operația de ștergere muchie la momentul i corespunde timpului de adăugare muchie t
	}
	qs := make([]query, q)
	addTime := map[edge]int{}
	for i := range qs {
		var op string
		if Fscan(in, &op); op[0] == '?' {
			qs[i].t = -1 // indică că trebuie afișat răspunsul
			continue
		}
		var v, w int
		Fscan(in, &v, &w)
		if v > w {
			v, w = w, v
		}
		e := edge{v, w}
		qs[i].e = e
		if op[0] == '+' {
			addTime[e] = i
		} else {
			addT := addTime[e]
			delete(addTime, e)
			qs[i].t = addT
			qs[addT].t = i
		}
	}
	for e, t := range addTime {
		qs[t].t = len(qs)
		qs = append(qs, query{e, t})
	}

	cc := n
	fa := make([]int, n+1)
	sz := make([]int, n+1)
	for i := range fa {
		fa[i] = i
		sz[i] = 1
	}
	undo := []int{}
	find := func(x int) int {
		for x != fa[x] {
			x = fa[x] // nu facem compresie de cale, pentru a facilita revocarea
		}
		return x
	}
	merge := func(e edge) {
		x, y := find(e.v), find(e.w)
		if x == y {
			return
		}
		if sz[x] > sz[y] {
			x, y = y, x
		}
		fa[x] = y
		sz[y] += sz[x]
		undo = append(undo, x)
		cc--
	}
	rollbackTo := func(k int) {
		for len(undo) > k {
			x := undo[len(undo)-1]
			undo = undo[:len(undo)-1]
			sz[fa[x]] -= sz[x]
			fa[x] = x
			cc++
		}
	}

	var f func(l, r int)
	f = func(l, r int) {
		if l+1 == r {
			if qs[l].t < 0 {
				ans = append(ans, cc)
				//ans = append(ans, find(qs[l].e.v) == find(qs[l].e.w))
			}
			return
		}
		mid := (l + r) >> 1
		initSize := len(undo)
		// Înainte de a parcurge [l,mid), conectăm toate muchiile conectate înainte de momentul l și care nu sunt șterse înainte de momentul mid
		for _, q := range qs[mid:r] {
			if q.t < l {
				merge(q.e)
			}
		}
		f(l, mid)
		rollbackTo(initSize)
		// Înainte de a parcurge [mid,r), conectăm toate muchiile conectate înainte de momentul mid și care nu sunt șterse înainte de momentul r
		for _, q := range qs[l:mid] {
			if q.t >= r {
				merge(q.e)
			}
		}
		f(mid, r)
		rollbackTo(initSize)
	}
	f(0, len(qs))

	return
}
