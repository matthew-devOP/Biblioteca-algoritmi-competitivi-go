package copypasta

import (
	"maps"
	"slices"
	"sort"
)

/* Arbore Indexat Binar (Fenwick Tree / Binary Indexed Tree - BIT)

Arbore Indexat Binar = Arbore de Segmente fără subarbore drept

https://en.wikipedia.org/wiki/Fenwick_tree
【RECOMANDAT】Ghid pentru inventarea BIT! https://leetcode.cn/problems/range-sum-query-mutable/solution/dai-ni-fa-ming-shu-zhuang-shu-zu-fu-shu-lyfll/

Vizualizare https://visualgo.net/zh/fenwicktree

todo De la 0 la infinit, explicație super-detaliată BIT https://www.luogu.com.cn/article/6ewhbfs5
 Optimizări și extensii pentru BIT https://www.luogu.com.cn/article/790vjft4
 BIT cu arbore de valori https://www.luogu.com.cn/article/8uekknpx
https://oi-wiki.org/ds/bit/
https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/FenwickTree.java.html

Template
LC307 https://leetcode.cn/problems/range-sum-query-mutable/
https://www.luogu.com.cn/problem/P3374

Întrebare: Date mai multe intervale, câte perechi de intervale se intersectează?
Răspuns: Sortează după capătul drept crescător. Astfel intervalele parcurse anterior sunt sigur în stânga.
   Apoi interogare [l,r] pentru câte capete drepte ale intervalelor anterioare sunt în [l,r], adică intervalele din stânga care intersectează [l,r].
   Celelalte intervale care intersectează [l,r] vor fi numărate în parcurgerile ulterioare.

https://codeforces.com/problemset/problem/1234/D 1600
https://leetcode.cn/problems/shu-zu-zhong-de-ni-xu-dui-lcof/
https://atcoder.jp/contests/arc075/tasks/arc075_c
Tip Interval Static - Rezolvare Offline
    https://www.luogu.com.cn/problem/P1972
    https://atcoder.jp/contests/abc174/tasks/abc174_f
    https://codeforces.com/problemset/problem/246/E 2400
    https://codeforces.com/problemset/problem/594/D 2500
Permutare LC2179 https://leetcode.cn/problems/count-good-triplets-in-an-array/
- Aceeași idee de permutare LC1713 https://leetcode.cn/problems/minimum-operations-to-make-a-subsequence/
Probleme Recomandate https://cp-algorithms.com/data_structures/fenwick.html#toc-tgt-12
Proprietățile arborelui Fenwick permit interogări și actualizări dinamice de valori extreme pe intervale [1,x] sau [x,n]
    https://codeforces.com/problemset/problem/629/D
    https://codeforces.com/problemset/problem/1635/F
Probleme Bune https://www.luogu.com.cn/problem/P2345 https://www.luogu.com.cn/problem/P5094
Statistici Multi-Variabilă https://codeforces.com/problemset/problem/1194/E
         T4 https://www.nowcoder.com/discuss/1022136
Cel mai mic ordin lexicografic după maximum k interschimbări de litere adiacente
- LC1505 https://leetcode.cn/problems/minimum-possible-integer-after-at-most-k-adjacent-swaps-on-digits/
LC2921 https://leetcode.cn/problems/maximum-profitable-triplets-with-increasing-prices-ii/

https://codeforces.com/problemset/problem/1915/F 1500
https://codeforces.com/problemset/problem/1234/D 1600
https://atcoder.jp/contests/abc157/tasks/abc157_e 1443~CF1600
https://codeforces.com/problemset/problem/627/B 1700 Problemă Template
https://codeforces.com/problemset/problem/652/D 1800 Numărare Incluziune Intervale
https://codeforces.com/problemset/problem/597/C 1900 Număr Subsecvențe Crescătoare lungime k
https://codeforces.com/problemset/problem/961/E 1900 (mai multe soluții)
https://codeforces.com/problemset/problem/2042/D 1900
https://codeforces.com/problemset/problem/629/D 2000
https://codeforces.com/problemset/problem/1288/E 2000 Transformare
https://codeforces.com/problemset/problem/1891/F 2000 Offline Arbore Backtracking
https://codeforces.com/problemset/problem/165/D 2100
https://codeforces.com/problemset/problem/703/D 2100 XOR Interval după Deduplicare
- Legătură https://www.luogu.com.cn/problem/P1972
https://codeforces.com/problemset/problem/1660/F2 2100 Modelare
https://codeforces.com/problemset/problem/1667/B 2100
https://codeforces.com/problemset/problem/301/D 2200 Numărare Perechi Divizibile
https://codeforces.com/problemset/problem/369/E 2200 Tehnici Statistici Interval
https://codeforces.com/problemset/problem/762/E 2200 Discretizare
- https://codeforces.com/problemset/problem/1045/G 2200 Similar 762E
https://codeforces.com/problemset/problem/1194/E 2200 Statistici Multi-Variabilă
https://codeforces.com/problemset/problem/2065/H 2200
https://codeforces.com/problemset/problem/628/E 2300 Număr Forme Z
- https://leetcode.cn/problems/max-black-square-lcci/ Problemă Similară
https://codeforces.com/problemset/problem/1167/F 2300
https://codeforces.com/problemset/problem/1967/C 2300
https://codeforces.com/problemset/problem/12/D 2400 Ordine Parțială 3D
https://codeforces.com/problemset/problem/246/E 2400
https://codeforces.com/problemset/problem/1401/E 2400 Segmente împart dreptunghiul în câte bucăți
https://codeforces.com/problemset/problem/2171/H 2400
https://codeforces.com/problemset/problem/594/D 2500
https://codeforces.com/problemset/problem/992/E 2500 Nastya and King-Shamans  si <= sj * 2，这个不等式至多成立 O(log U) 次
https://codeforces.com/problemset/problem/1334/F 2500
https://codeforces.com/problemset/problem/1635/F 2800
https://codeforces.com/problemset/problem/1446/F 3200
https://atcoder.jp/contests/dp/tasks/dp_q Optimizare DP cu Arbore Fenwick pe Valori
https://atcoder.jp/contests/abc392/tasks/abc392_f Poate fi rezolvat și cu Splay Tree
https://atcoder.jp/contests/abc256/tasks/abc256_f Sume Prefix Multiple
https://atcoder.jp/contests/abc221/tasks/abc221_e
https://atcoder.jp/contests/abc368/tasks/abc368_g
https://www.lanqiao.cn/problems/5131/learning/?contest_id=144
Contribuție https://www.lanqiao.cn/problems/12467/learning/?contest_id=167
https://codeforces.com/gym/101649 I 题
http://poj.org/problem?id=2155
http://poj.org/problem?id=2886

Pentru probleme despre【Inversiuni】, vezi cntInversions mai jos

*/

