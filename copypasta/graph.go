package copypasta

import (
	"container/heap"
	"fmt"
	"io"
	"math"
	"math/bits"
	"slices"
	"sort"
)

/*
Problemele LeetCode de pe această pagină au fost organizate în【Listă de Probleme】Algoritmi pe Grafuri（DFS/BFS/Sortare Topologică/Drum Minim/Arbore Minim de Acoperire/Graf Bipartit/Graf cu Ciclu de Bază/Drum Eulerian）
https://leetcode.cn/circle/discuss/01LUak/

Pentru probleme legate de【Grafuri pe Grilă】, vezi search.go

Construcție Graf
https://codeforces.com/problemset/problem/2027/C 1500
https://codeforces.com/problemset/problem/765/D 1700
https://codeforces.com/problemset/problem/1635/E 2200

Listă Probleme https://www.luogu.com.cn/training/81272#problems
Graph Theory Playlist https://www.youtube.com/playlist?list=PLDV1Zeh2NRsDGO4--qE8yH72HFL1Km93P
Trucuri de Teorie a Grafurilor și Extensii https://www.luogu.com.cn/blog/chengni5673/tu-lun-di-xiao-ji-qiao-yi-ji-kuo-zhan

Conversie greutate muchie în greutate nod: adaugă un nod între v-w, greutatea acestui nod este greutatea muchiei originale (nodurile din graful original au greutatea 0)
Conversie greutate nod în greutate muchie: descompune un nod în două noduri, conectează-le cu o muchie, greutatea noii muchii este greutatea nodului (muchiile din graful original au greutatea 0)
Alte cazuri: se poate folosi conversie echivalentă cu min/max https://codeforces.com/problemset/problem/915/F

Inducție Matematică
https://codeforces.com/problemset/problem/1515/F 2600

Graf Plan - Conversie Tăietură Minimă în Drum Minim
https://www.luogu.com.cn/problem/P4001
https://www.luogu.com.cn/problem/P7916
https://codeforces.com/contest/1749/problem/E 2400
https://codeforces.com/gym/104821/problem/E

TIPS: Folosește un array fa (inițializat cu -1) pentru a înregistra părintele nodului în arborele de căutare, astfel fiecare nod are o cale către rădăcină (fa al rădăcinii este -1)
NOTE: Pentru probleme legate de mulțimi independente, gândește din perspectiva colorării
NOTE: Nodurile cu gradul mai mare decât √M sunt cel mult 2√M
      Probleme conexe & Orientare Graf Neorientat https://leetcode.cn/problems/minimum-degree-of-a-connected-trio-in-a-graph/solution/gei-wu-xiang-tu-ding-xiang-by-lucifer100-c72d/

https://oeis.org/A031878 Maximal number of edges in Hamiltonian path in complete graph on n nodes
a(n) = C(n, 2)        n%2==0
a(n) = C(n, 2)-n/2+1  n%2==1

https://codeforces.com/problemset/problem/1364/D Ciclu și Mulțime Independentă
https://codeforces.com/problemset/problem/1198/C Cuplaj și Mulțime Independentă

https://codeforces.com/problemset/problem/41/E 1900 Construcție
https://codeforces.com/problemset/problem/412/D 2000 Inducție
https://codeforces.com/problemset/problem/788/B 2100 Conversie
https://codeforces.com/problemset/problem/723/E 2200 Adăugare muchii
https://codeforces.com/problemset/problem/1196/F 2200 A k-lea drum cel mai mic
https://codeforces.com/problemset/problem/788/C 2300 Conversie
https://codeforces.com/problemset/problem/632/F 2400 Conversie
Dat un graf neorientat, șterge exact o muchie, găsește toate indexurile muchiilor care pot transforma graful în graf bipartit https://codeforces.com/problemset/problem/19/E 2900
Problema turnării apei https://www.luogu.com.cn/problem/P1432
Arbore de acoperire cu restricții pe vârfuri https://codeforces.com/problemset/problem/723/F
Probă auxiliară https://codeforces.com/contest/1839/problem/E
https://ac.nowcoder.com/acm/contest/68572/H
https://www.luogu.com.cn/problem/P10247
- https://www.luogu.com.cn/contest/157761

Hashing mulțimi set hashing https://codeforces.com/problemset/problem/154/C

Arbore Trémaux https://en.wikipedia.org/wiki/Tr%C3%A9maux_tree
Arbore DFS și Arbore BFS https://atcoder.jp/contests/abc251/tasks/abc251_f
Demonstrație https://atcoder.jp/contests/abc251/editorial/3987

Graf Turneu (Tournament Graph)
Câteva proprietăți ale grafurilor turneu https://www.cnblogs.com/acha/p/9042984.html
- Ordinea topologică a SCC este unică
- În ordinea topologică, gradul de intrare al nodurilor din SCC diferite este strict mai mic pentru cele anterioare
https://codeforces.com/problemset/problem/1498/E
https://codeforces.com/problemset/problem/1514/E
todo Graf Turneu și Ciclu de 3 noduri https://codeforces.com/problemset/problem/117/C

Definiție Conectivitate
https://codeforces.com/problemset/problem/1689/E

todo《Provocări》Exemple + Exerciții
Secțiunea 2.5 - Drum Minim & Arbore Minim de Acoperire
3255 https://www.luogu.com.cn/problem/P2865 Al doilea drum cel mai scurt
3723 http://poj.org/problem?id=3723 Modelare+MST
3169 https://www.luogu.com.cn/problem/P4878 Sistem de constrângeri diferențiale
2139 http://poj.org/problem?id=2139 Floyd
3259 https://www.luogu.com.cn/problem/P2850 SPFA multi-sursă（se recomandă citirea textului original, traducerea Luogu este incompletă）
3268 https://www.luogu.com.cn/problem/P1821 Graf invers Dijkstra
https://onlinejudge.u-aizu.ac.jp/problems/2249 Actualizare cost în procesul Dijkstra, atenție la valoarea minimă a costului când distanțele sunt egale
https://onlinejudge.u-aizu.ac.jp/problems/2200 todo
1258 https://www.luogu.com.cn/problem/P1546 Prim
2377 http://poj.org/problem?id=2377 Arbore maxim de acoperire
https://onlinejudge.u-aizu.ac.jp/problems/2224 Pentru a elimina ciclurile din graful original, trebuie să eliminăm muchiile care nu sunt în arborele maxim de acoperire
2395 https://www.luogu.com.cn/problem/P1547 Cea mai lungă muchie din arborele minim de acoperire: lungimea ultimei muchii adăugate în MST în Kruskal
Secțiunea 3.5 - Graf Bipartit
3041 3057 1274 2112 1486 1466 3692 2724 2226
AOJ 2251
Secțiunea 3.5 - Flux în Rețea
Flux Maxim
3281 3469 3713 2987 2914 3155
Flux de Cost Minim
2135 2175 3686 3680 3068 2195 3422 AOJ 2266 AOJ 2230
Secțiunea 4.3 - SCC & 2SAT
2186 3683 3180 1236 3678 2723 2749
*/

// namespace
type graph struct{}

// Construcție Graf: Notație cu Listă de Adiacență
// g[v] reprezintă vecinii lui v
func (*graph) readGraph(in io.Reader, n, m int) {
	type neighbor struct{ to, wt int }
	g := make([][]neighbor, n)
	for i := 0; i < m; i++ {
		var v, w, wt int
		fmt.Fscan(in, &v, &w, &wt)
		v--
		w--
		g[v] = append(g[v], neighbor{w, wt})
		g[w] = append(g[w], neighbor{v, wt})
	}
}

// Construcție Graf: Notație cu Listă Înlănțuită (Forward Star)
// Vecinii nodului v formează o listă înlănțuită (folosind indici de array în loc de pointeri)
// La adăugarea unui vecin w al lui v, folosește【inserare la cap】pentru a insera w înainte de nodul cap al listei
func (*graph) readGraphList(in io.Reader, n, m int) {
	head := make([]int, n) // head[i] reprezintă nodul cap al listei de vecini pentru i
	for i := range head {
		head[i] = -1 // -1 reprezintă nil
	}
	type node struct{ to, next int }
	nodes := make([]node, m) // pentru graf neorientat este m*2
	for i := 0; i < m; i++ {
		var v, w int
		fmt.Fscan(in, &v, &w)
		v--
		w--
		nodes[i] = node{w, head[v]} // inserare la cap
		head[v] = i
	}

	// Parcurgere a tuturor vecinilor w ai lui v
	// Este la fel ca parcurgerea unei liste înlănțuite
	var v int
	for cur := head[v]; cur != -1; cur = nodes[cur].next {
		w := nodes[cur].to
		_ = w // do(w) ...
	}
}

// XOR Linked Tree 
// https://codeforces.com/blog/entry/135239

/* DFS (Parcurgere în Adâncime)
https://atcoder.jp/contests/abc126/tasks/abc126_e
https://atcoder.jp/contests/agc012/tasks/agc012_b Extindere gândire
https://codeforces.com/problemset/problem/744/A 1500
https://codeforces.com/problemset/problem/659/E 1600
https://codeforces.com/problemset/problem/1176/E 1700
https://codeforces.com/contest/1927/problem/F 1900 Găsește ciclu care conține muchie specificată
https://codeforces.com/contest/1547/problem/G 2100 Pentru fiecare nod i, determină câte căi există de la 1 la i（0/1/>=2/∞）
https://codeforces.com/problemset/problem/1470/D 2200 Colorează mai întâi, apoi recursie
https://codeforces.com/problemset/problem/1707/C 2400 Combinat cu MST
https://codeforces.com/problemset/problem/1519/E 2700 Orientare muchii înapoi în graf neorientat
https://atcoder.jp/contests/arc111/tasks/arc111_b
*/
func (*graph) dfs(g [][]int, st int) {
	// Cod din https://codeforces.com/problemset/problem/659/E
	vis := make([]bool, len(g))
	var cntV, cntE int
	var f func(int)
	f = func(v int) {
		vis[v] = true
		cntV++
		cntE += len(g[v])
		for _, w := range g[v] {
			if !vis[w] {
				f(w)
			}
		}
	}
	for i, b := range vis {
		if !b { // && len(g[i]) > 0
			cntV, cntE = 0, 0
			f(i)      // atenție la bucle și muchii multiple
			cntE /= 2 // graf neorientat
			if cntV-1 == cntE {
				// arbore
			} else {
				// are ciclu
			}
		}
	}

	{
		// dfs(v) returnează dacă v poate ajunge la destinație (fără a intra într-un ciclu)
		// Dacă indiferent cum merge v, va intra într-un ciclu (mers la infinit), returnează false
		// https://codeforces.com/problemset/problem/2118/D2 2200
		vis := make([]int8, len(g))
		var dfs func(int) bool
		dfs = func(v int) bool {
			if vis[v] != 0 {
				return vis[v] > 0
			}
			// Ajunge la destinație
			if g[v] == nil {
				vis[v] = 1
				return true
			}
			vis[v] = -1 // marchează mai întâi ca fiind în stiva dfs
			for _, w := range g[v] {
				// Există o cale care permite lui v să ajungă la destinație
				if dfs(w) {
					vis[v] = 1
					return true
				}
			}
			// Indiferent cum merge v, va intra într-un ciclu (mers la infinit)
			return false
		}
	}

	// Returnează un ciclu simplu cu start ca punct de pornire și de sosire
	// ! Trebuie să garantezi că start este într-un ciclu
	// De exemplu cycle=[1,2,3] reprezintă un ciclu 1->2->3->1
	// https://codeforces.com/contest/1927/problem/F folosește mai întâi tarjan pentru a elimina toate puntile
	cycleAt := func(start int) []int {
		vis := make([]bool, len(g))
		cycle := []int{}
		var dfs func(int, int) bool
		dfs = func(v, fa int) bool {
			vis[v] = true
			cycle = append(cycle, v) // v+1
			for _, w := range g[v] {
				if w != fa && (w == start || !vis[w] && dfs(w, v)) {
					return true
				}
			}
			cycle = cycle[:len(cycle)-1]
			return false
		}
		dfs(start, -1)
		return cycle
	}
	_ = cycleAt

	{
		// Metoda marcare par-impar
		// https://codeforces.com/problemset/problem/936/B
		vis := make([][2]bool, len(g))
		var f func(int, int8)
		f = func(v int, step int8) {
			vis[v][step] = true
			// ...
			for _, w := range g[v] {
				if !vis[w][step^1] {
					f(w, step^1)
				}
			}
		}
		f(st, 0)
	}

	{
		// Secvență Euleriană
		eulerPath := []int{}
		vis := make([]bool, len(g))
		var f func(int)
		f = func(v int) {
			eulerPath = append(eulerPath, v)
			vis[v] = true
			for _, w := range g[v] {
				if !vis[w] {
					f(w)
					eulerPath = append(eulerPath, v)
				}
			}
		}
		f(st)
	}

	{
		// Detectare ciclu/muchie înapoi în graf orientat/colorare 012
		//《Introducere în Algoritmi》p.353 Clasificarea muchiilor
		// vis[v] == 0：acest vârf nu a fost vizitat
		// vis[v] == 1：acest vârf a fost vizitat, subarborele său nu a fost parcurs complet
		// vis[v] == 2：acest vârf a fost vizitat, subarborele său a fost parcurs complet
		// LC802 https://leetcode.cn/problems/find-eventual-safe-states/
		// https://codeforces.com/problemset/problem/25/D
		// https://codeforces.com/problemset/problem/698/B
		// https://codeforces.com/problemset/problem/936/B
		// https://codeforces.com/problemset/problem/1217/D Colorează un graf orientat astfel încât niciun ciclu să nu aibă o singură culoare, găsește numărul minim de culori folosite
		// https://codeforces.com/problemset/problem/1547/G 2100
		// Combinat cu automat Aho-Corasick https://www.luogu.com.cn/problem/P2444
		color := make([]int8, len(g))
		var dfs func(int) bool
		dfs = func(v int) bool {
			color[v] = 1
			for _, w := range g[v] {
				c := color[w]
				if c == 0 { // nevizitat, adică muchie arbore în arborele DFS【muchie de ramură】
					if dfs(w) {
						return true
					}
				} else if c == 1 { // muchie înapoi (back edge), indică existența unui ciclu
					return true
				} // else: muchie înainte (forward edge) sau muchie transversală (cross edge), indică că există mai multe căi către w
			}
			color[v] = 2
			return false
		}
		for i, c := range color {
			if c == 0 {
				dfs(i) // ...
			}
		}
	}

	{
		// Clasificare graf neorientat: fără ciclu/buclă/ciclu general
		// https://codeforces.com/contest/1770/problem/D
		c := 0 // implicit: fără ciclu
		var f func(int, int)
		f = func(v, fa int) {
			vis[v] = true
			for _, w := range g[v] {
				if w == fa {
					continue
				}
				if w == v {
					// buclă (self-loop)
					c = 1
				} else if vis[w] { // muchie înapoi către strămoș v-anc sau anc-v（muchie înapoi inversă），de exemplu 1-2-3-1，unde 3-1 și 1-3 sunt ambele în starea vis
					// ciclu general
					c = 2
				} else { // muchie de ramură
					f(w, v)
				}
			}
		}
		_ = c
		f(0, -1)
	}

	{
		// Graf neorientat: găsește ciclu cu lungime >= k
		// Notă: Dacă există un singur ciclu (graf cu ciclu de bază), vezi pseudotree
		// Problemă șablon https://codeforces.com/problemset/problem/263/D
		// https://codeforces.com/problemset/problem/1325/F
		var k, end, begin int
		fa := make([]int, len(g))
		dep := make([]int, len(g))
		var f func(int, int, int) bool
		f = func(v, p, d int) bool {
			fa[v] = p
			dep[v] = d
			for _, w := range g[v] {
				if dep[w] == 0 {
					if f(w, v, d+1) {
						return true
					}
				} else if d-dep[w] >= k {
					end, begin = v, w
					return true
				}
			}
			return false
		}
		f(0, -1, 1)

		cycle := []any{begin + 1} // pentru afișare
		for v := end; v != begin; v = fa[v] {
			cycle = append(cycle, v+1)
		}
	}

	// Pentru găsirea ciclului în graf cu ciclu de bază vezi mai jos la pseudotree

	// Alte probleme de găsire a ciclurilor
	// https://codeforces.com/contest/1817/problem/B
}

// Aplicație DFS: Calculează componentele conexe și componenta conexă la care aparține fiecare punct (Connected Component, CC)
// Valorile ccIDs încep de la 1
func (*graph) calcCC(n int, g [][]int) (comps [][]int, ccIDs []int) {
	ccIDs = make([]int, n)
	idCnt := 0 // poate fi eliminat, folosește len(comps)+1 în loc
	var comp []int
	var f func(int)
	f = func(v int) {
		ccIDs[v] = idCnt
		comp = append(comp, v)
		for _, w := range g[v] {
			if ccIDs[w] == 0 {
				f(w)
			}
		}
	}
	for i, id := range ccIDs {
		if id == 0 {
			idCnt++
			comp = []int{}
			f(i)
			comps = append(comps, comp)
		}
	}
	return
}

/* BFS (Parcurgere în Lățime)
https://codeforces.com/problemset/problem/2115/A 1500 poate fi rezolvată și cu DP, sau mai rapid
https://codeforces.com/problemset/problem/689/B 1600 problemă șablon drum minim
https://codeforces.com/problemset/problem/601/A 1600 puzzle logic
https://codeforces.com/problemset/problem/1721/D 1800 BFS cu rollback
https://codeforces.com/problemset/problem/1851/F 1800 BFS cu rollback
https://codeforces.com/problemset/problem/1272/E 1900 modelare
https://codeforces.com/problemset/problem/1790/G 2300 antrenament abilitate discuție pe cazuri
https://codeforces.com/problemset/problem/1860/E 2400 punct de transfer Fast Travel Text Editor
https://codeforces.com/problemset/problem/1874/B 2400
https://codeforces.com/problemset/problem/605/D 2500 BFS optimizat cu arbore de intervale și căutare binară
https://codeforces.com/problemset/problem/79/D 2800
https://atcoder.jp/contests/abc160/tasks/abc160_d
https://atcoder.jp/contests/abc394/tasks/abc394_e
https://atcoder.jp/contests/abc429/tasks/abc429_e punct de transfer
https://atcoder.jp/contests/abc132/tasks/abc132_e graf pe straturi
https://atcoder.jp/contests/abc277/tasks/abc277_e graf pe straturi
https://leetcode.cn/problems/minimum-reverse-operations/ BFS optimizat cu Union-Find
*/
func (*graph) bfs(n, st int, g [][]int) {
	vis := make([]bool, n)
	vis[st] = true
	q := []int{st}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		// do v...
		for _, w := range g[v] {
			if !vis[w] {
				vis[w] = true
				q = append(q, w)
			}
		}
	}

	{
		// Construire array adâncime/drum minim
		dep := make([]int, n)
		for i := range dep {
			dep[i] = -1
		}
		dep[st] = 0
		q := []int{st}
		for len(q) > 0 {
			v := q[0]
			q = q[1:]
			// do(v, dep[v]) ...

			for _, w := range g[v] {
				if dep[w] == -1 {
					dep[w] = dep[v] + 1
					q = append(q, w)
				}
			}
		}
	}

	{
		// Drum minim de la toate sursele (All-Pairs Shortest Path)
		dist := make([][]int, n)
		for i := range dist {
			dist[i] = make([]int, n)
			for j := range dist[i] {
				dist[i][j] = -1
			}
			dist[i][i] = 0
			q := []int{i}
			for len(q) > 0 {
				v := q[0]
				q = q[1:]
				for _, w := range g[v] {
					if dist[i][w] == -1 {
						dist[i][w] = dist[i][v] + 1
						q = append(q, w)
					}
				}
			}
		}
	}

	{
		// BFS with rollback
		vis := make([]bool, n)
		vis[st] = true
		vs := []int{st}
		type pair struct{ v, fa int }
		q := []pair{{st, -1}}
	outer:
		for len(q) > 0 {
			p := q[0]
			q = q[1:]
			v, fa := p.v, p.fa
			for _, w := range g[v] {
				if !vis[w] {
					vis[w] = true
					q = append(q, pair{w, v})
					vs = append(vs, w)
				} else if w != fa {
					// ... (compatibil cu bucle și muchii multiple)
					break outer // caz de ieșire timpurie
				}
			}
		}
		for _, v := range vs {
			vis[v] = false
		}
	}

	{
		// BFS colorare 012
		// 0 nu este în coadă, nevizitat
		// 1 este în coadă, nevizitat
		// 2 nu este în coadă, vizitat
		// Probleme conexe https://codeforces.com/contest/1385/problem/E
		vis := make([]int8, n)
		vis[st] = 1
		q := []int{st}
		for len(q) > 0 {
			v := q[0]
			q = q[1:]
			// do v...
			for _, w := range g[v] {
				if vis[w] == 0 {
					vis[w] = 1
					q = append(q, w)
				}
			}
			vis[v] = 2
		}
	}
}

// Drum minim lexicografic minim · Prima variantă
// Secvența de greutăți ale nodurilor căii este lexicografic minimă（greutatea muchiilor este 1）
// https://codeforces.com/problemset/problem/1209/F 2600
// https://ac.nowcoder.com/acm/contest/76652/B
func (*graph) lexicographicallySmallestShortestPath(g [][]struct{ to, color int }, st, end int) []int {
	dis := make([]int, len(g))
	from := make([]int, len(g)) // opțional（pentru a afișa calea specifică）
	vis := make([]bool, len(g))
	vis[st] = true
	q := [][]int{{st}}
	for len(q) > 0 {
		vs := q[0]
		q = q[1:]
		type edge struct{ from, to int }
		nxt := map[int][]edge{}
		for _, v := range vs {
			for _, e := range g[v] {
				nxt[e.color] = append(nxt[e.color], edge{v, e.to})
			}
		}

		_keys := make([]int, 0, len(nxt))
		for k := range nxt {
			_keys = append(_keys, k)
		}
		slices.Sort(_keys)

		// Prioritizează muchiile cu color mai mic
		for _, color := range _keys {
			ws := []int{}
			for _, e := range nxt[color] {
				w := e.to
				if !vis[w] {
					vis[w] = true
					from[w] = e.from // înregistrează predecesorul fiecărui nod
					dis[w] = dis[e.from] ^ color
					ws = append(ws, w)
				}
			}
			if len(ws) > 0 {
				q = append(q, ws)
			}
		}
	}

	{
		// EXTRA：Afișează drumul minim lexicografic minim de la start la end
		path := []int{}
		for v := end; v != st; v = from[v] {
			path = append(path, v)
		}
		path = append(path, st)
		slices.Reverse(path)
	}

	return dis
}

