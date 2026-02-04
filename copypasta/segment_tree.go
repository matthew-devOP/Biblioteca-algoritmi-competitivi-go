package copypasta

import (
	"math/bits"
	"slices"
	"sort"
)

// Din perspectiva Căutării Binare pe Arbore de Segmente, te ajută să înțelegi Arborii de Segmente https://www.bilibili.com/video/BV15gRaYZE5o
// Arbore de Segmente cu Lazy Propagation (începe de la 13:30) https://www.bilibili.com/video/BV15D4y1G7ms
// Vizualizare https://visualgo.net/zh/segmenttree
// 《Ghid Avansat de Competiții Algoritmice》secțiunile 0x43 și 0x48
// https://oi-wiki.org/ds/seg/
// https://cp-algorithms.com/data_structures/segment_tree.html
// [Monoid 幺半群] Generalizing Segment Trees https://sharmaeklavya2.github.io/blog/generalizing-segment-trees.html
// Rezumat destul de detaliat https://www.acwing.com/blog/content/1684/
// Arbore de Segmente Avansat Partea 1 https://www.luogu.com.cn/blog/AlexWei/Segment-Tree-Part-1
// https://codeforces.com/blog/entry/18051
// https://codeforces.com/blog/entry/89313
// https://codeforces.com/blog/entry/15890
// Arbore de Segmente Eficient crazySegmentTree https://codeforces.com/blog/entry/89399 todo
// https://en.algorithmica.org/hpc/data-structures/segment-trees/
// Folosirea Arborilor de Segmente ca STL https://zhuanlan.zhihu.com/p/459679512 https://zhuanlan.zhihu.com/p/459880950
// Arbore de Segmente cu Spațiu Dublu (Array) https://www.cnblogs.com/chy-2003/p/11815396.html
// Colecție de Probleme Bizare cu Arbori de Segmente https://zhuanlan.zhihu.com/p/124181375
// Lista de Probleme Arbori de Segmente de la Limit https://www.luogu.com.cn/training/1124
// [Listă Probleme] Utilizări Avansate ale Arborilor de Segmente https://www.luogu.com.cn/training/221#problems todo
// Offline Range MEX queries in O(log n) https://codeforces.com/blog/entry/117688 todo

// https://www.luogu.com.cn/problem/P2068 Problemă Template (poate fi rezolvată și cu Arbore Fenwick)
// https://codeforces.com/problemset/problem/2050/F 1700 GCD
// https://codeforces.com/problemset/problem/914/D 1900 GCD
// https://codeforces.com/problemset/problem/380/C 2000 Cea mai lungă subsecvență de paranteze pe interval
// https://codeforces.com/contest/474/problem/E 2000 Valoare extremă și indicele ei
// https://codeforces.com/problemset/problem/522/D 2000 Lungimea minimă a segmentului pe interval
// https://codeforces.com/problemset/problem/920/F 2000 Rădăcină pătrată (poate fi rezolvată și cu Union-Find)
// - https://www.luogu.com.cn/problem/P4145
// - http://acm.hdu.edu.cn/showproblem.php?pid=4027
// https://codeforces.com/problemset/problem/1514/D 2000 Majority element absolut pe interval și numărul de apariții (Algoritmul de Vot Boyer-Moore)
// - LC169 https://leetcode.cn/problems/majority-element/
// - LC1157 https://leetcode.cn/problems/online-majority-element-in-subarray/
// - https://www.luogu.com.cn/problem/P3567
// - https://www.luogu.com.cn/problem/P3765
// https://codeforces.com/problemset/problem/703/D 2100 XOR al elementelor unice pe interval
// - Relație https://www.luogu.com.cn/problem/P1972
// https://codeforces.com/problemset/problem/1567/E 2200 Numărul de subarray-uri continuu crescătoare pe interval todo
// https://codeforces.com/problemset/problem/1179/C 2200
// https://codeforces.com/problemset/problem/1906/F 2200 Suma maximă a subarray-ului (nevid) offline
// https://codeforces.com/problemset/problem/438/D 2300 Modulo
// https://codeforces.com/problemset/problem/1093/G 2300 Manhattan k-dimensional (modificare punct + max interval)
// https://codeforces.com/problemset/problem/498/D 2400
// https://codeforces.com/problemset/problem/524/E 2400 Linie de scanare
// https://codeforces.com/problemset/problem/1187/D 2400 Problemă bună de transformare
// https://codeforces.com/problemset/problem/1326/E 2400
// https://codeforces.com/problemset/problem/1401/F 2400 Swap & reverse pe interval
// - Asociază cu gândirea recursivă pentru reverse bit
// https://codeforces.com/problemset/problem/1436/E 2400 MEX al MEX-urilor tuturor subarray-urilor
// MEX pe interval https://www.luogu.com.cn/problem/P4137
// - O abordare este offline + căutare binară pe arbore de segmente https://www.luogu.com.cn/blog/user7035/solution-p4137
// - Poate fi rezolvat și cu Arbore Fenwick https://www.luogu.com.cn/blog/Atalod/ti-xie-p4137-post
// - Abordarea online este Arbore de Segmente Persistent (menține poziția ultimei apariții a elementului și min pe interval)
// - https://zhuanlan.zhihu.com/p/563177000
// - Problemă de construcție inversă https://www.luogu.com.cn/problem/P6852
// https://codeforces.com/problemset/problem/1609/E 2400 Modificare punct + fără subsecvența abc
// https://codeforces.com/problemset/problem/295/E 2500 Dificultate supraevaluată
// https://codeforces.com/problemset/problem/1665/E 2500 Cele mai mici 31 de numere pe interval
// https://codeforces.com/problemset/problem/2117/H 2500
// https://codeforces.com/problemset/problem/2042/F 2600 Suma maximă a două subsegmente
// https://codeforces.com/problemset/problem/780/G 2700 Stivă
// https://codeforces.com/problemset/problem/19/D 2800
// https://codeforces.com/problemset/problem/280/D 2800
// https://codeforces.com/problemset/problem/765/F 3100 Diferența minimă
// - https://codeforces.com/problemset/problem/1793/F 2600 aceeași problemă cu CF765F
// - Nu permite egalitate https://www.luogu.com.cn/problem/P5926
// https://atcoder.jp/contests/abc285/tasks/abc285_f
// https://atcoder.jp/contests/abc339/tasks/abc339_e Arbore de Segmente pe Domeniu de Valori
// https://atcoder.jp/contests/abc356/tasks/abc356_f Dimensiunea componentelor conectate în graf dinamic
// https://atcoder.jp/contests/abc353/tasks/abc353_g
// https://www.luogu.com.cn/problem/P4588 Transformare
// https://www.luogu.com.cn/problem/P9474

