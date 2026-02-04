package copypasta

import (
	"maps"
	"math"
	"math/bits"
	"reflect"
	"slices"
	"sort"
	"unsafe"
)

/*
Notă: Codul de aici se concentrează pe structuri de date. Pentru algoritmi de statistică pe arbore, vezi secțiunea DP pe arbore din dp.go

De la specific la general: Gândește mai întâi cazul unui lanț, apoi adaugă treptat ramuri pentru a considera cazul general
Cum să enumerezi pe dreapta menținând stânga în problemele pe arbore? Consideră dacă două noduri sunt în relație de strămoș-descendent sau nu

NOTE: Pentru probleme cu arbori cu rădăcină, poți adăuga g[0] = append(g[0], -1) pentru a simplifica codul
NOTE: Deoarece calea dintre oricare două puncte pe arbore echivalează cu diferența simetrică a două căi de la puncte la rădăcină, gândește-te în această direcție pentru probleme cu XOR pe arbore
NOTE: Atenție la cazul special când arborele are o singură muchie, în acest caz cele două frunze corespund aceleiași muchii
NOTE: Pentru probleme de perechi de noduri pe arbore, poți gândi din perspectiva „contribuției pe care o poate produce fiecare muchie" https://codeforces.com/problemset/problem/700/B
NOTE: Numărul de perechi de noduri de pe același nivel cu mai puțin de √n noduri nu depășește n√n, iar numărul de niveluri cu mai mult de √n noduri este mai mic de √n https://codeforces.com/problemset/problem/1806/E
NOTE: Relația dintre două noduri pe arbore: v și w sunt egale [caz special], v este strămoș al lui w, w este strămoș al lui v, altul (v și w sunt în doi subarborii diferiți) https://codeforces.com/problemset/problem/1778/E
NOTE: Înregistrând distanța de la fiecare punct la x pe calea de la x la rădăcină, poți găsi distanța până la x pe calea de la y la rădăcină și astfel să calculezi distanța de la y la x https://codeforces.com/problemset/problem/1790/F

Arborii aleatori au în medie n/2 noduri frunză
On the number of leaves in a random recursive tree https://projecteuclid.org/journals/brazilian-journal-of-probability-and-statistics/volume-29/issue-4/On-the-number-of-leaves-in-a-random-recursive-tree/10.1214/14-BJPS252.pdf

DFS simplu
https://atcoder.jp/contests/abc333/tasks/abc333_d
https://codeforces.com/problemset/problem/1675/D 1300 Împarte arborele în cât mai puține lanțuri
https://codeforces.com/problemset/problem/580/C 1500
https://codeforces.com/problemset/problem/34/D 1600
https://www.luogu.com.cn/problem/P2420

DFS ingenios
https://atcoder.jp/contests/abc163/tasks/abc163_f 2470=CF2579 Numărarea căilor pe arbore

Colorare alb-negru
https://codeforces.com/problemset/problem/1375/G 2800

BFS
https://atcoder.jp/contests/abc070/tasks/abc070_d
https://codeforces.com/problemset/problem/2018/C 1700

Utilizarea stivei recursive pentru a marca rapid nodurile strămoși https://codeforces.com/problemset/problem/1774/E
Problema tipică de statistică pe arbore (de jos în sus) https://codeforces.com/problemset/problem/766/E
Construcție bună https://codeforces.com/problemset/problem/260/D
Problemă bună cu discuție de cazuri https://codeforces.com/problemset/problem/765/E

Greedy pe arbore
https://codeforces.com/problemset/problem/1029/E 2100
https://atcoder.jp/contests/agc004/tasks/agc004_d

XOR pe căi în arbore
LC2791 https://leetcode.cn/problems/count-paths-that-can-form-a-palindrome-in-a-tree/
http://poj.org/problem?id=3764
https://www.luogu.com.cn/problem/UVA13277 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=878&page=show_problem&problem=5201

Mișcare pe arbore (move on tree)
https://codeforces.com/problemset/problem/1774/E

https://en.wikipedia.org/wiki/Tree_traversal#Pre-order,_NLR
Construirea unui arbore binar din preordine și inordine + validare https://atcoder.jp/contests/abc255/tasks/abc255_f

Reprezentarea minimă a arborelui: Analiza complexității
https://leetcode.cn/problems/special-binary-string/solutions/1731760/on-log-n-by-hqztrue-nrmw/

Altele
https://codeforces.com/problemset/problem/1491/E 2400
*/

// namespace
type tree struct{}

// Hash pentru arbori (Hashing root trees)
// O(nlogn)
// https://codeforces.com/blog/entry/113465?#comment-1010870
// Verifică dacă arborele este simetric (se pot ajusta ordinea fiilor) https://codeforces.com/problemset/problem/1800/G
func (*tree) hash(g [][]int, root int) {
	tid := map[string]int{}
	var dfs func(int, int) int
	dfs = func(v, fa int) int {
		ids := make([]int, 0, len(g[v]))
		for _, w := range g[v] {
			if w != fa {
				ids = append(ids, dfs(w, v))
			}
		}
		slices.Sort(ids)
		// do ids...

		_ids := append(ids[:0:0], ids...) // Poate fi omis dacă ids nu este folosit ulterior
		sh := (*reflect.SliceHeader)(unsafe.Pointer(&_ids))
		sh.Len *= bits.UintSize / 8
		s := *(*string)(unsafe.Pointer(sh))
		id, ok := tid[s]
		if !ok {
			id = len(tid) // Începe de la 0
			tid[s] = id
		}
		return id
	}
	dfs(root, -1)
}

// Izomorfism de arbori
// Algoritmul AHU
// https://oi-wiki.org/graph/tree-ahu/
// https://wwwmayr.in.tum.de/konferenzen/Jass08/courses/1/smal/Smal_Paper.pdf
// https://logic.pdmi.ras.ru/~smal/files/smal_jass08_slides.pdf
// todo https://www.zhihu.com/question/55484468/answer/991551284
// todo Tehnici corecte pentru hashing https://zhuanlan.zhihu.com/p/104346215
//
// https://www.luogu.com.cn/problem/P5043
// Combinat cu DP cu schimbare de rădăcină:
// - https://codeforces.com/contest/763/problem/D
// - https://codeforces.com/problemset/problem/1794/E Cod de referință https://codeforces.com/contest/1794/submission/196015876
// https://open.kattis.com/problems/twochartsbecomeone

// https://codeforces.com/contest/342/problem/E
func (*tree) bfsMultiSources(g [][]int, starts []int) {
	dis := make([]int, len(g))
	for i := range dis {
		dis[i] = 1e9
	}
	type pair struct{ v, fa int }
	q := []pair{}
	for _, v := range starts {
		q = append(q, pair{v, -1})
	}
	bfs := func(q []pair) {
		for _, p := range q {
			dis[p.v] = 0
		}
		for len(q) > 0 {
			p := q[0]
			q = q[1:]
			v := p.v
			for _, w := range g[v] {
				if w != p.fa && dis[v]+1 < dis[w] {
					dis[w] = dis[v] + 1
					q = append(q, pair{w, v})
				}
			}
		}
	}
	bfs(q)
}

// DFS: Calea dintre două noduri pe arbore
func (*tree) path(st, end int, g [][]int) (path []int) {
	var f func(v, fa int) bool
	f = func(v, fa int) bool {
		if v == st {
			path = append(path, v)
			return true
		}
		for _, w := range g[v] {
			if w != fa {
				if f(w, v) {
					path = append(path, v)
					return true
				}
			}
		}
		return false
	}
	// Căutare inversă
	f(end, -1)
	return
}

// Preprocesare: nodul move1[v][w] reprezintă nodul pe care îl atingem făcând un pas de la v spre w
// Se definește că nodul atins făcând un pas de la v la v este v
// https://codeforces.com/problemset/problem/1771/D
func (*tree) move1(g [][]int) [][]int {
	move1 := make([][]int, len(g))
	for i := range move1 {
		move1[i] = make([]int, len(g))
	}
	for rt := range move1 {
		var build func(int, int)
		build = func(v, fa int) {
			move1[v][rt] = fa
			for _, w := range g[v] {
				if w != fa {
					build(w, v)
				}
			}
		}
		build(rt, rt)
	}
	return move1
}

// Returnează distanța maximă de la fiecare punct v în sus la fa și apoi la alte puncte
// Trebuie să menținem adâncimea maximă și a doua cea mai mare adâncime pentru fiecare punct
// Vezi și „DP cu schimbare de rădăcină · Varianta 2" din dp.go
// https://oj.niumacode.com/problem/P1499
func (*tree) upDis(root int, g [][]struct{ to, wt int }) []int {
	type tuple struct{ fi, se, w int }
	downDis := make([]tuple, len(g))
	var build func(int, int)
	build = func(v, fa int) {
		fi, se, fw := 0, 0, -2
		for _, e := range g[v] {
			w := e.to
			if w == fa {
				continue
			}
			build(w, v)
			d := downDis[w].fi + e.wt
			if d > fi {
				se = fi
				fi, fw = d, w
			} else if d > se {
				se = d
			}
		}
		downDis[v] = tuple{fi, se, fw} // Lanțul cel mai lung în jos, al doilea cel mai lung, fiul w prin care trece lanțul cel mai lung
	}
	build(root, -1)

	upDis := make([]int, len(g))
	var dfs func(int, int, int)
	dfs = func(v, fa, maxD int) {
		upDis[v] = maxD
		for _, e := range g[v] {
			w := e.to
			if w == fa {
				continue
			}
			if w != downDis[v].w {
				dfs(w, v, max(maxD, downDis[v].fi)+e.wt)
			} else {
				dfs(w, v, max(maxD, downDis[v].se)+e.wt)
			}
		}
	}
	dfs(root, -1, 0)
	return upDis
}

// Două informații de bază: adâncimea nodului și dimensiunea subarborelui
// Adâncimea nodului:
// - Adâncime și strămoși: v este strămoș al lui w dacă și numai dacă dep[v]+dist(v,w)=dep[w]
// - Combinat cu ordinea DFS, poate exprima informații despre un subarbore la o anumită adâncime (vezi tree.inOutTimestamp)
// - Diametru și centru (vezi tree.diameter)
// Dimensiunea subarborelui:
// - Combinat cu ordinea DFS, transformă subarborele în interval (vezi tree.dfnOrder)
// - Centroid și point divide-and-conquer (vezi tree.findCentroid etc.)
// - Heavy-Light Decomposition (vezi tree.heavyLightDecomposition)
// - Folosit pentru a calcula contribuția fiecărei muchii la toate căile https://codeforces.com/problemset/problem/1401/D
//
// Problemă bună offline https://codeforces.com/problemset/problem/570/D
// Abordarea online pentru această problemă este să pui dfn-urile de aceeași adâncime în același grup (dfn-urile din același grup sunt sortate), pentru o anumită adâncime a unui subarbore, în grupul respectiv corespunde un segment continuu de dfn-uri, care poate fi găsit prin căutare binară
func (*tree) depthSize(root int, g [][]int, v int) {
	dep := make([]int, len(g))
	size := make([]int, len(g))
	maxDep := make([]int, len(g)) // EXTRA: Adâncimea maximă a subarborelui
	var build func(int, int, int) int
	build = func(v, fa, d int) int {
		dep[v] = d
		sz := 1
		for _, w := range g[v] {
			if w != fa {
				sz += build(w, v, d+1)
				maxDep[v] = max(maxDep[v], maxDep[w]+1)
			}
		}
		size[v] = sz
		return sz
	}
	build(root, -1, 0)

	// EXTRA: O strategie greedy este să sortezi g[v] după maxDep în ordine descrescătoare
	// https://codeforces.com/contest/1510/submission/111986751
	slices.SortFunc(g[v], func(a, b int) int { return maxDep[b] - maxDep[a] })
}