// Drum minim lexicografic minim · A doua variantă
// Metoda de mai sus（Prima variantă）necesită sortare, cum evităm sortarea?
// Introducere în programare competitivă ed. a 2-a p.173：Cale ideală（NEERC10）https://codeforces.com/gym/101309 Problema I
// - BFS invers de la end pentru a găsi drumul minim, apoi de la start mergi strat cu strat către end, la fiecare pas alege culoarea minimă și înregistrează toate nodurile cu culoarea minimă pentru iterația următoare
// EXTRA: Dacă se cere ca numerele nodurilor căii să fie lexicografic minime, la fiecare pas trebuie ales vârful cu numărul cel mai mic care satisface dis[w] == dis[v]-1
// LC499 https://leetcode.cn/problems/the-maze-iii/
func (*graph) lexicographicallySmallestShortestPath2(g [][]struct{ to, color int }, st, end int) []int {
	const inf int = 1e9
	dis := make([]int, len(g))
	for i := range dis {
		dis[i] = inf
	}
	dis[end] = 0
	q := []int{end}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		for _, e := range g[v] {
			if w := e.to; dis[v]+1 < dis[w] {
				dis[w] = dis[v] + 1
				q = append(q, w)
			}
		}
	}

	if dis[st] == inf {
		return nil
	}

	colorPath := []int{}
	check := []int{st}
	inC := make([]bool, len(g))
	inC[st] = true
	for loop := dis[st]; loop > 0; loop-- {
		minC := inf
		tmp := check
		check = nil
		for _, v := range tmp {
			for _, e := range g[v] {
				if w, c := e.to, e.color; dis[w] == dis[v]-1 {
					if c < minC {
						for _, w := range check {
							inC[w] = false
						}
						minC, check, inC[w] = c, []int{w}, true
					} else if c == minC && !inC[w] {
						check = append(check, w)
						inC[w] = true
					}
				}
			}
		}
		colorPath = append(colorPath, minC)
	}
	return colorPath
}

// Aplicație BFS: Găsește lungimea minimă a ciclului în graf neorientat neponderat
// Problemă bună https://codeforces.com/problemset/problem/1325/E
// LC2608 https://leetcode.cn/problems/shortest-cycle-in-a-graph/
/* Atenție nu poți ieși anticipat（chiar dacă parcurgi toți vecinii unui nod unde s-a găsit un ciclu）
0 3
0 5
3 4
4 5
1 9
1 11
9 10
11 10
2 6
2 8
6 7
8 7
0 1
0 2
1 2
*/
func (*graph) shortestCycleBFS(n int, g [][]int) int {
	const inf int = 1e9
	ans := inf
	dis := make([]int, n)
	for st := range g {
		for i := range dis {
			dis[i] = -1
		}
		dis[st] = 0
		type pair struct{ v, fa int }
		q := []pair{{st, -1}}
		for len(q) > 0 {
			p := q[0]
			q = q[1:]
			v, fa := p.v, p.fa
			for _, w := range g[v] {
				if dis[w] == -1 {
					dis[w] = dis[v] + 1
					q = append(q, pair{w, v})
				} else if w != fa {
					ans = min(ans, dis[w]+dis[v]+1)
				}
			}
		}
	}
	return ans
}

// Graf Eulerian（Circuit Eulerian）   Graf Semi-Eulerian（Drum Eulerian）
// Trece prin fiecare muchie a grafului exact o dată
// Graf Semi-Eulerian：Graf care are drum eulerian dar nu are circuit eulerian
// Metode de determinare：
// Circuit Eulerian graf neorientat：Conex și nu are noduri cu grad impar（toate nodurile au grad par）
// Drum Eulerian graf neorientat：Conex și are exact 0 sau 2 noduri cu grad impar（dacă are 2, alege unul dintre nodurile cu grad impar ca punct de pornire）
// Circuit Eulerian graf orientat：Are un singur SCC și fiecare nod are grad de intrare egal cu grad de ieșire
// Drum Eulerian graf orientat：1. Graful neorientat corespunzător este conex；2. Dacă fiecare nod are grad de intrare egal cu grad de ieșire atunci punctul de pornire este arbitrar；altfel punctul de pornire are gradul de ieșire cu unu mai mare decât gradul de intrare, punctul de sosire are gradul de intrare cu unu mai mare decât gradul de ieșire, și restul nodurilor au grad de intrare egal cu grad de ieșire
//
// Metoda inserării progresive a circuitelor（Algoritmul Hierholzer）https://oi-wiki.org/graph/euler/
// todo Circuit Eulerian în graf mixt
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/EulerianCycle.java.html
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/EulerianPath.java.html
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/DirectedEulerianCycle.java.html
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/DirectedEulerianPath.java.html
// https://algs4.cs.princeton.edu/42digraph/DirectedEulerianCycle.java.html
// NOTE: Sortarea muchiilor înainte de recursie garantează că calea afișată este lexicografic minimă
// Probleme șablon（afișare vârfuri）
// - Graf neorientat https://www.luogu.com.cn/problem/P2731 https://www.luogu.com.cn/problem/P1341
// - Graf orientat https://www.luogu.com.cn/problem/P7771
//         LC332 muchii bidirecționale https://leetcode.cn/problems/reconstruct-itinerary/
// Probleme șablon（afișare muchii）
// - Graf orientat LC2097 https://leetcode.cn/problems/valid-arrangement-of-pairs/ 2651
// LC753 https://leetcode.cn/problems/cracking-the-safe/ 2274
// https://codeforces.com/problemset/problem/1511/D 1600 Construcție
// https://codeforces.com/problemset/problem/723/E 2200 noduri virtuale
// https://codeforces.com/problemset/problem/21/D 2400 Circuit Eulerian cu muchii care pot fi parcurse repetat
// https://codeforces.com/problemset/problem/209/C 2400 Adaugă muchii pentru ca graful să aibă circuit eulerian
// https://codeforces.com/problemset/problem/1038/E 2400 Șterge muchii pentru ca graful să aibă drum eulerian
// https://codeforces.com/problemset/problem/1186/F 2400
// https://codeforces.com/problemset/problem/1361/C 2500 Conversie
// https://codeforces.com/problemset/problem/1994/F 2500
// https://codeforces.com/problemset/problem/36/E 2600 Uniunea a două drumuri euleriene
// https://codeforces.com/problemset/problem/527/E 2600
// https://atcoder.jp/contests/abc286/tasks/abc286_g Graf neorientat Contracție de noduri
// https://ac.nowcoder.com/acm/contest/4010/H Construcție
//
// Teorema BEST
// https://en.wikipedia.org/wiki/BEST_theorem
// https://cmwqf.github.io/2020/09/12/%E6%B5%85%E8%B0%88BEST%E5%AE%9A%E7%90%86/
// https://luckyglass.github.io/2020/20Nov24thArt1/
// https://www.luogu.com.cn/problem/P5807
// https://atcoder.jp/contests/abc336/tasks/abc336_g

// Circuit Eulerian/Drum Eulerian în graf neorientat（pentru graf orientat vezi mai jos）
func (*graph) eulerianPathOnUndirectedGraph(m int, g [][]struct{ to, eid int }) []int {
	// Sortare, garantează ordinea lexicografică minimă
	for _, es := range g {
		sort.Slice(es, func(i, j int) bool { return es[i].to < es[j].to })
	}

	var st int
	oddDegCnt := 0
	for i := len(g) - 1; i >= 0; i-- { // parcurgere inversă garantează punctul de pornire cu ordinea lexicografică minimă
		if deg := len(g[i]); deg > 0 {
			if deg&1 == 1 {
				st = i
				oddDegCnt++
			} else if oddDegCnt == 0 {
				st = i
			}
		}
	}
	if oddDegCnt > 2 {
		return nil
	}

	// NOTE: Dacă nu există grad impar, returnează circuit eulerian
	// Atenție: Dacă m~1e6, se recomandă să scrii dfs în afara funcției pentru a preveni MLE
	path := make([]int, 0, len(g)) // m
	vis := make([]bool, m)
	var dfs func(int)
	dfs = func(v int) {
		for len(g[v]) > 0 {
			e := g[v][0]
			g[v] = g[v][1:]
			i := e.eid
			if vis[i] {
				continue
			}
			vis[i] = true
			w := e.to
			dfs(w)
			// Pentru afișare muchii, atenție este în ordine inversă
			// path = append(path, i)   [2]int{v, w}
		}
		// Pentru afișare noduri（trebuie inversat path la final）
		path = append(path, v)
	}
	dfs(st) // for i := range g { dfs(i) }

	slices.Reverse(path) // dacă afișăm noduri
	return path
}

// Circuit Eulerian/Drum Eulerian în【Graf complet】neorientat
// Dacă n este par, vor fi eliminate câteva muchii
// https://codeforces.com/contest/1981/problem/D 2400
func (*graph) eulerianPathOnUndirectedCompleteGraph(n int) []int {
	g := make([]int, n)
	vis := make([][]bool, n)
	for i := range vis {
		vis[i] = make([]bool, n)
	}
	if n%2 == 0 {
		// Elimină n/2-1 muchii, garantează cel mult două noduri cu grad impar
		// Dacă se cere circuit eulerian, i începe de la 1（elimină n/2 muchii, garantează că toate nodurile au grad par）
		for i := 2; i < n; i += 2 {
			vis[i-1][i] = true
			vis[i][i-1] = true
		}
	}

	// Dacă nu sunt permise bucle, adaugă acest for（atenție buclele nu afectează paritatea gradului）
	for i, r := range vis {
		r[i] = true
	}

	// Atenție: Dacă n~1e3, va duce la adâncime de recursie ~1e6, se recomandă să scrii dfs în afara funcției pentru a preveni MLE
	path := []int{}
	var dfs func(int)
	dfs = func(v int) {
		for ; g[v] < n; g[v]++ {
			w := g[v]
			if vis[v][w] {
				continue
			}
			vis[v][w] = true
			vis[w][v] = true
			dfs(w)
		}
		path = append(path, v) // înregistrează nodul
	}
	dfs(0)
	slices.Reverse(path)
	return path
}

// Circuit Eulerian/Drum Eulerian în graf orientat
func (*graph) eulerianPathOnDirectedGraph(m int, g [][]struct{ to, eid int }) []int {
	// La citirea grafului, calculează gradul de intrare ...
	inDeg := make([]int, len(g))

	// Sortare, garantează ordinea lexicografică minimă
	for _, es := range g {
		sort.Slice(es, func(i, j int) bool { return es[i].to < es[j].to })
	}

	st := -1
	end := -1
	for i, es := range g {
		if len(es) == inDeg[i]+1 { // gradul de ieșire este cu unu mai mare decât gradul de intrare, este punct de pornire
			if st >= 0 {
				return nil // nu există drum eulerian
			}
			st = i
			//break // dacă se garantează că există drum eulerian, break direct
		}
		if len(es)+1 == inDeg[i] { // gradul de intrare este cu unu mai mare decât gradul de ieșire, este punct de sosire
			if end >= 0 {
				return nil // nu există drum eulerian
			}
			end = i
			//break
		}
	}
	if st < 0 {
		st = 0 // alege oricare punct de pornire（de exemplu cu ordinea lexicografică minimă），în acest caz returnează circuit eulerian
	}

	// Atenție: Dacă m~1e6, se recomandă să scrii dfs în afara funcției pentru a preveni MLE
	path := make([]int, 0, m+1)
	var dfs func(int)
	dfs = func(v int) {
		for len(g[v]) > 0 {
			e := g[v][0]
			g[v] = g[v][1:]
			dfs(e.to)
			// NOTE: Pentru afișare muchii mută aici append e.eid
		}
		path = append(path, v)
	}
	dfs(st)

	slices.Reverse(path)
	return path
}

/* Temă - Arbore DFS
Explicații+Set probleme https://codeforces.com/blog/entry/68138
Problemă bună：https://codeforces.com/problemset/problem/1325/F
*/

// Punct de articulație (cut vertices / articulation points)
// https://codeforces.com/blog/entry/68138
// https://oi-wiki.org/graph/cut/#_1
// low(v): Cea mai mică marcă temporală care poate fi atinsă fără a trece prin părintele lui v
// Problemă șablon https://www.luogu.com.cn/problem/P3388
// Vezi și findVertexBCC
func (*graph) findCutVertices(n int, g [][]int) (isCut []bool) {
	isCut = make([]bool, n)
	dfn := make([]int, n) // Timpul când DFS ajunge la nodul v（începe de la 1）
	// low[v] este definit ca minimul următoarelor două cazuri
	// 1. dfn[v]
	// 2. dfn al nodului către care pointează muchia înapoi din subtree(v), adică prin exact o muchie care nu este în arborele DFS, dfn al nodului care poate ajunge la subtree(v)
	dfsClock := 0
	var tarjan func(int, int) int
	tarjan = func(v, fa int) int { // nu trebuie să consideri muchii multiple
		dfsClock++
		dfn[v] = dfsClock
		lowV := dfsClock
		childCnt := 0
		for _, w := range g[v] {
			if dfn[w] == 0 {
				childCnt++
				lowW := tarjan(w, v)
				lowV = min(lowV, lowW)
				if lowW >= dfn[v] { // în subarborele cu rădăcina w nu există muchie înapoi care să conecteze înapoi la strămoșul lui v（poate conecta la v, aceasta este tot punct de articulație）
					isCut[v] = true
				}
			} else if w != fa { // （w!=fa poate fi omis, dar este păstrat pentru a evita numărarea dublă în unele probleme）   Găsește muchie înapoi v-w a lui v, folosește dfn[w] pentru a actualiza lowV
				lowV = min(lowV, dfn[w])
			}
		}
		if fa == -1 && childCnt == 1 { // Caz special：Rădăcina arborelui cu un singur fiu în arborele DFS, după eliminare nu crește numărul de componente conexe, în acest caz nu este punct de articulație
			isCut[v] = false
		}
		return lowV
	}
	for v, timestamp := range dfn {
		if timestamp == 0 {
			tarjan(v, -1)
		}
	}

	cuts := []int{}
	for v, is := range isCut {
		if is {
			cuts = append(cuts, v) // v+1
		}
	}

	return
}

// Punte（muchie de tăiere）
// https://oi-wiki.org/graph/cut/#_4
// https://algs4.cs.princeton.edu/41graph/Bridge.java.html
// Problemă șablon LC1192 https://leetcode.cn/problems/critical-connections-in-a-network/
//       https://codeforces.com/problemset/problem/1000/E
// https://codeforces.com/contest/1927/problem/F
// Probleme recomandate https://cp-algorithms.com/graph/bridge-searching.html#toc-tgt-2
// Combinat cu MST https://codeforces.com/problemset/problem/160/D
// Combinat cu drum minim https://codeforces.com/problemset/problem/567/E
// https://codeforces.com/problemset/problem/118/E
// https://codeforces.com/problemset/problem/1986/F Se poate calcula mărimea subarborelui în același timp cu calcularea puntii
// todo Construcție https://codeforces.com/problemset/problem/550/D
func (*graph) findBridges(n int, edges [][]int) (isBridge []bool) {
	type neighbor struct{ to, eid int }
	g := make([][]neighbor, n)
	for i, e := range edges {
		v, w := e[0], e[1]
		g[v] = append(g[v], neighbor{w, i})
		g[w] = append(g[w], neighbor{v, i})
	}

	isBridge = make([]bool, len(edges))
	dfn := make([]int, len(g)) // valoarea începe de la 1
	dfsClock := 0
	var tarjan func(int, int) int
	tarjan = func(v, fid int) int { // folosește fid în loc de fa, poate fi compatibil cu cazul de muchii multiple
		dfsClock++
		dfn[v] = dfsClock
		lowV := dfsClock
		for _, e := range g[v] {
			if w := e.to; dfn[w] == 0 {
				lowW := tarjan(w, e.eid)
				lowV = min(lowV, lowW)
				if lowW > dfn[v] { // în subarborele cu rădăcina w nu există muchie înapoi care să conecteze înapoi la v sau la strămoșul lui v, deci v-w este cu siguranță punte
					isBridge[e.eid] = true
				}
			} else if e.eid != fid { // Găsește muchie înapoi v-w a lui v, folosește dfn[w] pentru a actualiza lowV
				lowV = min(lowV, dfn[w])
			}
		}
		return lowV
	}
	for v, timestamp := range dfn {
		if timestamp == 0 {
			tarjan(v, -1)
		}
	}

	// EXTRA: Indexurile tuturor muchiilor punte
	bridgeEIDs := []int{}
	for eid, b := range isBridge {
		if b {
			bridgeEIDs = append(bridgeEIDs, eid)
		}
	}

	return
}

/*
Componente Biconexe ale Grafului Neorientat (Biconnected Components - BCC) / Graf Puternic Conex
Componente biconexe pe vârfuri (v-BCC)：Orice punct de articulație este punct comun pentru cel puțin două componente biconexe diferite
Componenta biconexă pe vârfuri se mai numește și Block
După contracție formează un arbore block-cut / BC-tree https://en.wikipedia.org/wiki/Biconnected_component#Block-cut_tree
Fiecare muchie arbore este exact într-o componentă biconexă pe vârfuri
Numărul de noduri al fiecărei componente biconexe pe vârfuri este numărul de noduri al unui ciclu maxim
https://oi-wiki.org/graph/bcc/
https://www.csie.ntu.edu.tw/~hsinmu/courses/_media/dsa_13spring/horowitz_306_311_biconnected.pdf

Problemă șablon https://www.luogu.com.cn/problem/P8435
https://www.luogu.com.cn/problem/P3225
Problemă bună https://codeforces.com/problemset/problem/962/F
LCP54 https://leetcode.cn/problems/s5kipK/
todo Combinat cu descompunerea în lanțuri pe arbore https://codeforces.com/problemset/problem/487/E

Folosește https://csacademy.com/app/graph_editor/ pentru a afișa exemplele de mai jos
Exemplu de bază - un punct de articulație, două cicluri simple
1 2
2 3
3 4
4 1
3 5
5 6
6 7
7 3
Exemplu de bază - două puncte de articulație, trei cicluri simple（atenție la muchia care conține două puncte de articulație）
7 3
7 4
1 2
2 3
3 1
3 4
4 5
5 6
6 4
*/
func (G *graph) findVertexBCC(g [][]int) (comps [][]int, bccIDs []int) {
	// Pentru contracția nodurilor
	bccIDs = make([]int, len(g)) // ID-ul începe de la 1
	idCnt := 0
	isCut := make([]bool, len(g))

	dfn := make([]int, len(g)) // valoarea începe de la 1
	dfsClock := 0
	st := []int{}
	var tarjan func(int, int) int
	tarjan = func(v, fa int) int {
		dfsClock++
		dfn[v] = dfsClock
		lowV := dfsClock
		childCnt := 0
		st = append(st, v)
		for _, w := range g[v] {
			if dfn[w] == 0 {
				childCnt++
				lowW := tarjan(w, v)
				lowV = min(lowV, lowW)
				if lowW >= dfn[v] {
					isCut[v] = true
					idCnt++
					bccIDs[v] = idCnt
					comp := []int{v}
					for {
						u := st[len(st)-1]
						st = st[:len(st)-1]
						bccIDs[u] = idCnt
						comp = append(comp, u)
						if u == w {
							break
						}
					}
					comps = append(comps, comp)
				}
			} else if w != fa {
				lowV = min(lowV, dfn[w])
			}
		}
		if fa == -1 && childCnt == 1 {
			isCut[v] = false
		}
		return lowV
	}
	for v, timestamp := range dfn {
		if timestamp == 0 {
			if len(g[v]) == 0 { // nod izolat（isolated vertex）
				idCnt++
				bccIDs[v] = idCnt
				comps = append(comps, []int{v})
				continue
			}
			tarjan(v, -1)
		}
	}

	// Notă：Dacă g este graf conex, atunci dacă len(comps) == 1, nu există punct de articulație；altfel fiecare v-BCC are cel puțin un punct de articulație

	// EXTRA: Contracție noduri
	// BCC și punctele de articulație devin noduri în noul graf, și se conectează fiecare punct de articulație cu toate BCC-urile care îl conțin
	cutIDs := make([]int, len(g))
	for i, ok := range isCut {
		if ok {
			idCnt++ // atribuie ID punctelor de articulație după BCC
			cutIDs[i] = idCnt
		}
	}
	for v, comp := range comps {
		v++
		for _, w := range comp {
			if w = cutIDs[w]; w > 0 {
				// add(v, w)
				// add(w, v)
				// ...
			}
		}
	}

	return
}

// Notație cu stocare muchii
func (G *graph) findVertexBCC2(g [][]int) (comps [][]int, bccIDs []int) {
	bccIDs = make([]int, len(g)) // ID-ul începe de la 1
	idCnt := 0
	isCut := make([]bool, len(g)) // pentru contracția nodurilor

	dfn := make([]int, len(g)) // valoarea începe de la 1
	dfsClock := 0
	type edge struct{ v, w int } // eid
	st := []edge{}
	var tarjan func(int, int) int
	tarjan = func(v, fa int) int {
		dfsClock++
		dfn[v] = dfsClock
		lowV := dfsClock
		childCnt := 0
		for _, w := range g[v] {
			e := edge{v, w} // ne.eid
			if dfn[w] == 0 {
				st = append(st, e)
				childCnt++
				lowW := tarjan(w, v)
				lowV = min(lowV, lowW)
				if lowW >= dfn[v] {
					isCut[v] = true
					idCnt++
					comp := []int{}
					//eids := []int{}
					for {
						e, st = st[len(st)-1], st[:len(st)-1]
						if bccIDs[e.v] != idCnt {
							bccIDs[e.v] = idCnt
							comp = append(comp, e.v)
						}
						if bccIDs[e.w] != idCnt {
							bccIDs[e.w] = idCnt
							comp = append(comp, e.w)
						}
						//eids = append(eids, e.eid)
						if e.v == v && e.w == w {
							break
						}
					}
					// Componentă biconexă pe vârfuri cactus：numărul de noduri și muchii este același, înseamnă că acest v-BCC este un ciclu simplu, și toate muchiile de pe ciclu aparțin unui singur ciclu simplu
					//if len(comp) == len(eids) {
					//	for _, eid := range eids {
					//		onSimpleCycle[eid] = true
					//	}
					//}
					comps = append(comps, comp)
				}
			} else if w != fa && dfn[w] < dfn[v] {
				st = append(st, e) // în metoda simplificată, poate fi omis
				lowV = min(lowV, dfn[w])
			}
		}
		if fa == -1 && childCnt == 1 {
			isCut[v] = false
		}
		return lowV
	}
	for v, timestamp := range dfn {
		if timestamp == 0 {
			if len(g[v]) == 0 { // nod izolat (isolated vertex)
				idCnt++
				bccIDs[v] = idCnt
				comps = append(comps, []int{v})
				continue
			}
			tarjan(v, -1)
		}
	}

	// EXTRA: Contracție noduri
	// BCC și punctele de articulație devin noduri în noul graf, și se conectează fiecare punct de articulație cu toate BCC-urile care îl conțin
	cutIDs := make([]int, len(g))
	for i, ok := range isCut {
		if ok {
			idCnt++ // atribuie ID punctelor de articulație după BCC
			cutIDs[i] = idCnt
		}
	}
	for v, comp := range comps {
		v++
		for _, w := range comp {
			if w = cutIDs[w]; w > 0 {
				// add(v, w)
				// add(w, v)
				// ...
			}
		}
	}

	return
}