// Dacă o problemă poate fi rezolvată cu Divide & Conquer, atunci versiunea cu modificări poate fi rezolvată cu Arbore de Segmente
// Cel mai lung substring continuu identic cu modificări LC2213 https://leetcode.cn/problems/longest-substring-of-one-repeating-character/
// Suma maximă a subsegmentului cu modificări (Xiaobai se plimbă prin parc) https://www.luogu.com.cn/problem/P4513
// - Cod https://www.luogu.com.cn/record/50262292
// - https://codeforces.com/edu/course/2/lesson/4/2/practice/contest/273278/problem/A
// - https://www.spoj.com/problems/GSS3/ 2007-08-03
// - Suma maximă a 2 subsegmente https://codeforces.com/problemset/problem/2042/F
// - Suma maximă a k subsegmente https://codeforces.com/problemset/problem/280/D 2800 folosind ideea de "regret" din teoria fluxurilor
// Suma maximă a subsegmentului cu modificări + OR pe biți https://www.luogu.com.cn/problem/P7492 https://www.luogu.com.cn/contest/42328
// House Robber cu modificări https://www.luogu.com.cn/problem/P3097
// - LC3165 https://leetcode.cn/problems/maximum-sum-of-subsequence-with-non-adjacent-elements/

// Arbore de Segmente cu Potențial: rădăcină pătrată pe interval, modulo pe interval, GCD cu un număr pe interval - toate pot fi actualizate prin forță brută
// Despre operații avansate pe Arbore de Segmente https://www.luogu.com/article/aentaeud
// Rădăcină pătrată pe interval vezi CF920F
// Modulo pe interval vezi CF438D
// GCD cu un număr pe interval vezi https://www.luogu.com.cn/problem/P9989 https://www.cnblogs.com/Athanasy/p/17940070
// https://www.luogu.com.cn/problem/P10516
// Vezi și Segment Tree Beats al profesorului Ji https://www.luogu.com.cn/problem/P6242 【Template】Arbore de Segmente 3 (operații min/max pe interval, istoric min/max pe interval)
// Vezi și Kinetic Tournament Tree (KTT) https://www.luogu.com.cn/problem/P5693
// https://www.luogu.com.cn/problem/P10587

// Probleme recomandate https://cp-algorithms.com/data_structures/segment_tree.html#toc-tgt-12
// LeetCode https://leetcode.cn/tag/segment-tree/
// Vezi și DP optimizat cu Structuri de Date în dp.go
// Vezi și DP Dinamic în dp.go

// todo http://poj.org/problem?id=2991
// Transformare în domeniu de valori http://poj.org/problem?id=3368
// - https://www.luogu.com.cn/problem/SP1684
// - https://www.luogu.com.cn/problem/UVA11235
// http://poj.org/problem?id=3470
// todo http://poj.org/problem?id=1201

// Căutare Binară pe Arbore de Segmente
// LC2286 https://leetcode.cn/problems/booking-concert-tickets-in-groups/
// LC2940 https://leetcode.cn/problems/find-building-where-alice-and-bob-can-meet/
// https://codeforces.com/problemset/problem/605/D 2500

// EXTRA: Arbore de Segmente pe Valori / Arbore de Segmente pe Domeniu de Valori
// Explicații și exerciții https://www.luogu.com.cn/blog/bfqaq/qian-tan-quan-zhi-xian-duan-shu
// Scurtă discuție despre Arbori de Segmente pe Valori și Arbori Persistenți https://www.luogu.com.cn/blog/your-alpha1022/WeightSegmentTree-ChairmanTree
// Despre Arbore Fenwick cu Arbori pe Valori https://www.luogu.com.cn/blog/bfqaq/qian-tan-shu-zhuang-shuo-zu-quan-zhi-shu
// https://codeforces.com/problemset/problem/1042/D 1800
// todo Valoarea maximă a numerelor care apar o singură dată pe interval https://codeforces.com/problemset/problem/69/E

// EXTRA: Arbore în Arbore
// Cod în fenwick_tree.go
// Relație parțială tridimensională: Arbore Fenwick cu Arbore de Segmente pe Valori cu Noduri Dinamice https://www.luogu.com.cn/problem/P3810
// https://www.luogu.com.cn/problem/P3380
// - Două abordări O((n+q)lognlogU):
// - Arbore Fenwick cu Arbore de Segmente pe Valori cu Noduri Dinamice (AC)
// - Arbore de Segmente pe Valori cu Noduri Dinamice cu Arbore Balansat pe Indici (TLE) https://www.luogu.com.cn/record/136191286
// Arbore de Segmente Bidimensional https://www.luogu.com.cn/problem/P3437
// - LC308 https://leetcode.cn/problems/range-sum-query-2d-mutable/
// https://www.luogu.com.cn/problem/P4514
// Arbore în Arbore cu Marcare Permanentă https://www.luogu.com.cn/blog/Hoshino-kaede/chao-leng-men-shuo-ju-jie-gou-er-wei-xian-duan-shu-yang-xie
// https://codeforces.com/problemset/problem/19/D 2800

// EXTRA: Optimizarea Construcției de Graf cu Arbore de Segmente
// Fiecare poziție corespunde la O(logn) noduri pe arborele de segmente, fiecare interval poate fi descompus în cel mult O(logn) intervale pe arborele de segmente
// Această proprietate poate fi folosită pentru optimizarea construcției de graf
// https://www.luogu.com.cn/blog/forever-captain/DS-optimize-graph
// https://codeforces.com/problemset/problem/786/B 2300
// https://codeforces.com/problemset/problem/1903/F 2500
// todo https://www.luogu.com.cn/problem/P6348