// Ordine DFS (marcaje temporale de intrare/ieșire) · Varianta 1
// Ideea de bază: Transformă problemele pe arbore (în special problemele de subarbore) în probleme de interval
// Vezi și inOutTimestamp mai jos
// Explicații: https://leetcode.cn/problems/minimum-score-after-removals-on-a-tree/solution/dfs-shi-jian-chuo-chu-li-shu-shang-wen-t-x1kk/
// Video: https://www.bilibili.com/video/BV1pW4y1r7xs/
//
// LC2322 https://leetcode.cn/problems/minimum-score-after-removals-on-a-tree/ 2392
// LC3327 https://leetcode.cn/problems/check-if-dfs-strings-are-palindromes/ 2454
// https://codeforces.com/problemset/problem/1328/E 1900 Exemplu
// https://codeforces.com/problemset/problem/1899/G 1900
// https://codeforces.com/problemset/problem/877/E 2000
// https://codeforces.com/problemset/problem/383/C 2000
// https://codeforces.com/problemset/problem/620/E 2100
// https://codeforces.com/problemset/problem/893/F 2300 Arbore de segmente persistent
// https://codeforces.com/problemset/problem/1528/C 2300 Problemă bună (necesită utilizarea completă a proprietăților marcajelor temporale de intrare/ieșire)
// https://codeforces.com/problemset/problem/2002/D2 2300
// https://codeforces.com/problemset/problem/258/E 2400
// https://codeforces.com/problemset/problem/916/E 2400
// https://codeforces.com/problemset/problem/1467/E 2500
// https://codeforces.com/problemset/problem/372/D 2600
// - Rezolvă mai întâi această problemă https://www.luogu.com.cn/problem/P3320
// https://codeforces.com/problemset/problem/1110/F 2600
// https://codeforces.com/problemset/problem/1416/D 2600
// https://codeforces.com/problemset/problem/163/E 2800 AC 自动机 
// https://codeforces.com/problemset/problem/176/E 3100
// https://ac.nowcoder.com/acm/contest/6383/B
// https://ac.nowcoder.com/acm/contest/9247/B Dat un arbore k-ar complet cu n noduri în preordine, reconstruiește arborele
// - Mai întâi construiește arborele cu BFS, apoi rulează DFS pe arborele construit
// - Sau poți să nu folosești BFS, și să construiești direct graful bazat pe proprietățile arborelui k-ar complet: (indicii nodurilor sunt de la 0 la n-1)
// - for w := 1; w < n; w++ { v := (w - 1) / k; g[v] = append(g[v], w) }
// Altele: Vezi secțiunea despre algoritmul Mo pe arbore din mo.go
func (*tree) dfnOrder(root int, g [][]int, a []int) {
	n := len(a)
	dfnToVal := make([]int, n)
	// Interval închis [l,r]   0 <= l <= r <= n-1
	nodes := make([]struct{ l, r int }, n)
	dfn := 0 // Numerotare în ordine DFS (Depth-First Numbering)
	var buildDFN func(int, int)
	buildDFN = func(v, fa int) {
		nodes[v].l = dfn
		dfnToVal[dfn] = a[v] // Scriem aici pentru preordine; pentru postordine, mută această linie și dfn++ după bucla for
		dfn++
		for _, w := range g[v] {
			if w != fa {
				buildDFN(w, v)
			}
		}
		nodes[v].r = dfn - 1
	}
	buildDFN(root, -1)

	// Returnează [f este nodul strămoș al lui v]
	// if nodes[v].l > nodes[w].l { v, w = w, v }
	// Cazul f == v trebuie tratat separat
	// LC2322 https://leetcode.cn/problems/minimum-score-after-removals-on-a-tree/ 2392
	// Verifică dacă un set dat de noduri se află toate pe o singură cale https://codeforces.com/contest/1702/problem/G2 2000
	// https://codeforces.com/problemset/problem/1527/D 2400
	isAncestor := func(f, v int) bool { return nodes[f].l < nodes[v].l && nodes[v].l <= nodes[f].r }

	{
		dfnToNodeID := make([]int, n)
		for v, o := range nodes {
			dfnToNodeID[o.l] = v
		}
	}

	{
		// Cum se folosește? De obicei combinat cu arbori de intervale indexați (Fenwick Tree) / arbori de segmente
		var v int
		var update, query func(int, int)
		var queryOne func(int)

		o := nodes[v]
		update(o.l, o.r) // Actualizează subarborele (interval închis)
		query(o.l, o.r)  // Interogare subarbore (interval închis)
		queryOne(o.l)    // Interogare nod individual
	}

	{
		// Dacă recursivitatea consumă prea multă memorie, poate fi înlocuită cu simularea manuală a stivei
		// Codul de mai jos este pentru arbori direcționați, nu necesită transmiterea lui fa
		// https://codeforces.com/contest/163/submission/233981400
		root := 0
		nodes := make([]struct{ l, r int }, n) // Interval închis la stânga, deschis la dreapta
		type stackInfo struct{ v, i int }
		st := []stackInfo{{root, 0}}
		nodes[root].l = 1
		dfn := 0
		for len(st) > 0 {
			p := st[len(st)-1]
			v, i := p.v, p.i
			if i < len(g[v]) {
				dfn++
				w := g[v][i]
				nodes[w].l = dfn
				st[len(st)-1].i++
				st = append(st, stackInfo{w, 0})
			} else {
				nodes[v].r = dfn + 1
				st = st[:len(st)-1]
			}
		}
	}

	_ = isAncestor
}

// Ordine DFS (marcaje temporale de intrare/ieșire) · Varianta 2
func (*tree) inOutTimestamp(g [][]int, root int) {
	// Ordine DFS
	timeIn := make([]int, len(g))
	timeOut := make([]int, len(g))
	at := make([]int, len(g)+1)
	clock := 0 // Poate fi modificat să înceapă de la -1
	var build func(int, int)
	build = func(v, fa int) {
		clock++
		timeIn[v] = clock
		at[clock] = v
		for _, w := range g[v] {
			if w != fa {
				build(w, v)
			}
		}
		timeOut[v] = clock
	}
	build(root, -1) // Atenție la cazul de pădure (forest)

	// Returnează [f este nodul strămoș al lui v]
	// Cazul f == v trebuie tratat separat
	// https://codeforces.com/problemset/problem/916/E 2400
	isAncestor := func(f, v int) bool { return timeIn[f] < timeIn[v] && timeIn[v] <= timeOut[f] }
	isAncestor2 := func(v, w int) bool { return isAncestor(v, w) || isAncestor(w, v) }

	{
		// Combinat cu marcajele temporale de adâncime, căutare binară pentru a găsi gama de noduri la o anumită adâncime dintr-un subarbore
		// https://www.lanqiao.cn/problems/5892/learning/?contest_id=145
		// https://codeforces.com/problemset/problem/1076/E 1900
		// https://codeforces.com/problemset/problem/208/E 2100
		// - https://www.luogu.com.cn/problem/P5384
		// - https://atcoder.jp/contests/abc202/tasks/abc202_e
		// https://codeforces.com/problemset/problem/570/D 2200
		// https://codeforces.com/problemset/problem/246/E 2400 CF208E + offline
		// https://www.luogu.com.cn/problem/P7768
		var a []int // Greutăți de noduri   read... 
		type info struct{ tin, tout, dep int }
		nodes := make([]info, len(g))
		depTS := make([][]int, len(g))
		rowVal := make([][]int, len(g))
		ts := 0
		var f func(int, int, int)
		f = func(v, fa, d int) {
			ts++
			nodes[v].tin = ts
			nodes[v].dep = d
			depTS[d] = append(depTS[d], ts)
			rowVal[d] = append(rowVal[d], a[v])
			for _, w := range g[v] {
				if w != fa {
					f(w, v, d+1)
				}
			}
			nodes[v].tout = ts
		}
		f(root, -1, 0)

		// Returnează gama de indici [l,r) în depTS[d] pentru nodurile din subarborele v la adâncimea absolută d
		// Combinat cu RMQ poate calcula greutatea maximă a nodurilor din acea linie
		// d += nodes[v].dep // Adâncime relativă: dacă d este calculat de la v, trebuie adăugată adâncimea nodului în întregul arbore
		query := func(v, d int) (int, int) {
			nf := nodes[v]
			l := sort.SearchInts(depTS[d], nf.tin)
			r := sort.SearchInts(depTS[d], nf.tout+1)
			return l, r
		}
		_ = query
	}

	_, _ = isAncestor, isAncestor2
}

// Acoperire minimă cu căi pe arbore, cerând ca căile să nu se intersecteze, adică fiecare vârf să fie acoperit exact o dată (lungimea căii poate fi 0, adică un singur punct)
// Abordarea greedy este ca pentru fiecare punct și subarborele său să încercăm să facem acel punct să unească două căi din subarborii săi, formând astfel o singură cale (folosind acel punct ca „punct de cot")
// Abordarea DP definește dp[i][0/1] ca numărul minim de căi care acoperă subarborele cu rădăcina i, unde 0 înseamnă că i nu formează o cale cu părintele (folosit ca punct de cot), iar 1 înseamnă că i formează o cale cu părintele (nu este folosit ca punct de cot)
// - Implementarea DP vezi https://blog.csdn.net/clove_unique/article/details/52724434
// https://en.wikipedia.org/wiki/Path_cover
// https://codeforces.com/problemset/problem/618/D
func (*tree) minPathCover(g [][]int) int {
	// Consideră numărul de muchii pe arbore în acoperirea minimă cu căi
	// Este evident că pentru fiecare cale adițională în acoperire, numărul de muchii pe arbore scade cu una
	// Prin urmare: numărul minim de căi = n - numărul maxim de muchii pe arbore
	edgeNum := 0
	var f func(int, int) bool
	f = func(v, fa int) bool {
		c := 0
		for _, w := range g[v] {
			if w != fa && f(w, v) {
				c++
			}
		}
		if c < 2 {
			edgeNum += c
			return true // Poate fi unit cu nodul părinte
		}
		edgeNum += 2
		return false // Nu se unește cu nodul părinte
	}
	f(0, -1)
	return len(g) - edgeNum
}

// Diametrul arborelui / Lanțul cel mai lung       (Abordare DP pe arbore vezi diameter în dp.go)
// Returnează cele două capete ale unui diametru al arborelui și lungimea diametrului (lungimea lanțului cel mai lung)
// Centrul arborelui: punctul de mijloc al diametrului arborelui. Când lungimea diametrului este pară există unul, când este impară există două
// - Dacă adaugi un punct de mijloc la fiecare muchie, poți garanta că centrul arborelui este unul singur
// Proprietăți:
// - Punctul de mijloc al diametrului are suma minimă a distanțelor către toate frunzele
// - Pentru doi arbori, notează capetele diametrului primului arbore ca u și v, capetele diametrului celui de-al doilea arbore ca x și y. Dacă conectezi cei doi arbori cu o muchie, noul arbore va avea un diametru ale cărui capete vor fi cu siguranță două dintre punctele u,v,x,y
//
// De ce nu poți folosi o abordare similară găsirii diametrului pentru a găsi diametrul unui **graf**? De exemplu, făcând două BFS-uri
// Contraexemplu:
// 1 2
// 1 3
// 2 4
// 3 5
// 2 5
// Pornind BFS din 1, este posibil să consideri 5 ca punctul cel mai îndepărtat, apoi pornind BFS din 5 va fi greșit, corect ar fi să pornești BFS din 4
//
// 随机树的直径 https://zhuanlan.zhihu.com/p/398621082
// 树的直径与重心（含动态维护） https://www.luogu.com.cn/blog/Loveti/problem-tree
//
// LC1245 https://leetcode.cn/problems/tree-diameter/
// https://codeforces.com/problemset/problem/1404/B 1900
// https://codeforces.com/problemset/problem/337/D 2000
// https://codeforces.com/problemset/problem/455/C 2100 两棵树连边，连边之后直径最小
// - 简化版 LC3203 https://leetcode.cn/problems/find-minimum-diameter-after-merging-two-trees/
// https://codeforces.com/problemset/problem/734/E 2100 转换的好题 
// https://codeforces.com/problemset/problem/1000/E 2100 e-BCC
// https://codeforces.com/problemset/problem/379/F 2400
// https://codeforces.com/problemset/problem/911/F 2400 贪心
// https://codeforces.com/problemset/problem/1004/E 2400 直径的性质
// https://codeforces.com/problemset/problem/1819/C 2400
// https://codeforces.com/problemset/problem/1617/E 2700 转换成求部分直径 
// - https://oeis.org/A072339
// https://codeforces.com/problemset/problem/516/D 2800
// https://codeforces.com/problemset/problem/842/E 2800 动态加点求直径端点个数
// https://www.luogu.com.cn/problem/P3304 必须边 
// https://www.luogu.com.cn/problem/T238762?contestId=65460 求树中任意一个与 x 距离为 k 的点 
// https://www.lanqiao.cn/problems/5890/learning/?contest_id=145
func (*tree) diameter(st int, g [][]int) (int, int, int) {
	maxD, u := -1, 0
	var findMaxDepth func(int, int, int)
	findMaxDepth = func(v, fa, d int) {
		if d > maxD {
			maxD, u = d, v
		}
		for _, w := range g[v] {
			if w != fa {
				findMaxDepth(w, v, d+1) // d+e.wt
			}
		}
	}
	findMaxDepth(st, -1, 0)
	dv := u
	maxD = -1
	findMaxDepth(u, -1, 0)
	dw := u

	// EXTRA: Obține toate capetele diametrului
	// Orice capăt al diametrului poate fi obținut pornind dintr-unul dintre capetele unui diametru
	// După găsirea diametrului dv-dw, rulează DFS o dată din fiecare capăt, pentru a găsi toate capetele diametrului
	// Notă: Această scriere plus cea de mai sus folosește în total patru DFS-uri, se poate face cu doar două, vezi https://codeforces.com/contest/592/submission/119472149
	// Capătul diametrului cu indicele cel mai mic https://codeforces.com/problemset/problem/592/D
	// Distanța nestrictă a doua ca lungime pe arbore https://ac.nowcoder.com/acm/contest/9557/C (O altă abordare vezi secondDiameter mai jos)
	isEnd := make([]bool, len(g))
	var findAllEnds func(int, int, int)
	findAllEnds = func(v, fa, d int) {
		if d == maxD {
			isEnd[v] = true
			return
		}
		for _, w := range g[v] {
			if w != fa {
				findAllEnds(w, v, d+1)
			}
		}
	}
	findAllEnds(dv, -1, 0)
	findAllEnds(dw, -1, 0)
	ends := []int{}
	for v, e := range isEnd {
		if e {
			ends = append(ends, v)
		}
	}

	// EXTRA: Obține toate punctele de pe diametru
	// https://ac.nowcoder.com/acm/contest/9753/C
	onDiameter := make([]bool, len(g))
	var findVerticesOnDiameter func(int, int, int) bool
	findVerticesOnDiameter = func(v, fa, d int) bool {
		if d == maxD {
			onDiameter[v] = true
			return true
		}
		for _, w := range g[v] {
			if w != fa {
				if findVerticesOnDiameter(w, v, d+1) {
					onDiameter[v] = true
				}
			}
		}
		return onDiameter[v]
	}
	findVerticesOnDiameter(dv, -1, 0)
	findVerticesOnDiameter(dw, -1, 0)
	dvs := []int{}
	for v, on := range onDiameter {
		if on {
			dvs = append(dvs, v)
		}
	}

	// EXTRA: Obține toate nodurile de pe diametru în path
	// path[len(path)/2] este centrul arborelui (unul dintre ele)
	// https://codeforces.com/problemset/problem/1819/C
	path := []int{}
	var findDiameterPath func(int, int) bool
	findDiameterPath = func(v, fa int) bool {
		if v == dw {
			path = append(path, v)
			return true
		}
		for _, w := range g[v] {
			if w != fa && findDiameterPath(w, v) {
				path = append(path, v)
				return true
			}
		}
		return false
	}
	findDiameterPath(dv, -1)

	// EXTRA: Calculează pentru fiecare punct din arborele fără rădăcină punctul cel mai îndepărtat și distanța (Purple Book p.282 problemă de gândire)
	// Pornește DFS din cele două capete ale oricărui diametru, ia valoarea maximă
	// https://codeforces.com/problemset/problem/337/D 2000
	// https://codeforces.com/problemset/problem/911/F 2400
	// Puncte la distanță k de fiecare punct https://atcoder.jp/contests/abc267/tasks/abc267_f
	// https://leetcode.cn/problems/find-the-last-marked-nodes-in-tree/
	farthest := make([]struct{ v, d int }, len(g))
	for i := range farthest {
		farthest[i].d = -1
	}
	var findFarthest func(int, int, int, int)
	findFarthest = func(v, fa, d, tar int) {
		if d > farthest[v].d {
			farthest[v].d = d
			farthest[v].v = tar
		}
		for _, w := range g[v] {
			if w != fa {
				findFarthest(w, v, d+1, tar)
			}
		}
	}
	findFarthest(dv, -1, 0, dv)
	findFarthest(dw, -1, 0, dw)

	return dv, dw, maxD
}