// Componentă biconexă pe muchii (e-BCC)：După eliminarea tuturor puntilor din graful neorientat, fiecare CC rămas este e-BCC
// După contracție formează un arbore punte (bridge tree)
// Dacă fiecare nod este cel mult într-un ciclu, atunci este graf cactus
// Problemă șablon https://www.luogu.com.cn/problem/P8436
// Problemă șablon https://codeforces.com/problemset/problem/1000/E
// https://codeforces.com/problemset/problem/231/E Graf cactus
// O problemă mai comprehensivă https://codeforces.com/problemset/problem/732/F
// https://codeforces.com/gym/104270/problem/B DSU
// - https://www.luogu.com.cn/problem/P9886
func (G *graph) findEdgeBCC(n int, edges [][]int) (comps [][]int, bccIDs []int) {
	isBridge := G.findBridges(n, edges)
	type neighbor struct{ to, eid int }
	var g [][]neighbor

	// Calculează bccID pentru fiecare nod din graful original
	bccIDs = make([]int, len(g))
	idCnt := 0
	var comp []int
	var initBid func(int)
	initBid = func(v int) {
		bccIDs[v] = idCnt
		comp = append(comp, v)
		for _, e := range g[v] {
			if w := e.to; !isBridge[e.eid] && bccIDs[w] == 0 {
				initBid(w)
			}
		}
	}
	for i, id := range bccIDs {
		if id == 0 {
			idCnt++
			comp = []int{}
			initBid(i)
			comps = append(comps, comp)
		}
	}

	// EXTRA: Contracție noduri, complexitate O(M)
	// Parcurge edges, dacă bccIDs capetelor sunt diferite（punte）atunci conectează
	g2 := make([][]int, idCnt)
	for _, e := range edges {
		v, w := e[0], e[1]
		v, w = bccIDs[v]-1, bccIDs[w]-1
		if v != w {
			g2[v] = append(g2[v], w)
			g2[w] = append(g2[w], v)
		}
	}

	// De asemenea poate parcurge isBridge, capetele puntii au cu siguranță bccIDs diferite
	for i, b := range isBridge {
		if b {
			e := edges[i]
			v, w := e[0], e[1]
			v, w = bccIDs[v]-1, bccIDs[w]-1
			g2[v] = append(g2[v], w)
			g2[w] = append(g2[w], v)
		}
	}

	return
}

// Arbore Rotund-Pătrat (Round-square tree)
// Noduri rotunde: noduri din graful original
// Noduri pătrate: noduri virtuale pentru fiecare componentă biconexă pe vârfuri
// Motivație: Contracția directă a componentelor biconexe pe vârfuri pierde informații, cum să conectăm componentele biconexe cu nodurile din graful original?
// Obiectiv: Să putem calcula rapid drumul minim între oricare două noduri din graf
//
// Arbore Rotund-Pătrat în sens restrâns (Graf Cactus) Cactus / Cactus tree
// O muchie este în cel mult un ciclu simplu / Oricare două cicluri simple au cel mult un vârf comun
// Notă: Pentru componentele biconexe cu doar două noduri nu e nevoie de nod pătrat
// Imagine la https://en.wikipedia.org/wiki/Cactus_graph
// A connected graph in which any two simple cycles have at most one vertex in common
// Equivalently, it is a connected graph in which every edge belongs to at most one simple cycle
// Dacă graful nu are cicluri pare, atunci nu pot exista două cicluri impare care împart o muchie (pentru că aceasta ar forma un ciclu par), deci nicio muchie nu este în două cicluri, graful este cactus (notă: reciproc, un graf cactus poate avea cicluri pare)
//
// Arbore Rotund-Pătrat în sens larg (Round-square tree)
// O muchie poate fi în mai multe cicluri simple
// Notă: Pentru componentele biconexe cu doar două noduri trebuie să creăm nod pătrat
// https://oi-wiki.org/graph/block-forest/
// Block graph: Fiecare componentă biconexă pe vârfuri este graf complet https://en.wikipedia.org/wiki/Block_graph
//
// Cactus static https://www.luogu.com.cn/problem/P5236
// todo https://www.luogu.com.cn/problem/P4129
//  https://www.luogu.com.cn/problem/P4244
//  https://www.luogu.com.cn/problem/P3687
// todo Cactus dinamic https://www.luogu.com.cn/problem/P5237
// todo Listă probleme Arbore Rotund-Pătrat - Instrument puternic pentru cactus https://immortalco.blog.uoj.ac/blog/1955
//
// todo Listă probleme https://www.cnblogs.com/alex-wei/p/high_level_graph_theory.html
//  https://www.luogu.com.cn/problem/P4630
//  https://www.luogu.com.cn/problem/P4606
//  https://www.luogu.com.cn/problem/P5058
//  https://www.luogu.com.cn/problem/P4334
//  https://www.luogu.com.cn/problem/P8456
//  https://codeforces.com/problemset/problem/1763/F 3000
//  https://codeforces.com/problemset/problem/487/E 3200
//  https://www.luogu.com.cn/problem/UVA1464
// https://atcoder.jp/contests/abc318/tasks/abc318_g 2260
func (*graph) roundSquareTree(n int, edges [][]int, abs func(int) int) {
	type nb struct{ to, wt int }
	g := make([][]nb, n)
	for _, e := range edges {
		v, w, wt := e[0], e[1], e[2]
		v--
		w--
		g[v] = append(g[v], nb{w, wt})
		g[w] = append(g[w], nb{v, wt})
	}

	g2 := make([][]nb, len(g)*2)
	ringWtSum := make([]int, len(g)*2)
	bccID := len(g)
	dis := make([]int, len(g))

	dfn := make([]int, len(g))
	dfsClock := 0
	st := []int{}
	aWt := make([]int, len(g)) // dacă stocăm muchii în stivă, poate fi combinat cu stiva
	var tarjan func(int, int) int
	tarjan = func(v, fa int) int {
		st = append(st, v)
		dfsClock++
		dfn[v] = dfsClock
		lowV := dfsClock
		for _, e := range g[v] {
			w := e.to
			if dfn[w] == 0 {
				aWt[w] = e.wt
				dis[w] = dis[v] + e.wt
				lowW := tarjan(w, v)
				lowV = min(lowV, lowW)
				if lowW >= dfn[v] { // v este punct de articulație
					// conectează v cu nodul pătrat bccID, greutatea muchiei este 0
					g2[v] = append(g2[v], nb{bccID, 0})
					g2[bccID] = append(g2[bccID], nb{v, 0})
					ancestor := st[len(st)-1]
					ringWtSum[bccID] = aWt[ancestor] + dis[ancestor] - dis[v] // lungimea ciclului pentru această componentă biconexă
					// parcurge nodurile din această componentă biconexă (cu excepția punctului de articulație v)
					for {
						x := st[len(st)-1]
						st = st[:len(st)-1]
						d := dis[x] - dis[v]
						d = min(d, ringWtSum[bccID]-d)
						// conectează nodul x cu nodul pătrat bccID, greutatea muchiei este distanța minimă d de la x la v
						g2[x] = append(g2[x], nb{bccID, d})
						g2[bccID] = append(g2[bccID], nb{x, d})
						if x == w {
							break
						}
					}
					bccID++
				}
			} else if w != fa && dfn[w] < dfn[v] { // muchie înapoi către strămoș
				aWt[v] = e.wt
				lowV = min(lowV, dfn[w])
			}
		}
		return lowV
	}
	tarjan(0, -1)

	const mx = 20 // bits.Len(numărul maxim de noduri * 2)
	pa := make([][mx]int, bccID)
	dep := make([]int, bccID)
	dis2 := make([]int, bccID)
	var buildPa func(int, int)
	buildPa = func(v, fa int) {
		pa[v][0] = fa
		for _, e := range g2[v] {
			if w := e.to; w != fa {
				dis2[w] = dis2[v] + e.wt
				dep[w] = dep[v] + 1
				buildPa(w, v)
			}
		}
	}
	buildPa(0, -1)
	for i := 0; i+1 < mx; i++ {
		for v := range pa {
			if p := pa[v][i]; p != -1 {
				pa[v][i+1] = pa[p][i]
			} else {
				pa[v][i+1] = -1
			}
		}
	}
	getLca := func(v, w int) (int, int) {
		if dep[v] > dep[w] {
			v, w = w, v
		}
		for k := uint(dep[w] - dep[v]); k > 0; k &= k - 1 {
			w = pa[w][bits.TrailingZeros(k)]
		}
		if w == v { // un nod este strămoșul celuilalt (cu siguranță nod rotund)
			return v, -1
		}
		for i := mx - 1; i >= 0; i-- {
			if pv, pw := pa[v][i], pa[w][i]; pv != pw {
				v, w = pv, pw
			}
		}
		if pa[v][0] < len(g) { // nod rotund
			return pa[v][0], -1
		}
		// în acest caz pa[v][0] este nod pătrat
		return v, w // două noduri rotunde sub nodul pătrat
	}
	// Returnează distanța minimă între două noduri pe cactus
	getDis := func(v, w int) int {
		x, y := getLca(v, w)
		if y < 0 { // x = lca
			return dis2[v] + dis2[w] - dis2[x]*2
		}
		// Vezi diagrama pentru înțelegere https://cdn.luogu.com.cn/upload/image_hosting/k0rtviky.png
		dxy := abs(dis[x] - dis[y]) // x și y sunt în aceeași componentă biconexă, trebuie folosite informațiile dis din graful original
		dxy = min(dxy, ringWtSum[pa[x][0]]-dxy)
		return dis2[v] + dis2[w] - dis2[x] - dis2[y] + dxy
	}

	// EX: Verifică dacă drumul simplu de la src la dst conține nodul target
	// Este suficient ca pe drum să existe un nod pătrat conectat cu target
	// https://atcoder.jp/contests/abc318/tasks/abc318_g
	pathContains := func(src, dst, target int) (ok bool) {
		var g2 [][]int
		var dfs func(int, int) bool
		dfs = func(v, fa int) bool {
			if v == dst {
				return true
			}
			for _, w := range g2[v] {
				if w != fa && dfs(w, v) {
					if !ok && w >= n {
						for _, x := range g2[w] {
							if x == target {
								ok = true
								break
							}
						}
					}
					return true
				}
			}
			return false
		}
		dfs(src, -1)
		return
	}

	_ = []any{getDis, pathContains}
}

//

type dijkstraPair struct{ v, dis int }
type dijkstraHeap []dijkstraPair

func (h dijkstraHeap) Len() int             { return len(h) }
func (h dijkstraHeap) Less(i, j int) bool   { return h[i].dis < h[j].dis }
func (h dijkstraHeap) Swap(i, j int)        { h[i], h[j] = h[j], h[i] }
func (h *dijkstraHeap) Push(v any)          { *h = append(*h, v.(dijkstraPair)) }
func (h *dijkstraHeap) Pop() (v any)        { a := *h; *h, v = a[:len(a)-1], a[len(a)-1]; return }
func (h *dijkstraHeap) push(v dijkstraPair) { heap.Push(h, v) }
func (h *dijkstraHeap) pop() dijkstraPair   { return heap.Pop(h).(dijkstraPair) }

// Drum minim de la o singură sursă - Dijkstra
// Potrivit pentru grafuri rare O(mlogm)
// Această implementare este versiunea cu actualizare leneșă (lazy) a lui Dijkstra, cu complexitate O(mlogm)
// Dacă la inserarea în heap elementul este deja în heap, schimbăm să actualizăm direct elementul în loc să inserăm, complexitatea devine O(mlogn)
//
// st poate fi și o mulțime de noduri, echivalent cu a rula drum minim pentru mai multe noduri simultan
// Video explicativ (problema a patra) https://www.bilibili.com/video/BV1wj411G7sH/
// Vizualizare https://visualgo.net/zh/sssp
// https://oi-wiki.org/graph/shortest-path/#dijkstra
// Note despre probleme de drum minim https://www.luogu.com.cn/blog/SCN/zui-duan-lu-wen-ti-bi-ji
// Universal Optimality https://mp.weixin.qq.com/s/V0MlmsoZdcRIZcxsRgAzuA
//
// Problemă șablon https://www.luogu.com.cn/problem/P3371 https://www.luogu.com.cn/problem/P4779
//       https://atcoder.jp/contests/abc340/tasks/abc340_d
//       https://codeforces.com/problemset/problem/20/C 1900
// Număr de drumuri minime https://www.luogu.com.cn/problem/P1144
//           https://www.luogu.com.cn/problem/P1608
// [Înțelegere esențială] https://atcoder.jp/contests/abc271/tasks/abc271_e
// https://atcoder.jp/contests/abc191/tasks/abc191_e
// https://atcoder.jp/contests/abc192/tasks/abc192_e
// https://codeforces.com/problemset/problem/229/B 1700 Căutare binară
// https://codeforces.com/problemset/problem/2023/B 1700 Modelare
// https://codeforces.com/problemset/problem/1725/M 1800 Drum minim pe graf pe straturi
// https://codeforces.com/problemset/problem/1915/G 1800 Două criterii
// https://codeforces.com/problemset/problem/1842/D 1900 Transformare
// https://codeforces.com/problemset/problem/449/B 2000 [Înțelegere esențială] Găsește muchii care pot fi șterse prin drum minim
// https://codeforces.com/problemset/problem/545/E 2000 MST
// - https://atcoder.jp/contests/arc090/tasks/arc090_c
// https://codeforces.com/problemset/problem/938/D 2000 Super-sursă
// - LC2473 https://leetcode.cn/problems/minimum-cost-to-buy-apples/
// https://atcoder.jp/contests/abc204/tasks/abc204_e 1710=CF2004
// https://codeforces.com/problemset/problem/507/E 2100 Două criterii + înregistrare ID drum
// https://codeforces.com/problemset/problem/1005/F 2100
// https://codeforces.com/problemset/problem/567/E 2200 * Muchii critice, muchii pseudo-critice (combinate cu punți)
// https://codeforces.com/problemset/problem/1486/E 2200 Drum minim care implică două muchii adiacente
// https://codeforces.com/problemset/problem/715/B 2300 https://leetcode.cn/problems/modify-graph-edge-weights/
// https://codeforces.com/problemset/problem/786/B 2300 Construcție graf optimizată cu arbore de intervale
// - https://www.luogu.com.cn/problem/P5025 [SNOI2017] Bombă todo
// https://codeforces.com/problemset/problem/1693/C 2300 Transformare
// https://codeforces.com/problemset/problem/1442/C 2400 Drum minim pe graf pe straturi - compresie spațiu
// https://codeforces.com/problemset/problem/1473/E 2400 Drum minim pe graf pe straturi - transformare
// https://codeforces.com/problemset/problem/1715/E 2400 Optimizare pantă
// https://codeforces.com/problemset/problem/1753/D 2400 Modelare + transformare + drum minim multi-sursă
// https://atcoder.jp/contests/abc245/tasks/abc245_g 2270=CF2428
// https://codeforces.com/problemset/problem/1253/F 2500 Multi-sursă la sursă unică + transformare ingenioasă
// - Problemă similară https://codeforces.com/problemset/problem/196/E 2600 Portal
// https://codeforces.com/problemset/problem/1528/D 2500 Modelare [Problemă bună]
// https://codeforces.com/problemset/problem/1163/F 3000 todo Drum minim dinamic
// https://atcoder.jp/contests/arc064/tasks/arc064_c * Graf dens
// https://atcoder.jp/contests/abc237/tasks/abc237_e Transformare
// LC864 https://leetcode.cn/problems/shortest-path-to-get-all-keys/ 2259 Modelare
// https://www.luogu.com.cn/problem/P4644 Modelare
// https://www.luogu.com.cn/problem/P2446 [SDOI2010] Cucerirea Continentului
// https://www.luogu.com.cn/problem/P4042 [AHOI2014/JSOI2014] Jocul Cavalerului
// Probleme recomandate https://cp-algorithms.com/graph/dijkstra.html#toc-tgt-5
// todo Combinat cu algoritmul extins Euclid https://www.acwing.com/problem/content/3418/
// todo Combinat cu structură similară Union-Find https://ac.nowcoder.com/acm/problem/19789
// Arbore de drumuri minime
// - todo https://xyzl.blog.luogu.org/Shortest-Path-Tree-SPT
// - LC1786 https://leetcode.cn/problems/number-of-restricted-paths-from-first-to-last-node/ Sortare topologică pe arborele de drumuri minime
// - https://codeforces.com/contest/1076/problem/D 1800 Sortare topologică pe arborele de drumuri minime
func (*graph) dijkstraShortestPath(n, st int, edges [][]int) (dis []int) {
	type neighbor struct{ to, wt int }
	g := make([][]neighbor, n)
	for _, e := range edges {
		v, w, wt := e[0], e[1], e[2]
		g[v] = append(g[v], neighbor{w, wt})
		g[w] = append(g[w], neighbor{v, wt})
	}

	const inf int = 1e18
	dis = make([]int, n)
	for i := range dis {
		dis[i] = inf
	}
	dis[st] = 0            // dacă nu scriem această linie, dis[st] calculat va fi lungimea ciclului minim care conține st
	from := make([]int, n) // vezi mai jos "drumul de la st la end"
	for i := range from {
		from[i] = -1 // i
	}
	h := dijkstraHeap{{st, 0}}
	for len(h) > 0 {
		p := h.pop()
		v := p.v
		// În ciclul de mai jos, newD < dis[w] poate introduce același nod w de mai multe ori în heap
		// Adică, în heap pot exista mai multe instanțe ale aceluiași nod, și aceste instanțe au valori dis [diferite]
		// Când nodul este scos din heap a doua oară și ulterior, deoarece dis[v] a fost deja actualizat la drumul minim, vecinii săi au fost și ei actualizați, așa că sărim peste
		if p.dis > dis[v] {
			continue
		}
		// Al k-lea dis[v] care ajunge aici este al k-lea cel mai mic drum minim din toate dis
		// Folosește această idee pentru a rezolva https://ac.nowcoder.com/acm/contest/65157/C
		for _, e := range g[v] {
			w := e.to
			newD := p.dis + e.wt
			if newD < dis[w] {
				dis[w] = newD
				from[w] = v
				h.push(dijkstraPair{w, newD})
			}
		}
	}

	// Verifică dacă se poate ajunge la destinație
	//if dis[end] == inf { return -1 }

	// EXTRA: Orice drum de la st la end
	// Înregistrează indexul muchiei https://codeforces.com/problemset/problem/507/E
	getAnyPath := func(end int) (path []int) {
		for x := end; x != -1; x = from[x] {
			path = append(path, x)
		}
		slices.Reverse(path)
		return
	}
	_ = getAnyPath

	// EXTRA: Care muchii sunt pe drumul minim de la st la end?
	//
	// Prima metodă:
	// Plecând de la end, calculează un drum minim dist2, atunci muchiile care satisfac
	//     dis[v] + wt + dist2[w] == dis[end] || dis[w] + wt + dist2[v] == dis[end]
	// sunt pe drumul minim
	//
	// A doua metodă:
	// Plecând de la end cu DFS/BFS, muchiile care satisfac dis[v] + wt == dis[w] sunt pe drumul minim
	// Vezi detalii https://leetcode.cn/problems/find-edges-in-shortest-paths/solution/dijkstra-zui-duan-lu-dfsbfs-zhao-bian-py-yf48/
	{
		vis := make([]bool, len(g))
		var rdfs func(int)
		rdfs = func(w int) {
			vis[w] = true
			for _, e := range g[w] {
				v := e.to
				if dis[v]+e.wt != dis[w] {
					continue
				}
				// Marchează muchiile pe drumul minim (la construirea grafului stochează și indexul muchiei)
				//onPath[e.i] = true
				if !vis[v] {
					rdfs(v)
				}
			}
		}
		var end int
		rdfs(end)
	}

	// EXTRA: Construiește arbore orientat de drumuri minime (toate nodurile, cu excepția rădăcinii, au gradul de intrare 1)
	// https://atcoder.jp/contests/abc252/tasks/abc252_e
	{
		g2 := make([][]neighbor, n)
		vis := make([]bool, n)
		for v, es := range g {
			for _, e := range es {
				w := e.to
				if vis[w] { // există deja o muchie către w. Dacă eliminăm această verificare, construim un DAG
					continue
				}
				if dis[v]+e.wt == dis[w] {
					g2[v] = append(g2[v], e)
					vis[w] = true
				}
			}
		}
	}

	// EXTRA: Rulează sortare topologică pe DAG-ul drumului minim (de exemplu numărare drumuri minime)
	// LC1976 https://leetcode.cn/problems/number-of-ways-to-arrive-at-destination/
	// Număr de drumuri minime https://www.luogu.com.cn/problem/P1144 https://www.luogu.com.cn/problem/P1608
	// De asemenea, tranziția poate fi scrisă în codul pentru calcularea drumului minim, vezi https://www.luogu.com.cn/record/56683589
	// Situație de urgență https://www.acwing.com/problem/content/1477/
	// Toate drumurile duc la Roma https://www.acwing.com/problem/content/1579/
	{
		deg := make([]int, n)
		for v, es := range g {
			for _, e := range es {
				if dis[v]+e.wt == dis[e.to] {
					deg[e.to]++
				}
			}
		}

		f := make([]int, n)
		f[st] = 0 //
		q := []int{st}
		for len(q) > 0 {
			v := q[0]
			q = q[1:]
			for _, e := range g[v] {
				if w := e.to; dis[v]+e.wt == dis[w] {
					// do f[v] -> f[w] ...

					if deg[w]--; deg[w] == 0 {
						q = append(q, w)
					}
				}
			}
		}
	}

	// EXTRA: Al doilea drum cel mai scurt - Varianta 1
	// Problemă șablon https://www.luogu.com.cn/problem/P2865
	// LC2045 https://leetcode.cn/problems/second-minimum-time-to-reach-destination/ 2202
	// Numărare al doilea drum cel mai scurt https://codeforces.com/contest/1650/problem/G http://poj.org/problem?id=3463 https://www.acwing.com/problem/content/385/
	// Număr de drumuri cu lungime maximă (lungimea drumului minim + K) [NOIP2017 Nivel Avansat] Plimbare în parc https://www.luogu.com.cn/problem/P3953
	{
		const inf int = 1e18
		dist := make([]int, n)
		for i := range dist {
			dist[i] = inf
		}
		dist[st] = 0
		dist2 := make([]int, n)
		for i := range dist2 {
			dist2[i] = inf
		}
		h := dijkstraHeap{{st, 0}}
		for len(h) > 0 {
			p := h.pop()
			v, d := p.v, p.dis
			if d > dist2[v] { // atenție este dist2
				continue
			}
			for _, e := range g[v] {
				w := e.to
				newD := d + e.wt
				if newD < dist[w] {
					dist2[w] = dist[w]
					dist[w] = newD
					h.push(dijkstraPair{w, newD})
				} else if dis[w] < newD && newD < dist2[w] { // pentru al doilea drum strict cel mai scurt trebuie scris dis[w] < newD
					dist2[w] = newD
					h.push(dijkstraPair{w, newD})
				}
			}
		}
	}

	// EXTRA: Al doilea drum cel mai scurt - Varianta 2
	// O altă metodă pentru al doilea drum cel mai scurt, cu aplicabilitate mai largă
	// https://atcoder.jp/contests/abc245/tasks/abc245_g 2270=CF2428
	{
		const inf int = 1e18
		type pair struct{ d, d2 int }
		dis := make([]pair, n)
		for i := range dis {
			dis[i].d = inf
			dis[i].d2 = inf
		}
		h := dijkstraHeap{{st, 0}}
		for len(h) > 0 {
			p := h.pop()
			v, d := p.v, p.dis
			if dis[v].d == inf {
				dis[v].d = d
			} else if dis[v].d2 == inf && d > dis[v].d { // dacă nu se cere strict al doilea drum cel mai scurt, poate fi eliminat d > dis[v].d
				dis[v].d2 = d
			} else {
				continue
			}
			for _, e := range g[v] {
				h.push(dijkstraPair{e.to, d + e.wt})
			}
		}
	}

	return
}