/* Câteva detalii
Înțelegerea următoarelor aspecte va ajuta la testarea codului (Hack)

Intervalul [1,1] corespunde nodului cu numărul 1<<bits.Len(uint(n-1))   1e5 => 2^17       Aceasta arată și că nodul cu numărul x2 față de nodul [1,1] nu va depăși limitele array-ului
Intervalul [n,n] corespunde nodului cu numărul 1<<bits.Len(uint(n))-1   1e5 => 2^17-1
Când n≠2^k, în memorie următorul după intervalul [n,n] este intervalul [1,1]

Numărul de noduri pe ultimul rând
Suma numerelor nodurilor de pe ultimul rând
https://www.luogu.com.cn/problem/P9689?contestId=133572

Când este spațiul cel mai ineficient utilizat? (pentru implementarea standard a arborelui de segmente)
Când n=2^k-1, atunci este nevoie doar de spațiu 2n

Când este spațiul cel mai eficient utilizat? (pentru implementarea standard a arborelui de segmente)
Când n=2^k+d (d<<2^k)
record table
i/n    n i range
1.0000 1 1 [1,1]
1.5000 2 3 [2,2]
1.6667 3 5 [2,2]
1.7500 4 7 [4,4]
1.8000 5 9 [2,2]
2.1667 6 13 [5,5]
2.5000 10 25 [7,7] **《算法竞赛进阶指南》用的例子
2.7222 18 49 [11,11]
2.8500 20 57 [17,17]
2.8529 34 97 [19,19]
3.1389 36 113 [29,29] ** 首个超过 3n 的例子
3.3088 68 225 [53,53]
3.3472 72 241 [65,65]
3.4015 132 449 [101,101]
3.5368 136 481 [121,121]
3.6402 264 961 [233,233]
3.6507 272 993 [257,257]
3.6942 520 1921 [457,457]
3.7595 528 1985 [497,497]
3.8163 1040 3969 [977,977]
3.8191 1056 4033 [1025,1025]
3.8454 2064 7937 [1937,1937]
3.8774 2080 8065 [2017,2017]
3.9072 4128 16129 [4001,4001]
3.9079 4160 16257 [4097,4097]
3.9223 8224 32257 [7969,7969]
3.9381 8256 32513 [8129,8129]
3.9534 16448 65025 [16193,16193]
3.9535 16512 65281 [16385,16385]
3.9610 32832 130049 [32321,32321]
3.9689 32896 130561 [32641,32641]
3.9766 65664 261121 [65153,65153]
3.9767 65792 261633 [65537,65537] ** 1e5 以内的最大值
3.9805 131200 522241 [130177,130177]
3.9844 131328 523265 [130817,130817]
3.9883 262400 1046529 [261377,261377]
3.9883 262656 1047553 [262145,262145]
3.9902 524544 2093057 [522497,522497]
3.9922 524800 2095105 [523777,523777]
3.9941 1049088 4190209 [1047041,1047041]
3.9941 1049600 4192257 [1048577,1048577]

Cercetare interesantă: ∑ LCA al subseturilor de frunze
https://codeforces.com/problemset/problem/1905/E 2400

*/

// Arborele de Segmente are două tipuri de indici: unul pentru array-ul de noduri și altul pentru intervalele menținute de arbore
// Indicii array-ului de noduri: în general încep de la 1. Dacă vrei să începi de la 0, schimbă indicii copiilor în o*2+1 și o*2+2
// Indicii intervalului: încep de la 0. Dacă ești obișnuit cu array-uri care încep de la 1, poți schimba să înceapă de la 1

// l și r pot fi scrise și ca parametri ai metodei, testele arată că nu există diferență în eficiență
// Având în vedere avantajele pentru debug și bug free, le scriem în structura parametrilor
type seg []struct {
	l, r int
	val  int // info
}

// Combinare date din două noduri: folosit atât în maintain cât și în query
// Operația trebuie să satisfacă aditivitatea pe intervale
// De exemplu + * | & ^ min max gcd mulMatrix Vot Boyer-Moore Suma maximă a subsegmentului ...
func (seg) mergeInfo(a, b int) int {
	return max(a, b)
}

// Actualizare punct: vezi update
func (t seg) set(o, val int) {
	t[o].val = t.mergeInfo(t[o].val, val)
}

func (t seg) maintain(o int) {
	t[o].val = t.mergeInfo(t[o<<1].val, t[o<<1|1].val)
}

// Indicii încep de la 0
// Apelare cu o=1, l=0, r=n-1
func (t seg) build(a []int, o, l, r int) {
	t[o].l, t[o].r = l, r
	if l == r {
		t[o].val = a[l]
		return
	}
	m := (l + r) >> 1
	t.build(a, o<<1, l, m)
	t.build(a, o<<1|1, m+1, r)
	t.maintain(o)
}

// Apelare cu o=1  0<=i<=n-1
func (t seg) update(o, i, val int) {
	if t[o].l == t[o].r {
		t.set(o, val)
		return
	}
	m := (t[o].l + t[o].r) >> 1
	if i <= m {
		t.update(o<<1, i, val)
	} else {
		t.update(o<<1|1, i, val)
	}
	t.maintain(o)
}

// Apelare cu o=1  [l,r] 0<=l<=r<=n-1
func (t seg) query(o, l, r int) int {
	if l <= t[o].l && t[o].r <= r {
		return t[o].val
	}
	m := (t[o].l + t[o].r) >> 1
	if r <= m {
		return t.query(o<<1, l, r)
	}
	if m < l {
		return t.query(o<<1|1, l, r)
	}
	lRes := t.query(o<<1, l, r)
	rRes := t.query(o<<1|1, l, r)
	return t.mergeInfo(lRes, rRes)
}

func (t seg) queryAll() int { return t[1].val }

// Căutare Binară pe Arbore de Segmente: returnează primul indice din [l,r] care satisface f, dacă nu există returnează -1
// De exemplu pentru a găsi primul element >= target din [l,r], arborele trebuie să mențină maximul pe interval
//     t.findFirst(1, l, r, func(nodeMax int) bool { return nodeMax >= target })
// Apelare cu o=1
// https://leetcode.cn/problems/booking-concert-tickets-in-groups/
// - https://leetcode.cn/problems/booking-concert-tickets-in-groups/submissions/517574644/
// https://leetcode.cn/problems/find-building-where-alice-and-bob-can-meet/
// - https://leetcode.cn/problems/find-building-where-alice-and-bob-can-meet/submissions/517575667/
func (t seg) findFirst(o, l, r int, f func(int) bool) int {
	if t[o].l > r || t[o].r < l || !f(t[o].val) {
		return -1
	}
	if t[o].l == t[o].r {
		return t[o].l
	}
	idx := t.findFirst(o<<1, l, r, f)
	if idx < 0 {
		idx = t.findFirst(o<<1|1, l, r, f)
	}
	return idx
}

// Căutare Binară pe Arbore de Segmente: returnează ultimul indice din [l,r] care satisface f, dacă nu există returnează -1
// De exemplu pentru a găsi ultimul element <= target din [l,r], arborele trebuie să mențină minimul pe interval
//     t.findLast(1, l, r, func(nodeMin int) bool { return nodeMin <= target })
// Apelare cu o=1
func (t seg) findLast(o, l, r int, f func(int) bool) int {
	if t[o].l > r || t[o].r < l || !f(t[o].val) {
		return -1
	}
	if t[o].l == t[o].r {
		return t[o].l
	}
	idx := t.findLast(o<<1|1, l, r, f)
	if idx < 0 {
		idx = t.findLast(o<<1, l, r, f)
	}
	return idx
}

// Indicii lui a încep de la 0, indicii intervalelor arborelui încep de asemenea de la 0
func newSegmentTree(a []int) seg {
	n := len(a)
	if n == 0 {
		panic("slice can't be empty")
	}
	t := make(seg, 2<<bits.Len(uint(n-1)))
	t.build(a, 1, 0, n-1)
	return t
}

//