// 非严格次长直径
// https://ac.nowcoder.com/acm/contest/9557/C
func (*tree) secondDiameter(st int, g [][]int) int {
	n := len(g)
	maxD, u, cntD := -1, 0, make([]int, n)
	var f func(v, fa, d int)
	f = func(v, fa, d int) {
		if d > maxD {
			maxD, u = d, v
		}
		cntD[d]++
		for _, w := range g[v] {
			if w != fa {
				f(w, v, d+1)
			}
		}
	}
	maxD = -1
	f(st, -1, 0)

	// Pornește din cele două capete ale diametrului p q pentru a calcula lista de adâncimi, cele mai mari două sunt diametrele p-q și q-p, al treilea de la sfârșit este diametrul nestrictă al doilea ca lungime
	// Aici folosește sortare radix
	maxD, cntD = -1, make([]int, n)
	f(u, -1, 0)
	f(u, -1, 0)
	if cntD[maxD] > 2 {
		return maxD
	}
	return maxD - 1
}

// Centroidul arborelui
// Proprietăți:
//    Când centroidul este rădăcină, numărul maxim de noduri în subarbori este minim, și toate subarborii au dimensiunea < numărul de noduri/2, sau altfel spus, numărul maxim de noduri în subarbori < numărul de noduri/2
//        Invers, dacă există un subarbore cu dimensiunea ≥ numărul de noduri/2, atunci centroidul este în acel subarbore
//    Un arbore are cel mult două centroizi, și sunt adiacenți
//    Un arbore cu un număr impar de noduri are un singur centroid
//    Dintre toate distanțele de la toate punctele din arbore către un anumit punct, suma distanțelor către centroid este minimă; dacă sunt două centroizi, suma distanțelor este aceeași
//    - Concluzie: Conectând doi arbori printr-o muchie, alegând să conectezi centroizii lor respectivi, poți minimiza suma distanțelor tuturor perechilor de puncte https://codeforces.com/problemset/problem/294/E 2300
//    - Această concluzie se aplică și arborilor cu muchii ponderate
//    Conectând doi arbori printr-o muchie pentru a obține un nou arbore, noul centroid se află pe calea dintre vechii centroizi
//    După adăugarea sau ștergerea unui nod frunză dintr-un arbore, centroidul rămâne neschimbat sau se mută la un nod adiacent (cu alte cuvinte, numărul de centroizi poate trece de la unul la două, de la două la unul, sau altfel spus, se poate mișca cel mult cu jumătate de muchie)
//    Centroidul arborelui se află întotdeauna pe lanțul greu al nodului rădăcină https://www.luogu.com.cn/problem/P5666
//    Centroidul arborelui se află întotdeauna pe calea de la centroidul fiului său greu către nodul rădăcină https://www.luogu.com.cn/problem/P5666
// Folosit frecvent ca pas de împărțire în descompunerea centroidului
//
// https://oi-wiki.org/graph/tree-centroid/
// https://en.wikipedia.org/wiki/Tree_(graph_theory)#Properties
//    Every tree has a center consisting of one vertex or two adjacent vertices.
//    The center is the middle vertex or middle two vertices in every longest path.
//    Similarly, every n-vertex tree has a centroid consisting of one vertex or two adjacent vertices.
//    In the first case removal of the vertex splits the tree into subtrees of fewer than n/2 vertices.
//    In the second case, removal of the edge between the two centroidal vertices splits the tree into two subtrees of exactly n/2 vertices.
// 树的直径与重心（含动态维护） https://www.luogu.com.cn/blog/Loveti/problem-tree
// 树重心的性质及动态维护 https://www.cnblogs.com/qlky/p/5781081.html
//
// https://codeforces.com/problemset/problem/1406/C 1700 求两个重心 
// https://codeforces.com/problemset/problem/685/B 1900 求每棵子树的重心 
// https://codeforces.com/problemset/problem/294/E 2300
// https://codeforces.com/problemset/problem/708/C 2300 Edge replacement 后哪些点可以是重心 
// todo https://atcoder.jp/contests/abc362/tasks/abc362_f 重心性质
func (*tree) findCentroid(root int, g [][]int) (centroid int) {
	minOfMaxSubSize := math.MaxInt
	var findCt func(int, int) int
	findCt = func(v, fa int) int {
		size := 1
		maxSubSize := 0
		for _, w := range g[v] {
			if w != fa {
				sz := findCt(w, v)
				maxSubSize = max(maxSubSize, sz)
				size += sz
			}
		}
		// NOTĂ: Dacă poți accesa doar o parte din g, len(g) aici trebuie schimbat cu size-ul corespunzător
		maxSubSize = max(maxSubSize, len(g)-size) // Dimensiunea subarborelui în sus
		if maxSubSize < minOfMaxSubSize {
			minOfMaxSubSize = maxSubSize
			centroid = v
		}
		return size
	}
	findCt(root, -1)
	return
}

// Descompunere centroid (CD, Centroid Decomposition)
// Potrivit pentru a trata probleme legate de căi pe arbore
// După examinarea tuturor căilor care trec printr-un centroid, nu mai trebuie să examinezi acel centroid, pur și simplu îl ștergi
// De fiecare dată procesează recursiv cu centroidul ca rădăcină, astfel adâncimea recursiei nu va depăși O(logn)
// Sau altfel spus, fiecare punct este acoperit de cel mult O(log n) căi care fac cotitură la centroid
// https://oi-wiki.org/graph/tree-divide/
// https://zhuanlan.zhihu.com/p/359209926
// https://codeforces.com/blog/entry/81661
// https://www.luogu.com.cn/blog/user9012/dian-fen-zhi-lve-xie
// https://liu-cheng-ao.blog.uoj.ac/blog/2969
// todo 重心树 代码 https://www.luogu.com.cn/record/103317317
//
// 模板题 https://www.luogu.com.cn/problem/P4178
// - http://poj.org/problem?id=1741
// todo 无需去重的做法（染色法）https://www.luogu.com.cn/blog/1239004072Angel/solution-p4178
// 多个询问 https://www.luogu.com.cn/problem/P3806
// - http://poj.org/problem?id=2114
// https://www.luogu.com.cn/problem/P4149
// 也可以树形 DP https://codeforces.com/problemset/problem/161/D 1800
// https://codeforces.com/problemset/problem/321/C 2100
// https://codeforces.com/problemset/problem/914/E 2400
// 好题 https://codeforces.com/contest/1174/problem/F 2400
// - https://codeforces.com/contest/1174/submission/82371930
// https://codeforces.com/problemset/problem/293/E 2700 两个距离约束
// https://codeforces.com/problemset/problem/776/F 2800
// https://www.luogu.com.cn/problem/P2664
// https://www.luogu.com.cn/problem/SP2939
// https://ac.nowcoder.com/acm/contest/11171/D ∑∑min(a[i],a[j])*dis(i,j)
// UVa12161 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&page=show_problem&problem=3313
// 距离相关
// - https://atcoder.jp/contests/yahoo-procon2018-final/tasks/yahoo_procon2018_final_c
// - https://leetcode.cn/problems/maximize-the-number-of-target-nodes-after-connecting-trees-i/ 
// -- https://leetcode.com/problems/maximize-the-number-of-target-nodes-after-connecting-trees-i/solutions/6103520/centroid-decomposition-o-n-log-n-m-log-m-solution/
// - https://judge.yosupo.jp/problem/vertex_add_range_contour_sum_on_tree

// Descompunere centroid · Varianta întâi
// Parcurge subarborele din dreapta B, verifică subarborele din stânga A (calea este punct din A - centroid - punct din B)
func (tree) centroidDecomposition(g [][]struct{ to, wt int }) int {
	deleted := make([]bool, len(g))
	// Notă: De fapt trebuie doar să salvezi size-ul vecinilor lui ct, dar acest lucru nu este ușor de menținut
	size := make([]int, len(g))
	var findCentroid func(int, int, int) (int, int, int)
	findCentroid = func(v, fa, compSize int) (minSize, ct, faCt int) {
		minSize = math.MaxInt
		maxSubSize := 0
		size[v] = 1
		for _, e := range g[v] {
			w := e.to
			if w != fa && !deleted[w] {
				minSizeW, ctW, faCtW := findCentroid(w, v, compSize)
				if minSizeW < minSize {
					minSize, ct, faCt = minSizeW, ctW, faCtW
				}
				maxSubSize = max(maxSubSize, size[w])
				size[v] += size[w]
			}
		}
		maxSubSize = max(maxSubSize, compSize-size[v])
		if maxSubSize < minSize {
			minSize, ct, faCt = maxSubSize, v, fa
		}
		return
	}

	ans := 0
	tmp := make([]int, len(g))
	var dfs func(int, int, int)
	dfs = func(v, fa, compSize int) {
		_, ct, faCt := findCentroid(v, fa, compSize)
		//if size[v] == 1 {
		//	return
		//}

		pathValSet := map[int]bool{0: true} // 0 表示重心的数据
		for _, e := range g[ct] {
			w := e.to
			if deleted[w] {
				continue
			}
			tmp := tmp[:0]
			var f func(int, int, int)
			f = func(v, fa, pathVal int) {
				// do path & pathValSet like 2sum

				tmp = append(tmp, pathVal)
				for _, e := range g[v] {
					if w := e.to; w != fa && !deleted[w] {
						f(w, v, pathVal+e.wt)
					}
				}
			}
			f(w, ct, e.wt)
			// 注意在递归结束后，才把 tmp 的数据加入 pathValSet
			// 否则会把在同一棵子树内的数据当作另一棵子树的数据
			for _, pathVal := range tmp {
				pathValSet[pathVal] = true
			}
		}

		// 删除重心
		deleted[ct] = true
		for _, e := range g[ct] {
			w := e.to
			if !deleted[w] {
				if w != faCt {
					dfs(w, ct, size[w])
				} else {
					dfs(w, ct, compSize-size[ct])
				}
			}
		}
	}
	dfs(0, -1, len(g))
	return ans
}