const fenwickInitVal = 0 // -1e18

type fenwick []int

func newFenwickTree(n int) fenwick {
	t := make(fenwick, n+1)
	for i := range t {
		t[i] = fenwickInitVal
	}
	return t
}

func (fenwick) op(a, b int) int {
	return a + b // max(a, b)
}

// Crește a[i] cu val
// 1<=i<=n
func (t fenwick) update(i int, val int) {
	for ; i < len(t); i += i & -i {
		t[i] = t.op(t[i], val)
	}
}

// Calculează suma prefix a[1] + ... + a[i]
// 1<=i<=n
func (t fenwick) pre(i int) int {
	res := fenwickInitVal
	i = min(i, len(t)-1)
	for ; i > 0; i &= i - 1 {
		res = t.op(res, t[i])
	}
	return res
}

// Calculează suma interval a[l] + ... + a[r]
// 1<=l<=r<=n
func (t fenwick) query(l, r int) int {
	if r < l {
		return 0
	}
	return t.pre(r) - t.pre(l-1)
}

// Găsește al k-lea cel mai mic număr în BIT de valori (k începe de la 1)
// Aici fiecare frunză t[i] reprezintă numărul de apariții al lui i
// Returnează cel mai mic x astfel încât ∑i=[1..x] t[i] >= k
// Idee similară Multiplicării Binare: caută poziții cu ∑<k, apoi +1 = răspuns
// Dacă al k-lea cel mai mic număr nu există, returnează len(t)
// Notă: Pentru BIT obișnuit, echivalent cu lowerBound (primul indice cu prefix sum >= k), vezi https://codeforces.com/problemset/problem/992/E
// https://oi-wiki.org/ds/fenwick/#modificare-punct-interogare-global-al-k-lea-mic
// https://codeforces.com/blog/entry/61364
//
// https://codeforces.com/problemset/problem/1404/C 2300
// https://codeforces.com/problemset/problem/992/E 2500
// https://codeforces.com/problemset/problem/1030/F 2500
// https://atcoder.jp/contests/abc287/tasks/abc287_g
// https://www.luogu.com.cn/problem/P4137 Căutare Binară
// - Codul se găsește în rangeMex de pe această pagină
func (t fenwick) kth(k int) (res int) {
	const height = 17 // bits.Len(uint(n))
	for b := 1 << (height - 1); b > 0; b >>= 1 {
		if nxt := res | b; nxt < len(t) && t[nxt] < k {
			k -= t[nxt]
			res = nxt
		}
	}
	return res + 1
}