// Marcare Întârziată - Lazy Propagation (Modificare Interval)
// Pentru Arbore de Segmente 0-1 cu flip pe interval, vezi segment_tree01.go
//
// 【Operație unică de actualizare】
// + min/max https://codeforces.com/edu/course/2/lesson/5/2/practice/contest/279653/problem/A
//           【推荐】https://codeforces.com/problemset/problem/1208/D 1900
//           https://codeforces.com/problemset/problem/1321/E 2000
//           https://codeforces.com/problemset/problem/52/C 2200
//           https://codeforces.com/problemset/problem/1110/F 2600
//           转换 https://codeforces.com/gym/294041/problem/E
//           todo 转换 https://atcoder.jp/contests/abc327/tasks/abc327_f
//           DP https://atcoder.jp/contests/dp/tasks/dp_w
// + ∑ https://codeforces.com/edu/course/2/lesson/5/2/practice/contest/279653/problem/D
//     https://www.luogu.com.cn/problem/P2068
//     https://www.luogu.com.cn/problem/P3372
// + + ∑ https://atcoder.jp/contests/abc357/tasks/abc357_f
// | & https://codeforces.com/edu/course/2/lesson/5/2/practice/contest/279653/problem/C
// = min https://codeforces.com/edu/course/2/lesson/5/2/practice/contest/279653/problem/E
// = ∑ https://codeforces.com/edu/course/2/lesson/5/2/practice/contest/279653/problem/F 
//     https://codeforces.com/problemset/problem/558/E 2300
// + 某个区间的不小于 x 的最小下标 https://codeforces.com/edu/course/2/lesson/5/3/practice/contest/280799/problem/C
// https://codeforces.com/problemset/problem/292/E   1900 Scriere simplificată pentru interogare punct
// - https://codeforces.com/contest/292/submission/173659179
// https://codeforces.com/problemset/problem/1881/G  2000 Fără palindroame de lungime >= 2
// https://codeforces.com/problemset/problem/620/E   2100
// https://codeforces.com/problemset/problem/1295/E  2200
// https://codeforces.com/problemset/problem/1557/D  2200 max max cu discretizare
// https://codeforces.com/problemset/problem/718/C   2300 Înmulțire matriceală ∑
// https://codeforces.com/problemset/problem/1797/E  2300 phi*
// https://codeforces.com/problemset/problem/115/E   2400 DP
// https://codeforces.com/problemset/problem/121/E   2400 Update special, uneori se degradează la actualizare punct
// https://codeforces.com/problemset/problem/145/E   2400
// https://codeforces.com/problemset/problem/377/D   2400
// https://codeforces.com/problemset/problem/446/C   2400 Șir Fibonacci, Șir Fibonacci Generalizat https://gemini.google.com/app/62b7bb3403b692db către sus
// https://codeforces.com/problemset/problem/1114/F  2400
// https://codeforces.com/problemset/problem/1221/F  2400 Acoperire puncte cu pătrate, Tehnică: transformă adăugarea de puncte în adăugare de intervale
// https://codeforces.com/problemset/problem/1638/E  2400 Colorful Operations
// https://codeforces.com/problemset/problem/1969/E  2400
// https://codeforces.com/problemset/problem/266/E   2500 Sumă prefix ponderată cu puterea k
// https://codeforces.com/problemset/problem/618/E   2500 Rotație http://poj.org/problem?id=2991
// https://codeforces.com/problemset/problem/739/C   2500 Design forme
// https://codeforces.com/problemset/problem/1701/F  2500 Design stări
// https://codeforces.com/problemset/problem/240/F   2600
// https://codeforces.com/problemset/problem/1439/C  2600 Proprietatea O(log^2) pentru =max sumă
// https://codeforces.com/problemset/problem/1614/E  2600
// https://codeforces.com/problemset/problem/2009/G3 2700
// https://codeforces.com/problemset/problem/794/F   2800 Modificare cifre, testează înțelegerea lazy propagation
// https://codeforces.com/problemset/problem/1209/G2 3200 todo
// https://www.luogu.com.cn/problem/P2574
// https://www.luogu.com.cn/problem/P1502 Stelele ferestrei
//
// Căutare Binară pe Arbore de Segmente
// https://atcoder.jp/contests/abc389/tasks/abc389_f
// LC2502 https://leetcode.cn/problems/design-memory-allocator/
// - Versiune întărită https://www.luogu.com.cn/problem/P2894
// LC2589 https://leetcode.cn/problems/minimum-time-to-complete-all-tasks/ Căutare binară pe arbore de segmente combinată cu actualizare
// - LCP32 https://leetcode.cn/problems/t3fKg1/
//
// Menținere sumă de pătrate LC2916 https://leetcode.cn/problems/subarrays-distinct-element-sum-of-squares-ii/
// todo https://www.luogu.com.cn/problem/P1471
// Adăugare șir Fibonacci pe interval https://codeforces.com/problemset/problem/446/C 2400 https://gemini.google.com/app/62b7bb3403b692db către sus
// Adăugare progresie aritmetică pe interval (metoda diferențelor) https://www.luogu.com.cn/problem/P1438
//                      https://codeforces.com/edu/course/2/lesson/5/4/practice/contest/280801/problem/B
//   Actualizare polinomială Competitive Programmer's Handbook Ch.28
// Adăugare progresie geometrică pe interval (q constant)
//   După extragerea primului termen, rămâne fix 1 + q^1 + q^2 + ... + q^(lungime interval arbore segmente-1)
//    Poate fi preprocesată suma prefix a 1 + q^1 + q^2 + ...
//    Arborele de segmente menține suma primilor termeni
//
// 【Operații multiple de actualizare compuse】
// = + max https://www.luogu.com.cn/problem/P1253 Cod https://www.luogu.com.cn/record/207200750
// * + ∑ https://www.luogu.com.cn/problem/P3373 Cod https://www.luogu.com.cn/record/207204766
//       LC1622 https://leetcode.cn/problems/fancy-sequence/
//       https://atcoder.jp/contests/abc332/tasks/abc332_f 1786=CF2062 Valoare așteptată
// = + ∑ https://codeforces.com/edu/course/2/lesson/5/4/practice/contest/280801/problem/A
// * + ∑ai^k(k≤10) https://www.zhihu.com/question/564007656 B
// Arbore de segmente care menține adunare, înmulțire, atribuire, sumă pătrate, sumă cuburi pe interval http://acm.hdu.edu.cn/showproblem.php?pid=4578
// - https://www.cnblogs.com/dyhaohaoxuexi/p/14046275.html
// Notă: Atribuirea pe interval (=x) poate fi văzută ca *0 urmat de +x
// Vectori tridimensionali * + swap ∑^2 http://118.190.20.162/view.page?gpid=T119（necesită înregistrare CCF）
//
// Segment Tree Beats al profesorului Ji (Seg-beats)
// todo https://oi-wiki.org/ds/seg-beats/
//  Demonstrație complexitate https://codeforces.com/blog/entry/149516
//  https://codeforces.com/blog/entry/57319
//  Explicație detaliată operații min/max interval și istoric min/max interval https://www.luogu.com.cn/blog/Hakurei-Reimu/seg-beats
//  Problemă template https://www.luogu.com.cn/problem/P6242
//
// Aplicarea ideii Lazy în alte structuri de date
// https://codeforces.com/problemset/problem/1413/D 1700 Cunoscând aprovizionarea + ordinea de cumpărare minimă, verifică dacă este valid