// 点分治 · 其二
// 适用场景：对每个点，计算和这个点有关的【路径信息】，比如距离、路径上的节点满足什么性质等
// 1. 从重心出发，统计整个重心连通块的数据
// 2. 对于重心的子树 A，先去掉子树 A 在第 1 步中统计的数据
// 3. 然后递归子树 A，对于子树 A 中的每个点 x，计算子树 A 中的点经过 x 到不在子树 A 的点的【路径信息】
// 4. 递归结束，恢复子树 A 的数据，处理重心的下一棵子树 B，回到第 2 步
// 5. 去掉整个重心连通块的数据，处理下一个重心连通块
// 下面的代码以 https://codeforces.com/problemset/problem/914/E 2400 为例
// - 对于每个顶点，输出经过该顶点的回文路径的数量
// todo https://leetcode.com/problems/maximize-the-number-of-target-nodes-after-connecting-trees-i/solutions/6103520/centroid-decomposition-o-n-log-n-m-log-m-solution/
func (tree) centroidDecomposition2(g [][]int, s string) []int {
	deleted := make([]bool, len(g))
	size := make([]int, len(g))
	var findCentroid func(int, int, int) (int, int, int)
	findCentroid = func(v, fa, compSize int) (minSize, ct, faCt int) {
		minSize = math.MaxInt
		maxSubSize := 0
		size[v] = 1
		for _, w := range g[v] {
			if w != fa && !deleted[w] {
				minSizeW, ctW, faCtW := findCentroid(w, v, compSize)
				if minSizeW < minSize {
					minSize, ct, faCt = minSizeW, ctW, faCtW
				}
				maxSubSize = max(maxSubSize, size[w])
				size[v] += size[w]
			}
		}
		maxSubSize = max(maxSubSize, compSize-size[v])
		if maxSubSize < minSize {
			minSize, ct, faCt = maxSubSize, v, fa
		}
		return
	}

	ans := make([]int, len(g))
	for i := range ans {
		ans[i] = 1
	}

	// 更新从 ct 出发的路径信息
	// delta = 1 或 -1
	cnt := [1 << 20]int{}
	var updateCC func(int, int, int, int)
	updateCC = func(v, fa, delta, pathMask int) {
		//pathMask++
		pathMask ^= 1 << (s[v] - 'a')
		cnt[pathMask] += delta
		for _, w := range g[v] {
			if w != fa && !deleted[w] {
				updateCC(w, v, delta, pathMask)
			}
		}
	}

	// （用两数之和的思路思考）
	// 计算「经过 v 向上，在重心拐弯，到其它子树」的路径信息
	// pathMask 从 ct 的儿子开始
	// 每个 v 至多被 O(log n) 个在重心拐弯的路径覆盖
	var calc func(int, int, int) int
	calc = func(v, fa, pathMask int) int {
		pathMask ^= 1 << (s[v] - 'a')
		// 单独计算：从 v 出发的路径信息
		res := cnt[pathMask]
		for i := 1; i < len(cnt); i <<= 1 {
			res += cnt[pathMask^i]
		}
		// 把 v 下面的也加上，这样最终算出的是经过 v 的路径信息
		for _, w := range g[v] {
			if w != fa && !deleted[w] {
				res += calc(w, v, pathMask)
			}
		}
		ans[v] += res
		return res
	}

	var dfs func(int, int, int)
	dfs = func(v, fa, compSize int) {
		_, ct, faCt := findCentroid(v, fa, compSize)

		updateCC(ct, -1, 1, 0)
		// 单独计算：从 ct 出发的路径信息
		res := cnt[0]
		for i := 1; i < len(cnt); i <<= 1 {
			res += cnt[i]
		}
		// 再加上经过 ct 的路径信息
		for _, w := range g[ct] {
			if deleted[w] {
				continue
			}
			// 排除 w 子树后再计算
			updateCC(w, ct, -1, 1<<(s[ct]-'a'))
			res += calc(w, ct, 0)
			updateCC(w, ct, 1, 1<<(s[ct]-'a'))
		}
		// v->w 和 w->v 算了两次，同时去掉 [v] 这一个点的路径信息（注意初始化的时候 ans[i] = 1）
		ans[ct] += res / 2

		// 去掉整个重心连通块的路径信息
		updateCC(ct, -1, -1, 0)
		// 删除重心
		deleted[ct] = true

		// 处理其它重心连通块
		for _, w := range g[ct] {
			if !deleted[w] {
				if w != faCt {
					dfs(w, ct, size[w])
				} else {
					dfs(w, ct, compSize-size[ct])
				}
			}
		}
	}
	dfs(0, -1, len(g))
	return ans
}

// 动态点分治 点分树
// 维护 x 到 ct 的信息和 ct 到其余点的信息，就可以快速地处理 x 到其余所有点的信息（对于一个 x 来说，它的 ct 有 O(logn) 个）
// 适用于不关心树的形态的问题，比如路径问题，联通块问题，寻找关键点问题等等
// 提示：结合【贡献法】
// https://oi-wiki.org/graph/dynamic-tree-divide/
// https://oi-wiki.org/graph/tree-divide/#%E7%82%B9%E5%88%86%E6%A0%91
//
// 无修改 https://www.luogu.com.cn/problem/P3241
// 单点修改 https://www.luogu.com.cn/problem/P6329
// todo 点分树+堆 https://www.luogu.com.cn/problem/P2056 https://www.luogu.com.cn/problem/SP2666
//  借助点分树移动答案 https://www.luogu.com.cn/problem/P3345
//  动态加点的点分树+平衡树 https://www.luogu.com.cn/problem/P3920 
//  - 除去动态加点就是点分树套路。加点时默认新点的点分父亲为原树父亲，当某点分子树不平衡度超过某个阈值，重新点分治即可。
//  边分树+虚树 https://www.luogu.com.cn/problem/P4220
//  边分树+虚树 https://www.luogu.com.cn/problem/P4565
//  思维 | 最大深度最小的点分树 https://www.luogu.com.cn/problem/P5912
//  所有路径的点权异或和 + 单点修改 https://codeforces.com/gym/527120/problem/B CCPC 2024 上海市赛
func (*tree) centroidDecompositionTree(g [][]struct{ to, wt int }, root int, a []int) {
	deleted := make([]bool, len(g))
	size := make([]int, len(g))
	var findCentroid func(int, int, int) (int, int, int)
	findCentroid = func(v, fa, compSize int) (minSize, ct, faCt int) {
		minSize = math.MaxInt
		maxSubSize := 0
		size[v] = 1
		for _, e := range g[v] {
			w := e.to
			if w != fa && !deleted[w] {
				if minSizeW, ctW, faCtW := findCentroid(w, v, compSize); minSizeW < minSize {
					minSize, ct, faCt = minSizeW, ctW, faCtW
				}
				maxSubSize = max(maxSubSize, size[w])
				size[v] += size[w]
			}
		}
		maxSubSize = max(maxSubSize, compSize-size[v])
		if maxSubSize < minSize {
			minSize, ct, faCt = maxSubSize, v, fa
		}
		return
	}

	// paCts[x] 存储着 x 到其 ct 的信息（x 在 O(logn) 个重心连通块中）
	// paCts[x][0] 是最大的重心连通块，paCts[x][-1] 是最小的重心连通块
	// 注意：这个顺序不能表示与 x 的远近关系（可能 x 就在 paCts[x][0] 旁边，但离 paCts[x][1] 比较远）
	type disInfo struct{ ct, sonI, ctDis int }
	paCts := make([][]disInfo, len(g))

	// sonInfo[ct][i] 存储着 ct 到其重心连通块内的 g[ct][i] 这棵子树的其余点的信息
	sonInfo := make([][]fenwick, len(g))

	// mergeSonInfo[ct] 存储着 ct 到其重心连通块内的其余点的信息（不含 ct 这个点）
	mergeSonInfo := make([]fenwick, len(g))

	var dfs func(int, int, int)
	dfs = func(v, fa, compSize int) {
		_, ct, faCt := findCentroid(v, fa, compSize)

		sonInfo[ct] = make([]fenwick, len(g[ct]))
		totA := make(fenwick, compSize+1)
		for idx, e := range g[ct] {
			w := e.to
			if deleted[w] {
				continue
			}
			var sizeW int
			if w != faCt {
				sizeW = size[w]
			} else {
				sizeW = compSize - size[ct]
			}
			sumA := make(fenwick, sizeW+1)
			var f func(int, int, int)
			f = func(v, fa, d int) {
				paCts[v] = append(paCts[v], disInfo{ct, idx, d})
				sumA[d] += a[v]
				totA[d] += a[v]
				for _, e := range g[v] {
					w := e.to
					if w != fa && !deleted[w] {
						f(w, v, d+e.wt) // d+1
					}
				}
			}
			f(w, ct, e.wt) // 1
			for i := 1; i <= sizeW; i++ {
				if j := i + i&-i; j <= sizeW {
					sumA[j] += sumA[i]
				}
			}
			sonInfo[ct][idx] = sumA
		}
		for i := 1; i <= compSize; i++ {
			if j := i + i&-i; j <= compSize {
				totA[j] += totA[i]
			}
		}
		mergeSonInfo[ct] = totA

		deleted[ct] = true
		for _, e := range g[ct] {
			w := e.to
			if deleted[w] {
				continue
			}
			if w != faCt {
				dfs(w, ct, size[w])
			} else {
				dfs(w, ct, compSize-size[ct])
			}
		}
	}
	dfs(root, -1, len(g))

	update := func(x, val int) {
		delta := val - a[x]
		a[x] = val
		for _, p := range paCts[x] {
			sonInfo[p.ct][p.sonI].update(p.ctDis, delta)
			mergeSonInfo[p.ct].update(p.ctDis, delta)
		}
	}

	// https://www.luogu.com.cn/problem/P6329
	query := func(cur, k int) int {
		// 单独统计 cur
		res := a[cur]
		// 统计 cur 作为重心时，到它所在重心连通块的其余点的信息
		res += mergeSonInfo[cur].pre(min(k, len(mergeSonInfo[cur])-1))
		for _, p := range paCts[cur] {
			if p.ctDis > k {
				continue
			}
			// 单独统计 cur 与 p.ct 的信息
			res += a[p.ct]
			// 统计 p.ct 到重心连通块内的其余点的信息（个数），注意不能包含 cur 所在子树（否则就重复统计了）
			res += mergeSonInfo[p.ct].pre(min(k-p.ctDis, len(mergeSonInfo[p.ct])-1)) -
				sonInfo[p.ct][p.sonI].pre(min(k-p.ctDis, len(sonInfo[p.ct][p.sonI])-1))
		}
		return res
	}

	_ = []any{update, query}
}

// 边分治
// todo https://oi-wiki.org/graph/tree-divide/#%E8%BE%B9%E5%88%86%E6%B2%BB

