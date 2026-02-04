package copypasta

import (
	"cmp"
	. "fmt"
	"io"
	"math"
	"slices"
	"sort"
)

// Pentru explicații despre descompunerea rădăcină, vezi sqrt_decomposition.go

// Algoritmul lui Mo pe Zhihu: https://www.zhihu.com/people/mythly/answers

// Algoritmul lui Mo: Descompunere în Blocuri pentru interogări
// todo Prezentare generală a diferitelor variante ale algoritmului lui Mo
//    https://www.luogu.com.cn/blog/DPair2005/talk-talk-bruh-forces-in-oi
//    https://www.cnblogs.com/WAMonster/p/10118934.html
//    https://ouuan.github.io/post/%E8%8E%AB%E9%98%9F%E5%B8%A6%E4%BF%AE%E8%8E%AB%E9%98%9F%E6%A0%91%E4%B8%8A%E8%8E%AB%E9%98%9F%E8%AF%A6%E8%A7%A3/
//    https://blog.csdn.net/weixin_43914593/article/details/108485396
// todo [Recomandat] Articole și liste de probleme https://www.luogu.com.cn/training/2914
// todo Listă de probleme https://www.luogu.com.cn/training/73984
// https://cp-algorithms.com/data_structures/sqrt_decomposition.html#toc-tgt-8

// Algoritmul lui Mo Standard (fără operații de modificare)
// Video explicativ https://www.bilibili.com/video/BV1p3h3zYEbc/
// Explicație text https://leetcode.cn/problems/threshold-majority-queries/solutions/3740919/mo-dui-suan-fa-hui-gun-mo-dui-pythonjava-x7yw/
// Esența este reducerea numărului de mutări ale capetelor de interval de la O(nm) la O(n√m) prin schimbarea inteligentă a ordinii de răspundere la interogări, unde n este lungimea array-ului și m este numărul de interogări
// Pentru fiecare bloc, capătul drept se mișcă constant spre dreapta sau constant spre stânga în [1,n], în timp ce capătul stâng "oscilează" doar în interiorul blocului
// Pentru fiecare bloc, numărul maxim de mutări ale capătului drept este n, numărul mediu de mutări este n/2, numărul total de mutări este O(n * număr de blocuri) = O(n^2 / dimensiune bloc), cu coeficient între 1/2 ~ 1
// Pentru fiecare interogare, numărul de mutări ale capătului stâng este O(dimensiune bloc), numărul total de mutări este O(m * dimensiune bloc)
// n^2 / dimensiune bloc = m * dimensiune bloc => când dimensiunea blocului este n/√m, numărul total de mutări este optim, fiind O(n√m).
// Pentru date aleatoare, dimensiunea blocului n/√(2m) este mai bună. Vezi https://zhuanlan.zhihu.com/p/1920472309522740969
// Notă 1: Dacă dimensiunea blocului este √n, atunci numărul de mutări este aproximativ (n+m)√n >= 2n√m, egalitate doar când n=m (inegalitate fundamentală), unde partea dreaptă a inegalității este numărul de mutări când dimensiunea blocului este n/√m
// Notă 2: Pentru a preveni ca dimensiunea blocului să fie 0, în cod trebuie să folosim ceil(n/√m)
//
// https://oi-wiki.org/misc/mo-algo/
// Problemă șablon https://www.luogu.com.cn/problem/P1494
// https://www.luogu.com.cn/problem/P2709
// https://www.luogu.com.cn/problem/P4462
// Apare exact de două ori https://www.luogu.com.cn/problem/P7764
// https://www.luogu.com.cn/problem/P5673
// https://ac.nowcoder.com/acm/problem/25458
// Apare de cel puțin două ori https://ac.nowcoder.com/acm/problem/20545
// Apare de cel puțin k ori https://codeforces.com/problemset/problem/375/D
// Apare de cel puțin k ori https://www.codechef.com/problems/KCHIPS
// https://codeforces.com/contest/220/problem/B
// https://atcoder.jp/contests/abc242/tasks/abc242_g
// https://atcoder.jp/contests/abc293/tasks/abc293_g
// Interval mex https://blog.csdn.net/includelhc/article/details/79593496
//     Problemă de construcție inversă https://www.luogu.com.cn/problem/P6852
// https://codeforces.com/contest/86/problem/D
// https://codeforces.com/problemset/problem/617/E 2200
// https://codeforces.com/contest/877/problem/F
// https://atcoder.jp/contests/abc405/tasks/abc405_g Algoritmul lui Mo + Descompunere în Blocuri
// - Problemă similară https://leetcode.cn/problems/kth-smallest-path-xor-sum/
// https://www.codechef.com/problems/QCHEF
func normalMo(a []int, queries [][]int) []int {
	n := len(a)
	nq := len(queries)
	// Notă: Deoarece capătul drept al fiecărui bloc se mișcă în medie n^/(2B) ori, iar capătul stâng se mișcă în total 2qB ori, cei doi de 2 se anulează
	blockSize := int(math.Ceil(float64(n) / math.Sqrt(float64(nq))))
	type moQuery struct{ bid, l, r, qid int } // [l,r)
	qs := make([]moQuery, nq)
	for i, q := range queries {
		// Inputul este indexat de la 1
		l, r := q[0], q[1] // read...
		qs[i] = moQuery{l / blockSize, l, r + 1, i}
	}
	slices.SortFunc(qs, func(a, b moQuery) int {
		if a.bid != b.bid {
			return a.bid - b.bid
		}
		// Sortare cu alternanță par-impar
		if a.bid%2 == 0 {
			return a.r - b.r
		}
		return b.r - a.r
	})

	cnt := 0
	l, r := 1, 1 // Intervalul începe de la 1, pentru a facilita debug-ul
	move := func(idx, delta int) {
		// NOTĂ: Unele probleme au logica strict simetrică când delta este 1 și -1
		// v := a[idx-1]
		// ...
		// cnt += delta
		if delta > 0 {
			cnt++
		} else {
			cnt--
		}
	}
	getAns := func(q moQuery) int {
		// Atenție: q.r este incrementat cu 1, ține cont de asta la calcule
		// sz := q.r - q.l
		// ...
		return cnt
	}
	ans := make([]int, len(qs))
	for _, q := range qs {
		for ; l < q.l; l++ {
			move(l, -1)
		}
		for l > q.l {
			l--
			move(l, 1)
		}
		for ; r < q.r; r++ {
			move(r, 1)
		}
		for r > q.r {
			r--
			move(r, -1)
		}
		ans[q.qid] = getAns(q)
	}
	return ans
}