// O altă variantă Dijkstra
// Potrivită pentru grafuri dense O(n^2)
// LC2662 https://leetcode.cn/problems/minimum-cost-of-a-path-with-special-roads/ 2154
// Modelare https://codeforces.com/contest/1528/problem/D
func (*graph) dijkstraShortestPath2(g [][]int, st int) []int {
	n := len(g)
	const inf int = 1e18
	dis := make([]int, n+1) // dis[n] folosit ca santinelă
	for i := range dis {
		dis[i] = inf
	}
	dis[st] = 0
	vis := make([]bool, n)
	for {
		v := n
		for w, b := range vis {
			if !b && dis[w] < dis[v] {
				v = w
			}
		}
		if dis[v] == inf {
			return dis
		}
		vis[v] = true
		for w, wt := range g[v] {
			dis[w] = min(dis[w], dis[v]+wt)
		}
	}
}

// Drum minim 0-1 / BFS 0-1
// https://oi-wiki.org/graph/bfs/#%E5%8F%8C%E7%AB%AF%E9%98%9F%E5%88%97-bfs
// https://codeforces.com/blog/entry/22276
// EXTRA: Drum minim 1-2 https://codeforces.com/blog/entry/90917
// - https://en.wikipedia.org/wiki/Dijkstra%27s_algorithm#Specialized_variants
// - Algoritmul Dial https://chatgpt.com/c/6829c9b6-e418-8011-8fc6-4f3b633ee6f1
//
// https://codeforces.com/problemset/problem/173/B 1800
// https://codeforces.com/problemset/problem/1063/B 1800
// https://codeforces.com/problemset/problem/1941/G 2000 de asemenea poate BFS (necesită mod adecvat de construire a grafului)
// https://codeforces.com/problemset/problem/877/D 2100 de asemenea poate BFS
// https://codeforces.com/problemset/problem/590/C 2200 graf pe grilă
// https://codeforces.com/problemset/problem/821/D 2200 tehnici de construire graf
// https://codeforces.com/problemset/problem/1340/C 2400 tehnici de construire graf
// https://codeforces.com/problemset/problem/1442/C 2400
// https://codeforces.com/problemset/problem/1749/E 2400 tehnici de construire graf
// https://codeforces.com/problemset/problem/346/D 2600 combinat cu sortare topologică
// Tehnici de construire graf https://www.lanqiao.cn/problems/6281/learning/?contest_id=146
// Unde este 1 https://atcoder.jp/contests/abc213/tasks/abc213_e
//         https://atcoder.jp/contests/abc176/tasks/abc176_d
func (*graph) bfs01(g [][]struct{ to, wt int }, st int) []int {
	const inf int = 1e18
	dis := make([]int, len(g))
	for i := range dis {
		dis[i] = inf
	}
	dis[st] = 0
	type vd struct{ v, d int }
	ql, qr := []vd{{st, dis[st]}}, []vd{}
	for len(ql) > 0 || len(qr) > 0 {
		var p vd
		if len(ql) > 0 {
			ql, p = ql[:len(ql)-1], ql[len(ql)-1]
		} else {
			p, qr = qr[0], qr[1:]
		}
		v := p.v
		if p.d > dis[v] {
			continue
		}
		for _, e := range g[v] {
			w, wt := e.to, e.wt
			newD := p.d + wt
			if newD < dis[w] {
				dis[w] = newD
				if wt == 0 {
					ql = append(ql, vd{w, newD})
				} else {
					qr = append(qr, vd{w, newD})
				}
			}
		}
	}
	return dis
}

// Drum minim de la o singură sursă SPFA O(nm) - Bellman-Ford optimizat cu coadă
// Pentru construirea unui graf (pe grilă) care să facă SPFA (sau varianta cu coadă pură) să ruleze în cazul cel mai rău, vezi GraphHackSPFA în main/testutil/rand.go
// Vizualizare https://visualgo.net/zh/sssp
// https://oi-wiki.org/graph/shortest-path/#bellman-ford
// https://cp-algorithms.com/graph/bellman_ford.html
// https://en.wikipedia.org/wiki/Bellman%E2%80%93Ford_algorithm
//
// Problemă șablon https://www.luogu.com.cn/problem/P3385
// Folosește ideea Bellman-Ford
// - LC787 https://leetcode.cn/problems/cheapest-flights-within-k-stops/
// - LC1928 https://leetcode.cn/problems/minimum-cost-to-reach-destination-in-time/
// Drum minim cu greutăți de muchii crescătoare http://acm.hdu.edu.cn/showproblem.php?pid=4479
//
// EXTRA: Sistem de constrângeri diferențiale
// Dacă există Xi-Xj<=Ck, conectează o muchie orientată j->i cu greutatea Ck. Astfel calcularea drumului minim garantează Xi-Xj<=Ck
// Apoi adaugă un nod 0, conectează muchii orientate cu greutatea 0 către toate celelalte noduri, reprezentând Xi-X0<=0
// Astfel, când nu există ciclu negativ, se obține o soluție cu numere non-pozitive (găsește mai întâi o soluție, apoi adaugă Δ la toate)
// Problemă șablon https://www.luogu.com.cn/problem/P4878
// Al i-lea interval trebuie să selecteze cel puțin limit[i] LC2589 https://leetcode.cn/problems/minimum-time-to-complete-all-tasks/
// - [Explicație gândire] O(nlogn) Greedy + Căutare binară pe stivă monotonă https://leetcode.cn/problems/minimum-time-to-complete-all-tasks/solution/tan-xin-pythonjavacgo-by-endlesscheng-w3k3/
// - Versiune avansată LCP32 https://leetcode.cn/problems/t3fKg1/
// - https://www.luogu.com.cn/problem/P1250
// - https://www.luogu.com.cn/problem/SP116
// - http://poj.org/problem?id=1201
// - todo Afișare soluție https://atcoder.jp/contests/abc216/tasks/abc216_g
func (*graph) spfaShortestPath(n, st int, edges [][]int) (dis []int) { // returnează nil când există ciclu negativ
	type neighbor struct{ to, wt int }
	g := make([][]neighbor, n)
	for _, e := range edges {
		v, w, wt := e[0], e[1], e[2]
		g[v] = append(g[v], neighbor{w, wt})
		g[w] = append(g[w], neighbor{v, wt})
	}

	const inf int = 1e18 // 1e9+1
	dis = make([]int, n)
	for i := range dis {
		dis[i] = inf
	}
	dis[st] = 0
	q := []int{st}
	inQ := make([]bool, n)
	inQ[st] = true
	relaxedCnt := make([]int, n) // pentru detectarea ciclului negativ
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		inQ[v] = false
		for _, e := range g[v] {
			w := e.to
			newD := dis[v] + e.wt
			if newD < dis[w] {
				dis[w] = newD
				relaxedCnt[w] = relaxedCnt[v] + 1
				// A fost găsit un ciclu negativ accesibil din st
				if relaxedCnt[w] >= n {
					return nil
				}
				if !inQ[w] {
					inQ[w] = true
					q = append(q, w)
				}
			}
		}
	}
	// Notă: După terminarea ciclului, toate inQ[i] sunt false

	// EXTRA: Dacă scopul este doar găsirea ciclului negativ, inițial introducem toate nodurile în coadă
	// Atenție: nu putem pleca doar dintr-un singur nod pentru a găsi ciclul negativ, deoarece acel nod ar putea să nu poată ajunge la ciclul negativ
	// https://www.luogu.com.cn/problem/P2868

	// EXTRA: Afișare ciclu negativ
	// https://cp-algorithms.com/graph/finding-negative-cycle-in-graph.html
	// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/BellmanFordSP.java.html

	return
}

// Drum minim între oricare două noduri Floyd-Warshall O(n^3) - Esența este calcularea Min-plus matrix multiplication
// [Diagramă] Te învăț să inventezi algoritmul Floyd! https://leetcode.cn/problems/find-the-city-with-the-smallest-number-of-neighbors-at-a-threshold-distance/solution/dai-ni-fa-ming-floyd-suan-fa-cong-ji-yi-m8s51/
// https://en.wikipedia.org/wiki/Floyd%E2%80%93Warshall_algorithm
// https://en.wikipedia.org/wiki/Min-plus_matrix_multiplication
// https://cp-algorithms.com/graph/all-pair-shortest-path-floyd-warshall.html#toc-tgt-5
//
// Solving the all pairs shortest path problem after minor update of a large dense graph
// https://arxiv.org/abs/2412.15122
//
// Problemă șablon https://www.luogu.com.cn/problem/B3647
// Închidere tranzitivă https://www.luogu.com.cn/problem/B3611
// https://atcoder.jp/contests/abc286/tasks/abc286_e 1128=CF1564 Menține proprietate adițională - Greutate nod în greutate muchie / Consideră doar greutatea nodului de start
// https://codeforces.com/problemset/problem/295/B 1700 Adăugare dinamică noduri
// https://codeforces.com/problemset/problem/1204/C 1700
// https://codeforces.com/problemset/problem/33/B 1800
// https://codeforces.com/problemset/problem/25/C 1900 Adăugare dinamică muchii
// https://codeforces.com/problemset/problem/691/E 1900 Închidere tranzitivă + Ridicare la putere matriceală rapidă
// https://codeforces.com/problemset/problem/416/E 2500 Muchii pe drumul minim
// https://codeforces.com/problemset/problem/2057/E2 2500 Adăugare dinamică muchii wt = 0
// https://atcoder.jp/contests/abc143/tasks/abc143_e Număr minim de realimentări - Rulează Floyd de două ori
// LC2977 https://leetcode.cn/problems/minimum-cost-to-convert-string-ii/ DP
// https://atcoder.jp/contests/abc243/tasks/abc243_e Găsește muchii care nu afectează drumul minim
// https://atcoder.jp/contests/abc074/tasks/arc083_b [Problemă inversă] Reconstituie matricea g inițială din matricea dis 
// https://www.luogu.com.cn/problem/P1613
// https://codeforces.com/gym/105139/problem/L Folosește drumuri minime pentru a simplifica analiza cazurilor
// Închidere tranzitivă UVa247 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=4&page=show_problem&problem=183
// Notă: La calcularea închiderii tranzitive, dacă i-k nu sunt conectate, bucla interioară nu trebuie rulată
// Calea cu greutatea maximă minimă între oricare două puncte UVa10048 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=12&page=show_problem&problem=989
func (*graph) floydShortestPath(n int, edges [][]int) [][]int {
	// f[k][i][j] reprezintă lungimea drumului minim de la i la j „trecând prin noduri intermediare cu numărul cel mult k", prima dimensiune poate fi comprimată
	// De ce se poate elimina prima dimensiune? f[i][k] și f[k][j] nu vor fi suprascrise?
	// Vezi Introduction to Algorithms ediția a treia, exercițiul 25.2-4 (există rezolvări online)

	// Inițializare, asigură f[i][i] = 0
	// Notă: Dacă nu există cerința de adăugare dinamică de muchii, nu contează dacă f[i][i] este inițializat la 0
	// Dar trebuie să ai grijă dacă există logică în cod care verifică valoarea f[i][i]
	// Truc: După calcularea f[i][j] cu Floyd, dacă trebuie să verifici toate f[i][j], poți folosi proprietatea f[i][j] = f[j][i], verificând doar cazurile j < i, reducând astfel cantitatea de calcule la jumătate

	const inf = math.MaxInt / 2
	f := make([][]int, n)
	for i := range f {
		f[i] = make([]int, n)
		for j := range f[i] {
			f[i][j] = inf
		}
		f[0][0] = 0
	}
	for _, e := range edges {
		v, w, wt := e[0], e[1], e[2]
		f[v][w] = min(f[v][w], wt)
		f[w][v] = min(f[w][v], wt)
	}

	for mid := range f {
		for i := range f {
			if f[i][mid] == inf { // Optimizare pentru grafuri rare
				continue
			}
			for j := range f {
				f[i][j] = min(f[i][j], f[i][mid]+f[mid][j])
			}
		}
	}

	// Dacă după terminarea calculului există f[i][i] < 0, înseamnă că există ciclu negativ

	// Adăugare dinamică de muchii
	// https://codeforces.com/problemset/problem/25/C 1900
	// https://codeforces.com/problemset/problem/2057/E2 2500 wt = 0
	// https://atcoder.jp/contests/abc375/tasks/abc375_f
	// https://atcoder.jp/contests/abc416/tasks/abc416_e
	// LC2642 https://leetcode.cn/problems/design-graph-with-shortest-path-calculator/
	// LC2959 https://leetcode.cn/problems/number-of-possible-sets-of-closing-branches/ Combinat cu DP cu compresie pe biți
	for i := range f {
		// Atenție când from=i sau to=j, f[i][from] și f[to][j] de mai jos au nevoie de valori ca f[i][i]
		// Deci inițializare cu 0 pentru ușurință în calcul
		f[i][i] = 0
	}
	addEdge := func(from, to, wt int) {
		// Nu poate face niciun drum minim mai scurt
		if wt >= f[from][to] {
			return
		}
		for i := range f {
			for j := range f {
				f[i][j] = min(f[i][j], f[i][from]+wt+f[to][j])                         // pentru graf orientat folosește această linie
				f[i][j] = min(f[i][j], f[i][from]+wt+f[to][j], f[i][to]+wt+f[from][j]) // pentru graf neorientat folosește această linie
			}
		}
	}
	_ = addEdge

	return f
}

// Floyd cu compresie pe biți
// Complexitate temporală O(n^3/w), w=bits.UintSize，în general este 64
// LC2101 https://leetcode.cn/problems/detonate-the-maximum-bombs/ 1880
// https://atcoder.jp/contests/abc287/tasks/abc287_h
func (*graph) floydBitset(n int, edges [][]int) []int {
	f := make([]Bitset, n) // f[i] reprezintă mulțimea de noduri accesibile pornind de la i
	for i := range f {
		f[i] = NewBitset(n)
		f[i].Set(i) // i poate ajunge la el însuși
	}
	for _, e := range edges {
		v, w := e[0], e[1] // muchie orientată v->w
		f[v].Set(w)
	}
	for k := range f {
		for i := range f {
			if f[i].Has(k) { // i poate ajunge la k
				f[i].Or(f[k]) // nodurile la care k poate ajunge, i poate ajunge de asemenea           i->j acum poate i->k->j
			}
		}
	}
	reach := make([]int, n) // reach[i] reprezintă numărul de noduri accesibile pornind de la i（atenție la enunț, în general trebuie să include pe sine）
	for i, s := range f {
		reach[i] = s.OnesCount()
	}
	return reach
}

// Floyd pe submulțimi
// LC2959 https://leetcode.cn/problems/number-of-possible-sets-of-closing-branches/
func (*graph) floydSubset(n int, edges [][]int) {
	g := make([][]int, n)
	for i := range g {
		g[i] = make([]int, n)
		for j := range g[i] {
			g[i][j] = math.MaxInt / 2
		}
	}
	for _, e := range edges {
		x, y, wt := e[0], e[1], e[2]
		g[x][y] = min(g[x][y], wt)
		g[y][x] = min(g[y][x], wt)
	}

	f := make([][][]int, 1<<n)
	for i := range f {
		f[i] = make([][]int, n)
		for j := range f[i] {
			f[i][j] = make([]int, n)
			for k := range f[i][j] {
				f[i][j][k] = math.MaxInt / 2
			}
		}
	}

	f[0] = g
	// check f[0][i][j] ...

	for s := uint(1); s < 1<<n; s++ {
		k := bits.TrailingZeros(s) // Nod intermediar (alege orice element din s)
		t := s ^ 1<<k
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				f[s][i][j] = min(f[t][i][j], f[t][i][k]+f[t][k][j])
				if j < i {
					// Deoarece f[s][i][j] = f[s][j][i], trebuie să verificăm doar jumătate
					// verifică f[s][i][j] ...
				}
			}
		}
	}
}

// Ciclu minim
//
// Vezi și Dijkstra cu ștergere muchie：
//（graf neorientat）Pentru fiecare muchie v-w, calculează drumul minim de la v la w fără a trece prin muchia v-w, apoi adaugă greutatea muchiei v-w
//（graf orientat）v->w，calculează drumul minim de la w la v, apoi adaugă greutatea muchiei v->w
//
// Primește matrice de adiacență weights
// weights[v][w] == inf înseamnă că nu există muchie v-w
// https://oi-wiki.org/graph/min-circle/#floyd
// NOTE: Pentru grafuri neponderate vezi shortestCycleBFS
func (*graph) shortestCycleFloydWarshall(weights [][]int) int {
	const inf int = 1e18
	n := len(weights)
	dist := make([][]int, n)
	for i := range dist {
		dist[i] = slices.Clone(weights[i])
	}
	ans := inf
	for k := range dist {
		for i := range k {
			for j := range i {
				ans = min(ans, dist[i][j]+weights[i][k]+weights[k][j])
			}
		}
		for i := range dist {
			for j := range dist {
				dist[i][j] = min(dist[i][j], dist[i][k]+dist[k][j])
			}
		}
	}
	return ans
}

// Drum minim între oricare două puncte Johnson O(nmlogm)
// Dacă există ciclu negativ returnează nil
// https://en.wikipedia.org/wiki/Johnson%27s_algorithm
// https://oi-wiki.org/graph/shortest-path/#johnson
// Problemă șablon https://www.luogu.com.cn/problem/P5905
func (G *graph) shortestPathJohnson(n int, edges [][]int) [][]int {
	const inf int = 1e18
	type neighbor struct{ to, wt int }
	g := make([][]neighbor, n+1)
	for _, e := range edges {
		v, w, wt := e[0], e[1], e[2] // numerotarea nodurilor în input începe de la 1
		g[v] = append(g[v], neighbor{w, wt})
		g[w] = append(g[w], neighbor{v, wt})
	}

	// Creează nod virtual 0 și conectează-l cu toate celelalte noduri cu muchii de greutate 0
	const src = 0
	for v := 1; v <= n; v++ {
		g[src] = append(g[src], neighbor{v, 0})
		g[v] = append(g[v], neighbor{src, 0})
	}

	// Rulează SPFA（omite construcția grafului, atenție numărul de noduri este n+1）
	h := G.spfaShortestPath(n+1, 0, edges)
	if h == nil {
		return nil
	}

	// Calculează noile greutăți ale muchiilor
	for v := 1; v <= n; v++ {
		for i, e := range g[v] {
			g[v][i].wt += h[v] - h[e.to]
		}
	}

	// Rulează Dijkstra cu fiecare nod ca sursă（omite construcția grafului, atenție numărul de noduri este n+1）
	dist := make([][]int, n+1)
	for st := 1; st <= n; st++ {
		dist[st] = G.dijkstraShortestPath(n+1, st, edges)
		for end, d := range dist[st] {
			if d < inf {
				dist[st][end] -= h[st] - h[end]
			}
		}
	}
	return dist
}

// EXTRA: Drum minim cu congruență
// Returnează numărul de valori b pentru care ∑a[i]*x[i] = b are soluție cu numere nenegative, unde 0<=b<=limit
// a[i] >= 0
// https://oi-wiki.org/graph/mod-shortest-path/
// Mașină de sărit https://www.luogu.com.cn/problem/P3403
// https://www.luogu.com.cn/problem/P2371
// https://codeforces.com/problemset/problem/986/F
func (*graph) shortestPathMod(a []int, limit int) (ans int) {
	slices.Sort(a) // Optimizare constantă
	dis := make([]int, a[0])
	for i := range dis {
		dis[i] = math.MaxInt
	}
	dis[0] = 0
	h := dijkstraHeap{{}}
	for len(h) > 0 {
		top := h.pop()
		v := top.v
		if top.dis > dis[v] {
			continue
		}
		for _, ai := range a[1:] {
			w := (v + ai) % a[0]
			if newD := dis[v] + ai; newD < dis[w] {
				dis[w] = newD
				h.push(dijkstraPair{w, newD})
			}
		}
	}
	// dis[i] reprezintă cel mai mic număr care poate fi obținut prin adunarea numerelor altele decât a[0], și satisface dis[i] ≡ i (mod a[0])
	// Dacă dis[i] != inf înseamnă că se poate obține dis[i] + k*a[0]
	// Dacă dis[target%a[0]] <= target înseamnă că se poate obține target
	for _, d := range dis {
		if d <= limit {
			ans += (limit-d)/a[0] + 1
		}
	}
	return
}

// Al k-lea drum cel mai scurt
// Algoritm A*   astar
// Optimizare cu heap persistentă și unificabilă
// https://en.wikipedia.org/wiki/K_shortest_path_routing
// https://www.youtube.com/watch?v=CgW0HPHqFE8
// todo https://oi-wiki.org/graph/kth-path/
// todo Problemă șablon https://www.luogu.com.cn/problem/P2483

// Arbore Steiner Minim (minimum Steiner tree problem)
// Input：Un graf neorientat ponderat, k noduri cheie
// Returnează：Costul minim pentru a conecta k noduri cheie
// https://en.wikipedia.org/wiki/Steiner_tree_problem
// https://oi-wiki.org/graph/steiner-tree/
// Problemă șablon https://www.luogu.com.cn/problem/P6192
// https://codeforces.com/problemset/problem/152/E 2500 Afișare soluție
// - https://www.luogu.com.cn/problem/P4294 WC08 Plan de vizitare
func (*graph) minimumSteinerTree(n int, edges [][]int, points []int) int {
	type nb struct{ to, wt int }
	g := make([][]nb, n)
	for _, e := range edges {
		v, w, wt := e[0], e[1], e[2]
		g[v] = append(g[v], nb{w, wt})
		g[w] = append(g[w], nb{v, wt})
	}

	const inf int = 1e9
	k := len(points)
	f := make([][]int, 1<<k)
	for i := range f {
		f[i] = make([]int, n)
		for j := range f[i] {
			f[i][j] = inf
		}
	}
	for i, v := range points {
		f[1<<i][v] = 0
	}

	inQ := make([]bool, n)
	for s := 1; s < len(f); s++ {
		fs := f[s]
		for sub := s & (s - 1); sub > s^sub; sub = (sub - 1) & s {
			for i := 0; i < n; i++ {
				fs[i] = min(fs[i], f[sub][i]+f[s^sub][i]) // Îmbină drumurile minime
			}
		}
		// SPFA
		q := []int{}
		for i, fv := range fs {
			if fv < inf {
				q = append(q, i)
				inQ[i] = true
			}
		}
		for len(q) > 0 {
			v := q[0]
			q = q[1:]
			inQ[v] = false
			for _, e := range g[v] {
				w := e.to
				if newD := fs[v] + e.wt; newD < fs[w] {
					fs[w] = newD
					if !inQ[w] {
						inQ[w] = true
						q = append(q, w)
					}
				}
			}
		}
	}
	ans := slices.Min(f[len(f)-1])
	return ans
}