const todoInit = 0

type lazySeg []struct {
	l, r int
	sum  int // info
	todo int
}

func (lazySeg) mergeInfo(a, b int) int {
	return a + b // % mod
}

func (lazySeg) mergeTodo(a, b int) int {
	return a + b // % mod
}

func (t lazySeg) apply(o int, f int) {
	cur := &t[o]

	// Actualizează impactul lui f asupra întregului interval (acest exemplu: adunare interval)
	cur.sum += f * (cur.r - cur.l + 1) // % mod

	cur.todo = t.mergeTodo(f, cur.todo)
}

func (t lazySeg) maintain(o int) {
	t[o].sum = t.mergeInfo(t[o<<1].sum, t[o<<1|1].sum)
}

func (t lazySeg) spread(o int) {
	f := t[o].todo
	if f == todoInit {
		return
	}
	t.apply(o<<1, f)
	t.apply(o<<1|1, f)
	t[o].todo = todoInit
}

// Indicii încep de la 0
// Apelare cu o=1, l=0, r=n-1
func (t lazySeg) build(a []int, o, l, r int) {
	t[o].l, t[o].r = l, r
	t[o].todo = todoInit
	if l == r {
		t[o].sum = a[l]
		return
	}
	m := (l + r) >> 1
	t.build(a, o<<1, l, m)
	t.build(a, o<<1|1, m+1, r)
	t.maintain(o)
}

// Apelare cu o=1  [l,r] 0<=l<=r<=n-1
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

// Apelare cu o=1  [l,r] 0<=l<=r<=n-1
func (t lazySeg) query(o, l, r int) int {
	if l <= t[o].l && t[o].r <= r {
		return t[o].sum
	}
	t.spread(o)
	m := (t[o].l + t[o].r) >> 1
	if r <= m {
		return t.query(o<<1, l, r)
	}
	if m < l {
		return t.query(o<<1|1, l, r)
	}
	lRes := t.query(o<<1, l, r)
	rRes := t.query(o<<1|1, l, r)
	return t.mergeInfo(lRes, rRes)
}

func (t lazySeg) queryAll() int { return t[1].sum }

// Căutare Binară pe Arbore de Segmente: returnează primul indice din [l,r] care satisface f, dacă nu există returnează -1
// De exemplu pentru a găsi primul element >= target din [l,r], arborele trebuie să mențină maximul pe interval
//     t.findFirst(1, l, r, func(nodeMax int) bool { return nodeMax >= target })
// Apelare cu o=1
func (t lazySeg) findFirst(o, l, r int, f func(int) bool) int {
	if t[o].l > r || t[o].r < l || !f(t[o].sum) {
		return -1
	}
	if t[o].l == t[o].r {
		return t[o].l
	}
	t.spread(o)
	idx := t.findFirst(o<<1, l, r, f)
	if idx < 0 {
		idx = t.findFirst(o<<1|1, l, r, f)
	}
	return idx
}

// Căutare Binară pe Arbore de Segmente: returnează ultimul indice din [l,r] care satisface f, dacă nu există returnează -1
// De exemplu pentru a găsi ultimul element <= target din [l,r], arborele trebuie să mențină minimul pe interval
//     t.findLast(1, l, r, func(nodeMin int) bool { return nodeMin <= target })
// Apelare cu o=1
func (t lazySeg) findLast(o, l, r int, f func(int) bool) int {
	if t[o].l > r || t[o].r < l || !f(t[o].sum) {
		return -1
	}
	if t[o].l == t[o].r {
		return t[o].l
	}
	t.spread(o)
	idx := t.findLast(o<<1|1, l, r, f)
	if idx < 0 {
		idx = t.findLast(o<<1, l, r, f)
	}
	return idx
}

// Indicii lui a încep de la 0, indicii intervalelor arborelui încep de asemenea de la 0
func newLazySegmentTree(a []int) lazySeg {
	n := len(a)
	if n == 0 {
		panic("slice can't be empty")
	}
	t := make(lazySeg, 2<<bits.Len(uint(n-1)))
	t.build(a, 1, 0, n-1)
	return t
}

// EXTRA: Potrivit pentru scenarii în care trebuie extrase valorile tuturor elementelor
// https://atcoder.jp/contests/abc332/tasks/abc332_f
func (t lazySeg) spreadAll(o int) {
	if t[o].l == t[o].r {
		return
	}
	t.spread(o)
	t.spreadAll(o << 1)
	t.spreadAll(o<<1 | 1)
}

//

// Arbore de Segmente cu Noduri Dinamice · Primul · Modificare Punct      implicit segment tree
// Notă: Dacă primești TLE poți folosi func init() { debug.SetGCPercent(-1) } pentru accelerare
// Test de performanță bazat pe 295E:
// Noduri dinamice           1374ms  https://codeforces.com/problemset/submission/295/328591887
// Noduri dinamice + GC oprit  1030ms  https://codeforces.com/problemset/submission/295/328591917
// Arbore segmente normal + discretizare   624ms  https://codeforces.com/problemset/submission/295/328591269
//
// LC327 https://leetcode.cn/problems/count-of-range-sum/
// LC2770 https://leetcode.cn/problems/maximum-number-of-jumps-to-reach-the-last-index/ 1533
// LC2736 https://leetcode.cn/problems/maximum-sum-queries/ 2533
// https://codeforces.com/problemset/problem/2000/H 2200
// - Problemă similară https://www.luogu.com.cn/problem/P2894
// https://codeforces.com/problemset/problem/911/G 2500 merge move
// https://codeforces.com/problemset/problem/1614/E 2600 todo
// https://atcoder.jp/contests/abc351/tasks/abc351_f
// Arbore în Arbore vezi fenwick_tree.go
var emptyStNode = &stNode{val: stNodeDefaultVal}

func init() {
	emptyStNode.lo = emptyStNode
	emptyStNode.ro = emptyStNode
}

const stNodeDefaultVal = 0 // Dacă calculezi maxim și există numere negative, schimbă în math.MinInt

type stNode struct {
	lo, ro *stNode
	l, r   int
	val    int
}

func (stNode) mergeInfo(a, b int) int {
	return max(a, b)
}

func (o *stNode) maintain() {
	// Notă: nu verificăm dacă o.lo și o.ro sunt goale, pentru că folosim emptyStNode
	o.val = o.mergeInfo(o.lo.val, o.ro.val)
}