// Numărare Puncte 2D Offline
// Pentru fiecare interogare, calculează numărul de puncte în [x1,x2] x [y1,y2]
// Offline: descompune în două interogări mai mici: puncte în [1,x2] x [y1,y2] minus puncte în [1,x1-1] x [y1,y2]
// Enumerează x crescător, actualizând 【BIT de Valori】 și răspunzând la interogări offline
// https://www.luogu.com.cn/problem/P2163
// https://www.luogu.com.cn/problem/P3755
// LC3382 https://leetcode.cn/problems/maximum-area-rectangle-with-point-constraints-ii/
// https://codeforces.com/problemset/problem/1899/G 1900
func areaPointCountOffline(points []struct{ x, y int }, queries []struct{ x1, x2, y1, y2 int }) []int {
	xMap := map[int][]int{} // Toate coordonatele y ale punctelor din aceeași coloană
	yMap := map[int][]int{} // Toate coordonatele x ale punctelor din același rând (nefolosit, poate fi simplificat la []int, apoi sortat și deduplicate pentru ys)
	for _, p := range points {
		x, y := p.x, p.y
		xMap[x] = append(xMap[x], y)
		yMap[y] = append(yMap[y], x)
	}

	// Pentru discretizare
	xs := slices.Sorted(maps.Keys(xMap))
	ys := slices.Sorted(maps.Keys(yMap))

	// Interogări offline
	type data struct{ qid, sign, y1, y2 int }
	qs := make([][]data, len(xs))
	for i, q := range queries {
		x1 := sort.SearchInts(xs, q.x1) // Discretizare, indicii încep de la 0
		x2 := sort.SearchInts(xs, q.x2+1) - 1
		if x1 > x2 {
			continue
		}
		y1 := sort.SearchInts(ys, q.y1)
		y2 := sort.SearchInts(ys, q.y2+1) - 1
		if y1 > y2 {
			continue
		}
		if x1 > 0 {
			qs[x1-1] = append(qs[x1-1], data{i, -1, y1, y2})
		}
		qs[x2] = append(qs[x2], data{i, 1, y1, y2})
	}

	// Răspunde la interogări
	ans := make([]int, len(queries))
	t := make(fenwick, len(ys)+1)
	for i, x := range xs { // Enumerează x crescător
		// Adaugă toate punctele cu coordonata x în arborele Fenwick
		for _, y := range xMap[x] {
			// Discretizare, indicii încep de la 1
			t.update(sort.SearchInts(ys, y)+1, 1) // Greutate punct implicită val=1
		}
		for _, q := range qs[i] {
			// Interogare: numărul de puncte cu x <= x (deja satisfăcut) și y în [y1,y2]
			ans[q.qid] += q.sign * t.query(q.y1+1, q.y2+1) // Indicii încep de la 1
		}
	}
	return ans
}