// Arbore Minim de Acoperire MST Kruskal
// Potrivit pentru grafuri rare O(mlogm)，sau când muchiile sunt deja sortate după greutate
// Proprietăți：
// - Pentru MST diferite, numărul de muchii cu aceeași greutate este același（aplicație vezi mai jos la numărarea arborilor minimi de acoperire）
// - Pentru orice schemă corectă de adăugare muchii, după adăugarea muchiilor cu greutate mai mică decât o anumită valoare, conectivitatea grafului este aceeași
// - Pentru calea între oricare două puncte, MST realizează minimizarea greutății maxime a muchiei（prin demonstrație prin reducere la absurd）
// https://oi-wiki.org/graph/mst/#kruskal
// https://cp-algorithms.com/graph/mst_kruskal.html
// Suma greutăților MST pentru graf complet aleator cu greutăți muchii în [0,1] este ζ(3) = 1.202…
// - https://en.wikipedia.org/wiki/Random_minimum_spanning_tree
// - https://www.sciencedirect.com/science/article/pii/0166218X85900587
//
// TIPS: Pentru probleme care combină greutăți de noduri și muchii, se poate crea un nod sursă super, conectând fiecare nod i cu nodul sursă super, greutatea muchiei fiind greutatea nodului i. Astfel se convertește în problemă MST.
// LC1168 https://leetcode.cn/problems/optimize-water-distribution-in-a-village/
//
// Menținere MST cu inserții online de muchii - fără LCT
// https://codeforces.com/blog/entry/130107
//
// Problemă șablon https://www.luogu.com.cn/problem/P3366
//       https://codeforces.com/edu/course/2/lesson/7/2/practice/contest/289391/problem/E
//       https://atcoder.jp/contests/abc218/tasks/abc218_e
// https://www.luogu.com.cn/problem/P1547 Muchia cea mai lungă din MST: lungimea ultimei muchii adăugate în MST în Kruskal
// https://codeforces.com/problemset/problem/1468/J 1800 Analiză pe cazuri
// https://codeforces.com/problemset/problem/1095/F 1900 MST mixt cu greutăți muchii a[i]+a[j]
// - Pentru graf complet găsește cel mai mic a[i] și conectează-l cu restul nodurilor
// https://codeforces.com/problemset/problem/1857/G 2000
// - https://ac.nowcoder.com/acm/contest/1056/A
// https://codeforces.com/problemset/problem/1108/F 2100 Unicitatea MST
// https://codeforces.com/problemset/problem/733/F 2200 Combinat cu LCA
// https://codeforces.com/problemset/problem/2118/D2 2200
// https://codeforces.com/problemset/problem/891/C 2300 Determină dacă muchiile date sunt toate într-un singur MST
// https://codeforces.com/problemset/problem/160/D 2300 Muchii critice, muchii pseudo-critice (combinat cu muchii de tăiere)
// - LC1489 https://leetcode.cn/problems/find-critical-and-pseudo-critical-edges-in-minimum-spanning-tree/
// https://codeforces.com/problemset/problem/632/F 2400
// https://codeforces.com/problemset/problem/1408/E 2400 Graf bipartit fără cicluri
// https://codeforces.com/problemset/problem/1633/E 2400 MST cu valoare absolută
// https://codeforces.com/problemset/problem/1707/C 2400 Combinat cu arbore de căutare DFS
// https://codeforces.com/problemset/problem/875/F 2500 Arbore cu ciclu de bază
// https://codeforces.com/problemset/problem/1120/D 2500
// https://codeforces.com/problemset/problem/196/E 2600 Portal
// https://codeforces.com/problemset/problem/1981/E 2600
// https://codeforces.com/problemset/problem/827/D 2700 Pentru fiecare muchie din graf, care este greutatea maximă pentru care muchia rămâne în toate MST-urile
// https://codeforces.com/problemset/problem/1149/D 3000 Proprietăți MST pentru graf cu doar două tipuri de greutăți + drumul minim dintr-o singură sursă în toate MST-urile
// https://atcoder.jp/contests/abc210/tasks/abc210_e Necesită cunoștințe de teoria numerelor
// https://atcoder.jp/contests/abc270/tasks/abc270_f Enumerare
// https://atcoder.jp/contests/abc282/tasks/abc282_e Fără ciclu înseamnă arbore parțial
// https://atcoder.jp/contests/abc355/tasks/abc355_f
// https://atcoder.jp/contests/arc076/tasks/arc076_b 1615=CF1932 Necesită puțină atenție
// - https://www.luogu.com.cn/problem/P8074
// https://atcoder.jp/contests/typical90/tasks/typical90_ai MST subarbore trebuie să conțină puncte speciale
// https://leetcode.cn/problems/checking-existence-of-edge-length-limited-paths/ EXTRA: Combinat cu descompunere Heavy-Light poate interoga online greutatea maximă minimă pe calea între două puncte
// https://www.luogu.com.cn/problem/P10949
func (*graph) mstKruskal(n int, edges [][]int) int {
	// Dacă intervalul greutăților muchiilor este mic, se poate folosi și sortare cu găleți
	slices.SortFunc(edges, func(a, b []int) int { return a[2] - b[2] })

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

	sum := 0
	cntE := 0
	for _, e := range edges {
		v, w, wt := e[0], e[1], e[2]
		//v, w, wt := e.v, e.w, e.wt
		fv, fw := find(v), find(w)
		if fv != fw {
			fa[fv] = fw
			sum += wt
			cntE++ // Folosit pentru a verifica dacă graful este conex, sum calculat este lipsit de sens dacă graful nu este conex
		}
	}

	// Graful nu este conex
	if cntE < n-1 {
		return -1
	}
	return sum
}

// Arbore Parțial de Cost Minim MST Prim
// Potrivit pentru grafuri dense O(n^2), primește matrice de adiacență dis
// dis[v][w] == inf înseamnă că nu există muchie v-w
// Unele probleme necesită calcularea MST pe componente conexe, în acest caz este necesar root
// Vizualizare https://visualgo.net/zh/mst
// https://oi-wiki.org/graph/mst/#prim
// Problemă șablon https://www.luogu.com.cn/problem/P1546
// LC1584 https://leetcode.cn/problems/min-cost-to-connect-all-points/
// https://codeforces.com/problemset/problem/1245/D 1900 Super sursă, afișare soluție
// https://codeforces.com/contest/1508/problem/C
// https://codeforces.com/problemset/problem/632/F
// todo https://codeforces.com/problemset/problem/959/E
func (*graph) mstPrim(dis [][]int, root int) (mstSum int, edges [][2]int) {
	edges = make([][2]int, 0, len(dis)-1)

	// Atenție: dis trebuie să asigure dis[i][i] = inf, pentru a evita impactul buclelor

	const inf int = 2e9
	// minD[i].d reprezintă distanța minimă de la MST curent la nodul i, muchia corespunzătoare este minD[i].v-i
	minD := make([]struct{ v, d int }, len(dis))
	for i := range minD {
		minD[i].d = inf
	}
	minD[root].d = 0
	inMST := make([]bool, len(dis)) // Inițial toate nodurile nu sunt în MST
	for {
		// Conform teoremei tăieturii, calculează distanța minimă de la nodurile care nu sunt în MST curent la MST curent, adică minD[v].d
		v := -1
		for w, in := range inMST {
			if !in && (v < 0 || minD[w].d < minD[v].d) {
				v = w
			}
		}
		if v < 0 { // MST calculat
			return
		}

		// Adaugă în MST
		inMST[v] = true
		mstSum += minD[v].d
		if v != root {
			edges = append(edges, [2]int{minD[v].v, v})
		}

		// Actualizează minD
		for w, d := range dis[v] {
			// Notă: Dacă minD nu are alte utilizări după terminarea mstPrim, verificarea !inMST[w] poate fi eliminată
			if !inMST[w] && d < minD[w].d {
				minD[w].d = d
				minD[w].v = v
			}
		}
	}
}

// Algoritmul Prim pentru mai multe componente conexe
// Returnează suma greutăților MST pentru fiecare componentă conexă mstSum, și muchiile fiecărui MST edges
// Atenție: dis trebuie să asigure dis[i][i] = inf, pentru a evita impactul buclelor
func (*graph) mstPrimMultiComp(dis [][]int) (totalMST int, mstSum []int, edges [][][2]int) {
	const inf int = 2e9

	nodes := []int{}
	vis := make([]bool, len(dis))
	var dfs func(int)
	dfs = func(v int) {
		vis[v] = true
		nodes = append(nodes, v)
		for w, d := range dis[v] {
			if d < inf && !vis[w] {
				dfs(w)
			}
		}
	}

	// minD[i].d reprezintă distanța minimă de la MST curent la nodul i, muchia corespunzătoare este minD[i].v-i
	minD := make([]struct{ v, d int }, len(dis))
	for i := range minD {
		minD[i].d = inf
	}
	inMST := make([]bool, len(dis)) // Inițial toate nodurile nu sunt în MST
	for root, b := range vis {
		if b {
			continue
		}
		nodes = []int{}
		dfs(root)

		sum := 0
		es := [][2]int{}
		minD[root].d = 0
		for {
			// Conform teoremei tăieturii, calculează distanța minimă de la nodurile care nu sunt în MST curent la MST curent, adică minD[v].d
			v := -1
			for _, w := range nodes {
				if !inMST[w] && (v < 0 || minD[w].d < minD[v].d) {
					v = w
				}
			}
			if v < 0 { // MST calculat
				break
			}

			// Adaugă în MST
			inMST[v] = true
			sum += minD[v].d
			if v != root {
				es = append(es, [2]int{minD[v].v, v})
			}

			// Actualizează minD
			for _, w := range nodes {
				if !inMST[w] && dis[v][w] < minD[w].d {
					minD[w].d = dis[v][w]
					minD[w].v = v
				}
			}
		}
		totalMST += sum
		mstSum = append(mstSum, sum)
		edges = append(edges, es)
	}
	return
}

// Algoritmul Borůvka
// Pentru calcularea pădurii parțiale de cost minim a unui graf neorientat cu greutăți de muchii distincte
// Vezi xorMST în trie01.go
// https://en.wikipedia.org/wiki/Bor%C5%AFvka%27s_algorithm
// https://oi-wiki.org/graph/mst/#boruvka
// https://www.geeksforgeeks.org/boruvkas-algorithm-greedy-algo-9/
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/BoruvkaMST.java.html
// https://codeforces.com/problemset/problem/888/G
// todo https://codeforces.com/problemset/problem/1550/F https://www.luogu.com.cn/blog/ETHANK/boruvka-xiao-ji

// Arbore Parțial de Cost Minim cu Restricție de Grad pe Nod Singular O(n^2)
// Gradul nodului root nu depășește lim
// Nu depășește http://poj.org/problem?id=1639 https://codeforces.com/gym/100227 A https://www.acwing.com/problem/content/349/
// todo EXTRA: Cazul exact (necesită căutare binară WQS) https://codeforces.com/problemset/problem/125/E
func (*graph) limitDegreeMST(dis [][]int, root, lim int) int {
	const inf int = 2e9

	n := len(dis)
	mstSum := 0
	rootDeg := 0
	mst := make([][]int, n)
	for i := range mst {
		mst[i] = make([]int, n)
		for j := range mst[i] {
			mst[i][j] = inf
		}
	}

	inComp := make([]bool, n)
	inComp[root] = true // Mai jos calculează toate componentele conexe după eliminarea root
	minD := make([]struct{ v, d int }, n)
	for i := range minD {
		minD[i].d = inf
	}
	inMST := make([]bool, n)
	for st, inC := range inComp {
		if !inC {
			comp := []int{}
			var dfs func(int)
			dfs = func(v int) {
				comp = append(comp, v)
				inComp[v] = true
				for w, d := range dis[v] {
					if d < inf && !inComp[w] {
						dfs(w)
					}
				}
			}
			dfs(st)

			// Calculează MST pentru această componentă conexă
			minD[st].d = 0
			for {
				v := -1
				for _, w := range comp {
					if !inMST[w] && (v < 0 || minD[w].d < minD[v].d) {
						v = w
					}
				}
				if v < 0 {
					break
				}
				mstSum += minD[v].d
				inMST[v] = true
				for _, w := range comp {
					if !inMST[w] && dis[v][w] < minD[w].d {
						minD[w].d = dis[v][w]
						minD[w].v = v
					}
				}
			}

			// MST intern pentru componentă conexă, conectează muchiile
			closest := st
			for _, w := range comp {
				if w == st {
					continue
				}
				mst[minD[w].v][w] = minD[w].d
				mst[w][minD[w].v] = minD[w].d
				if dis[root][w] < dis[root][closest] {
					closest = w // Găsește și nodul cel mai apropiat de root din această componentă
				}
			}

			// Fiecare componentă conexă se conectează la root prin closest
			d := dis[root][closest]
			mstSum += d
			mst[root][closest] = d
			mst[closest][root] = d
			rootDeg++
		}
	}

	type maxEdge struct{ v, w, wt int }
	dp := make([]maxEdge, n) // dp[i] reprezintă muchia cu greutatea maximă pe calea de la root la i
	var f func(int, int)
	f = func(v, fa int) {
		for w, wt := range mst[v] {
			if wt < inf && w != fa {
				if wt < dp[v].wt {
					dp[w] = dp[v]
				} else {
					dp[w] = maxEdge{v, w, wt}
				}
				f(w, v)
			}
		}
	}
	f(root, -1)

	for rootDeg < lim {
		maxDec, maxV := 0, 0
		for v, d := range dis[root] {
			// Enumeră muchiile non-arbore care pornesc din root, verifică dacă se poate reduce mstSum
			if d < inf && mst[root][v] == inf {
				if dec := mst[dp[v].v][dp[v].w] - d; dec > maxDec {
					maxDec, maxV = dec, v
				}
			}
		}
		if maxDec == 0 { // Nu se mai poate reduce mstSum
			break
		}

		// Reduce mstSum: șterge muchia arbore dp[maxV].v-dp[maxV].w, adaugă muchia non-arbore root-maxV
		mstSum -= maxDec
		mst[dp[maxV].v][dp[maxV].w] = inf
		mst[dp[maxV].w][dp[maxV].v] = inf
		mst[root][maxV] = dis[root][maxV]
		mst[maxV][root] = dis[root][maxV]
		rootDeg++

		// Recalculează starea dp pentru calea cu rădăcina maxV
		dp[maxV] = maxEdge{root, maxV, dis[root][maxV]}
		f(maxV, root) // Atenție: aici fa este root, deci se vor actualiza doar subarborii afectați de ștergerea și adăugarea muchiei de mai sus
	}
	return mstSum
}

// Al Doilea Arbore Parțial de Cost Minim Strict
// https://oi-wiki.org/graph/mst/#_13
// https://cp-algorithms.com/graph/second_best_mst.html
// Problemă șablon (strict) https://www.luogu.com.cn/problem/P4180 https://www.acwing.com/problem/content/358/
// Notă: Al doilea arbore parțial de cost minim non-strict
//     Implementarea este mai simplă, menține doar valoarea maximă pe cale, vezi https://oi-wiki.org/graph/mst/#_10
func (*graph) strictlySecondMST(n int, edges []struct{ v, w, wt int }) int {
	sort.Slice(edges, func(i, j int) bool { return edges[i].wt < edges[j].wt })

	fa := make([]int, n)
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

	mstSum := 0
	inMST := make([]bool, len(edges))
	type nb struct{ to, wt int }
	g := make([][]nb, n)
	for i, e := range edges {
		v, w, wt := e.v, e.w, e.wt
		if fv, fw := find(v), find(w); fv != fw {
			fa[fv] = fw
			mstSum += wt
			inMST[i] = true
			g[v] = append(g[v], nb{w, wt}) // MST
			g[w] = append(g[w], nb{v, wt})
		}
	}

	const mx = 17
	type pair struct{ p, fi, se int }
	pa := make([][mx]pair, n)
	dep := make([]int, n)
	var build func(v, p, d int)
	build = func(v, p, d int) {
		pa[v][0].p = p
		dep[v] = d
		for _, e := range g[v] {
			if w := e.to; w != p {
				pa[w][0].fi = e.wt
				build(w, v, d+1)
			}
		}
	}
	build(0, -1, 0)

	merge := func(xFi, xSe, yFi, ySe int) (int, int) {
		fi, se := max(xFi, yFi), 0
		if xFi == yFi {
			se = max(xSe, ySe)
		} else if xFi > yFi {
			se = max(xSe, yFi)
		} else {
			se = max(xFi, ySe)
		}
		return fi, se
	}
	for i := 0; i+1 < mx; i++ {
		for v := range pa {
			if p := pa[v][i]; p.p != -1 {
				pp := pa[p.p][i]
				fi, se := merge(p.fi, p.se, pp.fi, pp.se)
				pa[v][i+1] = pair{pp.p, fi, se}
			} else {
				pa[v][i+1].p = -1
			}
		}
	}

	// Returnează greutatea maximă și strict a doua greutate maximă pe cale
	queryPath := func(v, w int) (fi, se int) {
		if dep[v] > dep[w] {
			v, w = w, v
		}
		for i := 0; i < mx; i++ {
			if (dep[w]-dep[v])>>i&1 > 0 {
				p := pa[w][i]
				fi, se = merge(fi, se, p.fi, p.se)
				w = p.p
			}
		}
		if w != v {
			for i := mx - 1; i >= 0; i-- {
				if pv, pw := pa[v][i], pa[w][i]; pv.p != pw.p {
					fi, se = merge(fi, se, pv.fi, pv.se)
					fi, se = merge(fi, se, pw.fi, pw.se)
					v, w = pv.p, pw.p
				}
			}
			fi, se = merge(fi, se, pa[v][0].fi, pa[v][0].se)
			fi, se = merge(fi, se, pa[w][0].fi, pa[w][0].se)
		}
		return
	}

	const inf int = 1e9 // 1e18
	delta := inf
	for i, e := range edges {
		v, w, wt := e.v, e.w, e.wt
		if inMST[i] || v == w { // Atenție: sari peste bucle
			continue
		}
		fi, se := queryPath(v, w)
		if wt > fi {
			delta = min(delta, wt-fi) // Înlocuiește pentru a obține MST mai mare, ia diferența minimă de înlocuire
		} else if se > 0 { // În acest moment cu siguranță wt == fi
			delta = min(delta, wt-se) // wt = fi > se, de asemenea se poate înlocui
		}
	}
	if delta == inf {
		return -1
	}
	mstSum += delta

	return mstSum
}

// Arbore Parțial de Cost Minim cu Distanță Manhattan O(nlogn)
// LC1584 https://leetcode.cn/problems/min-cost-to-connect-all-points/
// Implementare vezi soluția oficială https://leetcode.cn/problems/min-cost-to-connect-all-points/solution/lian-jie-suo-you-dian-de-zui-xiao-fei-yo-kcx7/
func (*graph) manhattanMST(points []struct{ x, y, i int }, abs func(int) int) (mst int) {
	n := len(points)
	// La citire adaugă indici la points

	type edge struct{ v, w, dis int }
	edges := []edge{}

	build := func() {
		sort.Slice(points, func(i, j int) bool { a, b := points[i], points[j]; return a.x < b.x || a.x == b.x && a.y < b.y })

		// Discretizare y-x
		type pair struct{ v, i int }
		ps := make([]pair, n)
		for i, p := range points {
			ps[i] = pair{p.y - p.x, i}
		}
		slices.SortFunc(ps, func(a, b pair) int { return a.v - b.v })
		kth := make([]int, n)
		k := 1
		kth[ps[0].i] = k
		for i := 1; i < n; i++ {
			if ps[i].v != ps[i-1].v {
				k++
			}
			kth[ps[i].i] = k
		}

		const inf int = 2e9
		tree := make([]int, k+1)
		idRec := make([]int, k+1)
		for i := range tree {
			tree[i] = inf
			idRec[i] = -1
		}
		update := func(pos, val, id int) {
			for ; pos > 0; pos &= pos - 1 {
				if val < tree[pos] {
					tree[pos] = id
					idRec[pos] = id
				}
			}
		}
		query := func(pos int) int {
			minVal, minID := inf, -1
			for ; pos < len(tree); pos += pos & -pos {
				if tree[pos] < minVal {
					minVal = tree[pos]
					minID = idRec[pos]
				}
			}
			return minID
		}

		for i := n - 1; i >= 0; i-- {
			p := points[i]
			pos := kth[i]
			if j := query(pos); j != -1 {
				q := points[j]
				dis := abs(p.x-q.x) + abs(p.y-q.y)
				edges = append(edges, edge{p.i, q.i, dis})
			}
			update(pos, p.x+p.y, i)
		}
	}
	build()
	for i := range points {
		points[i].x, points[i].y = points[i].y, points[i].x
	}
	build()
	for i := range points {
		points[i].x = -points[i].x
	}
	build()
	for i := range points {
		points[i].x, points[i].y = points[i].y, points[i].x
	}
	build()

	sort.Slice(edges, func(i, j int) bool { return edges[i].dis < edges[j].dis })

	uf := newUnionFind(n)
	left := n - 1
	for _, e := range edges {
		if uf.merge(e.v, e.w) >= 0 {
			mst += e.dis
			left--
			if left == 0 {
				break
			}
		}
	}
	return
}

// Arbore de Reconstrucție Kruskal
// Transformă informația greutăților muchiilor în informații de greutate noduri
// https://oi-wiki.org/graph/mst/#kruskal-%E9%87%8D%E6%9E%84%E6%A0%91
// https://zhuanlan.zhihu.com/p/620736214
// https://www.luogu.com/article/dhp0nwcb
// https://codeforces.com/problemset/problem/1578/L 2400

// Numărarea Arborilor Parțiali de Cost Minim - Teorema lui Kirchhoff
// https://www.luogu.com.cn/problem/P4208
// todo

