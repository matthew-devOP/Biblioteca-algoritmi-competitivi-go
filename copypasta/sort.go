package copypasta

import (
	"bytes"
	"math"
	"slices"
	"sort"
)

/*
【Listă de probleme】Algoritmi de căutare binară (răspuns binar/minimizarea valorii maxime/maximizarea valorii minime/al K-lea cel mai mic)
https://leetcode.cn/circle/discuss/SqopEo/

https://en.algorithmica.org/hpc/data-structures/binary-search/
BFPRT https://en.wikipedia.org/wiki/Median_of_medians
Construirea celui mai rapid algoritm de sortare în Go https://blog.csdn.net/ByteDanceTech/article/details/124464192
Test de performanță sort.Ints https://codeforces.com/contest/977/submission/75301978

Pentru un interval binar de lungime n, numărul de căutări binare în cel mai rău caz este egal cu lungimea binară a lui n, bits.Len(n)

Testează-ți înțelegerea: ai învățat esența căutării binare?
https://codeforces.com/problemset/problem/1945/E 1700
https://codeforces.com/problemset/problem/1999/G2 1700
https://codeforces.com/problemset/problem/1624/F 2000

LC853 https://leetcode.cn/problems/car-fleet/
Sortare personalizată LC1366 https://leetcode.cn/problems/rank-teams-by-votes/ 1626

### Căutare binară
https://codeforces.com/problemset/problem/600/B 1300
https://codeforces.com/problemset/problem/1538/C 1300
https://codeforces.com/problemset/problem/165/B 1500
https://codeforces.com/problemset/problem/1971/E 1500
https://codeforces.com/problemset/problem/1792/D 1700
https://codeforces.com/problemset/problem/799/C 1800
https://atcoder.jp/contests/abc248/tasks/abc248_d
https://atcoder.jp/contests/abc334/tasks/abc334_d sume prefix

### Răspuns binar: găsire minim
https://codeforces.com/problemset/problem/604/B 1400 există și soluție O(n)
https://codeforces.com/problemset/problem/1701/C 1400
https://codeforces.com/problemset/problem/991/C 1500
https://codeforces.com/problemset/problem/1208/B 1500
https://codeforces.com/problemset/problem/1665/C 1600
https://codeforces.com/problemset/problem/1843/E 1600
https://codeforces.com/problemset/problem/1118/D2 1700
https://codeforces.com/problemset/problem/2110/D 1700 există și soluție O(n+m)
https://codeforces.com/problemset/problem/645/D 1800 există și soluție O(n)
https://codeforces.com/problemset/problem/1073/C 1800
https://codeforces.com/problemset/problem/2037/F 2100

### Răspuns binar: găsire maxim
https://codeforces.com/problemset/problem/670/D2 1500
https://codeforces.com/problemset/problem/760/B 1500
https://codeforces.com/problemset/problem/812/C 1500 înregistrează simultan un subprodus
https://codeforces.com/problemset/problem/1610/C 1600
https://codeforces.com/problemset/problem/1856/C 1600 poate fi rezolvată și fără binar
https://codeforces.com/problemset/problem/1946/C 1600
https://codeforces.com/problemset/problem/1260/D 1900 uniune de intervale
https://codeforces.com/problemset/problem/1996/F 1900 valoare indirectă binară
https://atcoder.jp/contests/abc227/tasks/abc227_d 1643=CF1954
- https://leetcode.cn/problems/maximum-running-time-of-n-computers/
https://atcoder.jp/contests/abc229/tasks/abc229_g
https://www.luogu.com.cn/problem/P1083 [NOIP 2012 提高組] Împrumutare săli de clasă
https://www.luogu.com.cn/problem/P5937

### Valoare indirectă binară
Pentru a garanta actualizarea răspunsului în orice situație, trebuie să adăugăm unu la limita superioară
https://codeforces.com/problemset/problem/2038/B 2100
https://atcoder.jp/contests/abc389/tasks/abc389_e
https://www.luogu.com.cn/problem/P1314

### Minimizarea valorii maxime (binar pe limita superioară upper, dacă îndeplinește cerințele, de exemplu toate elementele devin <= upper returnează true, altfel returnează false, adică dacă îndeplinește cerințele micșorăm right, altfel mărim left)
Ca și cum am folosi un capac pentru a comprima valoarea maximă, făcând-o cât mai mică posibil
https://www.lanqiao.cn/problems/5129/learning/?contest_id=144
https://codeforces.com/problemset/problem/1840/D 1400
https://codeforces.com/problemset/problem/2070/C 1500
https://codeforces.com/problemset/problem/883/I 1900 DP
https://codeforces.com/problemset/problem/1918/D 1900
https://codeforces.com/problemset/problem/1837/F 2400
https://codeforces.com/problemset/problem/314/D 2500
https://codeforces.com/problemset/problem/875/E 2600
https://codeforces.com/problemset/problem/505/E 2900 todo revizuire idee
https://www.luogu.com.cn/problem/P2680

### Maximizarea valorii minime (binar pe limita inferioară low+1, dacă îndeplinește cerințele, de exemplu toate elementele devin >= low+1 returnează false, altfel returnează true, pentru motivul acestei returnări vezi mai jos la 【Tehnici de utilizare sort.Search·Prima】)
https://codeforces.com/problemset/problem/1623/C 1600
https://codeforces.com/problemset/problem/2167/E 1600
https://codeforces.com/problemset/problem/460/C 1700
https://codeforces.com/problemset/problem/2046/C 2100
https://codeforces.com/problemset/problem/1550/E 2500
https://codeforces.com/problemset/problem/627/D 2600
https://atcoder.jp/contests/abc374/tasks/abc374_e 1504=CF1849
https://atcoder.jp/contests/abc215/tasks/abc215_f 1853=CF2113
https://www.luogu.com.cn/problem/P3017

### Minimizarea medianei
https://codeforces.com/contest/2008/problem/H 2100

### Maximizarea medianei
https://codeforces.com/problemset/problem/1201/C 1400 poate fi rezolvată și greedy
https://codeforces.com/problemset/problem/1993/D 2200

### Al K-lea cel mai mic/mare (unele probleme pot fi rezolvate și cu heap)
Al k-lea cel mai mic echivalează cu: găsirea celui mai mic x, astfel încât numerele <= x să fie cel puțin k (k pornește de la 1)
Al k-lea cel mai mare echivalează cu: găsirea celui mai mare x, astfel încât numerele >= x să fie cel puțin k (k pornește de la 1)
https://codeforces.com/problemset/problem/912/E 2400
https://codeforces.com/problemset/problem/1983/F 2500
https://codeforces.com/problemset/problem/1446/F 3200
https://atcoder.jp/contests/abc155/tasks/abc155_d 1845 comprehensiv
https://atcoder.jp/contests/abc149/tasks/abc149_e 1905
https://atcoder.jp/contests/arc173/tasks/arc173_a poate fi rezolvată și cu bază nouă

### Programare fracționară 0-1
Problemele sunt menționate mai jos la「search01」

### Căutare binară greu de imaginat (și asta poate fi binară?!)
https://codeforces.com/problemset/problem/1707/A 1600

《Provocare》Exerciții secțiunea 3.1
3258 https://www.luogu.com.cn/problem/P2855 binar valoare minimă
3273 https://www.luogu.com.cn/problem/P2884 binar valoare maximă
3104 https://codeforces.com/gym/101649 D http://poj.org/problem?id=3104 răspuns binar, condiția de verificare este ∑max(0,(ai-t)/k)<=t
3045 https://www.luogu.com.cn/problem/P1842 greedy, sortare după s+w
2976 http://poj.org/problem?id=2976 programare fracționară 0-1
3111 https://codeforces.com/gym/101649 K http://poj.org/problem?id=3111 programare fracționară 0-1
3579 http://poj.org/problem?id=3579 după sortare răspuns binar
3685 http://poj.org/problem?id=3685 binar pe diagonală poate garanta monotonia
2010 https://www.luogu.com.cn/problem/P4952 https://www.luogu.com.cn/problem/P3963
	Algoritm unu: după sortare binar pe mediană, copiază array-ul pe ambele părți pentru nthElement
	Algoritm doi: după sortare folosește două heap-uri pentru a menține suma primelor k elemente prefix și suma ultimelor k elemente sufix, apoi enumerează mediana
3662 https://www.luogu.com.cn/problem/P1948 răspuns binar, condiția de verificare este drum minim 0-1 <=k
1759 http://poj.org/problem?id=1759 transformă formula recursivă în diferență, astfel poți face binar pe B, verificând dacă minimul este nenegativ
3484 https://www.acwing.com/problem/content/122/ binar pe poziție

https://codeforces.com/problemset/problem/1697/D 1900
https://atcoder.jp/contests/abc203/tasks/abc203_d binar ascuns
https://codeforces.com/problemset/problem/1354/D 1900 binar ascuns
https://codeforces.com/problemset/problem/1181/D 2200 problemă bună de transformare

A k-a cea mai mică sumă de subsecvență https://codeforces.com/gym/101234/problem/G https://leetcode.cn/problems/find-the-k-sum-of-an-array/
- Ideea este în soluția mea https://leetcode.cn/problems/find-the-k-sum-of-an-array/solution/zhuan-huan-dui-by-endlesscheng-8yiq/

https://oeis.org/A001768 Numere de sortare: numărul de comparații pentru merge insertion sort pe n elemente
https://oeis.org/A001855 Numere de sortare: numărul maximal de comparații pentru sortarea a n elemente prin inserție binară
https://oeis.org/A003071 Numere de sortare: numărul maximal de comparații pentru sortarea a n elemente prin uniune de liste
https://oeis.org/A036604 Numere de sortare: numărul minimal de comparații necesare pentru a sorta n elemente
*/