//

// Versiune cu Diferențe
// Referință: "Ghid Avansat de Programare Competitivă" și "Provocări în Programare Competitivă"
// Folosind array de diferențe, implementează adunare interval și interogare interval în O(log n)
// a[1] = diff[1]
// a[2] = diff[1] + diff[2]
// a[m] = diff[1] + ... + diff[m]
// 所以 a[1] + ... + a[m]
//   = ∑(m-i+1)*diff[i]
//   = (m+1)∑diff[i] - ∑i*diff[i]
// https://ac.nowcoder.com/acm/problem/50454
// https://codeforces.com/problemset/problem/383/C 2000
// https://codeforces.com/problemset/problem/916/E 2400
// todo Diferențe 2D - Cele Șapte Minute ale Creației https://www.luogu.com.cn/problem/P4514
// todo Interogări Offline (grupate pe x și y) https://codeforces.com/contest/1824/problem/D

// [0] menține ∑diff[i]
// [1] menține ∑i*diff[i]
// Pentru o mai bună utilizare a cache-ului, scris ca [][2] în loc de [2][]
type fenwickDiff [][2]int

func newFenwickTreeDiff(n int) fenwickDiff {
	return make(fenwickDiff, n+1)
}

func (t fenwickDiff) _add(i, val int) {
	for iv := i * val; i < len(t); i += i & -i {
		t[i][0] += val
		t[i][1] += iv
	}
}

// a[l] 到 a[r] 增加 val
// 1<=l<=r<=n
func (t fenwickDiff) add(l, r, val int) {
	t._add(l, val)
	t._add(r+1, -val)
}

// Calculează suma prefix a[1] + ... + a[i]
// 1<=i<=n
func (t fenwickDiff) pre(i0 int) int {
	var s0, s1 int
	for i := i0; i > 0; i &= i - 1 {
		s0 += t[i][0]
		s1 += t[i][1]
	}
	return (i0+1)*s0 - s1
}

// Calculează suma interval a[l] + ... + a[r]
// 1<=l<=r<=n
func (t fenwickDiff) query(l, r int) int {
	return t.pre(r) - t.pre(l-1)
}

//

// Arbore Fenwick 2D
// https://codeforces.com/problemset/problem/1093/E 2400 Împărțire pe prima dimensiune, reduce complexitatea spațială de la O(n^2) la O(n^2 / B)
type fenwick2D [][]int

func newFenwickTree2D(n, m int) fenwick2D {
	t := make(fenwick2D, n+1)
	for i := range t {
		t[i] = make([]int, m+1)
	}
	return t
}

// Modificare Punct
func (t fenwick2D) update(x, y, val int) {
	for i := x; i < len(t); i += i & -i {
		for j := y; j < len(t[i]); j += j & -j {
			t[i][j] += val
		}
	}
}

// Suma elementelor în subrectunghiul cu colțul stânga-sus (1,1) și colțul dreapta-jos (x,y)
func (t fenwick2D) pre(x, y int) (res int) {
	for i := x; i > 0; i &= i - 1 {
		for j := y; j > 0; j &= j - 1 {
			res += t[i][j]
		}
	}
	return
}

// Suma elementelor în subrectunghiul cu colțul stânga-sus (x1,y1) și colțul dreapta-jos (x2,y2)
func (t fenwick2D) query(x1, y1, x2, y2 int) int {
	return t.pre(x2, y2) - t.pre(x2, y1-1) - t.pre(x1-1, y2) + t.pre(x1-1, y1-1)
}