func (o *stNode) update(i, val int) {
	if o.l == o.r {
		o.val = o.mergeInfo(o.val, val)
		return
	}
	m := (o.l + o.r) >> 1 // Folosim shift dreapta în loc de împărțire, garantând rotunjire în jos și pentru negative     sau o.l + (o.r - o.l) / 2
	if i <= m {
		if o.lo == emptyStNode {
			o.lo = &stNode{lo: emptyStNode, ro: emptyStNode, l: o.l, r: m, val: stNodeDefaultVal}
		}
		o.lo.update(i, val)
	} else {
		if o.ro == emptyStNode {
			o.ro = &stNode{lo: emptyStNode, ro: emptyStNode, l: m + 1, r: o.r, val: stNodeDefaultVal}
		}
		o.ro.update(i, val)
	}
	o.maintain()
}

func (o *stNode) query(l, r int) int {
	if o == emptyStNode || l > o.r || r < o.l {
		return stNodeDefaultVal
	}
	if l <= o.l && o.r <= r {
		return o.val
	}
	return o.mergeInfo(o.lo.query(l, r), o.ro.query(l, r))
}

// Interval de interogare: valoarea minimă, valoarea maximă
// 0 1e9
// -2e9 2e9
func newStRoot(l, r int) *stNode {
	return &stNode{lo: emptyStNode, ro: emptyStNode, l: l, r: r, val: stNodeDefaultVal}
}

// Arbore de Segmente cu Noduri Dinamice · Al Doilea · Lazy Propagation (Modificare Interval)
// https://codeforces.com/problemset/problem/1557/D 2200 (memorie limitată)
// https://codeforces.com/problemset/problem/803/G 2300
// https://codeforces.com/problemset/problem/915/E 2300 (Notă: această problemă are multiple soluții)
// https://www.luogu.com.cn/problem/P5848 https://codeforces.com/edu/course/2/lesson/5/4/practice/contest/280801/problem/F
var emptyLazyNode = &lazyNode{sum: lazyNodeDefaultVal, todo: lazyNodeDefaultTodoVal}

func init() {
	emptyLazyNode.lo = emptyLazyNode
	emptyLazyNode.ro = emptyLazyNode
}

const lazyNodeDefaultVal = 0
const lazyNodeDefaultTodoVal = 0

type lazyNode struct {
	lo, ro *lazyNode
	l, r   int
	sum    int // info
	todo   int
}

func (lazyNode) mergeInfo(a, b int) int {
	return a + b // max(a, b)
}

func (lazyNode) mergeTodo(a, b int) int {
	return a + b // max(a, b)
}

func (o *lazyNode) apply(f int) {
	o.sum += (o.r - o.l + 1) * f    // % mod
	o.todo = o.mergeTodo(f, o.todo) // % mod
}

func (o *lazyNode) maintain() {
	o.sum = o.mergeInfo(o.lo.sum, o.ro.sum)
}

func (o *lazyNode) spread() {
	m := (o.l + o.r) >> 1
	if o.lo == emptyLazyNode {
		o.lo = &lazyNode{lo: emptyLazyNode, ro: emptyLazyNode, l: o.l, r: m, sum: lazyNodeDefaultVal, todo: lazyNodeDefaultTodoVal}
	}
	if o.ro == emptyLazyNode {
		o.ro = &lazyNode{lo: emptyLazyNode, ro: emptyLazyNode, l: m + 1, r: o.r, sum: lazyNodeDefaultVal, todo: lazyNodeDefaultTodoVal}
	}
	if f := o.todo; f != lazyNodeDefaultTodoVal {
		o.lo.apply(f)
		o.ro.apply(f)
		o.todo = lazyNodeDefaultTodoVal
	}
}

func (o *lazyNode) update(l, r int, add int) {
	if l <= o.l && o.r <= r {
		o.apply(add)
		return
	}
	o.spread()
	m := (o.l + o.r) >> 1
	if l <= m {
		o.lo.update(l, r, add)
	}
	if m < r {
		o.ro.update(l, r, add)
	}
	o.maintain()
}

func (o *lazyNode) query(l, r int) int {
	if o == emptyLazyNode || l > o.r || r < o.l {
		return lazyNodeDefaultVal
	}
	if l <= o.l && o.r <= r {
		return o.sum
	}
	o.spread()
	lRes := o.lo.query(l, r)
	rRes := o.ro.query(l, r)
	return o.mergeInfo(lRes, rRes)
}

// Interval de interogare: valoarea minimă, valoarea maximă
// 0 1e9
// -2e9 2e9
func newLazyRoot(l, r int) *lazyNode {
	return &lazyNode{lo: emptyLazyNode, ro: emptyLazyNode, l: l, r: r, sum: lazyNodeDefaultVal, todo: lazyNodeDefaultTodoVal}
}

// EXTRA: Combinare Arbori de Segmente (Merge)
// https://www.luogu.com.cn/problem/P5494
// todo Câteva probleme https://www.luogu.com.cn/blog/styx-ferryman/xian-duan-shu-ge-bing-zong-ru-men-dao-fang-qi
//   https://codeforces.com/blog/entry/83969
//   https://www.luogu.com.cn/problem/P4556
//   https://www.luogu.com.cn/problem/P5298
//   https://codeforces.com/problemset/problem/600/E
// rt = rt.merge(rt2)
func (o *stNode) merge(b *stNode) *stNode {
	if o == nil {
		return b
	}
	if b == nil {
		return o
	}
	if o.l == o.r {
		// Combină după necesitate, de exemplu adunare
		o.val += b.val
		return o
	}
	o.lo = o.lo.merge(b.lo)
	o.ro = o.ro.merge(b.ro)
	o.maintain()
	return o
}

// EXTRA: Divizare Arbori de Segmente (Split)
// Separă intervalul [l,r] din o în b
// https://www.luogu.com.cn/blog/cyffff/talk-about-segument-trees-split
// https://www.luogu.com.cn/problem/P5494
// rt, rt2 := rt.split(nil, l, r)
func (o *stNode) split(b *stNode, l, r int) (*stNode, *stNode) {
	if o == emptyStNode || l > o.r || r < o.l {
		return o, emptyStNode
	}
	if l <= o.l && o.r <= r {
		return emptyStNode, o
	}
	if b == emptyStNode {
		b = &stNode{lo: emptyStNode, ro: emptyStNode, l: o.l, r: o.r, val: stNodeDefaultVal}
	}
	o.lo, b.lo = o.lo.split(b.lo, l, r)
	o.ro, b.ro = o.ro.split(b.ro, l, r)
	o.maintain()
	b.maintain()
	return o, b
}

// Arbore de Segmente pe Valori - găsește al k-lea cel mai mic element
// Înainte de apelare trebuie garantat că 1 <= k <= root.val
func (o *stNode) kth(k int) int {
	if o.l == o.r {
		return o.l
	}
	cntL := o.lo.val
	if k <= cntL {
		return o.lo.kth(k)
	}
	return o.ro.kth(k - cntL)
}

//