// Algoritmul lui Mo cu Modificări (suportă modificări punctuale)
// https://oi-wiki.org/misc/modifiable-mo-algo/
// https://codeforces.com/blog/entry/72690
// Problemă șablon Numără culori https://www.luogu.com.cn/problem/P1903
// https://codeforces.com/problemset/problem/940/F
// https://codeforces.com/problemset/problem/1476/G
// todo https://www.codechef.com/FEB17/problems/DISTNUM3
func moWithUpdate(in io.Reader) []int {
	var n, q int
	Fscan(in, &n, &q)
	a := make([]int, n+1) // Începe de la 1, pentru a facilita debug-ul
	for i := 1; i <= n; i++ {
		Fscan(in, &a[i])
	}
	blockSize := int(math.Round(math.Pow(float64(n), 2.0/3)))
	type query struct{ lb, rb, l, r, t, qid int }
	type modify struct{ pos, val int }
	qs := []query{}
	ms := []modify{}
	for ; q > 0; q-- {
		var op string
		if Fscan(in, &op); op[0] == 'Q' {
			var l, r int
			Fscan(in, &l, &r)
			// Convertit la închis-stânga, deschis-dreapta
			qs = append(qs, query{l / blockSize, (r + 1) / blockSize, l, r + 1, len(ms), len(qs)})
		} else {
			var pos, val int
			Fscan(in, &pos, &val)
			ms = append(ms, modify{pos, val})
		}
	}
	sort.Slice(qs, func(i, j int) bool {
		a, b := qs[i], qs[j]
		if a.lb != b.lb {
			return a.lb < b.lb
		}
		if a.rb != b.rb {
			if a.lb&1 == 0 {
				return a.rb < b.rb
			}
			return a.rb > b.rb
		}
		if a.rb&1 == 0 {
			return a.t < b.t
		}
		return a.t > b.t
	})

	const mx int = 1e6 // TODO
	cnt, cc := [mx + 1]int{}, 0
	l, r, now := 1, 1, 0
	add := func(val int) {
		if cnt[val] == 0 {
			cc++
		}
		cnt[val]++
	}
	del := func(val int) {
		cnt[val]--
		if cnt[val] == 0 {
			cc--
		}
	}
	// Notă: Deoarece funcțiile imbricate nu sunt inline, scrierea directă în bucla for now din fluxul principal va fi mult mai rapidă
	timeSlip := func(l, r int) {
		m := ms[now]
		p, v := m.pos, m.val
		if l <= p && p < r {
			del(a[p])
			add(v)
		}
		a[p], ms[now].val = v, a[p]
	}
	getAns := func(q query) int {
		// Atenție: q.r este incrementat cu 1, ține cont de asta la calcule
		// sz := q.r - q.l
		// ...
		return cc
	}
	ans := make([]int, len(qs))
	for _, q := range qs {
		for ; r < q.r; r++ {
			add(a[r])
		}
		for ; l < q.l; l++ {
			del(a[l])
		}
		for l > q.l {
			l--
			add(a[l])
		}
		for r > q.r {
			r--
			del(a[r])
		}
		for ; now < q.t; now++ {
			timeSlip(q.l, q.r)
		}
		for now > q.t {
			now--
			timeSlip(q.l, q.r)
		}
		ans[q.qid] = getAns(q)
	}
	return ans
}