// Altă scriere: prima dimensiune [l1,r1], a doua dimensiune [l2,r2]
func (t fenwick2D) query2(l1, r1, l2, r2 int) int {
	return t.pre(r1, r2) - t.pre(r1, l2-1) - t.pre(l1-1, r2) + t.pre(l1-1, l2-1)
}

//

// Arbore Fenwick 2D cu Diferențe
// https://codeforces.com/problemset/problem/869/E 2400
// https://codeforces.com/problemset/problem/341/D 2500 XOR Actualizare Interval Interogare Interval
type fenwickDiff2 [][]int

func newFenwickTreeDiff2(n, m int) fenwickDiff2 {
	t := make(fenwickDiff2, n+1)
	for i := range t {
		t[i] = make([]int, m+1)
	}
	return t
}

func (t fenwickDiff2) add(x, y, val int) {
	for i := x; i < len(t); i += i & -i {
		for j := y; j < len(t[i]); j += j & -j {
			t[i][j] += val
		}
	}
}

// Crește valoarea regiunii din matricea 2D cu colțul stânga-sus (x1,y1) și colțul dreapta-jos (x2,y2) cu val
// Indicii încep de la 1
func (t fenwickDiff2) update(x1, y1, x2, y2, val int) {
	t.add(x1, y1, val)
	t.add(x1, y2+1, -val)
	t.add(x2+1, y1, -val)
	t.add(x2+1, y2+1, val)
}

// Obține valoarea la poziția (x,y) din matricea 2D
// Indicii încep de la 1
func (t fenwickDiff2) get(x, y int) (res int) {
	for i := x; i > 0; i &= i - 1 {
		for j := y; j > 0; j &= j - 1 {
			res += t[i][j]
		}
	}
	return
}

//