// Leagă două array-uri împreună pentru sortare
// Mod de utilizare: sort.Sort(zip{a, b})
type zip struct {
	a []int
	b []int
}

//func (p zip) Less(i, j int) bool { return p.a[i] < p.a[j] || p.a[i] == p.a[j] && p.b[i] < p.b[j] }
func (p zip) Less(i, j int) bool { return p.a[i] < p.a[j] }
func (p zip) Len() int           { return len(p.a) }
func (p zip) Swap(i, j int) {
	p.a[i], p.a[j] = p.a[j], p.a[i]
	p.b[i], p.b[j] = p.b[j], p.b[i]
}

// Înregistrează indicii elementelor interschimbate în timpul procesului de sortare
// r := swapRecorder{a, &[][2]int{}}
// sort.Sort(r)
// Problemă conexă https://codeforces.com/problemset/problem/266/C
type swapRecorder struct {
	sort.IntSlice
	swaps *[][2]int
}

func (r swapRecorder) Swap(i, j int) {
	// La QuickSort i și j pot fi egale
	if i == j {
		return
	}
	*r.swaps = append(*r.swaps, [2]int{i, j})
	r.IntSlice[i], r.IntSlice[j] = r.IntSlice[j], r.IntSlice[i]
}

func sortCollections() {
	{
		var a []int

		// Verifică dacă este secvență non-descrescătoare
		sort.IntsAreSorted(a)
		slices.IsSorted(a)

		// Verifică dacă este secvență strict crescătoare
		sort.SliceIsSorted(a, func(i, j int) bool { return a[i] <= a[j] })
		slices.IsSortedFunc(a, func(x, y int) int { return x - y - 1 })

		// Verifică dacă este secvență non-crescătoare
		sort.IsSorted(sort.Reverse(sort.IntSlice(a)))
		slices.IsSortedFunc(a, func(x, y int) int { return y - x })

		// Verifică dacă este secvență strict descrescătoare
		sort.SliceIsSorted(a, func(i, j int) bool { return a[i] >= a[j] })
		slices.IsSortedFunc(a, func(x, y int) int { return y - x - 1 })

		var x int
		_ = []any{
			sort.SearchInts(a, x),       // indicele primului număr >= x, sau len(a) dacă nu există
			sort.SearchInts(a, x+1),     // indicele primului număr >  x, sau len(a) dacă nu există
			sort.SearchInts(a, x+1) - 1, // indicele ultimului număr <= x, sau -1 dacă nu există
			sort.SearchInts(a, x) - 1,   // indicele ultimului număr <  x, sau -1 dacă nu există
		}

		// Notă: pentru numere floating point se poate folosi Nextafter pentru a calcula următorul float > x
		math.Nextafter(float64(x), math.MaxFloat64)  // pentru x=1, rezultatul este 1.0000000000000002
		math.Nextafter(float64(x), -math.MaxFloat64) // pentru x=1, rezultatul este 0.9999999999999999

		_ = []any{
			sort.SearchInts(a, x+1),          // numărul de elemente <= x
			sort.SearchInts(a, x),            // numărul de elemente <  x
			len(a) - sort.SearchInts(a, x),   // numărul de elemente >= x
			len(a) - sort.SearchInts(a, x+1), // numărul de elemente >  x
		}
	}

	// a este un array non-descrescător cu multe elemente duplicate, returnează numărul de elemente distincte din a
	// Complexitate temporală O(klogn), unde k este numărul de elemente distincte din a
	distinctAsc := func(a []int) (cnt int) {
		for len(a) > 0 {
			cnt++
			i := sort.SearchInts(a, a[0]+1)
			a = a[i:]
		}
		return
	}

	// a este un array non-crescător cu multe elemente duplicate, returnează numărul de elemente distincte din a
	// Complexitate temporală O(klogn), unde k este numărul de elemente distincte din a
	distinctDesc := func(a []int) (cnt int) {
		for len(a) > 0 {
			cnt++
			i := sort.Search(len(a), func(i int) bool { return a[i] < a[0] })
			a = a[i:]
		}
		return
	}

	// În mai multe intervale închise-stânga deschise-dreapta, găsește toate intervalele care se intersectează cu [l,r)
	// https://codeforces.com/problemset/problem/1817/A
	type interval struct{ l, r int }
	searchIntervals := func(a []interval, l, r int) {
		li := sort.Search(len(a), func(i int) bool { return a[i].r > l })
		if li < len(a) && a[li].l < r { // cel puțin un interval
			ri := sort.Search(len(a), func(i int) bool { return a[i].l >= r }) - 1
			leftL := max(l, a[li].l)
			rightR := min(r, a[ri].r)
			if li == ri { // doar un interval [leftL, rightR)
				_ = rightR - leftL

			} else { // mai multe intervale
				// [leftL, a[li].r) + ... + [a[ri].l, rightR)
				midFull := ri - li - 1
				_ = midFull

			}
		}
	}

	// Numărul minim de interschimbări necesare pentru a sorta un array (cu elemente distincte)
	// Metodă: discretizare urmată de căutarea ciclurilor de permutare
	// LC2471 https://leetcode.cn/problems/minimum-number-of-operations-to-sort-a-binary-tree-by-level/
	// https://codeforces.com/problemset/problem/1983/D 1700
	minSwaps := func(a []int) int {
		n := len(a)
		// Construiește inversa P^-1 după discretizarea lui a (b echivalează cu array-ul pos, numărul minim de interschimbări este același)
		b := make([]int, n)
		for i := range b {
			b[i] = i
		}
		slices.SortFunc(b, func(x, y int) int { return a[x] - a[y] })

		ans := n
		for i, v := range b {
			if v < 0 {
				continue
			}
			for b[i] >= 0 {
				nxt := b[i]
				b[i] = -1
				i = nxt
			}
			// După m-1 interschimbări, cele m elemente din acest ciclu sunt sortate
			ans--
		}
		return ans
	}

	// Sortare prin Inserție
	// Problemă conexă LC1536 https://leetcode.cn/problems/minimum-swaps-to-arrange-a-binary-grid/
	insertionSort := func(a []int) {
		n := len(a)
		for i := 1; i < n; i++ {
			v := a[i]
			j := i // se poate folosi și căutare binară pentru a găsi punctul final al ciclului, reducând astfel numărul de comparații
			for ; j > 0 && a[j-1] > v; j-- {
				a[j] = a[j-1]
			}
			a[j] = v
		}
	}

	// Tehnici de utilizare sort.SearchInts
	lowerBound := sort.SearchInts
	upperBound := func(a []int, x int) int { return sort.SearchInts(a, x+1) }
	upperBound = func(a []int, x int) int { return sort.Search(len(a), func(i int) bool { return a[i] > x }) }
	// Intervalul de indici egali cu x: [lowerBound(x), upperBound(x))
	// lowerBound-1 este indicele valorii maxime <x (-1 înseamnă nu există), când există mai multe valori maxime se ia indicele cel mai mare
	// upperBound-1 este indicele valorii maxime <=x (-1 înseamnă nu există), când există mai multe valori maxime se ia indicele cel mai mare

	// Tehnici de utilizare sort.Search · Prima
	// sort.Search(n, f) trebuie să îndeplinească: când x crește, f(x) este mai întâi false apoi true
	// Dacă f(x) este mai întâi true apoi false, și obiectivul este să găsim cel mai mare x pentru care f(x) este true
	// În acest caz putem face binar pe !f(x), rezultatul binar este cel mai mic x pentru care f(x) este false, scăzând 1 obținem cel mai mare x pentru care f(x) este true
	// Deoarece trebuie să scădem 1 din rezultat, limita superioară transmisă la sort.Search trebuie să fie +1
	// O variantă mai simplă este să incrementăm x++ în interiorul f(x), astfel nu mai este nevoie să ajustăm ±1 pentru limita superioară și rezultat
	//
	// Mai jos exemplificăm această tehnică calculând int(sqrt(90)) prin căutare binară
	// Aceasta echivalează cu găsirea celui mai mare x care satisface x*x<=90
	// Definim f(x) să returneze x*x<=90, observăm că aceasta este o f(x) mai întâi true apoi false
	// Putem modifica pentru a verifica f(x+1), adică să folosim rezultatul returnat de f(x+1) în locul lui f(x)
	// În același timp, modificăm f(x) să fie mai întâi false apoi true, adică să returneze x*x>90
	// Astfel rezultatul binar se va opri exact pe cel mai mare x pentru care f(x) originală este true
	sort.Search(10, func(x int) bool {
		x++
		return x*x > 90
	})

	// Desigur, această căutare binară pentru valoarea maximă poate fi scrisă și cu intervalul deschis-stânga închis-dreapta (referință la codul sursă sort.Search)
	search2 := func(n int, f func(int) bool) int {
		// Definim f(0) == true și f(n+1) == false.
		// Invariant: f(l) == true, f(r+1) == false.
		// Avantajul acestei definiții este menționat în comentariul de dinainte de return
		l, r := 0, n
		for l < r {
			mid := int(uint(l+r+1) >> 1) // mid=⌈(l+r)/2⌉, garantând astfel că mid cade în intervalul (l,r]
			// l < mid ≤ r
			if f(mid) {
				l = mid // preserves f(l) == true
			} else {
				r = mid - 1 // preserves f(r+1) == false
			}
		}
		// l == r, f(r+1) == false, and f(l) (= f(r)) == true  =>  answer is l.
		return l
	}

	// Tehnici de utilizare sort.Search · A doua
	// Dacă trebuie să calculăm ceva legat de rezultatul binar
	// Putem înregistra datele relevante când valoarea returnată este true (dacă există mai multe locuri care returnează true, se poate folosi defer pentru simplificare)
	// Astfel evităm recalcularea după terminarea căutării binare
	// Pentru a garanta că se declanșează cel puțin o dată true, în unele cazuri trebuie să adăugăm +1 la limita superioară binară
	// https://codeforces.com/problemset/problem/1100/E

	// Specificare limite inferioare și superioare [l,r)
	searchRange := func(l, r int) int {
		return l + sort.Search(r-l, func(x int) bool {
			x += l
			// ...

			return true
		})
	}

	//

	// Căutare binară pe șiruri de caractere · Prima
	// Șirul are lungime fixă n, intervalul binar de la "aaa...a" la "zzz...z"
	binarySearchS1 := func(n int) []byte {
		up := 1
		for i := 0; i < n; i++ {
			up *= 26
		}
		kthString := func(k int) []byte {
			s := bytes.Repeat([]byte{'a'}, n)
			for i := n - 1; i >= 0 && k > 0; i-- {
				s[i] += byte(k % 26)
				k /= 26
			}
			return s
		}
		kth := sort.Search(up, func(k int) bool {
			s := kthString(k)
			_ = s
			// do s ...

			return true
		})
		return kthString(kth)
	}

	// Căutare binară pe șiruri de caractere · A doua
	// Lungimea șirului nu este fixă, maxim L, intervalul binar de la "a", "b" la "zzz...z"
	binarySearchS2 := func(L int) []byte {
		up := 1
		for i := 0; i < L; i++ {
			up *= 26
		}
		up = (up - 1) / 25 * 26 // calculează numărul de șiruri (suma progresiei geometrice 26 + 26*26 + ... + 26^L)
		kthString := func(k int) []byte {
			s := []byte{}
			for k++; k > 0; k /= 26 {
				k--
				s = append(s, byte('a'+k%26))
			}
			slices.Reverse(s)
			return s
		}
		kth := sort.Search(up, func(k int) bool {
			s := kthString(k)
			_ = s
			// do s ...

			return true
		})
		return kthString(kth)
	}

	//

	// Al k-lea cel mai mic în matrice ordonată
	// Matrice ordonată: fiecare rând și fiecare coloană sunt secvențe non-descrescătoare
	// LC378 https://leetcode.cn/problems/kth-smallest-element-in-a-sorted-matrix/
	// LC719 https://leetcode.cn/problems/find-k-th-smallest-pair-distance/
	kthSmallest := func(a [][]int, k int) int {
		// Notă: k pornește de la 1
		n, m := len(a), len(a[0])
		mn, mx := a[0][0], a[n-1][m-1]
		ans := sort.Search(mx-mn, func(v int) bool {
			v += mn
			cnt := 0
			for i, j := 0, m-1; i < n && j >= 0; {
				if v < a[i][j] {
					j--
				} else {
					cnt += j + 1
					i++
				}
			}
			return cnt >= k
		}) + mn
		return ans
	}

	// A k-a cea mai mică sumă de interval (elementele array-ului sunt nenegative)
	// Fiecare sumă de interval poate fi privită ca un element dintr-o matrice superior triunghiulară ordonată, când elementele array-ului sunt nenegative, această matrice este o secvență non-descrescătoare de la stânga la dreapta și de jos în sus
	// 1508 https://leetcode.cn/problems/range-sum-of-sorted-subarray-sums/
	kthSmallestRangeSum := func(a []int, k int) int {
		// 1 <= k <= n*(n+1)/2
		n := len(a)
		sum := make([]int, n+1)
		for i, v := range a {
			sum[i+1] = sum[i] + v
		}
		ans := sort.Search(sum[n], func(v int) bool {
			cnt := 0
			for l, r := 0, 1; r <= n; {
				if v < sum[r]-sum[l] {
					l++
				} else {
					cnt += r - l
					r++
				}
			}
			return cnt >= k
		})
		return ans
	}

	// A k-a cea mai mică sumă de subset (elementele array-ului sunt nenegative)
	// k pornește de la 1
	// Pe lângă căutarea binară, o altă metodă este folosirea min-heap
	// Inițial inserăm (a[0],0), apoi executăm k-1 operații: extragem vârful heap-ului, inserăm (top.v+a[top.i+1],top.i+1) și (top.v+a[top.i+1]-a[top.i],top.i+1)
	// Cod la https://codeforces.com/gym/101234/submission/116219928
	// https://codeforces.com/gym/101234/problem/G
	kthSubsetSum := func(a []int, k int) int {
		slices.Sort(a)
		// Limita superioară nu va depăși suma primelor log(k) elemente din a
		ans := sort.Search(2e9, func(sum int) bool {
			c := 0
			var dfs func(int, int)
			dfs = func(p, s int) {
				if c >= k || p == len(a) || s+a[p] > sum {
					return
				}
				c++
				dfs(p+1, s+a[p])
				dfs(p+1, s)
			}
			dfs(0, 0)
			return c >= k
		})
		return ans
	}

	//

	// NOTĂ: câți pași să luăm în căutarea binară/ternară pe numere reale:
	// Dacă rezultatul returnat nu este răspunsul final, atenție la impactul erorii asupra răspunsului
	// Datorită acumulării erorilor, la unele probleme eroarea poate avea un impact de până la n=2e5 ori, vezi https://codeforces.com/problemset/problem/578/C
	// Eroarea cauzată de înmulțire vezi https://codeforces.com/problemset/problem/653/D

	// NOTĂ: cel mai bine l și r să fie luați puțin mai largi la stânga și dreapta, pentru a garanta declanșarea logicii relevante
	// Vezi https://codeforces.com/edu/course/2/lesson/6/3/practice/contest/285083/problem/D

	// Căutare binară pe numere reale
	// LC2137 https://leetcode.cn/problems/pour-water-between-buckets-to-make-water-levels-equal/
	// Maximizarea mediei https://codeforces.com/edu/course/2/lesson/6/4/practice/contest/285069/problem/A
	// Programare fracționară 0-1 vezi mai jos
	binarySearchF := func(l, r float64, f func(x float64) bool) float64 {
		// Mai lax
		l--
		r++
		step := int(math.Log2((r - l) / eps)) // eps = 1e-8 este mai sigur (în general zecimale păstrate +2)
		for range step {
			mid := (l + r) / 2
			if f(mid) {
				r = mid // micșorează x
			} else {
				l = mid // mărește x
			}
		}
		return (l + r) / 2
	}

	// Căutare ternară pe numere reale
	// O altă variantă este cu raportul de aur, mai eficientă
	// NOTĂ: produsul mai multor funcții convexe rămâne funcție convexă; similar pentru concave ABC130F
	// https://codeforces.com/blog/entry/60702
	// Problemă șablon https://www.luogu.com.cn/problem/P3382
	// Problemă șablon https://ac.nowcoder.com/acm/contest/64272/c
	// https://codeforces.com/problemset/problem/605/C 2400
	// https://atcoder.jp/contests/abc130/tasks/abc130_f poate fi rezolvată și cu căutare ternară pe întregi
	// Probleme recomandate https://cp-algorithms.com/num_methods/ternary_search.html#toc-tgt-4
	ternarySearchF := func(l, r float64, f func(x float64) float64) float64 {
		// Mai lax
		l--
		r++
		const eps = 1e-8 // zecimale păstrate +2
		step := int(math.Log((r-l)/eps) / math.Log(1.5))
		for range step {
			m1 := l + (r-l)/3
			m2 := r - (r-l)/3
			v1, v2 := f(m1), f(m2)
			if v1 < v2 {
				r = m2 // pentru maxim scriem l = m1
			} else {
				l = m1 // pentru maxim scriem r = m2
			}
		}
		return (l + r) / 2 // f((l + r) / 2)
	}

	// Căutare ternară pe întregi · Prima variantă
	// Returnează vârful funcției unimodale în intervalul [l,r]
	// Compară valorile celor două puncte ternare, eliminând 1/3 din interval de fiecare dată
	// https://codeforces.com/blog/entry/11497
	// https://codeforces.com/blog/entry/43440
	// https://codeforces.com/blog/entry/60702
	// NOTĂ: Dacă există multe puncte discrete identice poate eșua (de exemplu căutarea ternară poate sări peste "valea" unde există minimul)
	// https://codeforces.com/problemset?order=BY_SOLVED_DESC&tags=ternary+search
	// https://codeforces.com/problemset/problem/1301/B 1500 nu necesită neapărat ternară
	// https://codeforces.com/problemset/problem/1355/E 2100
	// https://codeforces.com/problemset/problem/626/E 2400 maximizarea medie minus mediană
	// https://atcoder.jp/contests/abc130/tasks/abc130_f
	ternarySearchInt := func(l, r int, f func(x int) int) int {
		for r-l > 4 { // lungimea minimă a intervalului poate fi mărită în funcție de problemă
			m1 := l + (r-l)/3
			m2 := r - (r-l)/3
			v1, v2 := f(m1), f(m2)
			if v1 < v2 {
				r = m2 // pentru maxim scriem l = m1
			} else {
				l = m1 // pentru maxim scriem r = m2
			}
		}
		mnF, mnI := f(l), l
		for i := l + 1; i <= r; i++ {
			if v := f(i); v < mnF {
				mnF, mnI = v, i
			}
		}
		return mnI
	}

	// Căutare ternară pe întregi · A doua variantă
	// Returnează vârful funcției unimodale în intervalul [l,r]
	// Dacă căutăm minimul, returnează cel mai mic m care satisface f(m) < f(m+1)
	// Căutare binară pe punctul zero al derivatei (mai precis diferența de ordinul întâi), adică comparăm f(m) și f(m+1), m=(l+r)/2
	// Avantajul acestei variante este că două operații pot reduce range-ul de enumerare la jumătate, în timp ce varianta cu puncte ternare elimină doar 1/3 din range (eficiență ratio log(2)/log(1.5) ≈ 1.71)
	// Însă, dacă există valori f adiacente egale, și doar două: f(i-1)<f(i)=f(i+1)<f(i+2), această variantă va eșua, în timp ce varianta cu puncte ternare garantează intervalul între cele două puncte ternare și poate funcționa normal
	ternarySearchInt2 := func(l, r int, f func(x int) int) int {
		return l + sort.Search(r-l, func(m int) bool { return f(l+m) < f(l+m+1) }) // < pentru minim   > pentru maxim
	}

	// Căutare ternară pe întregi · A treia variantă
	// Implementare cu raportul de aur, mai eficientă

	//

	// Programare fracționară
	// Pentru min{∑ai/∑bi}: în check(k) verificăm dacă min∑(ai-k*bi) > 0, dacă da înseamnă că k este prea mic, altfel k este prea mare
	// Pentru max{∑ai/∑bi}: în check(k) verificăm dacă max∑(ai-k*bi) > 0, dacă da înseamnă că k este prea mic, altfel k este prea mare
	// https://oi-wiki.org/misc/frac-programming/
	// https://www.luogu.com.cn/blog/yestoday/post-01-fen-shuo-gui-hua-yang-xie
	// Problemă șablon https://codeforces.com/edu/course/2/lesson/6/4/practice/contest/285069/problem/C http://poj.org/problem?id=2976
	//       https://codeforces.com/gym/101649 K
	//       Medie maximă (dacă considerăm ci ca 1) https://www.luogu.com.cn/problem/P1570
	//       https://loj.ac/p/149
	// Media aritmetică (maximă/minimă) pentru subsegmente continue cu restricție de lungime
	//     https://codeforces.com/edu/course/2/lesson/6/4/practice/contest/285069/problem/A
	//     https://codeforces.com/problemset/problem/1003/C 1300
	//     - https://www.luogu.com.cn/problem/P1404
	//     - LC644 https://leetcode.cn/problems/maximum-average-subarray-ii/ (problemă premium)
	//     - Soluție O(n) vezi lucrarea lui Zhou Yuan din 2004 "Aplicarea gândirii combinației număr-formă în competițiile de informatică"
	//       (sau Purple Book p.243 exemplul 8-9, UVa 1451 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=447&page=show_problem&problem=4197)
	//     https://www.acwing.com/problem/content/104/
	//
	// Combinat cu rucsac 0-1, adică rucsac cu raport optim
	// https://www.luogu.com.cn/problem/P4377
	// https://ac.nowcoder.com/acm/contest/2271/F
	//
	// Combinat cu arbore de acoperire, adică arbore de acoperire cu raport optim
	// https://www.luogu.com.cn/problem/P4951 http://poj.org/problem?id=2728
	// https://atcoder.jp/contests/arc026/tasks/arc026_4
	//
	// Combinat cu detectarea ciclurilor negative, adică ciclu cu raport optim
	// https://www.luogu.com.cn/problem/P1768
	// https://www.luogu.com.cn/problem/P2868
	// https://www.luogu.com.cn/problem/P3199 http://poj.org/problem?id=3621
	// O(nm) https://www.luogu.com.cn/blog/rqy/solution-p3199
	//
	// Combinat cu flux în rețea, adică subgraf cu densitate maximă
	// https://www.luogu.com.cn/problem/UVA1389 http://poj.org/problem?id=3155
	//
	// Combinat cu flux de cost, adică flux cu raport optim
	// https://www.luogu.com.cn/problem/P3705
	//
	// Drum cu raport optim
	// https://atcoder.jp/contests/abc324/tasks/abc324_f
	// https://codeforces.com/edu/course/2/lesson/6/4/practice/contest/285069/problem/B
	//
	// Alte probleme
	// https://www.luogu.com.cn/problem/P4322
	// https://codeforces.com/problemset/problem/489/E 2300 combinat cu DP
	// https://codeforces.com/problemset/problem/993/D 2500
	search01 := func(ps [][2]int, k int) float64 {
		// Trebuie/cel puțin să alegem k perechi, maximizând ∑ai/∑bi
		// Dacă este medie aritmetică, bi=1
		n := len(ps)
		// Pentru siguranță, eps poate fi setat cu două ordine de mărime mai mare decât precizia cerută, dacă problema nu specifică cerință de precizie (de exemplu caută soluție), putem seta eps la 1/(100∑bi)
		// Notă: Dacă limita de timp este strânsă, se poate reduce precizia corespunzător
		const eps = 1e-8
		f := func(rate float64) bool {
			a := make([]float64, n)
			for i, p := range ps {
				a[i] = float64(p[0]) - rate*float64(p[1])
			}
			slices.Sort(a) // deoarece avem nevoie doar de cele mai mari k numere, se poate folosi și nthElement
			s := .0
			for _, v := range a[n-k:] {
				s += v
			}
			return s < 0
		}
		l, r := -1.0, 1e5+1 // r=max{ai}/min{bi}   adică calculăm limita inferioară și superioară conform ∑ai/∑bi, mai bine mai laxe
		step := int(math.Log2((r - l) / eps))
		for range step {
			mid := (l + r) / 2
			if f(mid) {
				r = mid
			} else {
				l = mid
			}
		}
		return (l + r) / 2
	}

	// Căutare binară WQS
	// Vezi dp.go

	// Divide and Conquer CDQ
	// Vezi dp.go

	// Căutare binară paralelă (Parallel Binary Search)
	// https://oi-wiki.org/misc/parallel-binsearch/
	// https://codeforces.com/blog/entry/45578
	// todo optimizarea căutării binare paralele pentru al k-lea cel mai mic în interval static https://www.luogu.com.cn/blog/2-6-5-3-5/zheng-ti-er-fen-xie-jue-jing-tai-ou-jian-di-k-xiao-di-you-hua
	// Problemă șablon https://www.luogu.com.cn/problem/P3527
	// todo https://atcoder.jp/contests/agc002/tasks/agc002_d
	//  https://www.hackerrank.com/contests/hourrank-23/challenges/selective-additions/problem
	//  https://www.codechef.com/problems/MCO16504
	parallelBinarySearch := func(n int, qs []struct{ l, r, v int }) []int {
		// La citirea interogărilor se poate procesa în formă închis-stânga deschis-dreapta

		ans := make([]int, n)
		tar := make([]int, n)
		for i := range tar {
			tar[i] = i
		}
		var f func([]int, int, int)
		f = func(tar []int, ql, qr int) {
			if len(tar) == 0 {
				return
			}
			if ql+1 == qr {
				for _, c := range tar {
					ans[c] = ql // qr
				}
				return
			}
			qm := (ql + qr) / 2
			for _, q := range qs[ql:qm] {
				_ = q
				// apply(q)

			}

			// Împarte tar în partea stângă și dreaptă bazat pe rezultatul interogării curente
			var left, right []int
			for _, who := range tar {
				_ = who

			}

			for _, q := range qs[ql:qm] {
				_ = q
				// rollback(q)

			}
			f(left, ql, qm)
			f(right, qm, qr)
		}
		f(tar, 0, len(qs)+1) // astfel ans[i] care nu pot satisface cerințele vor fi setate la len(qs)
		return ans
	}

	// Binary Lifting (Ridicare Binară)
	// https://www.acwing.com/problem/content/description/111/
	binaryLifting := func(a []int, check func(a []int) bool) (ans int) {
		n := len(a)
		for r := 0; r < n; { // atenție aici este <
			l := r
			for sz := 1; sz > 0; {
				if r+sz <= n && check(a[l:r+sz]) {
					r += sz
					sz *= 2
				} else {
					sz /= 2
				}
			}
			ans++
		}
		return
	}

	_ = []interface{}{
		distinctAsc, distinctDesc,
		searchIntervals,
		minSwaps, // Numărul minim de interschimbări necesare pentru a sorta un array (cu elemente distincte)
		insertionSort,
		lowerBound, upperBound, search2,
		searchRange,
		binarySearchS1, binarySearchS2,
		kthSmallest, kthSmallestRangeSum, kthSubsetSum,
		binarySearchF, ternarySearchF, ternarySearchInt, ternarySearchInt2,
		search01,
		parallelBinarySearch,
		binaryLifting,
	}
}