// 最近公共祖先 · 其一 · 基于树上倍增
// 【模板讲解】树上倍增算法（以及最近公共祖先） 
// - 请看 https://leetcode.cn/problems/kth-ancestor-of-a-tree-node/solution/mo-ban-jiang-jie-shu-shang-bei-zeng-suan-v3rw/
// O(nlogn) 预处理，O(logn) 查询
// 适用于查询量和节点数等同的情形
// 适用于可以动态添加节点（挂叶子）的情形
// NOTE: 多个点的 LCA 等于 dfn_min 和 dfn_max 的 LCA
// https://oi-wiki.org/graph/lca/#_5
// 另见 mo.go 中的【树上莫队】
//
// 倍增 LC1483 https://leetcode.cn/problems/kth-ancestor-of-a-tree-node/
// 模板题 https://www.luogu.com.cn/problem/P3379
// https://codeforces.com/problemset/problem/33/D 2000
// https://codeforces.com/problemset/problem/1304/E 2000
// https://codeforces.com/problemset/problem/1702/G2 2000 分类讨论
// - https://codeforces.com/problemset/problem/1527/D 2400 分类讨论（思路同 CF1702G2，但不需要倍增）
// https://codeforces.com/problemset/problem/519/E 2100 到两点距离相同的点的数量
// https://codeforces.com/problemset/problem/1535/E 2200
// https://codeforces.com/problemset/problem/379/F 2400
// https://codeforces.com/problemset/problem/916/E 2400
// https://codeforces.com/problemset/problem/1902/F 2400 线性基
// - https://www.luogu.com.cn/problem/P3292 [SCOI2016] 幸运数字
// https://codeforces.com/problemset/problem/372/D 2600
// - Rezolvă mai întâi această problemă https://www.luogu.com.cn/problem/P3320
// https://codeforces.com/problemset/problem/842/E 2800 动态加点求直径端点个数
// https://codeforces.com/problemset/problem/986/E 2800
// https://codeforces.com/problemset/problem/176/E 3100
// - 简化版 https://leetcode.cn/problems/minimum-weighted-subgraph-with-the-required-paths-ii/
// - 静态查询 https://atcoder.jp/contests/typical90/tasks/typical90_ai
// https://ac.nowcoder.com/acm/contest/6913/C 路径点权乘积 
// https://oj.niumacode.com/problem/P1499 包含两个点 x y 的最长路径
// k=3 个点的子树边权和 https://leetcode.cn/problems/minimum-weighted-subgraph-with-the-required-paths-ii/
//
// 维护元素和 LC2836 https://leetcode.cn/problems/maximize-value-of-function-in-a-ball-passing-game/
// 维护边权出现次数 LC2846 https://leetcode.cn/problems/minimum-edge-weight-equilibrium-queries-in-a-tree/
// 维护最大值（与 MST 结合）https://codeforces.com/problemset/problem/609/E 2100
//    变体 https://codeforces.com/problemset/problem/733/F 2200
// 维护最大值（与 MST 结合）LC1697 https://leetcode.cn/problems/checking-existence-of-edge-length-limited-paths/
// 维护最大值（与 MST 结合）LC1724（上面这题的在线版）https://leetcode.cn/problems/checking-existence-of-edge-length-limited-paths-ii/
// 维护最大值（与 MST 结合）https://codeforces.com/problemset/problem/827/D 2700 
// 维护最大值和严格次大值（严格次小 MST）：见 graph.go 中的 strictlySecondMST
// 维护前十大（点权）https://codeforces.com/problemset/problem/587/C 2200
// 维护最大子段和 https://codeforces.com/problemset/problem/1843/F2 2300
// 维护从 x 往上有几个不同的 OR https://codeforces.com/problemset/problem/1878/G 2300
// 维护最大值 https://www.hackerearth.com/practice/algorithms/graphs/graph-representation/practice-problems/algorithm/optimal-connectivity-c6ae79ca/
// http://acm.hdu.edu.cn/showproblem.php?pid=7345
//
// 树上倍增-查询深度最小的未被标记的点 https://codeforces.com/problemset/problem/980/E 2200
// 题目推荐 https://cp-algorithms.com/graph/lca.html#toc-tgt-2
// todo poj2763 poj1986 poj3728
func (*tree) lcaBinaryLifting(root int, g [][]int) {
	// 另见 dp.go 中的 binaryLifting

	const mx = 17 // bits.Len(最大节点数)
	pa := make([][mx]int, len(g))
	dep := make([]int, len(g)) // 根节点的深度为 0
	//dis := make([]int, len(g))
	var buildPa func(int, int)
	buildPa = func(v, p int) {
		pa[v][0] = p
		for _, w := range g[v] {
			if w == p {
				continue
			}
			dep[w] = dep[v] + 1
			//dis[w] = dis[v] + e.wt
			buildPa(w, v)
		}
	}
	buildPa(root, -1) // pa[root][0] = -1
	for i := range mx - 1 {
		for v := range pa {
			if p := pa[v][i]; p != -1 {
				pa[v][i+1] = pa[p][i]
			} else {
				pa[v][i+1] = -1
			}
		}
	}
	// Pornind de la v, sărim în sus până la adâncimea specificată d
	// https://en.wikipedia.org/wiki/Level_ancestor_problem
	// https://codeforces.com/problemset/problem/1535/E 2200
	uptoDep := func(v, d int) int {
		if d > dep[v] {
			panic(-1)
		}
		for k := uint32(dep[v] - d); k > 0; k &= k - 1 {
			v = pa[v][bits.TrailingZeros32(k)]
		}
		return v
	}
	getLCA := func(v, w int) int {
		if dep[v] > dep[w] {
			v, w = w, v
		}
		w = uptoDep(w, dep[v])
		if w == v {
			return v
		}
		for i := mx - 1; i >= 0; i-- {
			if pv, pw := pa[v][i], pa[w][i]; pv != pw {
				v, w = pv, pw
			}
		}
		return pa[v][0]
	}
	getDis := func(v, w int) int { return dep[v] + dep[w] - dep[getLCA(v, w)]*2 }
	//getDis := func(v, w int) int { return dis[v] + dis[w] - dis[getLCA(v, w)]*2 }

	{
		var dis []int
		// Pornind de la v, ne deplasăm spre rădăcină【cel mult】d distanță, returnând cel mai îndepărtat nod la care putem ajunge
		// Dacă căutăm nodul țintă la【cel puțin】d distanță, putem sări în sus cel mult d-1, apoi să sărim încă un nod în sus
		// 讲解 https://leetcode.cn/problems/find-weighted-median-node-in-tree/solutions/3700556/mo-ban-zui-jin-gong-gong-zu-xian-lcapyth-6ekj/
		//
		// NOIP2012·提高 疫情控制 https://www.luogu.com.cn/problem/P1084
		// 变形 https://codeforces.com/problemset/problem/932/D
		// 点权写法 https://codeforces.com/problemset/problem/1059/E 2400
		// https://www.luogu.com.cn/problem/P7167
		// https://leetcode.cn/problems/find-weighted-median-node-in-tree/
		uptoDis := func(v, d int) int {
			dv := dis[v]
			for i := mx - 1; i >= 0; i-- {
				if p := pa[v][i]; p != -1 && dv-dis[p] <= d {
					v = p
				}
			}
			// dep[v0] - dep[v] este numărul de pași efectuați
			return v
		}
		_ = uptoDis
	}

	// EXTRA: Intrare v și to, to poate fi un descendent al lui v, returnează al doilea nod pe calea de la v la to (un copil al lui v)
	// Dacă to nu este un descendent al lui v, returnează -1
	// https://codeforces.com/problemset/problem/1702/G2 2000 判断节点列表能否连成线（在某条路径上）
	// https://codeforces.com/problemset/problem/916/E 2400
	down1 := func(v, to int) int {
		if dep[to] <= dep[v] {
			return -1
		}
		to = uptoDep(to, dep[v]+1)
		if pa[to][0] == v {
			return to
		}
		return -1
	}

	// EXTRA: Pornind de la v, facem un pas în direcția lui to
	// Intrarea trebuie să garanteze că v != to
	move1 := func(v, to int) int {
		if v == to {
			panic(-1)
		}
		if getLCA(v, to) == v { // to este sub v
			return uptoDep(to, dep[v]+1)
		}
		// lca este deasupra lui v
		return pa[v][0]
	}

	// EXTRA: Pornind de la v, sărim în sus k pași
	// Dacă nu există, returnează -1
	// O(1) 求法见长链剖分
	uptoKthPa := func(v, k int) int {
		for ; k > 0 && v != -1; k &= k - 1 {
			v = pa[v][bits.TrailingZeros32(uint32(k))]
		}
		return v
	}

	// EXTRA: Intrare v și w, returnează punctul de mijloc pe calea de la v la w
	// Valoarea returnată este un array, deoarece pot exista două puncte de mijloc
	// În cazul în care există două puncte de mijloc, garantăm că primul punct din valoarea returnată este mai aproape de v
	midPath := func(v, w int) []int {
		lca := getLCA(v, w)
		dv := dep[v] - dep[lca]
		dw := dep[w] - dep[lca]
		if dv == dw {
			return []int{lca}
		}
		if dv > dw {
			mid := uptoKthPa(v, (dv+dw)/2)
			if (dv+dw)%2 == 0 {
				return []int{mid}
			}
			return []int{mid, pa[mid][0]}
		} else {
			mid := uptoKthPa(w, (dv+dw)/2)
			if (dv+dw)%2 == 0 {
				return []int{mid}
			}
			return []int{pa[mid][0], mid} // pa[mid][0] este mai aproape de v
		}
	}

	// EXTRA: Calculează lungimea celei mai lungi căi care conține v și w
	// https://oj.niumacode.com/problem/P1499
	var dis []int
	var downDis []struct{ fi, se, w int } // vezi tree.upDis
	var upDis []int                       // vezi tree.upDis
	includeDis := func(v, w int) int {
		if v == w {
			return upDis[v] + downDis[v].fi
		}
		if dep[v] > dep[w] { // Schimbăm în avans
			v, w = w, v
		}
		var getLCA func(int, int) (int, bool) // Dacă nu există relație de strămoș, returnează true
		lca, ok := getLCA(v, w)
		d := dis[v] + dis[w] - dis[lca]*2 + downDis[w].fi
		if ok { // Doar un caz, v merge în jos
			return d + downDis[v].fi
		}
		if uptoDep(w, dep[v]+1) != downDis[v].w {
			return d + max(upDis[v], downDis[v].fi) // v merge în sus sau merge pe lanțul maxim în jos
		}
		return d + max(upDis[v], downDis[v].se) // v merge în sus sau merge pe al doilea lanț maxim în jos
	}

	{
		// EXTRA: În timpul Binary Lifting, menținem alte proprietăți, cum ar fi valorile extreme ale ponderilor muchiilor etc.
		// 下面的代码来自 https://codeforces.com/problemset/problem/609/E 2100
		// EXTRA: 额外维护最值边的下标，见 https://codeforces.com/contest/733/submission/120955685
		// https://codeforces.com/problemset/problem/827/D 2700
		// 点权写法 https://codeforces.com/problemset/problem/1059/E 2400
		type nb struct{ to, wt int }
		var g [][]nb // read g ...

		const mx = 18
		type data int
		type pair struct {
			p     int
			maxWt data
		}
		pa := make([][mx]pair, len(g))
		dep := make([]int, len(g))
		var build func(int, int)
		build = func(v, p int) {
			pa[v][0].p = p
			for _, e := range g[v] {
				w := e.to
				if w == p {
					continue
				}
				pa[w][0].maxWt = data(e.wt)
				dep[w] = dep[v] + 1
				build(w, v)
			}
		}
		build(0, -1)

		merge := func(a, b data) data {
			return data(max(int(a), int(b)))
		}

		for i := range mx - 1 {
			for v := range pa {
				if p := pa[v][i]; p.p != -1 {
					pp := pa[p.p][i]
					pa[v][i+1] = pair{pp.p, merge(p.maxWt, pp.maxWt)}
				} else {
					pa[v][i+1].p = -1
				}
			}
		}

		// În timp ce calculăm LCA(v,w), calculăm și valorile extreme ale ponderilor muchiilor pe v-w
		getLCA := func(v, w int) (lca int, maxWt data) {
			//pathLen := dep[v] + dep[w]
			if dep[v] > dep[w] {
				v, w = w, v
			}
			for k := uint32(dep[w] - dep[v]); k > 0; k &= k - 1 {
				p := pa[w][bits.TrailingZeros32(k)]
				maxWt = merge(maxWt, p.maxWt)
				w = p.p
			}
			if w != v {
				for i := mx - 1; i >= 0; i-- {
					pv, pw := pa[v][i], pa[w][i]
					if pv.p != pw.p {
						maxWt = merge(maxWt, merge(pv.maxWt, pw.maxWt))
						v, w = pv.p, pw.p
					}
				}
				maxWt = merge(maxWt, merge(pa[v][0].maxWt, pa[w][0].maxWt))
				v = pa[v][0].p
			}
			// Dacă este pondere de nod, adăugăm aici maxWt = merge(maxWt, pa[v][0].maxWt)
			lca = v
			//pathLen -= dep[lca] * 2
			return
		}

		_ = getLCA
	}

	_ = []interface{}{getDis, uptoKthPa, down1, move1, midPath, includeDis}
}