func _(n int) {
	tree := make([]int, n+1)
	add := func(i, val int) {
		for ; i < len(tree); i += i & -i {
			tree[i] += val
		}
	}
	sum := func(i int) (res int) {
		for ; i > 0; i &= i - 1 {
			res += tree[i]
		}
		return
	}
	query := func(l, r int) int { return sum(r) - sum(l-1) } // [l,r]

	// Arbore Fenwick cu diferențe, util pentru actualizare interval + interogare punct queryOne(i) = a[i] + sum(i) // a începe de la 1
	// r+1 chiar dacă depășește n nu este problemă, deoarece nu va fi folosit
	// Problemă Template https://www.luogu.com.cn/problem/P3368
	addRange := func(l, r, val int) { add(l, val); add(r+1, -val) } // [l,r]

	// Afișează mex al arborelui Fenwick de valori (definit aici ca primul număr pozitiv lipsă)
	// Atenție: nu pot exista elemente duplicate
	mex := func() (res int) {
		const log = 17 // bits.Len(uint(n))
		for b := 1 << (log - 1); b > 0; b >>= 1 {
			if next := res | b; tree[next] == next {
				res = next
			}
		}
		res++ // mex
		return
	}

	// Optimizare constantă: construire arbore în O(n)
	// https://oi-wiki.org/ds/fenwick/#tricks
	init := func(a []int) { // len(tree) = len(a) + 1
		for i, v := range a {
			i++
			tree[i] += v
			if j := i + i&-i; j < len(tree) {
				tree[j] += tree[i]
			}
		}
	}

	// Indicii array-ului a încep de la 1
	initFrom := func(a []int) {
		for i := 1; i < len(a); i++ {
			if j := i + i&-i; j < len(a) {
				a[j] += a[i]
			}
		}
		tree = a
	}

	// Altă scriere (eficiența este aceeași cu calcularea de două ori)
	// https://www.luogu.com.cn/blog/countercurrent-time/qian-tan-shu-zhuang-shuo-zu-you-hua
	query = func(l, r int) (s int) {
		if l > r {
			panic(9)
		}
		l--
		for ; r > l; r &= r - 1 {
			s += tree[r]
		}
		for ; l > r; l &= l - 1 {
			s -= tree[l]
		}
		return
	}

	{
		// Optimizare Timestamp (folosită pentru multiple seturi de date + arbore Fenwick pe valori) https://oi-wiki.org/ds/fenwick/#optimizare-timestamp
		// https://codeforces.com/problemset/submission/1801/205042964
		const mx int = 1e6
		tree := [mx + 1]int{} // Implicit toate sunt 0
		time := [mx + 1]int{}
		curCase := 1 // Începe de la 1
		upd := func(i int, v int) {
			for ; i <= mx; i += i & -i {
				if time[i] != curCase {
					time[i] = curCase
					tree[i] = 0 // resetare
				}
				tree[i] += v
			}
		}
		pre := func(i int) (res int) {
			for ; i > 0; i &= i - 1 {
				if time[i] == curCase {
					res += tree[i]
				} // Altfel, echivalent cu res += 0
			}
			return
		}
		_, _ = upd, pre
	}

	// Una dintre metodele de calculare a inversiunilor
	// Dacă domeniul lui a este mare, este necesară discretizarea (dar atunci mai bine se folosește merge sort direct)
	// Metoda cu merge sort se găsește în mergeCount din misc.go
	// LCR 170. Numărul Total de Inversiuni de Tranzacționare https://leetcode.cn/problems/shu-zu-zhong-de-ni-xu-dui-lcof/
	// https://www.luogu.com.cn/problem/P1966 Permutare
	// https://www.luogu.com.cn/problem/P2995 Inversiuni Minime Circulare
	// https://codeforces.com/edu/course/2/lesson/4/3/practice/contest/274545/problem/A
	// https://www.luogu.com.cn/blog/203623/sol-p3760-tjoi2017-yi-huo-hu Paritatea inversiunilor
	// - https://ac.nowcoder.com/acm/contest/308/D
	// https://codeforces.com/problemset/problem/911/D 1800
	// https://codeforces.com/problemset/problem/986/B 1800
	// https://codeforces.com/problemset/problem/61/E 1900 Inversiuni Triple
	// https://codeforces.com/problemset/problem/362/C 1900 Extensie
	// https://codeforces.com/problemset/problem/1430/E 1900 reverse
	// https://codeforces.com/problemset/problem/1585/D 1900
	// https://codeforces.com/problemset/problem/540/E 2100 Inversiuni în interval 1e9
	// https://codeforces.com/problemset/problem/1096/F 2300 Extensie: valoarea așteptată a inversiunilor când unele poziții sunt nedeterminate 
	// https://codeforces.com/problemset/problem/220/E 2400 Prefix + Sufix
	// https://codeforces.com/problemset/problem/749/E 2400 Valoare Așteptată Contribuție
	// https://atcoder.jp/contests/abc296/tasks/abc296_f
	// https://atcoder.jp/contests/arc136/tasks/arc136_b
	// https://atcoder.jp/contests/abc396/tasks/abc396_f
	// https://atcoder.jp/contests/arc075/tasks/arc075_c
	// https://atcoder.jp/contests/chokudai_S001/tasks/chokudai_S001_l
	// https://ac.nowcoder.com/acm/problem/20861
	// https://ac.nowcoder.com/acm/contest/73854/G Inversiuni Coprimi Concurs Lunar Alb 87G
	// https://www.codechef.com/problems/DYNAINV?tab=statement
	cntInversions := func(a []int) int {
		n := len(a)
		tree := make([]int, n+1)
		add := func(i int) {
			for ; i <= n; i += i & -i {
				tree[i]++
			}
		}
		sum := func(i int) (res int) {
			for ; i > 0; i &= i - 1 {
				res += tree[i]
			}
			return
		}
		invCnt := 0
		for i, v := range a {
			// Deoarece i începe de la 0, facem sum înainte de add
			invCnt += i - sum(v)
			add(v)
		}
		return invCnt
	}

	// Numărul minim de operații necesare pentru a transforma array-ul a în array-ul b prin interschimbări adiacente
	// Dacă nu este posibil, returnează -1
	// https://atcoder.jp/contests/arc120/tasks/arc120_c
	// LC1850 https://leetcode.cn/problems/minimum-adjacent-swaps-to-reach-the-kth-smallest-number/ 2073
	minSwap := func(a, b []int) (res int) {
		tree := make([]int, len(a)+1)
		add := func(i int) {
			for i++; i < len(tree); i += i & -i {
				tree[i]++
			}
		}
		sum := func(i int) (res int) {
			for ; i > 0; i &= i - 1 {
				res += tree[i]
			}
			return
		}

		pos := map[int][]int{}
		for i, v := range a {
			pos[v] = append(pos[v], i)
		}
		for i, v := range b {
			p := pos[v]
			if len(p) == 0 {
				return -1
			}
			j := p[0]
			pos[v] = p[1:]
			res += i - sum(j)
			add(j)
		}
		return
	}

	_ = []interface{}{
		add, sum, query,
		addRange, mex, init, initFrom, cntInversions, minSwap,
	}
}