// Arbore Parțial cu Diferență Minimă
// Numerotarea nodurilor în edges începe de la 0 și nu există bucle
// https://www.luogu.com.cn/problem/P4234
// https://codeforces.com/edu/course/2/lesson/7/2/practice/contest/289391/problem/F
// Japan07, Exemplu din Purple Book 11-2, UVa1395 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=446&page=show_problem&problem=4141
func (*graph) minDiffMST(n int, edges [][3]int) int {
	m := len(edges)
	slices.SortFunc(edges, func(a, b [3]int) int { return a[2] - b[2] })
	nodes := make([]*lctNode, n+m)
	fa := make([]int, n+m)
	for i := range nodes {
		nodes[i] = &lctNode{id: i}
		nodes[i].mi = nodes[i]
		fa[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if fa[x] != x {
			fa[x] = find(fa[x])
		}
		return fa[x]
	}
	merge := func(from, to int) bool {
		x, y := find(from), find(to)
		if x == y {
			return false
		}
		fa[x] = y
		return true
	}
	cc := 0

	const inf int = 2e9 + 1
	ans := inf
	del := make([]bool, m)
	l := 0
	for i, e := range edges {
		v, w, wt := e[0], e[1], e[2]
		x, y, mid := nodes[v], nodes[w], nodes[n+i]
		if merge(v, w) {
			mid.link(x)
			mid.link(y)
			cc++
		} else {
			x.split(y)
			mi := y.mi
			del[mi.id-n] = true
			mi.cut(nodes[edges[mi.id-n][0]])
			mi.cut(nodes[edges[mi.id-n][1]])
			mid.link(x)
			mid.link(y)
		}
		for del[l] {
			l++
		}
		if cc == n-1 && wt-edges[l][2] < ans {
			ans = wt - edges[l][2]
		}
	}
	if ans == inf {
		ans = -1
	}
	return ans
}

// Arborescență Minimă (MSA, Minimum weight Spanning Arborescence) - Arbore Parțial de Cost Minim pe Graf Orientat (DMST)
// O(nm) Algoritmul Chu-Liu (Algoritmul Edmonds)
// https://en.wikipedia.org/wiki/Edmonds%27_algorithm
// https://oi-wiki.org/graph/dmst/
// todo De asemenea există algoritmul lui Tarjan O(m+nlogn)
//  https://oi-wiki.org/graph/dmst/#tarjan-dmst
//
// Problemă șablon https://www.luogu.com.cn/problem/P4716
// todo https://codeforces.com/problemset/problem/240/E
func (*graph) msaEdmonds(n, root int, edges [][3]int) (ans int) {
	const inf int = 2e9
	minW := make([]int, n)
	fa := make([]int, n)
	id := make([]int, n)
	rt := make([]int, n)
	for {
		for i := range minW {
			minW[i] = inf
		}
		for _, e := range edges {
			if v, w, wt := e[0], e[1], e[2]; wt < minW[w] {
				minW[w] = wt
				fa[w] = v
			}
		}
		for i, wt := range minW {
			if i != root && wt == inf {
				return -1
			}
		}
		cid := 0
		for i := range id {
			id[i] = -1
			rt[i] = -1
		}
		for i, wt := range minW {
			if i == root {
				continue
			}
			ans += wt
			v := i
			for ; v != root && id[v] < 0 && rt[v] != i; v = fa[v] {
				rt[v] = i
			}
			if v != root && id[v] < 0 { // rt[v] == i, există ciclu
				id[v] = cid
				for x := fa[v]; x != v; x = fa[x] {
					id[x] = cid
				}
				cid++
			}
		}
		if cid == 0 {
			return
		}
		for i, v := range id {
			if v < 0 {
				id[i] = cid
				cid++
			}
		}
		// Contracție de noduri
		tmp := edges
		edges = nil
		for _, e := range tmp {
			if v, w := id[e[0]], id[e[1]]; v != w {
				edges = append(edges, [3]int{v, w, e[2] - minW[e[1]]})
			}
		}
		root = id[root]
		minW = minW[:cid]
		id = id[:cid]
	}
}

// Componente Conexe ale Grafului Complementar O(n+m)
// Pentru detalii vezi soluția mea: https://www.luogu.com.cn/blog/endlesscheng/solution-cf1242b
// https://codeforces.com/blog/entry/93652
//
// https://codeforces.com/problemset/problem/1242/B 1900
// https://codeforces.com/problemset/problem/190/E  2100
// https://codeforces.com/problemset/problem/920/E  2100
// https://codeforces.com/problemset/problem/653/E  2400 Restricție de grad pe nod singular
// https://codeforces.com/problemset/problem/1508/C 2500 MST
func (*graph) inverseGraphComponents(g [][]int) [][]int {
	// Nodul cu gradul minim în graful original este nodul cu gradul maxim în graful complementar
	maxV := 0
	for v, ws := range g {
		if len(ws) < len(g[maxV]) {
			maxV = v
		}
	}

	// Caz special: graful original este complet, graful complementar nu are muchii
	if len(g[maxV]) == len(g)-1 {
		components := make([][]int, len(g))
		for i := range components {
			components[i] = []int{i} // i+1
		}
		return components
	}

	ccNum := len(g)
	fa := make([]int, len(g))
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
	merge := func(from, to int) {
		f, t := find(from), find(to)
		if f == t {
			return
		}
		ccNum--
		fa[f] = t
	}
	same := func(x, y int) bool { return find(x) == find(y) }

	has := make([]int, len(g))
	ts := 0
	mergeInv := func(v int) {
		ts++
		has[v] = ts
		for _, w := range g[v] {
			has[w] = ts
		}
		for i := range g {
			if has[i] != ts {
				merge(i, v)
			}
		}
	}
	mergeInv(maxV)
	// Îmbină brut restul punctelor care nu sunt în componenta conexă a lui maxV
	for v := range g {
		if !same(v, maxV) {
			mergeInv(v)
		}
	}

	tmp := map[int][]int{}
	for i := range fa {
		rootV := find(i)
		tmp[rootV] = append(tmp[rootV], i) // i+1
	}
	components := make([][]int, 0, len(tmp))
	for _, nodes := range tmp {
		components = append(components, nodes)
	}
	return components
}

// Verificare Graf Bipartit + Colorare
// Notă: Graf bipartit se mai numește și graf par
// https://en.wikipedia.org/wiki/Bipartite_graph
// https://oi-wiki.org/graph/bi-graph/#_3
// https://cp-algorithms.com/graph/bipartite-check.html
// Demonstrație auxiliară https://codeforces.com/contest/1839/problem/E
//
// Problemă șablon LC785 https://leetcode.cn/problems/is-graph-bipartite/
// Problemă șablon LC886 https://leetcode.cn/problems/possible-bipartition/
// https://atcoder.jp/contests/abc282/tasks/abc282_d Testează definiția
// https://atcoder.jp/contests/abc427/tasks/abc427_c Gândire inversă: definește mai întâi culorile, apoi muchiile
// https://codeforces.com/problemset/problem/862/B 1300 Testează definiția - câte muchii maxim se pot adăuga unui arbore pentru a rămâne graf bipartit
// https://codeforces.com/problemset/problem/1093/D 1700
// https://codeforces.com/problemset/problem/1354/E 2100 Combinat cu rucsac grupat
// https://codeforces.com/problemset/problem/1537/F 2200
// https://codeforces.com/problemset/problem/553/C 2200 Tehnici de colorare
// https://codeforces.com/problemset/problem/662/B 2200 Tehnici de colorare
// https://codeforces.com/problemset/problem/85/E 2600 Transformare
// https://codeforces.com/problemset/problem/547/D 2600 Transformare
// https://codeforces.com/problemset/problem/741/C 2600 Conversie
// https://codeforces.com/problemset/problem/600/F 2800 [Colorare muchii]
// https://www.luogu.com.cn/problem/P6185
// Combinat cu rucsac (NEERC01, Exemplu din Cartea Violet 9-19, UVa 1627) https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=825&page=show_problem&problem=4502
func (*graph) isBipartite(g [][]int) bool {
	colors := make([]int8, len(g)) // 0 reprezintă nodul nevizitat
	var dfs func(int, int8) bool
	dfs = func(v int, c int8) bool {
		colors[v] = c
		for _, w := range g[v] {
			// Dacă vrei grupare, transmite 3^c, ulterior poate fi folosit ca index
			// Dacă vrei să determini semnul bazat pe culoare, transmite -c
			if colors[w] == c || colors[w] == 0 && !dfs(w, 3^c) {
				return false
			}
		}
		return true
	}
	// Pot exista multiple componente conexe
	for i, c := range colors {
		if c != 0 {
			continue
		}
		if !dfs(i, 1) {
			return false
		}
	}
	return true
}

// Găsește ciclul de lungime impară într-un graf bipartit (absența ciclurilor impare este condiția necesară și suficientă pentru ca un graf să fie bipartit https://www.zhihu.com/question/52978925)
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/Bipartite.java.html
func (*graph) bipartiteFindOddLengthCycle(n int, g [][]int) (cycle []int) {
	colors := make([]int8, n) // 0 reprezintă nodul nevizitat
	fa := make([]int, n)
	var f func(int, int8) bool
	f = func(v int, c int8) bool {
		colors[v] = c
		for _, w := range g[v] {
			if colors[w] == c {
				cycle = append(cycle, w)
				for x := v; x != w; x = fa[x] {
					cycle = append(cycle, x)
				}
				//cycle = append(cycle, w)
				return false
			}
			if colors[w] == 0 {
				fa[w] = v
				if !f(w, 3-c) {
					return false
				}
			}
		}
		return true
	}
	for i, c := range colors {
		if c == 0 && !f(i, 1) {
			return
		}
	}
	return
}

/* Cuplaj, Cuplaj Perfect, Cuplaj Ponderat, Mulțime Independentă, Acoperire Vârfuri, Acoperire Muchii, Acoperire Căi, Mulțime Dominantă Vârfuri, Mulțime Dominantă Muchii
https://en.wikipedia.org/wiki/Matching_(graph_theory)
https://en.wikipedia.org/wiki/Perfect_matching Cuplaj perfect iff Cuplaj unic
https://en.wikipedia.org/wiki/Maximum_weight_matching
https://en.wikipedia.org/wiki/Independent_set_(graph_theory)
https://en.wikipedia.org/wiki/Maximal_independent_set
https://en.wikipedia.org/wiki/Edge_cover
https://en.wikipedia.org/wiki/Vertex_cover
https://en.wikipedia.org/wiki/Path_cover
https://en.wikipedia.org/wiki/Dominating_set
https://en.wikipedia.org/wiki/Edge_dominating_set https://leetcode.cn/problems/remove-all-ones-with-row-and-column-flips-ii/
https://brooksj.com/2019/06/20/%E6%A0%91%E7%9A%84%E6%9C%80%E5%B0%8F%E6%94%AF%E9%85%8D%E9%9B%86%EF%BC%8C%E6%9C%80%E5%B0%8F%E7%82%B9%E8%A6%86%E7%9B%96%E9%9B%86%EF%BC%8C%E6%9C%80%E5%A4%A7%E7%82%B9%E7%8B%AC%E7%AB%8B%E9%9B%86/

Mulțime independentă maximă vezi „Clica maximă" mai jos

Mulțime independentă + Acoperire vârfuri https://codeforces.com/problemset/problem/1470/D

Cuplaj maxim + Acoperire minimă muchii = n (graful nu conține noduri izolate)
Mulțime independentă maximă + Acoperire minimă vârfuri (acoperire minimă noduri) = n https://www.geeksforgeeks.org/vertex-cover-problem-set-1-introduction-approximate-algorithm-2/
    Mulțimea independentă maximă și acoperirea minimă a vârfurilor sunt complementare față de V (V este mulțimea vârfurilor grafului)
Kőnig's theorem https://en.wikipedia.org/wiki/K%C5%91nig%27s_theorem_(graph_theory)
    Pentru graf bipartit, acoperire minimă vârfuri = cuplaj maxim
    Prin urmare: mulțime independentă maximă = n - cuplaj maxim

Acoperire laser transformată în acoperire minimă vârfuri http://poj.org/problem?id=3041
Fie n-cuplaj, fie n-mulțime independentă https://codeforces.com/problemset/problem/1198/C

Acoperire minimă de căi pe DAG, cu cerința ca căile să fie disjuncte, adică fiecare vârf să fie acoperit exact o dată (lungimea căii poate fi 0, adică un singur punct)
Definiție specifică vezi Ghidul avansat p.436
Vezi și Provocare p.272
Inițial, fiecare punct este considerat o cale, astfel există n căi disjuncte
Graf cu noduri divizate: fiecare nod se împarte în nod de ieșire și nod de intrare, v->w din graful original corespunde la nod_ieșire_v -> nod_intrare_w din graful cu noduri divizate, ceea ce arată că graful cu noduri divizate este neapărat bipartit
Găsirea unei muchii de cuplaj în graful cu noduri divizate echivalează cu îmbinarea a două căi într-o singură cale, adică reducerea numărului de căi cu 1
Deci, câte muchii de cuplaj se găsesc, cu atât numărul de căi se reduce
Prin urmare: acoperire minimă de căi = numărul de noduri din graful original - cuplajul maxim din graful cu noduri divizate

Pentru metoda care permite intersecția căilor vezi Ghidul avansat p.437

Pentru acoperire minimă de căi pe arbore vezi graph_tree.go
*/

// Cuplaj Maxim în Graf Bipartit - Algoritm Maghiar/Algoritm Cale de Augmentare O(nm)    Hungarian algorithm
// Notă: Se recomandă mai mult Dinic, poate atinge complexitatea O(m√n) (și această complexitate în general nu ajunge la maxim)
// - Supersusprsa S conectată la partea stângă, partea dreaptă conectată la supersursa T, toate muchiile au capacitatea 1, atunci fluxul maxim de la S la T este cuplajul maxim al grafului bipartit
// - Dovada complexității de timp https://www.cnblogs.com/Itst/p/12556871.html
// - Dovada complexității de timp https://oi-wiki.org/graph/flow/max-flow/#%E7%89%B9%E6%AE%8A%E6%83%85%E5%BD%A2%E4%B8%8B%E7%9A%84%E6%97%B6%E9%97%B4%E5%A4%8D%E6%9D%82%E5%BA%A6%E5%88%86%E6%9E%90
// - Cod https://www.luogu.com.cn/record/123020820
// Vizualizare [Recomandat] https://visualgo.net/zh/matching
// - Selectează diagrama din stânga jos -> CP4 3.11a*, apoi selectează cale de augmentare -> Standard
// https://www.renfei.org/blog/bipartite-matching.html Recomandat
// https://oi-wiki.org/topic/graph-matching/bigraph-match/
// https://zhuanlan.zhihu.com/p/62981901
// https://en.wikipedia.org/wiki/Hall%27s_marriage_theorem
// https://www.geeksforgeeks.org/maximum-bipartite-matching/
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/BipartiteMatching.java.html
// Despre hack-ul de preprocesare cu greedy aleatoriu (cuplaj) https://bzoj.blog.uoj.ac/blog/2427
//
// Problemă șablon https://www.luogu.com.cn/problem/P3386 https://www.luogu.com.cn/problem/B3605
// LC1349 https://leetcode.cn/problems/maximum-students-taking-exam/
// LCP04 https://leetcode.cn/problems/broken-board-dominoes/
// LC2123 https://leetcode.cn/problems/minimum-operations-to-remove-adjacent-ones-in-matrix/
// Cuplaj în graf bipartit regulat https://loj.ac/p/180
// - Regulat înseamnă că toate nodurile au același grad
// [Cele 24 de probleme cu flux de rețea] Planul de împerechere a piloților https://loj.ac/p/6000 https://www.luogu.com.cn/problem/P2756
// [Cele 24 de probleme cu flux de rețea] Coexistență cavaleri (pentru această problemă Dinic este mai rapid) https://loj.ac/p/6226 https://www.luogu.com.cn/problem/P3355
// https://codeforces.com/problemset/problem/1139/E 2400
// todo https://codeforces.com/contest/1404/problem/E
//      https://codeforces.com/problemset/problem/1783/F Soluție https://www.luogu.com.cn/blog/DaiRuiChen007/CF1783F

// Algoritm Maghiar · Varianta întâi
func (*graph) maxBipartiteMatchingHungarian(g [][]int) (match []int, cnt int) {
	match = make([]int, len(g))
	for i := range match {
		match[i] = -1
	}
	vis := make([]int, len(g))
	ts := 0
	var dfs func(int) bool
	dfs = func(v int) bool {
		vis[v] = ts
		for _, w := range g[v] {
			mw := match[w]
			if mw == -1 || vis[mw] != ts && dfs(mw) {
				match[w] = v
				match[v] = w
				return true
			}
		}
		return false
	}
	for root := range g {
		if match[root] != -1 {
			continue
		}
		ts++
		if dfs(root) {
			cnt++ // +=2
		}
	}
	return
}

// Algoritmul Ungar · Varianta a doua
// Aplicabil când nodurile din stânga și dreapta sunt clar distinse, necesită ca g să stocheze muchii unidirecționale de la stânga la dreapta
// Comun în probleme de plasare domino 1x2 pe tablă sau probleme cu constrângeri de tip permutare
// https://atcoder.jp/contests/practice2/tasks/practice2_d
// 找 m 个完美匹配 https://atcoder.jp/contests/abc317/tasks/abc317_g
// https://codeforces.com/problemset/problem/1139/E 2400
func (*graph) maxBipartiteMatchingHungarianLR(nl, nr int, g [][]int) (matchL []int, cnt int) {
	// matchL[leftNode] = rightNode
	// matchR[rightNode] = leftNode
	matchL = make([]int, nl) // 可选
	for i := range matchL {
		matchL[i] = -1
	}
	matchR := make([]int, nr)
	for i := range matchR {
		matchR[i] = -1
	}
	vis := make([]int, len(matchL))
	ts := 0
	var dfs func(int) bool
	dfs = func(v int) bool {
		vis[v] = ts
		for _, w := range g[v] {
			lv := matchR[w]
			if lv == -1 || vis[lv] != ts && dfs(lv) {
				matchR[w] = v
				matchL[v] = w
				return true
			}
		}
		return false
	}
	for root := range g {
		ts++
		if dfs(root) {
			cnt++ // +=2
		}
	}
	return
}

// 二分图最大匹配 Hopcroft–Karp 算法 O(m√n)
// https://en.wikipedia.org/wiki/Hopcroft%E2%80%93Karp_algorithm
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/HopcroftKarp.java.html
// todo http://pepcy.cf/icpc-templates/003Graph/hk.html
// todo https://codeforces.com/problemset/problem/1630/F
func (*graph) maxBipartiteMatchingHopcroftKarp(n int, g [][]int) (match []int, cnt int) {
	panic("todo")
}

// Potrivire perfectă maximă pe graf bipartit ponderat - Problema alocării sarcinilor/Problema potrivirii căsătoriilor - Algoritmul KM (Kuhn–Munkres)
// Matricea de coeficienți privită ca un graf bipartit:
//    Din perspectiva unui punct din partea stângă către dreapta, vezi o linie a matricei
//    Din perspectiva unui punct din partea dreaptă către stânga, vezi o coloană a matricei
// Atenție: Codul de mai jos este O(n^4), cel O(n^3) este mai jos
// https://en.wikipedia.org/wiki/Assignment_problem
// https://en.wikipedia.org/wiki/Hungarian_algorithm
// https://oi-wiki.org/topic/graph-matching/bigraph-weight-match/
// 直观理解 KM 算法 https://www.cnblogs.com/wenruo/p/5264235.html
// 讲解+题单 https://www.luogu.com.cn/blog/suxxsfe/xiong-ya-li-suan-fa
// https://resources.mpi-inf.mpg.de/departments/d1/teaching/ss12/AdvancedGraphAlgorithms/Slides06.pdf
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/AssignmentProblem.java.html
// 模板题 https://www.luogu.com.cn/problem/P6577
// https://www.luogu.com.cn/problem/P3967
// 【网络流 24 题】分配问题 https://loj.ac/p/6012 https://www.luogu.com.cn/problem/P4014
// http://acm.hdu.edu.cn/showproblem.php?pid=2426
// EXTRA: 带权二分图最小边覆盖
// 转换成带权二分图最大匹配 https://cstheory.stackexchange.com/questions/14690/reducing-a-minimum-cost-edge-cover-problem-to-minimum-cost-weighted-bipartie-per
// LC1066 https://leetcode.cn/problems/campus-bikes-ii/
// LC1595 https://leetcode.cn/problems/minimum-cost-to-connect-two-groups-of-points/solution/kai-kai-yan-jie-zhuan-huan-cheng-zui-da-dai-quan-p/
// LC1879 https://leetcode.cn/problems/minimum-xor-sum-of-two-arrays/
// LC1947 https://leetcode.cn/problems/maximum-compatibility-score-sum/
// LC2172 https://leetcode.cn/problems/maximum-and-sum-of-array/
// LC2403 https://leetcode.cn/problems/minimum-time-to-kill-all-monsters/
// todo GCJ21 Round2D https://codingcompetitions.withgoogle.com/codejam/round/0000000000435915/00000000007dc2de
// https://projecteuler.net/problem=345
func (*graph) maxWeightedBipartiteMatchingKuhnMunkresSlow(wt [][]int) (match []int, sum int) {
	const inf int = 1e18
	// NOTĂ: Muchiile care nu există în wt ar trebui inițializate cu -inf

	match = make([]int, len(wt)) // Punct din partea dreaptă potrivit cu care punct din partea stângă
	for i := range match {
		match[i] = -1
	}
	// Inițializează etichete de vârf (labels)
	la := make([]int, len(wt))
	for i, r := range wt {
		la[i] = r[0]
		for _, w := range r[1:] {
			if w > la[i] {
				la[i] = w
			}
		}
	}
	lb := make([]int, len(wt))
	slack := make([]int, len(wt))
	for i := 0; i < len(wt); i++ {
		for { // Buclează până când DFS găsește o potrivire
			va := make([]bool, len(wt)) // Marcare vizitare: dacă este în arborele alternant
			vb := make([]bool, len(wt))
			for j := range slack {
				slack[j] = inf
			}
			var f func(int) bool
			f = func(v int) bool {
				va[v] = true
				for w, b := range vb {
					if !b {
						if delta := la[v] + lb[w] - wt[v][w]; delta == 0 { // Subgraf de egalitate
							vb[w] = true
							if match[w] == -1 || f(match[w]) {
								match[w] = v
								return true
							}
						} else if delta < slack[w] {
							slack[w] = delta
						}
					}
				}
				return false
			}
			if f(i) {
				break
			}
			// Actualizează etichete de vârf
			delta := inf
			for j, b := range vb {
				if !b && slack[j] < delta {
					delta = slack[j]
				}
			}
			for j := 0; j < len(wt); j++ {
				if va[j] {
					la[j] -= delta
				}
				if vb[j] {
					lb[j] += delta
				}
			}
		}
	}
	for w, v := range match {
		// Fără soluție sau nu selectat
		if v == -1 {
			//continue
			return nil, 0
		}
		sum += wt[v][w]
	}
	return
}

// O(n^3)
// ！下标要从 1 开始
// 建议用最大费用最大流 minCostFlowSPFA，更灵活
func (*graph) maxWeightedBipartiteMatchingKuhnMunkres(wt [][]int) (match []int, sum int) {
	const inf int = 1e18
	// NOTĂ: Muchiile care nu există în wt ar trebui inițializate cu -inf

	match = make([]int, len(wt)) // Punct din partea dreaptă potrivit cu care punct din partea stângă
	la := make([]int, len(wt))
	for i, row := range wt {
		la[i] = -inf
		for _, v := range row {
			if v > la[i] {
				la[i] = v
			}
		}
	}
	lb := make([]int, len(wt))
	slack := make([]int, len(wt))
	for i := 1; i < len(wt); i++ {
		vb := make([]bool, len(wt))
		for j := 1; j < len(wt); j++ {
			slack[j] = inf
		}
		last := make([]int, len(wt)) // Punctul din dreapta precedent în arborele alternant, folosit pentru a reconstitui calea alternantă
		y := 0
		match[0] = i // La început presupune că există o potrivire i-0
		for {
			vb[y] = true
			x, nextY := match[y], 0
			delta := inf
			for j := 1; j < len(wt); j++ {
				if !vb[j] {
					if d := la[x] + lb[j] - wt[x][j]; d < slack[j] {
						slack[j] = d
						last[j] = y
					}
					if slack[j] < delta {
						delta = slack[j]
						nextY = j
					}
				}
			}
			// Când delta=0, echivalent cu căutarea unui nivel în jos de-a lungul subgrafului de egalitate
			// Când delta>0, echivalent cu întoarcerea directă la muchia minimă (muchia nou adăugată la subgraful de egalitate) pentru a începe căutarea
			if delta > 0 {
				for j := 0; j < len(wt); j++ {
					if vb[j] {
						la[match[j]] -= delta
						lb[j] += delta
					} else {
						slack[j] -= delta
					}
				}
			}
			y = nextY
			if match[y] == 0 {
				break
			}
		}
		// Reconstruiește calea de augmentare prin întoarcere
		for ; y > 0; y = last[y] {
			match[y] = match[last[y]]
		}
	}
	for w := 1; w < len(wt); w++ {
		v := match[w]
		// Fără soluție sau nu selectat
		if v == 0 {
			//continue
			return nil, 0
		}
		sum += wt[v][w]
	}
	return
}

// 一般图（带权）最大匹配（带花树 Edmonds's blossom algorithm）    MWM
// https://en.wikipedia.org/wiki/Maximum_weight_matching
// https://en.wikipedia.org/wiki/Blossom_algorithm
// https://oi-wiki.org/topic/graph-matching/general-match/
// https://oi-wiki.org/topic/graph-matching/general-weight-match/
// TODO https://www.cnblogs.com/cjyyb/p/8719368.html 带花树算法学习笔记
// todo http://pepcy.cf/icpc-templates/003Graph/bls.html
// 模板题 https://www.luogu.com.cn/problem/P6113 https://uoj.ac/problem/79
// https://www.luogu.com.cn/problem/P4258
// https://www.luogu.com.cn/problem/P6699

// EXTRA: Potrivire perfectă (Perfect Match)     MWPM
// Potrivirea perfectă este în același timp și o acoperire cu muchii cu număr minim de muchii al grafului original

// EXTRA: Min Cost Perfect Matching (MCPM)
// https://courses.engr.illinois.edu/cs598csc/sp2010/Lectures/Lecture11.pdf

// Sortare topologică pentru grafuri orientate - Algoritmul Kahn
// Poate fi folosit pentru a determina dacă un graf orientat are cicluri, pentru a calcula DP pe DAG etc.
// https://oi-wiki.org/graph/topo/
// https://cp-algorithms.com/graph/topological-sort.html
//
// Noduri cheie în ordinea topologică: Pentru [sortare topologică cu prioritate pop id mic] și [sortare topologică cu prioritate pop id mare], dacă un punct are același indice în ambele ordini topologice, atunci acel punct este un nod cheie
//
// 模板题 https://www.luogu.com.cn/problem/B3644
// 树上拓扑+记录变成叶子的时间 LC2603 https://leetcode.cn/problems/collect-coins-in-a-tree/
// DAG DP https://atcoder.jp/contests/dp/tasks/dp_g 模板题：最长路径长度
//        LC2050 https://leetcode.cn/problems/parallel-courses-iii/
//        LC1857 https://leetcode.cn/problems/largest-color-value-in-a-directed-graph/
//        https://ac.nowcoder.com/acm/contest/6384/C
//        https://www.luogu.com.cn/problem/P3387
//        https://codeforces.com/problemset/problem/2110/D 1700
//        https://codeforces.com/problemset/problem/721/C 1800
// 删点 LC310 https://leetcode.cn/problems/minimum-height-trees/
// - https://codeforces.com/problemset/problem/1881/F 1700
// https://www.luogu.com.cn/problem/P3275 缩点+判断是否有环
// 拓扑序是否唯一：任意时刻队列中不能有超过一个元素
// - https://codeforces.com/problemset/problem/645/D 1800
// - LC444 https://leetcode.cn/problems/sequence-reconstruction/
// https://codeforces.com/problemset/problem/1572/A 1800
// https://codeforces.com/problemset/problem/1385/E 2000 混合图拓扑排序+定向
// https://codeforces.com/problemset/problem/269/C 2100 构造 
// https://codeforces.com/problemset/problem/1863/E 2100 与「环形」结合 
// https://codeforces.com/problemset/problem/915/D 2200 好题
// https://codeforces.com/problemset/problem/1037/E 2200 拓扑思想 
// https://codeforces.com/problemset/problem/1100/E 2200 混合图拓扑排序+定向
// https://codeforces.com/problemset/problem/1283/F 2200 与堆结合
// https://codeforces.com/problemset/problem/825/E 2300 与堆结合
// https://codeforces.com/problemset/problem/467/D 2400 缩点后的反图拓扑序 DP
// https://codeforces.com/problemset/problem/1463/E 2400 缩点后的拓扑序
// https://codeforces.com/problemset/problem/346/D 2600 结合 0-1 BFS
// https://codeforces.com/problemset/problem/1062/F 2900 关键点 次关键点
// Verifică dacă o secvență este o ordine topologică, poate imita algoritmul de sortare topologică, verifică de la început la sfârșit dacă gradul de intrare al nodurilor este 0, apoi reduce gradul de intrare al nodurilor adiacente, până găsești un nod cu grad de intrare diferit de 0 sau ajungi la sfârșit
func (*graph) topoSort(n int, edges [][]int) []int {
	g := make([][]int, n)
	deg := make([]int, len(g))
	for _, e := range edges {
		v, w := e[0], e[1]
		g[v] = append(g[v], w) // Atenție la tratarea cazului de buclă proprie
		deg[w]++
	}

	//fa := make([]int, len(g))
	//for i := range fa {
	//	fa[i] = -1
	//}
	//levels := make([]int, len(g))

	q := make([]int, 0, len(g))
	orders := q
	for i, d := range deg {
		if d == 0 {
			q = append(q, i)
			//levels[i] = 1
			// NOTĂ: Dacă punctul de pornire are particularități, poți inițializa dp aici
		}
	}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		// update dp[v]...

		for _, w := range g[v] {
			// dp[w] = max(dp[w], dp[v])

			if deg[w]--; deg[w] == 0 {
				//fa[w] = v
				//levels[w] = levels[v] + 1
				q = append(q, w)
			}
		}
	}

	// NOTĂ: Dacă cap(q) este mai mare decât 0, înseamnă că graful conține cicluri
	orders = orders[:len(g)-cap(q)]

	// NOTĂ: Dacă vrei să calculezi sortarea topologică în mod repetat, amintește-ți să copiezi deg

	{
		fa := make([]int, len(g))

		// EXTRA: path from end to start
		var end = len(g) - 1
		path := make([]int, 0, len(g))
		for v := end; v != -1; v = fa[v] {
			path = append(path, v)
		}
	}

	return orders
}