// Divide et Impera cu Arbore de Segmente / Arbore de Segmente Temporal
// Potrivit pentru probleme cu trei tipuri de operații: Adăugare, Ștergere, Interogare
// https://oi-wiki.org/topic/segment-tree-offline/
//
// https://www.luogu.com.cn/problem/list?tag=446
// https://www.luogu.com.cn/problem/P5787 Union-Find pe Tipuri
// https://codeforces.com/problemset/problem/1140/F 2600
// https://codeforces.com/problemset/problem/2104/G 2700
// https://codeforces.com/problemset/problem/601/E 2800 Problemă introducere
// https://codeforces.com/problemset/problem/2069/F 2800
// https://codeforces.com/problemset/problem/938/G 2900
//
// Vezi și dynamicConnectivity în union_find.go
func _(a []struct{ v, w int }, ranges []struct{ l, r int }, k, numQ int) {
	type pair struct{ v, w int }
	g := make([][]pair, 2<<bits.Len(uint(numQ-1))) // ! Garantează că numQ > 0
	var update func(o, l, r, ql, qr int, p pair)
	update = func(o, l, r, ql, qr int, p pair) {
		if ql <= l && r <= qr {
			g[o] = append(g[o], p) // Agregare informații
			return
		}
		m := (l + r) / 2
		if ql <= m {
			update(o*2, l, m, ql, qr, p)
		}
		if m < qr {
			update(o*2+1, m+1, r, ql, qr, p)
		}
	}
	// Operația i începe după interogarea p.l și se termină după interogarea p.r
	// Deci p este natural închis la stânga, deschis la dreapta
	// În special, dacă p.l=0 sau p.r=0, înseamnă că operația începe/se termină înainte de prima interogare
	for i, p := range ranges {
		if p.l < p.r {
			update(1, 0, numQ-1, p.l, p.r-1, a[i])
		} // Altfel l=r, operația i nu afectează interogarea
	}

	var solve func(o, l, r int, f []int)
	solve = func(o, l, r int, f []int) {
		if g[o] != nil {
			// Declanșează operații
			//f = slices.Clone(f)
			for _, p := range g[o] {
				_ = p
				// ...
			}
			defer func() {
				// Anulare
				for _, p := range g[o] {
					_ = p
					// ...
				}
			}()
		}

		if l == r {
			// Operațiile înainte de interogarea l au fost aplicate
			// Putem răspunde acum la interogarea l
			// ...
			return
		}

		m := (l + r) / 2
		solve(o*2, l, m, f)
		solve(o*2+1, m+1, r, f)
	}
	solve(1, 0, numQ-1, make([]int, k+1))
}

// Arbore de Segmente Persistent (cunoscut și ca Arbore de Segmente Funcțional, Arbore Președinte) Persistent Segment Tree
// Calculând arborele de segmente pentru fiecare prefix, putem obține arborele de segmente pentru orice subarray
// https://oi-wiki.org/ds/persistent-seg/
// Explicație video https://www.bilibili.com/video/BV1D4SiB5Ee3/
// https://zhuanlan.zhihu.com/p/250565583
// https://blog.csdn.net/weixin_43914593/article/details/108861279
//
// Implementare cu array https://codeforces.com/problemset/submission/840/254783792
//        https://codeforces.com/problemset/submission/323/250523407
// Dimensiune array n * (bits.Len(n) + 4)
//
// Vezi și "Union-Find Persistent" în union_find.go
// Vezi și Wavelet Trees https://codeforces.com/blog/entry/52854 https://ideone.com/Tkters backup https://paste.ubuntu.com/p/36qFhNmKQj/
// Vezi și Matrice Wavelet Discretizată https://paste.ubuntu.com/p/5FmtXZPD4n/
//
// Problemă template https://www.luogu.com.cn/problem/P3919
// Problemă template https://www.luogu.com.cn/problem/P3834
// https://codeforces.com/problemset/problem/1227/D2 1800 Rezolvată cu algoritm online
// https://codeforces.com/problemset/problem/961/E 1900 Rezolvată cu algoritm online (calculează răspunsul în timp ce citești input)
// https://codeforces.com/problemset/problem/620/E 2100 Număr de tipuri distincte
// https://codeforces.com/problemset/problem/538/F 2200 Numărare puncte 2D
// https://codeforces.com/problemset/problem/1181/D 2200 Există multiple abordări
// https://codeforces.com/problemset/problem/893/F 2300 Arbore cu timestamp
// https://codeforces.com/problemset/problem/323/C 2400 Numărare puncte 2D
// https://codeforces.com/problemset/problem/786/C 2400
// https://codeforces.com/problemset/problem/813/E 2400 Diferențe
// https://codeforces.com/problemset/problem/1000/F 2400
// https://codeforces.com/problemset/problem/1080/F 2400 Forțat online
// https://codeforces.com/problemset/problem/484/E 2500 Căutare binară, transformată în găsirea celui mai lung interval cu numere deja completate, similar cu suma maximă subsegment
// https://codeforces.com/problemset/problem/837/G 2500 todo
// https://codeforces.com/problemset/problem/840/D 2500 Elementul minim cu apariții pe interval > lungime interval/k
// - LC1287 https://leetcode.cn/problems/element-appearing-more-than-25-in-sorted-array/
// https://codeforces.com/problemset/problem/1771/F 2500 XOR hash
// https://codeforces.com/problemset/problem/547/E 2800 Combinație: AC Automaton arbore fail, DFS ordonat pe arbore, construire arbore segmente persistent (poate fi făcut și cu arbore Fenwick)
// https://codeforces.com/problemset/problem/464/E 3000 Drum minim
// https://atcoder.jp/contests/abc253/tasks/abc253_f Actualizare interval, interogare punct
// https://www.luogu.com.cn/problem/P3755 Numărare puncte 2D
// https://www.luogu.com.cn/problem/P4137 MEX pe interval (abordare online): menține poziția ultimei apariții a elementului și min pe interval
// https://ac.nowcoder.com/acm/contest/7613/C
// http://poj.org/problem?id=2104
// http://acm.hdu.edu.cn/showproblem.php?pid=4417 Numărare puncte 2D
// Notă: Pentru numărare puncte 2D offline vezi areaPointCountOffline în fenwick_tree.go
type data struct{ cnt, sum int }
type pstNode struct {
	l, r   int
	lo, ro *pstNode
	data
}

func (pstNode) mergeInfo(l, r data) data {
	// **根据题目修改**
	return data{l.cnt + r.cnt, l.sum + r.sum}
}

func (pstNode) diffInfo(l, r data) data {
	// **根据题目修改**
	return data{r.cnt - l.cnt, r.sum - l.sum}
}

func (o *pstNode) maintain() {
	o.data = o.mergeInfo(o.lo.data, o.ro.data)
}