// Dat un array a și câteva interogări qs, calculează mex(a[l..r]) pentru fiecare interogare
// a[i]>=0, 1<=l<=r<=n
// Parcurge array-ul a, înregistrează ultima poziție de apariție lastPos a lui a[i] și poziția anterioară prevPos
// Construiește un arbore Fenwick pe valori care menține minimul prefix al lastPos[v]
// Condiția pentru menținerea minimului prefix în arborele Fenwick este ca fiecare modificare să poată doar să scadă, așa că parcurgem de la dreapta la stânga
// Pune interogările offline: sortează (sau grupează) după capătul drept, calculează mex. Principiul se găsește în comentariul de la query din cod
// https://www.luogu.com.cn/problem/P4137
// LC2003 https://leetcode.cn/problems/smallest-missing-genetic-value-in-each-subtree/
// - 需要将 a 转换成 DFS 序且从 0 开始，同时最终答案需要 +1
func rangeMex(a []int, qs []struct{ l, r, i int }) []int {
	const mx int = 1e5 + 2
	// Arbore Fenwick pe valori
	// Aici tree[v] = min{pos[v-lowbit(v)+1], ..., pos[v]}
	tree := [mx]int{}
	for i := range tree {
		tree[i] = 1e9
	}
	// Deoarece indicii arborelui Fenwick trebuie să fie pozitivi, deplasăm toți v cu +1
	update := func(v, pos int) {
		for v++; v < mx; v += v & -v {
			tree[v] = min(tree[v], pos)
		}
	}
	// Conform definiției de mai sus, pentru primul next care satisface condiția if, avem min{pos[1], ..., pos[next]} >= l, adică mex >= next (aici 1~next sunt după deplasarea +1)
	// Următoarele care satisfac if urmează aceeași logică
	query := func(l int) (res int) {
		const log = 17 // bits.Len(uint(mx))
		for b := 1 << (log - 1); b > 0; b >>= 1 {
			if next := res | b; next < mx && tree[next] >= l {
				res = next
			}
		}
		return
	}

	n, m := len(a), len(qs)
	prevPos := make([]int, n)
	lastPos := make([]int, mx)
	for i, v := range a {
		prevPos[i] = lastPos[v]
		lastPos[v] = i + 1
	}
	for v, pos := range lastPos {
		update(v, pos)
	}

	ans := make([]int, m)
	sort.Slice(qs, func(i, j int) bool { return qs[i].r > qs[j].r })
	for i, qi := n-1, 0; i >= 0; i-- {
		for ; qi < m && qs[qi].r == i+1; qi++ {
			ans[qs[qi].i] = query(qs[qi].l)
		}
		update(a[i], prevPos[i])
	}
	return ans
}