// 强连通分量分解 Strongly Connected Component (SCC)
// 模板题 https://www.luogu.com.cn/problem/P1726
//       https://atcoder.jp/contests/practice2/tasks/practice2_g
// 缩点后与 DAG DP 结合 https://codeforces.com/contest/1900/problem/E
// 计数 https://codeforces.com/problemset/problem/427/C
// https://www.luogu.com.cn/problem/P2341
// 建图转换 https://codeforces.com/problemset/problem/1239/D
// 与高斯消元结合 https://www.luogu.com.cn/problem/P6030
// https://codeforces.com/problemset/problem/999/E 2000
// https://codeforces.com/problemset/problem/467/D 2400 缩点 + DAG DP
// https://codeforces.com/problemset/problem/1515/G 2700

// SCC Kosaraju
// 支持自环和重边
// https://en.wikipedia.org/wiki/Kosaraju%27s_algorithm
// https://oi-wiki.org/graph/scc/#kosaraju
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/KosarajuSharirSCC.java.html
func (*graph) sccKosaraju(n int, edges [][]int) ([][]int, []int) {
	g := make([][]int, n)
	rg := make([][]int, len(g))
	for _, e := range edges {
		v, w := e[0], e[1]
		g[v] = append(g[v], w)
		rg[w] = append(rg[w], v)
	}

	// Generează ordinea DFS în postordine (folosită pentru parcurgerea în ordine inversă postordine, astfel SCC-urile generate sunt în ordine topologică)
	vs := make([]int, 0, len(g))
	vis := make([]bool, len(g))
	var dfs func(int)
	dfs = func(v int) {
		vis[v] = true
		for _, w := range g[v] {
			if !vis[w] {
				dfs(w)
			}
		}
		vs = append(vs, v)
	}
	for i, b := range vis {
		if !b {
			dfs(i)
		}
	}

	allScc := [][]int{}
	clear(vis)
	var scc []int
	var rdfs func(int)
	rdfs = func(v int) {
		vis[v] = true
		scc = append(scc, v)
		for _, w := range rg[v] {
			if !vis[w] {
				rdfs(w)
			}
		}
	}
outer:
	for i := len(g) - 1; i >= 0; i-- { // Parcurgere în ordine inversă postordine, astfel poți calcula SCC ca pentru grafuri neorientate
		v := vs[i]
		if vis[v] {
			continue
		}
		scc = []int{}
		rdfs(v)
		allScc = append(allScc, scc)

		// EXTRA: Verifică direct aici dacă gradul de ieșire este 0 după contracție (fără contracție efectivă)
		{
			for _, u := range scc {
				for _, w := range g[u] {
					if !vis[w] { // Gradul de ieșire nu este 0
						continue outer
					}
				}
			}
			// Gradul de ieșire este 0
		}
	}

	// Înregistrează indicele SCC-ului căruia îi aparține fiecare punct, folosit pentru contracție și interogări
	sid := make([]int, len(g))
	for i, cc := range allScc {
		// Poți de asemenea să combini ponderile aceluiași SCC etc. ...
		for _, v := range cc {
			sid[v] = i
		}
	}

	// Contracția punctelor: Transformă muchia v-w în sid[v]-sid[w]
	// După contracție obținem un DAG, numerotarea punctelor este în intervalul [0,len(scc)-1]
	// Atenție că aceasta poate produce muchii multiple, când nu pot exista muchii multiple folosește map sau sortează și elimină duplicatele pentru fiecare punct
	// 模板题 点权 https://www.luogu.com.cn/problem/P3387
	// 		 边权 https://codeforces.com/contest/894/problem/E
	// 检测路径是否可达/唯一/无穷 https://codeforces.com/problemset/problem/1547/G
	ns := len(allScc)
	g2 := make([][]int, ns)
	deg := make([]int, ns) // Calculează DP în ordine topologică
	for v, ws := range g {
		v = sid[v]
		for _, w := range ws {
			w = sid[w]
			if v != w {
				g2[v] = append(g2[v], w)
				deg[w]++
			}
		}
	}

	// EXTRA: 求有多少个点能被其他所有点访问到
	// https://www.luogu.com.cn/problem/P2341
	// 能到其它所有点 https://codeforces.com/problemset/problem/1777/E
	// - Tarjan 写法 https://codeforces.com/problemset/submission/1777/204187501
	numCanBeVisitedFromAll := func() int {
		clear(vis)
		lastComp := allScc[len(allScc)-1]
		rdfs(lastComp[0]) // Parcurge pe graful transpus
		for _, b := range vis {
			// Graful original nu este conex
			if !b {
				return 0
			}
		}
		return len(lastComp)
	}
	_ = numCanBeVisitedFromAll

	return allScc, sid
}

// SCC Tarjan
// Suportă bucle proprii și muchii multiple
// Constanta este puțin mai mică decât Kosaraju (testele pe AtCoder arată că pentru date de 5e5, Tarjan este mai rapid cu aproximativ 100ms față de Kosaraju)
// Pe CF cam la fel: Kosaraju 436ms https://codeforces.com/problemset/submission/1900/234527101
//                   Tarjan   451ms https://codeforces.com/problemset/submission/1900/234526944
// - Se estimează că este din cauza overhead-ului stivei de recursie (stiva de recursie pe 64 de biți consumă mai multă memorie decât pe 32 de biți, mai ușor de cache miss)
// https://en.wikipedia.org/wiki/Tarjan%27s_strongly_connected_components_algorithm
// https://oi-wiki.org/graph/scc/#tarjan
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/TarjanSCC.java.html
// https://stackoverflow.com/questions/32750511/does-tarjans-scc-algorithm-give-a-topological-sort-of-the-scc
// 与最小割结合 https://www.luogu.com.cn/problem/P4126
func (*graph) sccTarjan(g [][]int) ([][]int, []int) {
	// low(v) este definit ca minimul dintre următoarele două cazuri:
	// 1. dfn[v]
	// 2. dfn-ul nodurilor către care pointează muchiile înapoi din subtree(v), adică prin exact o muchie care nu este în arborele DFS, dfn-ul nodurilor care pot ajunge la subtree(v)
	allScc := [][]int{}
	dfn := make([]int, len(g)) // valoarea începe de la 1
	now := 0
	st := []int{}
	var tarjan func(int) int
	tarjan = func(v int) int {
		now++
		dfn[v] = now
		lowV := now
		st = append(st, v)
		for _, w := range g[v] {
			if dfn[w] == 0 {
				lowW := tarjan(w)
				lowV = min(lowV, lowW)
			} else { // dfn[w] > 0
				// Dacă acum dfn[w] != inf, înseamnă că w este în st, atunci găsim muchia v-w de la v către nodul său strămoș, folosim dfn[w] pentru a actualiza lowV
				// De fapt, nu este nevoie să verificăm dfn[w] != inf, putem lua direct min
				lowV = min(lowV, dfn[w])
			}
		}
		if dfn[v] == lowV { // Nu poți ajunge de la v la niciun strămoș al lui v
			scc := []int{}
			for {
				w := st[len(st)-1]
				st = st[:len(st)-1]
				// Evită ca punctul v din alt subarbore al arborelui de căutare, prin muchii transversale, să actualizeze greșit dfn[w] la lowV (notează că dfn[w] sunt toate mai mici decât valorile dfn ale punctelor parcurse ulterior)
				dfn[w] = math.MaxInt // Echivalent cu inStack[w] = false
				scc = append(scc, w) // Dacă vrei doar să calculezi sid, poți scrie aici sid[w] = sccCnt
				if w == v {
					break
				}
			}
			allScc = append(allScc, scc) // sccCnt++
		}
		return lowV
	}
	for i, timestamp := range dfn {
		if timestamp == 0 {
			tarjan(i)
		}
	}

	// Deoarece fiecare componentă tare conexă este calculată după ce toate componentele sale succesor tare conexe au fost calculate
	// allScc obținut mai sus este ordinea inversă a ordinii topologice
	slices.Reverse(allScc)

	// Contracția punctelor
	sid := make([]int, len(g))
	for i, scc := range allScc {
		// 还可以汇合同一个 SCC 的权值等 ...
		for _, v := range scc {
			sid[v] = i
		}
	}

	g2 := make([][]int, len(allScc))
	deg := make([]int, len(allScc))
	for v, ws := range g {
		v = sid[v]
		for _, w := range ws {
			w = sid[w]
			if v != w {
				g2[v] = append(g2[v], w)
				deg[w]++
			}
		}
	}

	return allScc, sid
}

// Gabow's algorithm
// 常数比 Kosaraju 大
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/GabowSCC.java.html

// 2-Satisfiability (2-SAT)
// https://oi-wiki.org/graph/2-sat/
// https://cp-algorithms.com/graph/2SAT.html
// https://zhuanlan.zhihu.com/p/50211772
// todo https://www.luogu.com.cn/blog/85514/post-2-sat-xue-xi-bi-ji
// 讲解+套题 https://codeforces.com/blog/entry/16205
// 2-SAT 总结 by kuangbin https://www.cnblogs.com/kuangbin/archive/2012/10/05/2712429.html
// NOTE: 一些建边的转换：
//       A 为真          (A)     ¬A⇒A     注：假可以推出一切   或者说：真不能推出假，假可以推出真
//       A 为假          (¬A)    A⇒¬A     同上
//       A 为真 B 就为真          A⇒B, ¬B⇒¬A
//       A 为假 B 就为假          ¬A⇒¬B, B⇒A
//       A,B 至少存在一个 (A|B)    ¬A⇒B, ¬B⇒A 意思是一个为假的时候，另一个一定为真 https://www.luogu.com.cn/problem/P4782
//       A,B 不能同时存在 (¬A|¬B)  A⇒¬B, B⇒¬A 就是上面的式子替换了一下（一个为真，另一个一定为假）
//       A,B 必须且只一个 (A^B)    A⇒¬B, B⇒¬A, ¬A⇒B, ¬B⇒A
//       A,B 同时或都不在 (¬(A^B)) A⇒B, B⇒A, ¬A⇒¬B, ¬B⇒¬A
// 模板题 https://www.luogu.com.cn/problem/P4782
// https://codeforces.com/problemset/problem/468/B 2000 建边练习 
// https://codeforces.com/problemset/problem/1971/H 2100 建边练习 
// 定义 Ai 表示「选 Xi」，这样若两个旗子 i j 满足 |Xi-Xj|<D 时，就相当于 Ai Aj 至少一个为假。其他情况类似 
// - https://atcoder.jp/contests/practice2/tasks/practice2_h
// https://codeforces.com/problemset/problem/568/C 2600
// https://codeforces.com/problemset/problem/1657/F 2600
func (G *graph) twoSAT(n int) []bool {
	// g 分为左右两部，左部 [0,n-1] 的点表示 x 为假的状态，右部 [n,2*n-1] 的点表示 x 为真的状态
	// 我们要做的，就是把状态连起来
	// 比如根据题意，若 x 为真，可以推出 y 为假
	// 就是添加一条 x+n 到 y 的有向边（以及逆否命题的边，见下）
	// 建好图后，求 SCC
	// 如果发现 x 和 x+n 在同一个 SCC 中，说明 x 为真和 x 为假同时成立，矛盾！
	// 如果不矛盾，我们还可以知道 x 是真还是假（见下）
	g := make([][]int, n*2)

	// 通过题意挖掘出如下性质（a b 为 0/1 表示假/真）
	//     x=a ⇒ y=b
	// 这同时意味着，其逆否命题也成立
	//     y=b^1 ⇒ x=a^1
	// 注：如果原命题及其逆否命题成对出现，那么只需要对原命题连边
	// https://codeforces.com/contest/1971/problem/H
	addEdge := func(x, a, y, b int) {
		x--
		y--
		v, w := x+a*n, y+b*n
		g[v] = append(g[v], w)
		v, w = y+(b^1)*n, x+(a^1)*n
		g[v] = append(g[v], w)
	}

	// 通过题意挖掘出如下性质（a b 为 0/1 表示假/真）
	//     x=a 和 y=b 两个条件至少一个成立
	// 用编程语言来说就是 x==a || y==b 成立
	// 比如 a=b=1，那么 x 为假可以推出 y 为真，y 为假可以推出 x 为真
	// 即 addEdge(x,a^1,y,b)
	// 推论：
	// 令 a=0，即 addEdge(x,1,x,0)，表示 x 恒为假
	// 令 a=1，即 addEdge(x,0,x,1)，表示 x 恒为真
	// https://www.luogu.com.cn/problem/P4782
	// https://codeforces.com/contest/1971/problem/H addClause(abs(a),a>0,abs(b),b>0)
	addClause := func(x int, a bool, y int, b bool) {
		va := 0
		if a {
			va = 1
		}
		vb := 0
		if b {
			vb = 1
		}
		addEdge(x, va^1, y, vb)
	}

	// read input & addEdge ...

	_, sid := G.sccTarjan(g)
	ans := make([]bool, n)
	for i, id := range sid[:n] {
		// x 和 ¬x 处于同一个 SCC 时无解（因为 x ⇔ ¬x）
		if id == sid[i+n] {
			return nil
		}
		// 由于假可以推出全部，所以：
		// sid[x] < sid[¬x] ⇔ (¬x ⇒ x) ⇔ x 为真
		// sid[x] > sid[¬x] ⇔ (x ⇒ ¬x) ⇔ x 为假
		ans[i] = id < sid[i+n]
	}

	_ = addClause
	return ans
}