func buildPST(a []data, l, r int) *pstNode {
	o := &pstNode{l: l, r: r}
	if l == r {
		if a != nil {
			o.data = a[l]
		}
		return o
	}
	m := (l + r) >> 1
	o.lo = buildPST(a, l, m)
	o.ro = buildPST(a, m+1, r)
	o.maintain()
	return o
}

// 单点更新
// 基于当前线段树，创建一棵新的线段树
func (o pstNode) update(i int, val int) *pstNode {
	if o.l == o.r {
		o.cnt++
		o.sum += val
		return &o
	}
	m := (o.l + o.r) >> 1
	if i <= m {
		o.lo = o.lo.update(i, val)
	} else {
		o.ro = o.ro.update(i, val)
	}
	o.maintain()
	return &o
}

// Interogare interval pe arborele de segmente corespunzător subarray-ului [l,r)
// Dacă este arbore de segmente pe domeniu de valori, devine【Numărare Puncte 2D Online】, calculează numărul de elemente (suma elementelor) în [l,r) x [ql,qr], unde ql și qr sunt valori discretizate
// Pentru numărare puncte 2D offline vezi areaPointCountOffline în fenwick.go
// ql := sort.SearchInts(sorted, queryLeft)
// qr := sort.SearchInts(sorted, queryRight)
// t[r].query(t[l], ql, qr), unde 0 <= l < r <= n
func (o *pstNode) query(old *pstNode, ql, qr int) data {
	if ql <= o.l && o.r <= qr {
		return o.diffInfo(old.data, o.data)
	}
	m := (o.l + o.r) >> 1
	if qr <= m {
		return o.lo.query(old.lo, ql, qr)
	}
	if m < ql {
		return o.ro.query(old.ro, ql, qr)
	}
	lRes := o.lo.query(old.lo, ql, qr)
	rRes := o.ro.query(old.ro, ql, qr)
	return o.mergeInfo(lRes, rRes)
}

// Interogare al k-lea cel mai mic număr din subarray-ul [l,r) (k începe de la 0)
// t[r].kth(t[l], k), unde 0 <= l < r <= n
// EXTRA: Modificări punct (vezi seg_in_bit.go) https://www.luogu.com.cn/problem/P2617
// EXTRA: Modificări interval https://www.luogu.com.cn/problem/P4119
func (o *pstNode) kth(old *pstNode, k int) int {
	if o.l == o.r {
		return o.l
	}
	cntL := o.lo.cnt - old.lo.cnt
	if k < cntL {
		return o.lo.kth(old.lo, k)
	}
	return o.ro.kth(old.ro, k-cntL)
}

// Arbore Președinte (Chairman Tree)
// Construiește un arbore de segmente pe domeniu de valori pentru fiecare prefix al lui a
func newPST(a []int) ([]*pstNode, []int) {
	sorted := slices.Clone(a)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)

	t := make([]*pstNode, len(a)+1)
	t[0] = buildPST(nil, 0, len(sorted)-1)
	for i, v := range a {
		j := sort.SearchInts(sorted, v)
		t[i+1] = t[i].update(j, v) // Numără apariții ale lui j, acumulează valoarea originală
	}
	return t, sorted
}

// countDiff numărul de elemente distincte într-un subarray
// Abordarea este să menținem poziția elementelor identice din stânga
// todo Referință https://www.luogu.com.cn/problem/solution/SP3267
// https://www.luogu.com.cn/problem/P1972
// https://www.luogu.com.cn/problem/SP3267

// Majority element absolut al subarray-ului și numărul de apariții (notă: majority returnată este valoarea discretizată)
// Când nu este găsit returnează mode = -1
// Link-uri probleme la început
// Mod de apelare t[r].countMode(t[l], k), unde k = (r-l+1)/2, adică jumătate din lungimea intervalului rotunjită în sus
// Această valoare k face ca în recursie să fie apelat cel mult unul dintre copiii stânga/dreapta
func (o *pstNode) countMode(old *pstNode, k int) (mode, count int) {
	if o.l == o.r {
		return o.l, o.cnt - old.cnt
	}
	if o.lo.cnt-old.lo.cnt >= k {
		return o.lo.countMode(old.lo, k)
	}
	if o.ro.cnt-old.ro.cnt >= k {
		return o.ro.countMode(old.ro, k)
	}
	return -1, 0
}

// Actualizare interval
// Înainte de apelare trebuie să copiezi nodul root
// Trebuie garantat că add este nenegativ
// https://atcoder.jp/contests/abc253/tasks/abc253_f
func (o *pstNode) updateRange(l, r int, add int) {
	if l <= o.l && o.r <= r {
		o.sum += add
		return
	}
	lo := *o.lo
	o.lo = &lo
	ro := *o.ro
	o.ro = &ro
	if add := o.sum; add > 0 {
		o.lo.sum += add
		o.ro.sum += add
		o.sum = 0
	}
	m := (o.l + o.r) >> 1
	if l <= m {
		o.lo.updateRange(l, r, add)
	}
	if r > m {
		o.ro.updateRange(l, r, add)
	}
}

// Interogare punct, folosit împreună cu actualizarea interval de mai sus
func (o *pstNode) querySingle(i int) int {
	if o.l == o.r {
		return o.sum
	}
	m := (o.l + o.r) >> 1
	if i <= m {
		return o.sum + o.lo.querySingle(i)
	}
	return o.sum + o.ro.querySingle(i)
}

//

// Arbore Președinte cu Noduri Dinamice
// Problemă template https://atcoder.jp/contests/abc339/tasks/abc339_g
// - Metodă de utilizare vezi cod https://atcoder.jp/contests/abc339/submissions/50126709
// https://codeforces.com/problemset/problem/1771/F 2500 Cod https://codeforces.com/contest/1771/submission/245657179

//

// EXTRA: Automat de Subsecvențe (Sequence Automation)
// https://www.luogu.com.cn/problem/P5826

// EXTRA: Marcare Permanentă
// todo Yi Ben Tong p239

//

// Arbore de Segmente Li Chao
// Folosit pentru menținerea relațiilor dintre segmente în planul cartezian, frecvent utilizat în probleme de optimizare a pantei
// todo https://oi-wiki.org/ds/li-chao-tree/
//  https://zhuanlan.zhihu.com/p/64946571
//  https://www.luogu.com.cn/blog/fzber0103/Li-Chao-Tree
//  Problemă template https://www.luogu.com.cn/problem/P4097
//  https://codeforces.com/problemset/problem/1175/G
//  https://codeforces.com/contest/1303/problem/G

//

// Wavelet Trees (Arbori Wavelet)
// todo https://www.geeksforgeeks.org/wavelet-trees-introduction/
// https://codeforces.com/blog/entry/52854
// https://www.youtube.com/watch?v=4aSv9PcecDw

// MISC: Suma numerelor nodurilor de pe ultimul rând al arborelui de segmente
// https://www.luogu.com.cn/problem/P9689?contestId=133572