// Cel mai mic strămoș comun · Varianta a doua · Bazat pe RMQ
// Preprocesare O(nlogn), interogare O(1)
// Deoarece preprocesarea tabelului ST se bazează pe o secvență de lungime 2n, constanta este mai mare decât algoritmul de Binary Lifting. Consumul de memorie este, de asemenea, cam de două ori mai mare (acest lucru poate fi ignorat)
// Avantajul este complexitatea scăzută a interogării, potrivit pentru situații cu multe interogări
// https://oi-wiki.org/graph/lca/#rmq
// todo DFS 序求 LCA（常数更小）https://www.luogu.com.cn/article/pu52m9ue https://www.cnblogs.com/alex-wei/p/DFN_LCA.html
// https://codeforces.com/problemset/problem/342/E
// 注：如果只有路径修改+查询，可以用欧拉序列 + 树状数组/线段树，见《挑战》p.332 http://poj.org/problem?id=2763
func (*tree) lcaRMQ(root int, g [][]int) {
	vs := make([]int, 0, 2*len(g)-1)  // Secvența Euler
	pos := make([]int, len(g))        // pos[v] reprezintă indexul primei apariții a lui v în vs
	dep := make([]int, 0, 2*len(g)-1) // Secvența adâncimilor, corespunde unu-la-unu cu secvența Euler
	disRoot := make([]int, len(g))    // disRoot[v] reprezintă distanța de la v la root
	var build func(v, p, d int)       // Dacă există ponderi pe muchii, este nevoie de parametru suplimentar dis
	build = func(v, p, d int) {
		pos[v] = len(vs)
		vs = append(vs, v)
		dep = append(dep, d)
		disRoot[v] = d
		for _, w := range g[v] {
			if w != p {
				build(w, v, d+1) // d+e.wt
				vs = append(vs, v)
				dep = append(dep, d)
			}
		}
	}
	build(root, -1, 0)

	type stPair struct{ v, i int }
	const mx = 17 + 1 // bits.Len(len(dep))
	var st [][mx]stPair
	stInit := func(a []int) {
		n := len(a)
		st = make([][mx]stPair, n)
		for i, v := range a {
			st[i][0] = stPair{v, i}
		}
		for j := 1; 1<<j <= n; j++ {
			for i := 0; i+1<<j <= n; i++ {
				if a, b := st[i][j-1], st[i+1<<(j-1)][j-1]; a.v < b.v {
					st[i][j] = a
				} else {
					st[i][j] = b
				}
			}
		}
	}
	stInit(dep)
	stQuery := func(l, r int) int { // [l,r) atenție că l r sunt numerotate de la 0
		k := bits.Len(uint(r-l)) - 1
		a, b := st[l][k], st[r-1<<k][k]
		if a.v < b.v {
			return a.i
		}
		return b.i
	}
	// Atenție la conversia indexurilor, la afișarea LCA trebuie să adăugăm +1
	getLCA := func(v, w int) int {
		pv, pw := pos[v], pos[w]
		if pv > pw {
			pv, pw = pw, pv
		}
		return vs[stQuery(pv, pw+1)]
	}
	getDis := func(v, w int) int { return disRoot[v] + disRoot[w] - disRoot[getLCA(v, w)]*2 }

	_ = getDis
}