// Algoritmul lui Mo cu Rollback
// Complexitate identică cu Algoritmul lui Mo Standard
// Video explicativ https://www.bilibili.com/video/BV1p3h3zYEbc/
// Explicație text https://leetcode.cn/problems/threshold-majority-queries/solutions/3740919/mo-dui-suan-fa-hui-gun-mo-dui-pythonjava-x7yw/
// https://oi-wiki.org/misc/rollback-mo-algo/
// Discuție despre Algoritmul lui Mo cu Rollback https://www.luogu.com.cn/blog/bfqaq/qian-tan-hui-gun-mu-dui
// todo Algoritmul lui Mo cu Rollback și aplicațiile sale simple https://www.cnblogs.com/Parsnip/p/10969989.html
// Problemă șablon: Moda minimă https://loj.ac/p/6285
// - https://leetcode.cn/problems/threshold-majority-queries/
// - https://ac.nowcoder.com/acm/contest/103151/F
// Problemă șablon https://www.luogu.com.cn/problem/P5906
// Cercetare istorică https://www.luogu.com.cn/problem/AT1219 https://atcoder.jp/contests/joisc2014/tasks/joisc2014_c
// todo https://www.luogu.com.cn/problem/P5386
// todo https://www.luogu.com.cn/problem/P6072
func moWithRollback(a []int, queries [][]int) []int {
	n, m := len(a), len(queries)

	cnt := make([]int, n+1)
	var sum int
	add := func(i int) {
		v := a[i]
		cnt[v]++
		// ...
	}
	getAns := func() int {
		// ...
		return sum
	}

	ans := make([]int, m)
	blockSize := int(math.Ceil(float64(n) / math.Sqrt(float64(m))))
	type query struct{ bid, l, r, qid int } // [l,r)
	qs := []query{}
	for i, q := range queries {
		l, r := q[0], q[1]
		r++ // Închis-stânga, deschis-dreapta
		// Intervale mari offline
		if r-l > blockSize {
			qs = append(qs, query{l / blockSize, l, r, i})
			continue
		}
		// Intervale mici rezolvate prin forță brută
		for j := l; j < r; j++ {
			add(j)
		}
		ans[i] = getAns()
		// Resetează datele ...
		for _, v := range a[l:r] {
			cnt[v] = 0
		}
		sum = 0
	}

	slices.SortFunc(qs, func(a, b query) int { return cmp.Or(a.bid-b.bid, a.r-b.r) })

	l, r := 0, 0
	for i, q := range qs {
		l0 := (q.bid + 1) * blockSize
		if i == 0 || q.bid > qs[i-1].bid {
			l, r = l0, l0
			// Resetează datele ...
			clear(cnt)
			sum = 0
		}

		// Capătul drept se mișcă doar spre dreapta
		for ; r < q.r; r++ {
			add(r)
		}

		// Altele, cum ar fi valorile extreme, le înregistrăm și aici în tmp
		tmp := sum
		// Dacă este un array, putem înregistra astfel
		// for j := q.l; j < l0; j++ { v := a[j]; tmpPos[v] = pos[v] }

		// Deoarece mai jos facem rollback, de fiecare dată l pornește de la l0
		// Parcurge intervalul [q.l, l0)
		for l > q.l {
			l--
			add(l)
		}
		ans[q.qid] = getAns()

		sum = tmp // Rollback
		// Rollback, menține întotdeauna l la poziția l0
		for ; l < l0; l++ {
			// Rollback ...
			v := a[l]
			// pos[v] = tmpPos[v]
			cnt[v]--
		}
	}
	return ans
}