// 基环树（环套树），英文名叫 pseudotree，基环树森林叫 pseudoforest
// https://en.wikipedia.org/wiki/Pseudoforest
// 对于内向基环树，由于每个点的出度均为一，可以用 []int 来表示图
// 基环树的讲解可以看一下我的这篇题解 https://leetcode.cn/problems/maximum-employees-to-be-invited-to-a-meeting/solution/nei-xiang-ji-huan-shu-tuo-bu-pai-xu-fen-c1i1b/
// 如果题目涉及到基环树上的路径，用倍增会更简单
// todo https://www.luogu.com.cn/blog/user52918/qian-tan-ji-huan-shu
// todo 题单 https://www.luogu.com.cn/blog/ShadderLeave/ji-huan-shu-bi-ji
//
// LC684 并查集更简单 https://leetcode.cn/problems/redundant-connection/
// LC2876 每个点能访问到的点的个数 https://leetcode.cn/problems/count-visited-nodes-in-a-directed-graph/
// LC2127 https://leetcode.cn/problems/maximum-employees-to-be-invited-to-a-meeting/
// LC2359 单源最短路 https://leetcode.cn/problems/find-closest-node-to-given-two-nodes/ 这题样例没有给环的例子
// todo LC2836 https://leetcode.cn/problems/maximize-value-of-function-in-a-ball-passing-game
// - 加强版 https://codeforces.com/problemset/problem/702/E 2100
// - 更简单的做法是倍增
// 统计每个环的长度 LC2360 https://leetcode.cn/problems/longest-cycle-in-a-graph/
// - https://codeforces.com/problemset/problem/1833/E 1600
// - https://codeforces.com/problemset/problem/711/D 1900
// https://codeforces.com/problemset/problem/1670/C 1400 无向图
// https://codeforces.com/problemset/problem/131/D  1600 【无向图 建反图】
// https://codeforces.com/problemset/problem/1530/D 1600 把基环树拆分成若干条链，然后把这些链合并成一个大环 
// https://codeforces.com/problemset/problem/1873/H 1700 复杂分类讨论
// https://codeforces.com/problemset/problem/1027/D 1700
// https://codeforces.com/problemset/problem/1770/D 2000
// https://codeforces.com/problemset/problem/1335/F 2200
// https://codeforces.com/problemset/problem/1907/G 2200
// https://codeforces.com/problemset/problem/1200/F 2300 拆点
// https://codeforces.com/problemset/problem/835/F 2500 去掉（基环上的）一条边后的最小直径 前后缀分解 环形问题 形状设计
// https://codeforces.com/problemset/problem/875/F 2500 最小生成基环树
// https://codeforces.com/problemset/problem/1270/G 2700 构造 建图
// https://codeforces.com/problemset/problem/235/D 3000 期望
// https://atcoder.jp/contests/abc357/tasks/abc357_e 内向基环树简单路径个数
// https://atcoder.jp/contests/abc266/tasks/abc266_f
// - 如果不是基环树，可以边双缩点，用大小 > 1 的点分割树，把不同的连通块标记不同的 ID
// https://atcoder.jp/contests/agc004/tasks/agc004_d
// https://ac.nowcoder.com/acm/contest/9977/c 删除一条边使得直径最长
// [IOI2008] 岛屿 https://www.luogu.com.cn/problem/P4381
// todo [NOI2013] 快餐店 https://www.luogu.com.cn/problem/P1399
func (*graph) pseudotree(g []int) { // g 为内向基环树（森林）
	deg := make([]int, len(g)) // g 上每个节点的入度
	for _, w := range g {
		deg[w]++
	}

	// 拓扑排序，剪掉 g 上的所有树枝
	// 拓扑排序后 deg 值为 1 的点必定在基环上，为 0 的点必定在树枝上
	// 注：拓扑排序时还可以做 DP，比如给树枝上的每个点标记反向深度
	rg := make([][]int, len(g)) // g 的反图（外向基环树）
	q := []int{}
	for i, d := range deg {
		if d == 0 {
			//f[i] = 1
			q = append(q, i)
		}
	}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		w := g[v]
		// 顺便建反图（在这里建反图可以避免加入基环上的边）
		rg[w] = append(rg[w], v)
		//f[v] += a[v]
		//f[w] = max(f[w], f[v])
		if deg[w]--; deg[w] == 0 {
			q = append(q, w)
		}
	}

	// 在反图上遍历入环点+树枝
	// 由于考虑了入环点，所以可以遍历到基环树上的所有点
	var rdfs func(int, int)
	rdfs = func(v, depth int) {
		// ...
		for _, w := range rg[v] {
			rdfs(w, depth+1)
		}
	}

	// 注意可能有多棵基环树
	for start, d := range deg {
		if d == 0 {
			continue
		}

		// 收集基环上的点
		ring := []int{start}
		for v := g[start]; v != start; v = g[v] {
			deg[v] = 0
			ring = append(ring, v)
		}

		// 遍历基环
		// 特别注意基环大小小于 3 的特殊情况
		for _, v := range ring {
			rdfs(v, 0)
		}
	}

	{
		// EXTRA: 无向图的情况
		// 去掉树枝后，剩余点的度数均超过 1
		var n int
		g := make([][]int, n)
		deg := make([]int, len(g))
		//for range len(g) {
		//  var v, w int
		//	Fscan(in, &v, &w)
		//	v--
		//	w--
		//	g[v] = append(g[v], w)
		//	g[w] = append(g[w], v)
		//	deg[v]++
		//	deg[w]++
		//}

		branchQueue := []int{}
		for i, d := range deg {
			if d == 1 {
				branchQueue = append(branchQueue, i)
			}
		}
		for len(branchQueue) > 0 {
			v := branchQueue[0]
			branchQueue = branchQueue[1:]
			for _, w := range g[v] {
				if deg[w]--; deg[w] == 1 {
					branchQueue = append(branchQueue, w)
				}
			}
		}

		// 求一个基环
		// https://codeforces.com/problemset/problem/835/F 2500
		cycle := []int{}
		//cycleWt := []int{} // 带权基环树，基环边权
		for start, d := range deg {
			if d > 1 {
				pre := -1
				cur := start
				for {
					cycle = append(cycle, cur)
					// 找下一个点
					for _, nxt := range g[cur] {
						if nxt != pre && deg[nxt] > 1 {
							// 带权基环树，在这里记录 cur-nxt 的边权
							//cycleWt = append(cycleWt, e.wt)
							pre = cur
							cur = nxt
							break
						}
					}
					if cur == start { // 下一个点是起点
						break
					}
				}
				break // 找到了基环（如果求多个基环，就改成把 cycle 加到 cycles 中）
			}
		}

		var curRoot int
		_ = curRoot
		// v 到 curRoot 的距离为 d
		var dfsBranch func(int, int, int) int
		dfsBranch = func(v, fa, d int) int {
			size := 1
			for _, w := range g[v] {
				if w != fa && deg[w] < 2 {
					sz := dfsBranch(w, v, d+1)
					size += sz
				}
			}
			return size
		}

		// 也可以遍历 cycle    for i, root := range cycle { ... }
		size := 0
		for root, d := range deg {
			if d > 1 { // root 在基环上
				curRoot = root
				sz := dfsBranch(root, -1, 0)
				size += sz
			}
		}

		// 其他
		{
			// 遍历基环（一般是求长度）
			vis := make([]bool, len(g))
			var f func(int) int
			f = func(v int) int {
				vis[v] = true
				size := 1
				for _, w := range g[v] {
					if !vis[w] && deg[w] > 1 {
						size += f(w)
					}
				}
				return size
			}
			for root, b := range vis {
				if !b && deg[root] > 1 {
					sz := f(root)
					// do sz ...
					_ = sz
				}
			}

			// 效率更高的非递归写法
			// 见 https://leetcode.cn/problems/longest-cycle-in-a-graph/solution/nei-xiang-ji-huan-shu-zhao-huan-li-yong-pmqmr/
			var to []int // 有向图无向图都可以
			time := make([]int, len(to))
			clock := 1
			for x, t := range time {
				if t > 0 { // 已访问
					continue
				}
				for t0 := clock; x >= 0; x = to[x] {
					if time[x] > 0 {
						if time[x] >= t0 { // 如果 < t0 意味着当前走的是树枝
							// 注：记录每个时间对应的节点，那么从 time[x] 到 clock-1 的点按顺序都在环上
							sz := clock - time[x]
							// do sz ...
							_ = sz
						}
						break
					}
					time[x] = clock
					clock++
				}
			}
		}

		{
			// EXTRA：给每个树枝编号
			ids := make([]int, n)
			id := 0
			var f func(int, int)
			f = func(v, fa int) {
				ids[v] = id
				for _, w := range g[v] {
					if w != fa && deg[w] < 2 {
						f(w, v)
					}
				}
			}
			for i, d := range deg {
				if d > 1 {
					id++
					f(i, -1)
				}
			}
		}
	}
}

// 网格图上的基环树
// 输入一个由上下左右箭头组成的网格图
// a[i][j] 表示第 i 行第 j 列的方向，0123 分别表示上下左右
// 例如这张图：https://assets.leetcode-cn.com/aliyun-lc-upload/uploads/2020/02/29/grid2.png
// - 注意图中有一个大小为 6 的基环
// 问：从网格图中的哪个坐标出发，可以访问到的不同坐标数最多？（不含出界坐标）
// 返回三个数：坐标个数、起点行坐标、起点纵坐标（从 0 开始）
// 如果有多个符合要求的起点坐标，返回最小字典序（取行坐标小的起点，行坐标相等的起点取纵坐标小的）
func (*graph) pseudotreeGrid(a [][]int) []int {
	n, m := len(a), len(a[0])
	type pair struct{ x, y int }
	dir4 := []pair{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	deg := make([][]int, n)
	for i := range deg {
		deg[i] = make([]int, m)
	}

	g := make([][]pair, n)
	for i, row := range a {
		g[i] = make([]pair, m)
		for j, v := range row {
			d := dir4[v]
			x, y := i+d.x, j+d.y
			if x < 0 || x >= n || y < 0 || y >= m {
				x, y = i, j // 出界指向自己，从而保证网格图是一棵内向基环树
			}
			g[i][j] = pair{x, y}
			deg[x][y]++
		}
	}

	rg := make([][][]pair, n)
	for i := range rg {
		rg[i] = make([][]pair, m)
	}
	q := []pair{}
	for i, row := range deg {
		for j, d := range row {
			if d == 0 {
				q = append(q, pair{i, j})
			}
		}
	}
	for len(q) > 0 {
		from := q[0]
		q = q[1:]
		to := g[from.x][from.y]
		if to.x < 0 {
			continue
		}
		x, y := to.x, to.y
		rg[x][y] = append(rg[x][y], from)
		if deg[x][y]--; deg[x][y] == 0 {
			q = append(q, to)
		}
	}

	var ans, ansI, ansJ int
	var rdfs func(int, int, int)
	rdfs = func(x, y, depth int) {
		if depth > ans || depth == ans && (x < ansI || x == ansI && y < ansJ) {
			ans, ansI, ansJ = depth, x, y
		}
		for _, from := range rg[x][y] {
			rdfs(from.x, from.y, depth+1)
		}
	}
	for i0, row := range deg {
		for j0, d := range row {
			if d == 0 {
				continue
			}
			ring := []pair{{i0, j0}}
			for p := g[i0][j0]; p.x != i0 || p.y != j0; p = g[p.x][p.y] {
				deg[p.x][p.y] = 0
				ring = append(ring, p)
			}
			for _, p := range ring {
				rdfs(p.x, p.y, len(ring))
			}
		}
	}
	return []int{ans, ansI, ansJ}
}

// yy 的东西：
// n 点 n+1 条边（双环树）
// 分类讨论，多加的一条边在哪：
// - 这条边的两个点在同一个树枝上：再形成一个基环（再细分，可以讨论 LCA 是否在基环上）
// -- 真桥、割点
// - 不在同一个树枝上：两个环，共享一条环上的路径
// - 树枝连基环：同上
// - 基环上两点相连
// -- 伪桥
// 性质：
// - 直径？
// - 任意两点最短路？
// - MST？
// - 最大独立集
// - 最小点覆盖
// 变形：
// - 这条边加在基环树的哪里，从而满足<?>性质/最优化<?>

// 圆方树的内容在上面

// 弦图：任意长度大于 3 的环都有一个弦（连接环中不相邻两点的边）的图称为弦图
// 单纯点 完美消除序列
// 最大势算法 Maximum Cardinality Search (MCS) http://www.ii.uib.no/~pinar/MCS-M.pdf
// https://oi-wiki.org/graph/chord/
// https://www.luogu.com.cn/blog/hsfzLZH1/chord-graph

// 寻找一个子图，要么其是一个 k-团，要么其每个顶点都至少有 k 个邻居（度不小于 k）
// https://codeforces.com/contest/1439/problem/B
func (*graph) findPseudoClique(g []map[int]bool, k int) []int {
	n := len(g)
	deg := make([]int, n)
	for i, vs := range g {
		deg[i] = len(vs)
	}

	left := n
	del := make([]bool, n)
	q := []int{}
	for i, d := range deg {
		if d < k {
			del[i] = true
			q = append(q, i)
		}
	}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		left--
		if deg[v] == k-1 {
			// 检查 v 和它的小伙伴们(邻居)能否组成 k-团
			clique := []int{}
			for w := range g[v] {
				if deg[w] >= k-1 {
					clique = append(clique, w)
				}
			}
			if len(clique) == k-1 {
				for i, v := range clique {
					for _, w := range clique[:i] {
						if !g[v][w] {
							goto deleteV
						}
					}
				}
				clique = append(clique, v)
				return clique
			}
		}
	deleteV:
		deg[v] = 0
		for w := range g[v] {
			if deg[w]--; deg[w] < k && !del[w] {
				del[w] = true
				q = append(q, w)
			}
		}
	}

	if left == 0 {
		return nil
	}

	pseudoClique := make([]int, 0, left)
	for i, d := range del {
		if !d {
			pseudoClique = append(pseudoClique, i)
		}
	}
	return pseudoClique
}

// 团 clique
// 图 G 中的团和图 G 的补图中的独立集是一一对应的
// 图 G 中的独立集和图 G 的补图中的团是一一对应的（等价说法）
// https://en.wikipedia.org/wiki/Clique_(graph_theory)
//
// 求最大权独立集 maximal weight independent set (MWIS)    节点的独立集     注意独立集不能有自环
// https://en.wikipedia.org/wiki/Clique_problem
// 另见 Bron–Kerbosch 算法 https://en.wikipedia.org/wiki/Bron%E2%80%93Kerbosch_algorithm
// Measure and Conquer: A Simple O(2^0.288n) Independent Set Algorithm http://citeseerx.ist.psu.edu/viewdoc/download?doi=10.1.1.321.6920&rep=rep1&type=pdf
//
// https://codeforces.com/problemset/problem/1105/E 2200
// https://codeforces.com/problemset/problem/1767/E 2500 最小点覆盖 = 所有点 - 最大独立集
func (*graph) maximalWeightIndependentSet(g []int, a []int) int {
	// g 为状压后的邻接矩阵
	// a 为点权
	// 返回最大权独立集
	// 时间复杂度分析见下面的 maximalCliques
	memo := map[int]int{0: 0}
	// s 表示剩余节点集合
	var dfs func(int) int
	dfs = func(s int) int {
		if v, ok := memo[s]; ok {
			return v
		}
		tz := bits.TrailingZeros(uint(s))
		lb := 1 << tz
		res := dfs(s ^ lb) // 不选 tz
		if g[tz]&lb == 0 { // tz 无自环，可以选
			// 所有与 tz 相邻的节点都不能选，从 s 中去掉
			// tz 我们选了，后面无需考虑，也从 s 中去掉
			res = max(res, dfs(s&^g[tz]^lb)+a[tz]) // 如果只算点的个数，把 a[tz] 改成 1
		}
		memo[s] = res
		return res
	}
	ans := dfs(1<<len(g) - 1)
	return ans
}

// 一种求最大团的做法，适用于点数不超过 50 的图
// 传入的 g 为状压后的邻接矩阵（对于最大独立集来说，g 是补图）
// 定义 f(s) 为 s 的所有子集中最大团的大小
// 则转移时要么不取 lowbit，要么取 lowbit 并去掉不与 lowbit 相邻的点（包括 lowbit）
// 将这一过程记忆化可大幅减少运行时间，理由如下：
// 由于每次都会去掉 lowbit，所以至多 k=len(g)/2 次递归后会进入二进制右半部分没有 1 的状态
// 前 k 次递归过程视作一棵二叉树，耗时为 O(2^k)
// 后 k 次递归过程记忆化占主导，耗时也为 O(2^k)
// 需要注意的是，前 k 次递归的结果是否记忆化并不重要，因为这部分只有 O(2^k) 个状态
// 总的来说，记忆化将计算量由原来的「二叉树规模」变成了「meet in the middle 规模」
// 注：求最大独立集等价于求补图的最大团 maximal cliques (MC)
func (*graph) maximalCliques(g []int, a []int) int {
	memo := map[int]int{0: 0}
	var dfs func(int) int
	dfs = func(s int) int {
		if v, ok := memo[s]; ok {
			return v
		}
		tz := bits.TrailingZeros(uint(s))
		memo[s] = max(dfs(s&(s-1)), dfs(s&g[tz])+a[tz]) // 如果只算点的个数把 a[tz] 改成 1
		return memo[s]
	}
	ans := dfs(1<<len(g) - 1)
	return ans
}

// todo 极大团计数
// 分团覆盖问题 Clique cover
// https://en.wikipedia.org/wiki/Clique_cover

// todo 图的同构
// 树的同构见 graph_tree.go

// 支配树 Lengauer−Tarjan 算法
// https://en.wikipedia.org/wiki/Dominator_(graph_theory)
// https://oi-wiki.org/graph/dominator-tree/
// todo https://www.luogu.com.cn/blog/Zenislt/qian-tan-zhi-pei-shu-lengauer-tarjan-algorithm
// todo 模板题 https://www.luogu.com.cn/problem/P5180
//  https://www.luogu.com.cn/problem/P2597

// 弦图：任意长度大于 3 的环都有一个弦（连接环中不相邻两点的边）的图称为弦图
// 单纯点 完美消除序列
// 最大势算法 Maximum Cardinality Search (MCS) http://www.ii.uib.no/~pinar/MCS-M.pdf
// https://oi-wiki.org/graph/chord/
// https://www.luogu.com.cn/blog/hsfzLZH1/chord-graph

// 三元环计数/判定 O(m√m)
// 三元环一定由 v-w、w-u 和 v-u 组成，暴力枚举 v-w-u，然后判断 u 是否为 v 的出点
// 因此枚举的复杂度为 ∑in[w]*out[w]
// 直接枚举肯定不行，不妨给边定向：度数大的指向度数小的，或者度数相同时编号小的指向编号大的（全序，从而得到一个 DAG）
// 考察枚举中的 w：若 deg[w]>√m，由于度数超过 √m 的点的个数至多为 O(√m)，根据定向规则，w 的入度也至多为 O(√m)；
//               若 deg[w]<=√m，由于 w 的邻边数量就是 deg[w]，所以入度也至多为 O(√m)
// 因此，这种定向方式保证了枚举中的 w 的入度至多为 O(√m)，从而总体复杂度为 ∑in[w]*out[w] < √m*∑out[w] < √m*m
// 注：若定向时从度数小的指向度数大的，同样地，w 的出度至多为 O(√m)，复杂度亦为 O(m√m)
// 讲解+题目 https://blog.nowcoder.net/n/9bfaeb850d6f4df6b257ffcf8e5889dd
// https://www.luogu.com.cn/blog/KingSann/fou-chang-yong-di-hei-ke-ji-san-yuan-huan-post
// https://www.luogu.com.cn/blog/i207M/san-yuan-huan-ji-shuo-xue-xi-bi-ji
// https://www.cnblogs.com/Khada-Jhin/p/10143074.html
// https://cdn.luogu.com.cn/upload/image_hosting/4ty1215p.png
// http://acm.hdu.edu.cn/showproblem.php?pid=6184
// 模板题 https://leetcode.cn/problems/paths-in-maze-that-lead-to-same-room/
func (*graph) countCycle3(n int, edges [][2]int) (ans int) {
	deg := make([]int, n)
	for _, e := range edges {
		v, w := e[0], e[1]
		v--
		w--
		deg[v]++
		deg[w]++
	}
	g := make([][]int, n)
	for _, e := range edges {
		v, w := e[0], e[1]
		v--
		w--
		if deg[v] > deg[w] || deg[v] == deg[w] && v > w {
			v, w = w, v
		}
		g[v] = append(g[v], w)
	}

	vis := make([]int, n)
	for i := range vis {
		vis[i] = -1
	}
	for v, ws := range g {
		for _, w := range ws {
			vis[w] = v // 这样写可以不用 reset vis
		}
		for _, w := range ws {
			for _, u := range g[w] {
				if vis[u] == v {
					ans++
				}
			}
		}
	}
	return
}

// 四元环计数/判定 O(m√m)
// 同三元环那样定向，将四元环拆成左右各两条边，这两条边为一条无向边和一条有向边，然后统计无向+有向的对数
// 具体参见 https://blog.csdn.net/weixin_43466755/article/details/112985722
// https://cdn.luogu.com.cn/upload/image_hosting/4ty1215p.png
// https://www.luogu.com.cn/blog/i207M/san-yuan-huan-ji-shuo-xue-xi-bi-ji
// 转换成判定 https://codeforces.com/problemset/problem/1468/M
func (*graph) countCycle4(n int, edges [][2]int) (ans int) {
	g := make([][]int, n)
	deg := make([]int, n)
	for _, e := range edges {
		v, w := e[0], e[1]
		v--
		w--
		g[v] = append(g[v], w)
		g[w] = append(g[w], v)
		deg[v]++
		deg[w]++
	}

	less := func(v, w int) bool { return deg[v] < deg[w] || deg[v] == deg[w] && v < w }

	g2 := make([][]int, n)
	for v, ws := range g {
		for _, w := range ws {
			if less(v, w) {
				g2[v] = append(g2[v], w)
			}
		}
	}

	cnt := make([]int, n)
	for v, ws := range g {
		for _, w := range ws {
			for _, u := range g2[w] {
				if less(v, u) {
					ans += cnt[u]
					cnt[u]++
				}
			}
		}
		for _, w := range ws {
			for _, u := range g2[w] {
				if less(v, u) {
					cnt[u] = 0
				}
			}
		}
	}
	return
}

// 五元环
// https://blog.csdn.net/weixin_30563319/article/details/96009073
// https://nanti.jisuanke.com/t/A1644

// 拟阵 Matroid
// https://en.wikipedia.org/wiki/Matroid
// todo 拟阵与最优化问题 https://www.luogu.com.cn/blog/cpp/ni-zhen-yu-zui-you-hua-wen-ti

// 仙人掌所有顶点所处环的最小顶点和最大顶点
// -1 表示不在环上
// https://codeforces.com/problemset/problem/901/C
// 与 FWT 结合 https://codeforces.com/problemset/problem/1218/D
func (*graph) cactusDFS(g [][]int, n int) [][2]int {
	minMax := make([][2]int, n)
	for i := range minMax {
		minMax[i] = [2]int{-1, -1}
	}
	vis := make([]int8, n)
	fa := make([]int, n)
	var f func(int)
	f = func(v int) {
		vis[v] = 1
		for _, w := range g[v] {
			if vis[w] == 0 {
				fa[w] = v
				f(w)
			} else if w != fa[v] && vis[w] == 1 {
				mn, mx := v, v
				for x := v; x != w; {
					x = fa[x]
					if x < mn {
						mn = x
					} else if x > mx {
						mx = x
					}
				}
				minMax[v] = [2]int{mn, mx}
				for x := v; x != w; {
					x = fa[x]
					minMax[x] = [2]int{mn, mx}
				}
			}
		}
		vis[v] = 2
	}
	// 连通图的话直接写 f(0)
	for i, b := range vis {
		if b == 0 {
			f(i)
		}
	}
	return minMax
}

// 另一种写法，基于栈
func (*graph) cactusDFS2(g [][]int, n int) [][2]int {
	minMax := make([][2]int, n)
	for i := range minMax {
		minMax[i] = [2]int{-1, -1}
	}
	vis := make([]int8, n)
	s := []int{}
	var f func(v, fa int)
	f = func(v, fa int) {
		vis[v] = 1
		s = append(s, v)
		for _, w := range g[v] {
			if vis[w] == 0 {
				f(w, v)
			} else if w != fa && vis[w] == 1 {
				mn, mx := w, w
				for i := len(s) - 1; s[i] != w; i-- {
					x := s[i]
					if x < mn {
						mn = x
					} else if x > mx {
						mx = x
					}
				}
				minMax[w] = [2]int{mn, mx}
				for i := len(s) - 1; s[i] != w; i-- {
					x := s[i]
					minMax[x] = [2]int{mn, mx}
				}
			}
		}
		s = s[:len(s)-1]
		vis[v] = 2
	}
	// 连通图的话直接写 f(0, -1)
	for i, b := range vis {
		if b == 0 {
			f(i, -1)
		}
	}
	return minMax
}

/*
misc

反复迭代 a <- a + a%10

https://codeforces.com/problemset/problem/1714/E 1400
https://codeforces.com/problemset/problem/1848/D 2200

0 0
5 0

1 2
2 4
3 6
4 8
6 12
7 14
8 16
9 18

11 12
12 14
13 16
14 18
16 2
17 4
18 6
19 8

变形：还有 k 次 +1 操作
*/

// 关于网络流的内容，见 graph_flow.go