// Cel mai mic strămoș comun · Varianta a treia · Algoritm offline Tarjan
// 时间复杂度 O(n+qα)
// 原论文 https://dl.acm.org/doi/pdf/10.1145/800061.808753
// https://core.ac.uk/download/pdf/82125836.pdf
// https://oi-wiki.org/graph/lca/#tarjan
// https://cp-algorithms.com/graph/lca_tarjan.html
// todo 线性做法 https://ljt12138.blog.uoj.ac/blog/4874
// 类似思路可以用在求 RMQ 上 https://codeforces.com/blog/entry/48994
//
// LC2646 https://leetcode.cn/problems/minimize-the-total-price-of-the-trips/
func (*tree) lcaTarjan(root int, edges, queries [][]int) []int {
	n := len(edges) - 1
	g := make([][]int, n)
	for _, e := range edges {
		v, w := e[0], e[1]
		g[v] = append(g[v], w)
		g[w] = append(g[w], v)
	}

	nq := len(queries)
	lca := make([]int, nq)
	dis := make([]int, nq) // dis(q.v,q.w)
	type query struct{ w, i int }
	qs := make([][]query, len(g))
	for i, q := range queries {
		v, w := q[0], q[1]
		// Prima variantă: garantează că atunci când v=w se actualizează exact unul (înțelege în combinație cu if w := q.w; w == v || ... de mai jos)
		qs[v] = append(qs[v], query{w, i})
		if v != w {
			qs[w] = append(qs[w], query{v, i})
		}

		// A doua variantă: tratează separat cazul v==w
		//if v != w {
		//	qs[v] = append(qs[v], query{w, i})
		//	qs[w] = append(qs[w], query{v, i})
		//} else {
		//	// do v==w...
		//	lca[i] = v
		//	dis[i] = 0
		//}
	}

	_fa := make([]int, len(g))
	for i := range _fa {
		_fa[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if _fa[x] != x {
			_fa[x] = find(_fa[x])
		}
		return _fa[x]
	}

	dep := make([]int, len(g))
	// De ce nu folosim un array bool?
	// Pentru do(v, w, lcaVW) din codul de mai jos
	// Dacă v este strămoșul lui w, atunci se va declanșa o dată după ce w termină recursivitatea și din nou după ce v termină recursivitatea
	// Dacă do are actualizări incrementale, atunci acest lucru este incorect
	// Metoda de marcare cu trei culori poate garanta că se va declanșa o singură dată
	color := make([]int8, len(g))
	var tarjan func(int, int)
	tarjan = func(v, d int) {
		dep[v] = d
		color[v] = 1
		for _, w := range g[v] {
			if color[w] == 0 {
				tarjan(w, d+1)
				_fa[w] = v // Echivalent cu a combina toate nodurile subarborelui lui w în v
			}
		}
		for _, q := range qs[v] {
			w := q.w
			// color[w] == 2 înseamnă că subarborele în care se află y a fost complet parcurs
			// Adică înseamnă că w a fost deja combinat în LCA-ul său cu v
			if w == v || color[w] == 2 {
				lcaVW := find(w)
				lca[q.i] = lcaVW
				dis[q.i] = dep[v] + dep[w] - dep[lcaVW]*2
				// do(v, w, lcaVW)...
			}
		}
		color[v] = 2
	}
	tarjan(root, 0)
	return lca
}

// Aplicarea LCA: Diferențiere pe arbore
// 入门（单点更新）LC2445 https://leetcode.cn/problems/number-of-nodes-with-value-one/
// Operația constă în actualizarea ponderilor nodurilor sau muchiilor pe calea v-w (inițial 0)
// Pentru ponderi de nod: diff[lca] -= val și diff[father[lca]] -= val
//    Considerăm x-lca-y ca x-lca'-lca-y, unde lca' este copilul lui lca,
//    atunci x-lca' corespunde cu diff[x] += val și diff[lca] -= val
//    lca-y corespunde cu diff[y] += val și diff[father[lca]] -= val
// Pentru ponderi de muchie: diff[lca] -= 2 * val (definim diff ca valoarea de diferențiere de la nod la părintele său)
// https://www.luogu.com.cn/blog/RPdreamer/ci-fen-and-shu-shang-ci-fen
// https://zhuanlan.zhihu.com/p/61299306
// todo https://loj.ac/d/1698
// 模板题（点权）https://www.luogu.com.cn/problem/P3128 LC2646 https://leetcode.cn/problems/minimize-the-total-price-of-the-trips/
// 模板题（边权）https://codeforces.com/problemset/problem/191/C
// https://www.luogu.com.cn/problem/P2680 好题
// https://codeforces.com/problemset/problem/1707/C
func (*tree) differenceInTree(n, root int, g, queries [][]int) []int {
	var pa [][]int
	var getLCA func(int, int) int

	diff := make([]int, n)
	update := func(v, w, val int) {
		diff[v] += val
		diff[w] += val
		lca := getLCA(v, w)
		diff[lca] -= val // 点权
		if f := pa[lca][0]; f >= 0 {
			diff[f] -= val // 点权
		}
		//diff[lca] -= 2 * val // 边权
	}
	for _, q := range queries {
		v, w, val := q[0], q[1], q[2]
		update(v, w, val)
	}

	// Calculăm de jos în sus ponderile nodurilor/muchiilor pentru fiecare punct
	ans := make([]int, n)
	var sumDiff func(int, int) int
	sumDiff = func(v, fa int) int {
		sumD := diff[v]
		for _, w := range g[v] {
			if w != fa {
				s := sumDiff(w, v)
				//ans[e.eid] = s // Pondere de muchie
				sumD += s
			}
		}
		ans[v] = sumD // Pondere de nod
		return sumD
	}
	sumDiff(root, -1)

	return ans
}

// LCA+DFN: Arbore virtual / Arbore auxiliar (Virtual Tree / Auxiliary Tree)
// https://oi-wiki.org/graph/virtual-tree/ 栈相比两次排序，效率更高
// 【点评】除了 DFS 遍历虚树，也可以把虚树上的所有点整合到数组 vtNodes 中，并计算出每个点的父节点 vtPa
//        然后按照 DFN 从小到大排序 vtNodes，倒着遍历 vtNodes 数组，就可以直接自底向上算了
//        但这样做还要再排序，并使用几个额外的数组，所以相比之下直接 DFS 更好
//
// 题单 https://www.luogu.com.cn/training/3682#problems
// https://codeforces.com/problemset/problem/1111/E 2500
// https://codeforces.com/problemset/problem/1725/E 2500
// https://codeforces.com/problemset/problem/613/D 2800 入门题
// https://codeforces.com/problemset/problem/1320/E 3000 换根 DP
// https://www.luogu.com.cn/problem/P4103 [HE14] 大工程（点对距离和，最短路径，最长路径/直径）
// - https://atcoder.jp/contests/abc359/tasks/abc359_g 点对距离和
// https://www.luogu.com.cn/problem/P3233 [HN14] 世界树
// https://www.luogu.com.cn/problem/P2495 [SD11] 消耗战
// https://www.luogu.com.cn/problem/P5891
// https://www.luogu.com.cn/problem/P7409
func (*tree) virtualTree(g [][]int) {
	var dep []int
	var getLCA func(int, int) int

	dfn := make([]int, len(g))
	ts := 0
	_ = ts

	// g.lca
	// În șablonul LCA (căutare în sus lcaBinaryLifting), adăugăm la începutul lui buildPa:
	// dfn[v] = ts; ts++

	vt := make([][]int, len(g))
	// vt := make([][]edge, len(g)) //（可选）
	isNode := make([]int, len(g)) // Folosit pentru a distinge între noduri cheie și LCA
	for i := range isNode {
		isNode[i] = -1
	}
	addVtEdge := func(v, w int) {
		vt[v] = append(vt[v], w)

		// (Opțional)
		// wt := dep[w] - dep[v]
		// vt[v] = append(vt[v], edge{w, wt})
		// Putem de asemenea calcula ponderile muchiilor în timpul DFS
	}

	const root = 0
	st := []int{root} // Folosim nodul rădăcină ca santinelă la baza stivei

	// nodes sunt "nodurile cheie" pentru fiecare interogare
	do := func(nodes []int, qid int) {
		slices.SortFunc(nodes, func(a, b int) int { return dfn[a] - dfn[b] })

		// Resetăm arborele virtual
		vt[root] = vt[root][:0]
		st = st[:1]

		for _, v := range nodes {
			isNode[v] = qid
			if v == root {
				continue
			}

			// (Opțional) Unele probleme necesită verificarea dacă atât v cât și pa[v][0] sunt în nodes

			vt[v] = vt[v][:0]
			lca := getLCA(st[len(st)-1], v) // Punct de cotitură
			// Backtracking
			for len(st) > 1 && dfn[lca] <= dfn[st[len(st)-2]] {
				addVtEdge(st[len(st)-2], st[len(st)-1])
				st = st[:len(st)-1]
			}
			if lca != st[len(st)-1] { // lca nu este în stivă (întâlnit pentru prima dată)
				vt[lca] = vt[lca][:0]
				addVtEdge(lca, st[len(st)-1])
				st[len(st)-1] = lca // Adăugăm în stivă

				// (Opțional) Marcăm lca ca nod virtual
			}
			st = append(st, v)
		}

		// Backtracking final
		for i := 1; i < len(st); i++ {
			addVtEdge(st[i-1], st[i])
		}

		// Calculăm pentru fiecare pereche din nodes:
		// Suma lungimilor căilor
		// Cea mai scurtă cale
		// Cea mai lungă cale (diametru)
		const inf int = 1e18
		sumWt, gMinL, gMaxL := 0, inf, 0
		var dfs func(int) (int, int, int)
		dfs = func(v int) (size, minL, maxL int) {
			// Dacă inNodes[v] != qid, atunci v este doar un "punct de cotitură" pe calea dintre nodurile cheie
			// În procesarea DP pe arbore virtual, poate fi necesar să considerăm suplimentar cazul în care v nu este în nodes
			imp := isNode[v] == qid
			if imp {
				size = 1
			}
			minL = inf
			for _, w := range vt[v] {
				sz, mn, mx := dfs(w)
				wt := dep[w] - dep[v]
				sumWt += wt * sz * (len(nodes) - sz) // Metoda contribuției
				size += sz

				mn += wt
				if imp {
					gMinL = min(gMinL, mn)
				} else {
					gMinL = min(gMinL, minL+mn)
					minL = min(minL, mn)
				}

				mx += wt
				gMaxL = max(gMaxL, maxL+mx)
				maxL = max(maxL, mx)
			}
			if minL == inf {
				minL = 0
			}
			return
		}

		rt := root
		if isNode[rt] != qid && len(vt[rt]) == 1 {
			// Atenție, root este doar o santinelă, trebuie să începem de la nodul rădăcină real
			rt = vt[rt][0]
		}
		dfs(rt)

		// (Opțional) Finalizare: resetăm array-urile auxiliare suplimentare
		//for _, v := range nodes { idx[v] = 0 }
	}

	_ = do
}

// Heavy-Light Decomposition (HLD)
// Proprietăți:
//    Fiecare nod din arbore aparține și doar unei singure lanțuri grele
//    Dacă v-w este o muchie ușoară, atunci size[w] < size[v]/2
//    De la nodul rădăcină la orice nod, numărul de lanțuri grele traversate este O(logn), numărul de muchii ușoare este O(logn)
//    Relația cu centroidul (vezi findCentroid)
// https://en.wikipedia.org/wiki/Heavy_path_decomposition
//    Considerând fiecare lanț greu ca un nod și fiecare muchie ușoară ca o muchie, putem obține un arbore de căi. Evident, înălțimea arborelui de căi este O(logn)
//    The paths of the decomposition may themselves be organized into a tree called the "path tree", "heavy path tree", or "compressed tree".
//    Each node of the path tree corresponds to a path of the heavy path decomposition.
//    If p is a path of the heavy path decomposition, then the parent of p in the path tree is the path containing the parent of the head of p.
//    The root of the path tree is the path containing the root of the original tree.
//    Alternatively, the path tree may be formed from the original tree by edge contraction of all the heavy edges.
// https://oi-wiki.org/graph/hld/
// https://cp-algorithms.com/graph/hld.html
// https://codeforces.com/blog/entry/81317
// 树链剖分详解 https://www.cnblogs.com/zwfymqz/p/8094500.html
// 树链剖分详解 https://www.luogu.com.cn/blog/communist/shu-lian-pou-fen-yang-xie
// O(log n) 查询 https://codeforces.com/blog/entry/127896
//
// Notă: Dacă nu există operații de modificare, metode mai simple sunt în lcaBinaryLifting (interogări de cale) și dfnOrder (interogări de subarbore)
// Notă: Dacă există doar modificări+interogări de cale, putem folosi secvența Euler + Fenwick Tree/Segment Tree, vezi "Programming Challenges" p.332
//
// 模板题（点权）https://www.luogu.com.cn/problem/P2590
//             https://www.luogu.com.cn/problem/P3384
//             https://www.luogu.com.cn/problem/P3178
//             https://codeforces.com/problemset/problem/343/D 2100
// 模板题（边权）https://atcoder.jp/contests/abc294/tasks/abc294_g 边权记录在每条边的下面那个点中（边权转点权）
// - 也可以转换成子树所有点的 dis 都增加了 delta，用欧拉序+差分树状数组维护
// https://codeforces.com/problemset/problem/609/E 2100 与最小生成树结合（边权）
// https://codeforces.com/problemset/problem/587/C 2200 归并树
// https://codeforces.com/problemset/problem/1174/F 2400 好题
// https://codeforces.com/problemset/problem/504/E 3000
// https://codeforces.com/problemset/problem/704/E 3300
// https://atcoder.jp/contests/abc133/tasks/abc133_f
// todo 题单 https://www.luogu.com.cn/training/1654
// todo https://www.luogu.com.cn/problem/P5127
// TODO: 处理边权的情况
//   https://www.luogu.com.cn/problem/P1505
//   https://www.luogu.com.cn/problem/P4315
//   https://www.luogu.com.cn/problem/P4114
// todo NOI21 轻重边 https://www.luogu.com.cn/problem/P7735
//  https://www.luogu.com.cn/problem/P4211
// 结合广义圆方树 https://codeforces.com/problemset/problem/487/E
//
// todo 把重儿子换到 g[v][0]，也是一种写法
func (*tree) heavyLightDecomposition(root int, g [][]int, vals []int) { // vals sunt ponderile nodurilor
	// Adâncime, dimensiune subarbore, fiu greu, nod părinte, vârful lanțului greu (adâncime minimă), ordine DFS (folosit ca indice în segment tree, începând de la 0)
	type node struct{ depth, size, hson, fa, top, dfn int }
	nodes := make([]node, len(g))
	//idv := make([]int, len(g)) // idv[nodes[v].dfn] == v
	var build func(int, int, int) int
	build = func(v, fa, dep int) int {
		size, hsz, hson := 1, 0, -1
		for _, w := range g[v] {
			if w != fa {
				sz := build(w, v, dep+1)
				size += sz
				if sz > hsz {
					hsz, hson = sz, w
				}
			}
		}
		nodes[v] = node{depth: dep, size: size, hson: hson, fa: fa}
		return size
	}
	build(root, -1, 0)

	dfn := 0
	var markTop func(int, int)
	markTop = func(v, top int) {
		o := &nodes[v]
		o.top = top
		o.dfn = dfn
		//idv[dfn] = v
		dfn++
		if o.hson != -1 {
			// Parcurgem prioritar fiul greu, garantând că ordinea DFS a punctelor de pe același lanț greu este continuă
			markTop(o.hson, top)
			for _, w := range g[v] {
				if w != o.fa && w != o.hson {
					markTop(w, w)
				}
			}
		}
	}
	markTop(root, root)

	// Inițializăm segment tree-ul cu ponderile nodurilor în ordinea DFS
	dfnVals := make([]int, len(g))
	for i, v := range vals {
		dfnVals[nodes[i].dfn] = v
	}
	t := newLazySegmentTree(dfnVals)

	doPath := func(v, w int, do func(l, r int)) {
		ov, ow := nodes[v], nodes[w]
		for ; ov.top != ow.top; ov, ow = nodes[v], nodes[w] {
			topv, topw := nodes[ov.top], nodes[ow.top]
			// Vârful lanțului greu în care se află v trebuie să fie mai adânc decât cel al lui w
			if topv.depth < topw.depth {
				v, w = w, v
				ov, ow = ow, ov
				topv, topw = topw, topv
			}
			do(topv.dfn, ov.dfn)
			// TODO: 边权下，处理轻边的情况
			v = topv.fa
		}
		if ov.depth > ow.depth {
			//v, w = w, v
			ov, ow = ow, ov
		}
		do(ov.dfn, ow.dfn)
		// TODO: 边权下，处理轻边的情况
	}
	updatePath := func(v, w, add int) { doPath(v, w, func(l, r int) { t.update(1, l, r, add) }) }
	queryPath := func(v, w int) (mx int) { mx = -1e18; doPath(v, w, func(l, r int) { mx = max(mx, t.query(1, l, r)) }); return } // % mod
	updateSubtree := func(v, add int) { o := nodes[v]; t.update(1, o.dfn, o.dfn+o.size-1, add) }
	querySubtree := func(v int) int { o := nodes[v]; return t.query(1, o.dfn, o.dfn+o.size-1) }

	// EXTRA: Găsim lanțul greu care are ca vârf pe st
	// hPath[-1] este nodul terminal al lanțului greu
	getHP := func(st int) []int {
		hPath := []int{st}
		for o := nodes[st]; o.hson != -1; o = nodes[o.hson] {
			hPath = append(hPath, o.hson)
		}
		return hPath
	}

	_ = []any{updatePath, queryPath, updateSubtree, querySubtree, getHP}
}

// Descompunere pe lanțuri lungi (Long Path Decomposition)
// Descompunerea pe lanțuri lungi, la fel ca Heavy-Light Decomposition, împarte un arbore în mai multe lanțuri disjuncte
// Însă, aici fiul greu nu mai este cel cu subarborele cel mai mare, ci nodul copil cu adâncimea maximă (fiul lung)
// Pe baza acestei definiții putem deduce că de la nodul rădăcină la orice nod, numărul de muchii ușoare traversate este O(√n) (imaginează-ți un arbore binar în care fiii lungi descresc constant)
// https://oi-wiki.org/graph/hld/#_14
// https://www.luogu.com.cn/blog/Ynoi/zhang-lian-pou-fen-xue-xi-bi-ji
// https://www.cnblogs.com/cj-chd/p/10076199.html
// https://www.cnblogs.com/zhoushuyu/p/9468669.html
// 应用：树上 k 级祖先 https://www.luogu.com.cn/problem/P5903 https://codeforces.com/problemset/problem/208/E
// Optimizarea DP-ului pe arbore prin descompunere pe lanțuri lungi:
//    Dacă tranziția DP-ului pe arbore depinde doar de adâncimea nodurilor, putem complet aplati un subarbore într-un lanț vertical
//    Astfel, la combinarea subarborilor, fiul lung va avea avantajul principal, adică celelalte subarbori vor fi combinate în fiul lung, ceea ce face ca fiecare nod să fie combinat cel mult o dată, obținând astfel o complexitate excelentă O(n)
//    Există câteva trucuri în implementarea specifică, vezi mai jos EXTRA privind optimizarea DP
// 子树深度众数 https://codeforces.com/problemset/problem/1009/F
// 距离等于 k 的点对数 https://codeforces.com/problemset/problem/161/D
func (*tree) heavyLightDecompositionByDepth(n, root int, g [][]int) {
	// Adâncime, adâncime maximă în subarbore, fiu greu, nod părinte, vârful lanțului lung (adâncime minimă)
	type node struct{ depth, maxDepth, hson, fa, top int }
	nodes := make([]node, n)

	var build func(v, fa, dep int) int
	build = func(v, fa, dep int) int {
		maxDep, hson := dep, -1
		for _, w := range g[v] {
			if w != fa {
				if mxD := build(w, v, dep+1); mxD > maxDep {
					maxDep, hson = mxD, w
				}
			}
		}
		nodes[v] = node{depth: dep, maxDepth: maxDep, hson: hson, fa: fa}
		return maxDep
	}
	build(root, -1, 0) // Pentru comoditate, fa este setat la -1

	var markTop func(v, top int)
	markTop = func(v, top int) {
		o := &nodes[v]
		o.top = top
		if o.hson != -1 {
			markTop(o.hson, top)
			for _, w := range g[v] {
				if w != o.fa && w != o.hson {
					markTop(w, w)
				}
			}
		}
	}
	markTop(root, root)

	{
		// EXTRA: Pentru fiecare vârf de lanț lung o, înregistrăm în sus și în jos liste de noduri de lungimea lanțului lung (acest cod poate fi integrat în markTop)
		up := make([][]int, n)
		down := make([][]int, n)
		for v, o := range nodes {
			if o.top != v {
				continue
			}
			l := o.maxDepth - o.depth + 1
			up[v] = make([]int, 0, l) // Poate să nu fie complet umplut
			for fa := v; fa != -1 && len(up[v]) < l; fa = nodes[fa].fa {
				up[v] = append(up[v], fa)
			}
			down[v] = make([]int, 0, l)
			for hson := v; hson != -1; hson = nodes[hson].hson {
				down[v] = append(down[v], hson)
			}
		}
		// Combinând up și down, putem obține strămoșul de nivel k în O(1) după preprocesarea Binary Lifting
		const mx = 17 // bits.Len(最大节点数)
		pa := make([][mx]int, n)
		for i, o := range nodes {
			pa[i][0] = o.fa
		}
		for i := 0; i+1 < mx; i++ {
			for v := range pa {
				if p := pa[v][i]; p != -1 {
					pa[v][i+1] = pa[p][i]
				} else {
					pa[v][i+1] = -1
				}
			}
		}
		uptoKthPa := func(v, k int) int {
			if k == 0 {
				return v
			}
			lk := bits.Len(uint(k)) - 1
			v = pa[v][lk]
			top := nodes[v].top
			k ^= 1 << lk
			k -= nodes[v].depth - nodes[top].depth
			if k >= 0 {
				return up[top][k]
			}
			return down[top][-k]
		}
		_ = uptoKthPa
	}

	{
		// EXTRA: Optimizări pentru anumite DP-uri
		hson := make([]int, n)
		var build func(v, fa int) int
		build = func(v, fa int) int {
			maxDep, hs := 0, -1
			for _, w := range g[v] {
				if w != fa {
					if mxD := build(w, v); mxD > maxDep {
						maxDep, hs = mxD, w
					}
				}
			}
			hson[v] = hs
			return maxDep + 1
		}
		build(root, -1)

		// Putem defini adâncimea maximă a subarborelui curent ca adâncimea maximă a sub-subarborelui+1, adică cu cât mai jos cu atât adâncimea mai mică
		// Avantajul acestei abordări este că după combinare, putem adăuga direct informația nodului curent la sfârșitul array-ului DP
		// 下面的代码来自 https://codeforces.com/problemset/problem/1009/F
		ans := make([]int, n)
		var dfs func(int, int) ([]int, int)
		dfs = func(v, fa int) (cnt []int, maxI int) { // maxI este indicele celui mai mare element din dreapta în cnt
			if hson[v] == -1 {
				return []int{1}, 0
			}
			cnt, maxI = dfs(hson[v], v)
			for _, w := range g[v] {
				if w != fa && w != hson[v] {
					subCnt, _ := dfs(w, v)
					// do...
					shift := len(cnt) - len(subCnt)
					for i, c := range subCnt {
						i += shift
						if cnt[i] += c; cnt[i] >= cnt[maxI] {
							maxI = i
						}
					}
				}
			}
			cnt = append(cnt, 1)
			if cnt[maxI] == 1 {
				maxI++ // 即 len(cnt)-1
			}
			ans[v] = len(cnt) - 1 - maxI // Convertim la definiția cerută de problemă
			return
		}
		dfs(root, -1)
	}
}

// DSU on tree / small to large (Combinare euristică pe arbore)
// Fiecare nod este combinat într-o altă mulțime de maximum O(nlogn) ori, deoarece odată combinat într-o altă mulțime, dimensiunea mulțimii în care se află nodul se dublează cel puțin
// https://oi-wiki.org/graph/dsu-on-tree/
// NOTE: 合并的时候最好先循环计算一遍答案，再循环合并一遍，这样的习惯可避免产生把合并之后的数值算入答案中的 bug
// 讲解+套题 https://pzy.blog.luogu.org/dsu-on-tree-xue-xi-bi-ji
// 讲解+套题 https://codeforces.com/blog/entry/44351 补充 https://codeforces.com/blog/entry/67696
// todo 套题 https://blog.csdn.net/m0_49959202/article/details/114925708
// https://codeforces.com/problemset/problem/161/D 1800 距离等于 k 的点对数
// - 变形题 https://ac.nowcoder.com/acm/contest/4853/E 题解 https://ac.nowcoder.com/discuss/394080
// https://codeforces.com/problemset/problem/208/E 2100
// https://codeforces.com/problemset/problem/570/D 2200
// https://codeforces.com/problemset/problem/600/E 2300
// https://codeforces.com/problemset/problem/1009/F 2300
// https://codeforces.com/problemset/problem/1805/E 2300
// https://codeforces.com/problemset/problem/246/E 2400
// https://codeforces.com/problemset/problem/375/D 2400
// https://codeforces.com/problemset/problem/1824/C 2500
// https://codeforces.com/problemset/problem/715/C 2700
// https://codeforces.com/problemset/problem/741/D 2900
// https://codeforces.com/problemset/problem/1455/G 2900
// https://codeforces.com/gym/104270/problem/B 点双
// - https://www.luogu.com.cn/problem/P9886
// https://atcoder.jp/contests/abc183/tasks/abc183_f
// https://www.luogu.com.cn/problem/U41492
// todo https://www.luogu.com.cn/problem/P3201 HNOI09 梦幻布丁
// https://leetcode.cn/problems/smallest-missing-genetic-value-in-each-subtree/ 所有子树 mex
// https://leetcode.cn/problems/maximum-good-subtree-score/
// https://ac.nowcoder.com/acm/contest/4010/E

// Varianta 1: Combinare în funcție de dimensiunea map-ului
// XOR al ponderilor nodurilor pe cale https://codeforces.com/problemset/problem/1709/E
func (*tree) smallToLarge(root int, g [][]int, vals []int) { // vals sunt ponderile nodurilor
	var f func(int, int, int) map[int]bool
	f = func(v, fa, xor int) map[int]bool {
		xor ^= vals[v]
		resMap := map[int]bool{xor: true}
		for _, w := range g[v] {
			if w == fa {
				continue
			}
			subM := f(w, v, xor)
			if len(subM) > len(resMap) {
				resMap, subM = subM, resMap
			}
			for x, rightRes := range subM {
				_, _ = x, rightRes
				// ...
			}
			maps.Copy(resMap, subM) // resMap ← subM
		}
		return resMap
	}
	f(root, -1, 0)
}

// Aplicare: Distanța maximă între două puncte de aceeași culoare
// Dacă schimbăm în culori diferite? Vezi maxDisOfDiffColor în dp.go
func (*tree) maxDisOfSameColor(a []int, es [][]int) (ans int) {
	n := len(a)
	type nb struct{ to, wt int }
	g := make([][]nb, n)
	for _, e := range es {
		v, w, wt := e[0], e[1], e[2]
		g[v] = append(g[v], nb{w, wt})
		g[w] = append(g[w], nb{v, wt})
	}

	var dfs func(int, int) (map[int]int, int)
	dfs = func(v, fa int) (resMap map[int]int, todo int) {
		resMap = map[int]int{a[v]: 0}
		for _, e := range g[v] {
			w := e.to
			if w == fa {
				continue
			}
			subM, td := dfs(w, v)
			td += e.wt
			if len(subM) > len(resMap) {
				resMap, subM = subM, resMap
				todo, td = td, todo
			}
			for x, rightL := range subM {
				rightL += td
				// Lanțurile stânga și dreapta formează o cale
				if leftL, ok := resMap[x]; ok {
					ans = max(ans, (leftL+todo)+rightL)
					resMap[x] = max(leftL, rightL-todo)
				} else {
					resMap[x] = rightL - todo // Uniformizăm
				}
			}
		}
		return
	}
	dfs(0, -1)
	return
}

// Varianta 2: Combinarea fiilor grei și ușori · Versiunea map
// De la nodul rădăcină la orice nod din arbore, numărul de muchii ușoare nu depășește O(logn)
// Unele probleme pot evita map-ul, folosind adăugare și anulare ca la Mo's algorithm, necesitând doar array-uri, de exemplu https://codeforces.com/problemset/problem/375/D
func (*tree) dsuMap(root int, g [][]int, vals []int) { // vals sunt ponderile nodurilor
	// Truc: putem de asemenea schimba fiul greu în g[v][0], facilitând implementarea
	hson := make([]int, len(g))
	var build func(int, int) int
	build = func(v, fa int) int {
		size, hsz, hs := 1, 0, -1
		for _, w := range g[v] {
			if w != fa {
				sz := build(w, v)
				size += sz
				if sz > hsz {
					hsz, hs = sz, w
				}
			}
		}
		hson[v] = hs // Fiul greu al unei frunze este -1
		return size
	}
	build(root, -1)

	// De exemplu: numărăm numărul de tipuri de ponderi de noduri în subarbore
	ans := make([]int, len(g))
	var f func(int, int) map[int]bool
	f = func(v, fa int) map[int]bool {
		if hson[v] < 0 { // Nod frunză
			ans[v] = 1
			return map[int]bool{vals[v]: true}
		}
		has := f(hson[v], v) // Calculăm mai întâi fiul greu
		merge := func(val int) {
			// do...
			has[val] = true
		}
		for _, w := range g[v] {
			if w != fa && w != hson[v] { // Ceilalți fii sunt combinați în rezultatul fiului greu
				subM := f(w, v)
				for val := range subM {
					merge(val)
				}
			}
		}
		merge(vals[v])
		ans[v] = len(has)
		return has
	}
	f(root, -1)
}

// Varianta 3: Combinarea fiilor grei și ușori · Versiunea array
// De la nodul rădăcină la orice nod din arbore, numărul de muchii ușoare nu depășește O(logn)
// Nu folosim map, ci adăugare și anulare ca la Mo's algorithm, necesitând doar array-uri, cu constantă mai mică
// De exemplu https://codeforces.com/problemset/problem/375/D
func (*tree) dsuArr(root int, g [][]int, vals []int) { // vals sunt ponderile nodurilor
	dfn := 0
	nodes := make([]struct{ l, r, hson int }, len(g)) // [l,r)
	nodeVals := make([]int, 0, len(g))
	var build func(int, int) int
	build = func(v, fa int) int {
		nodes[v].l = dfn
		dfn++
		nodeVals = append(nodeVals, vals[v])
		size, hsz, hson := 1, 0, -1
		for _, w := range g[v] {
			if w != fa {
				sz := build(w, v)
				size += sz
				if sz > hsz {
					hsz, hson = sz, w
				}
			}
		}
		nodes[v].r = nodes[v].l + size
		nodes[v].hson = hson
		return size
	}
	build(root, -1)

	// (Offline) Numărăm numărul de ponderi de noduri din subarbore cu frecvență >= k (1 <= k <= n)
	cnt := [1e5 + 1]int{}
	cc := make([]int, len(nodeVals)+1)
	var f func(int, int)
	f = func(v, fa int) {
		hson := nodes[v].hson
		for _, w := range g[v] {
			if w == fa || w == hson {
				continue
			}
			f(w, v)
			// Restaurăm starea, astfel încât următorul subarbore să nu fie afectat
			for _, x := range nodeVals[nodes[w].l:nodes[w].r] {
				cc[cnt[x]]--
				cnt[x]--
			}
		}
		if hson >= 0 {
			f(hson, v)
			// În acest moment datele fiului greu au fost deja adăugate
		}

		// Adăugăm datele nodului rădăcină
		cnt[vals[v]]++
		cc[cnt[vals[v]]]++

		for _, w := range g[v] {
			if w == fa || w == hson {
				continue
			}
			// Adăugăm datele fiilor care nu sunt grei
			for _, x := range nodeVals[nodes[w].l:nodes[w].r] {
				cnt[x]++
				cc[cnt[x]]++
			}
		}

		// Datele fiecărui nod din subarborele v au fost adăugate, răspundem la interogări
		// În acest moment cc[k] este numărul de ponderi de noduri din subarborele v cu frecvență >= k
		// ...
	}
	f(root, -1)
}

// Descompunere în blocuri pe arbore
// https://oi-wiki.org/ds/tree-decompose/
// https://ouuan.github.io/post/%E8%8E%AB%E9%98%9F%E5%B8%A6%E4%BF%AE%E8%8E%AB%E9%98%9F%E6%A0%91%E4%B8%8A%E8%8E%AB%E9%98%9F%E8%AF%A6%E8%A7%A3/#%E5%88%86%E5%9D%97%E6%96%B9%E5%BC%8F
// https://yfscfs.gitee.io/post/%E5%90%84%E7%A7%8D%E6%A0%91%E4%B8%8A%E5%88%86%E5%9D%97%E5%A7%BF%E5%8A%BF%E7%9A%84%E7%89%B9%E7%82%B9%E5%8F%8A%E5%B0%8F%E7%BB%93/
// https://www.cnblogs.com/hua-dong/p/8275227.html
// https://www.luogu.com.cn/blog/gxy001/shu-fen-kuai-xue-xi-bi-ji
// Problemă șablon - Regatul (王室联邦) https://www.luogu.com.cn/problem/P2325
func (*tree) limitSizeDecomposition(n, blockSize int, g [][]int) {
	// Există mai multe moduri de descompunere în blocuri pe arbore, codul de mai jos se bazează pe problema "王室联邦" (Kingdom)
	rt := []int{}         // Nodul rădăcină al fiecărui bloc
	bid := make([]int, n) // bid[i] reprezintă numărul blocului căruia îi aparține nodul i; rt[bid[i]] este nodul rădăcină al blocului căruia îi aparține i
	s := []int{}
	var f func(v, fa int)
	f = func(v, fa int) {
		sz := len(s)
		for _, w := range g[v] {
			if w != fa {
				f(w, v)
				if len(s)-sz >= blockSize {
					rt = append(rt, v)
					for len(s) > sz {
						bid[s[len(s)-1]] = len(rt) - 1
						s = s[:len(s)-1]
					}
				}
			}
		}
		s = append(s, v)
	}
	f(0, -1)
	if len(rt) == 0 {
		rt = []int{0}
	}
	for _, v := range s {
		bid[v] = len(rt) - 1
	}
}

// Secvența Prüfer (Prufer sequence)
// https://en.wikipedia.org/wiki/Pr%C3%BCfer_sequence
// https://chatgpt.com/c/682ec926-0540-8011-b07b-584afa1c9c98
// https://oeis.org/A000272 Cayley's formula https://en.wikipedia.org/wiki/Cayley%27s_formula
// https://www.luogu.com.cn/problem/P6086
// todo 光之大陆 https://www.acwing.com/problem/content/2420/
// todo https://codeforces.com/problemset/problem/156/D
func (*tree) treeToPrufer(n int, pa []int) []int { // pa transmis este părintele fiecărui nod când rădăcina este n
	deg := make([]int, n+1)
	for i := 1; i < n; i++ {
		deg[pa[i]]++
	}
	prufer := make([]int, n-2)
	for i, j := 0, 1; i < n-2; j++ {
		// Găsim cea mai mică frunză
		for deg[j] > 0 {
			j++
		}
		prufer[i] = pa[j] // Înregistrăm vecinul acestei frunze
		for i++; i < n-2; i++ {
			p := prufer[i-1]
			if deg[p]--; deg[p] > 0 || p > j {
				break
			}
			prufer[i] = pa[p]
		}
	}
	return prufer
}

func (*tree) pruferToTree(n int, prufer []int) []int {
	deg := make([]int, n+1)
	for _, p := range prufer {
		deg[p]++
	}
	prufer = append(prufer, n) // Setăm prufer[n-2] = n pentru uz ulterior convenabil
	pa := make([]int, n+1)
	for i, j := 0, 1; i < n-1; j++ {
		for deg[j] > 0 {
			j++
		}
		pa[j] = prufer[i]
		for ; i < n-2; i++ {
			p := prufer[i]
			if deg[p]--; deg[p] > 0 || p > j {
				break
			}
			pa[p] = prufer[i+1]
		}
		i++
	}
	pa[n] = -1
	return pa
}