// Algoritmul lui Mo pe Arbori
// Transformare în interogări pe secvențe prin ordonare DFS
// https://oi-wiki.org/misc/mo-algo-on-tree/
// Pentru descompunerea în blocuri pe arbori vezi limitSizeDecomposition în graph_tree.go
// NOTĂ: Pentru Algoritmul lui Mo cu Modificări pe arbori, elimină parametrii din timeSlip și înlocuiește if l <= p && p < r cu if vis[p] https://www.luogu.com.cn/record/46714923
// Problemă șablon Parcul cu dulciuri https://www.luogu.com.cn/problem/P4074
//       https://www.acwing.com/problem/content/2536/ https://www.luogu.com.cn/problem/SP10707
// https://leetcode.cn/problems/minimum-edge-weight-equilibrium-queries-in-a-tree/
func moOnTree(n, root, q int, g [][]int, vals []int) []int {
	vs := make([]int, 0, 2*n)
	tin := make([]int, n)
	tout := make([]int, n)
	var initTime func(v, fa int)
	initTime = func(v, fa int) {
		tin[v] = len(vs)
		vs = append(vs, v)
		for _, w := range g[v] {
			if w != fa {
				initTime(w, v)
			}
		}
		tout[v] = len(vs)
		vs = append(vs, v)
	}
	initTime(root, -1)

	// Logica initTime poate fi îmbinată în DFS-ul care calculează pa și dep
	var getLCA func(int, int) int // Vezi lcaBinarySearch în graph_tree.go

	blockSize := int(math.Ceil(float64(2*n) / math.Sqrt(float64(q)))) // int(math.Round(math.Pow(float64(2*n), 2.0/3)))
	type query struct{ lb, l, r, lca, qid int }
	qs := make([]query, q)
	for i := range qs {
		var v, w int
		//Fscan(in, &v, &w)
		v--
		w--
		if tin[v] > tin[w] {
			v, w = w, v
		}
		if lca := getLCA(v, w); lca != v {
			qs[i] = query{tout[v] / blockSize, tout[v], tin[w] + 1, lca, i}
		} else {
			qs[i] = query{tin[v] / blockSize, tin[v], tin[w] + 1, -1, i}
		}
	}
	sort.Slice(qs, func(i, j int) bool {
		a, b := qs[i], qs[j]
		if a.lb != b.lb {
			return a.lb < b.lb
		}
		if a.lb&1 == 0 {
			return a.r < b.r
		}
		return a.r > b.r
	})

	var k int // Numărul de elemente distincte din vals
	cnt := make([]int, k+1)
	cc := 0
	l, r := 0, 0
	vis := make([]bool, n)
	move := func(v int) {
		x := vals[v]
		vis[v] = !vis[v]
		if vis[v] {
			if cnt[x] == 0 {
				cc++
			}
			cnt[x]++
		} else {
			cnt[x]--
			if cnt[x] == 0 {
				cc--
			}
		}
	}
	getAns := func(q query) int {
		return cc
	}
	ans := make([]int, q)
	for _, q := range qs {
		for ; r < q.r; r++ {
			move(vs[r])
		}
		for ; l < q.l; l++ {
			move(vs[l])
		}
		for l > q.l {
			l--
			move(vs[l])
		}
		for r > q.r {
			r--
			move(vs[r])
		}
		if q.lca >= 0 {
			move(q.lca)
		}
		ans[q.qid] = getAns(q)
		if q.lca >= 0 {
			move(q.lca)
		}
	}
	return ans
}

// Algoritmul lui Mo Offline de Două Ori
// 1. Folosește Algoritmul lui Mo pentru a descompune interogările în blocuri (prima offline)
// 2. Înregistrează mișcările pointerilor stânga și dreapta ai algoritmului lui Mo (a doua offline)
// 3. Folosește un alt algoritm offline pentru a procesa mai eficient mișcările pointerilor
// https://oi-wiki.org/misc/mo-algo-secondary-offline/
// https://www.cnblogs.com/Nero-Claudius/p/MoQueue1.html
// todo https://www.luogu.com.cn/blog/gxy001/mu-dui-er-ci-li-xian
//  https://kewth.github.io/2019/10/16/%E8%8E%AB%E9%98%9F%E4%BA%8C%E6%AC%A1%E7%A6%BB%E7%BA%BF/
//  Perechi inverse pe interval static https://www.luogu.com.cn/problem/P5047
//  https://www.luogu.com.cn/problem/P4887
//  https://www.luogu.com.cn/problem/P5501
//  https://www.luogu.com.cn/problem/P5398
