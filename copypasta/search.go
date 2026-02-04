package copypasta

import (
	"math/bits"
	"slices"
	"sort"
)

/* Backtracking

Submulțimi (se poate face și cu enumerare binară)
https://codeforces.com/problemset/problem/550/B 1400
https://codeforces.com/problemset/problem/962/C 1400

Combinări
https://codeforces.com/problemset/problem/1778/C 1600 de asemenea se poate enumera submulțimi binar
https://atcoder.jp/contests/abc386/tasks/abc386_e

Permutări (unele probleme pot fi optimizate cu DP pe stări comprimate)
https://atcoder.jp/contests/abc326/tasks/abc326_d grilă
https://atcoder.jp/contests/abc328/tasks/abc328_e arbore de acoperire
https://atcoder.jp/contests/arc105/tasks/arc105_c

Partiții de mulțimi (numere Bell) https://oeis.org/A000110
Vezi partitionSet mai jos
https://codeforces.com/problemset/problem/954/I 2200
https://atcoder.jp/contests/abc390/tasks/abc390_d

Căutare exhaustivă
Tăieri de fezabilitate https://leetcode.cn/problems/combination-sum/solutions/2747858/liang-chong-fang-fa-xuan-huo-bu-xuan-mei-mhf9/
https://www.luogu.com.cn/problem/P1379
https://codeforces.com/problemset/problem/429/C 2300
https://codeforces.com/problemset/problem/1132/E 2300 rucsac
https://codeforces.com/problemset/problem/58/E 2400
https://atcoder.jp/contests/abc233/tasks/abc233_c
https://atcoder.jp/contests/abc319/tasks/abc319_c
https://atcoder.jp/contests/abc197/tasks/abc197_c
https://atcoder.jp/contests/abc396/tasks/abc396_d graf
https://www.luogu.com.cn/problem/P2567 Optimizare ordine de căutare: începe cu numerele mari, poți ieși mai devreme; dacă începi cu numerele mici, vei face multe operații inutile

Tăieri de optimalitate
https://codeforces.com/problemset/problem/68/D 2500

https://oeis.org/A038206 Can express a(n) with the digits of a(n)^2 in order, only adding plus signs
- LC2698 https://leetcode.cn/problems/find-the-punishment-number-of-an-integer/
https://oeis.org/A104113 Numbers which when chopped into one, two or more parts, added and squared result in the same number

Permutări fără repetiții: vezi nextPermutation
*/

/* Rezultate și concluzii

Self-Avoiding Walk https://mathworld.wolfram.com/Self-AvoidingWalk.html

COUNTING SELF-AVOIDING WALKS https://arxiv.org/pdf/1304.7216.pdf

https://oeis.org/A236753 lungime arbitrară Number of simple (non-intersecting) directed paths in (n X n)-grid graph
1, 28, 653, 28512, 3060417, 873239772, 687430009069, 1532025110398168, 9829526954625359697, 183563561823425961932572, 10056737067604248527218979485, 1626248896102138091401810358337184
https://leetcode.cn/problems/sequential-grid-path-cover/

https://oeis.org/A096969 Number of directed Hamiltonian paths in (n X n)-grid graph
1, 8, 40, 552, 8648, 458696, 27070560, 6046626568, 1490832682992, 1460089659025264, 1573342970540617696, 6905329711608694708440, 33304011435341069362631160, 663618176813467308855850585056, 14527222735920532980525200234503048

https://oeis.org/A001411 Number of n-step self-avoiding walks on square lattice
1, 4, 12, 36, 100, 284, 780, 2172, 5916, 16268, 44100, 120292, 324932, 881500, 2374444, 6416596, 17245332, 46466676, 124658732, 335116620, 897697164, 2408806028, 6444560484, 17266613812, 46146397316, 123481354908, 329712786220, 881317491628

https://oeis.org/A046170 Number of self-avoiding walks on a 2-D lattice of length n which start at the origin, take first step in the {+1,0} direction and whose vertices are always nonnegative in x and y
1, 2, 5, 12, 30, 73, 183, 456, 1151, 2900, 7361, 18684, 47652, 121584, 311259, 797311, 2047384, 5260692, 13542718, 34884239, 89991344, 232282110, 600281932, 1552096361, 4017128206, 10401997092, 26957667445, 69892976538

https://oeis.org/A007764 Number of non-intersecting (or self-avoiding) rook paths joining opposite corners of an n X n grid
1, 2, 12, 184, 8512, 1262816, 575780564, 789360053252, 3266598486981642, 41044208702632496804, 1568758030464750013214100, 182413291514248049241470885236, 64528039343270018963357185158482118, 69450664761521361664274701548907358996488

Number of simple (non-intersecting) directed paths [of length n] in (n X n)-grid graph
1, 8, 44, 232, 972, 4008, 14932, 55104, 191068, 657848 [10], 2176716, 7157296, 22902052, 72898328, 227471396, 706797600, 2162946116

https://oeis.org/A038373 Number of n-step self-avoiding paths on quadrant grid starting at quadrant origin
1, 2, 4, 10, 24, 60, 146, 366, 912, 2302, 5800, 14722, 37368, 95304, 243168, 622518, 1594622, 4094768, 10521384, 27085436, 69768478, 179982688, 464564220, 1200563864, 3104192722, 8034256412, 20803994184, 53915334890, 139785953076, 362681515714, 941361260956, 2444866458524, 6351963691964

Number of n-step self-avoiding paths on quadrant grid starting at center
1, 2, 8, 20, 64, 172, 520, 1432, 4176, 11504, 32824, 90024, 252992, 690596, 1919328, 5217716, 14380256, 38957328, 106676600

https://oeis.org/A145157 Number of Greek-key tours on an n X n board; i.e., self-avoiding walks on n X n grid starting in top left corner
1, 2, 8, 52, 824, 22144, 1510446, 180160012, 54986690944, 29805993260994, 41433610713353366, 103271401574007978038, 660340630211753942588170, 7618229614763015717175450784, 225419381425094248494363948728158

https://oeis.org/A000532 Number of Hamiltonian paths from NW to SW corners in an n X n grid
1, 1, 2, 8, 86, 1770, 88418, 8934966, 2087813834, 1013346943033, 1111598871478668, 2568944901392936854, 13251059359839620127088, 145194816279817259193401518, 3524171261632305641165676374930

https://oeis.org/A000129 Pell numbers: a(0) = 0, a(1) = 1; for n > 1, a(n) = 2*a(n-1) + a(n-2)
https://en.wikipedia.org/wiki/Pell_number
Number of lattice paths from (0,0) to the line x=n-1 consisting of U=(1,1), D=(1,-1) and H=(2,0) steps (i.e., left factors of Grand Schroeder paths)
for example, a(3)=5, counting the paths H, UD, UU, DU and DD
https://oeis.org/A048739 suma de prefixe pentru A000129

https://oeis.org/A001333 Number of n-step non-selfintersecting paths starting at (0,0) with steps of types (1,0), (-1,0) or (0,1)
https://codeforces.com/problemset/problem/954/F

*/
func backtracking() {
	// Tip exponențial, adică n bucle imbricate
	// https://codeforces.com/contest/459/problem/C
	loopAny := func(n, low, up int) { // sau lows ups []int
		vals := make([]int, n)
		var f func(int)
		f = func(p int) {
			if p == n {
				// do vals...

				return
			}
			for vals[p] = low; vals[p] <= up; vals[p]++ {
				f(p + 1)
			}
		}
		f(0)
	}

	// Submulțime arbitrară: selectează orice număr de elemente din mulțimea 1~n fără repetiții
	// Pentru implementare cu operații pe biți vezi loopCollection mai jos
	// Problemă template https://ac.nowcoder.com/acm/contest/6913/A
	chooseAny := func(n int) {
		{
			cnt := 0
			chosen := []int{}
			var f func(int)
			f = func(p int) {
				if p == n+1 {
					// do chosen... or just cnt++
					cnt++
					return
				}

				// Tăiere: se poate continua...

				// Nu selectăm p
				f(p + 1)

				// Selectăm p
				// Tăiere: se poate selecta p (dacă este în conflict cu elementele din chosen etc.)...

				chosen = append(chosen, p)
				f(p + 1) // Dacă se poate repeta, scrie f(p)
				chosen = chosen[:len(chosen)-1]
			}
			f(1)
		}

		{
			cnt := 0
			used := make([]bool, n+1)
			var f func(int)
			f = func(p int) {
				if p == n+1 {
					// do used... or just cnt++
					cnt++
					return
				}

				// Tăiere: se poate continua...

				// Nu selectăm p
				f(p + 1)

				// Selectăm p
				// Tăiere: se poate selecta p (dacă este în conflict cu elementele din used etc.)...

				used[p] = true
				f(p + 1)
				used[p] = false
			}
			f(1)
		}
	}

	// Submulțime parțială: selectează cel mult m elemente din mulțimea 1~n fără repetiții (0<=m<=n)
	chooseAtMost := func(n, m int) {
		chosen := []int{}
		var f func(int)
		f = func(p int) {
			if len(chosen) > m || len(chosen)+n-p+1 < m {
				return
			}
			if p == n+1 {
				// do chosen...

				return
			}
			// Nu selectăm p
			f(p + 1)
			// Selectăm p
			chosen = append(chosen, p)
			f(p + 1)
			chosen = chosen[:len(chosen)-1]
		}
		f(1)
	}

	// Enumeră toate submulțimile distincte ale lui a care conține elemente duplicate
	// LC90 https://leetcode.cn/problems/subsets-ii/
	subsetsUnique := func(a []int) (ans [][]int) {
		slices.Sort(a) // Asigură că a este sortat
		n := len(a)
		path := []int{}
		var dfs func(int)
		dfs = func(i int) {
			if i == n {
				ans = append(ans, slices.Clone(path))
				return
			}

			// Selectăm x
			x := a[i]
			path = append(path, x)
			dfs(i + 1)
			path = path[:len(path)-1] // Restabilim starea

			// Nu selectăm x, atunci toate numerele următoare egale cu x nu se selectează
			// Dacă nu sărim peste aceste numere, va rezulta "selectăm x nu selectăm x'" și "nu selectăm x selectăm x'" ambele adăugate în ans, ceea ce duce la duplicare
			i++
			for i < n && a[i] == x {
				i++
			}
			dfs(i)
		}
		dfs(0)
		return
	}

	// Permutări (fără repetiții)
	// Există n poziții, enumerăm de la stânga la dreapta valorile posibile pe fiecare poziție (valorile trebuie să fie în a și nu se pot repeta)
	// Comparativ cu căutarea submulțimilor de mai sus, acolo enumerăm pentru fiecare poziție dacă selectăm sau nu (două ramuri), aici fiecare poziție are n ramuri
	// https://www.luogu.com.cn/problem/P1118
	// LC1307 https://leetcode.cn/problems/verbal-arithmetic-puzzle/
	searchPermutations := func(a []int) bool {
		n := len(a)
		used := 0
		var dfs func(p, sum int) bool
		dfs = func(p, sum int) bool {
			//if sum > ... { } // Tăiere
			if p == n {
				// do sum...

				return sum == 0
			}
			// Pentru fiecare poziție, enumerăm valorile posibile, sărim peste valorile deja enumerate
			for i, v := range a {
				if used>>i&1 > 0 {
					continue
				}
				used |= 1 << i
				// copy sum and do v...
				s := sum
				s += v
				if dfs(p+1, s) {
					//used[i] = false
					return true
				}
				used ^= 1 << i
			}
			return false
		}
		return dfs(0, 0)
	}

	// Enumeră permutările distincte ale lui a care conține elemente duplicate
	// LC47 https://leetcode.cn/problems/permutations-ii/
	permuteUnique := func(a []int) (ans [][]int) {
		slices.Sort(a) // Asigură că a este sortat
		n := len(a)
		path := make([]int, n)
		onPath := make([]bool, n) // onPath[j] indică dacă a[j] a fost deja adăugat în permutare
		var dfs func(int)
		dfs = func(i int) { // i reprezintă a câta poziție din permutare urmează să fie completată
			if i == n {
				ans = append(ans, slices.Clone(path))
				return
			}
			// Enumerăm a[j] care va fi adăugat în path[i]
			for j, on := range onPath {
				// Dacă a[j] este deja în permutare, continue
				// Dacă a[j] este egal cu numărul anterior a[j-1], și a[j-1] nu este în permutare, continue
				if on || j > 0 && a[j] == a[j-1] && !onPath[j-1] {
					continue
				}
				path[i] = a[j]   // Adăugăm în permutare
				onPath[j] = true // a[j] este acum în permutare (notăm indexul)
				dfs(i + 1)
				onPath[j] = false
			}
		}
		dfs(0)
		return
	}

	// Combinări cu repetiție
	// De exemplu LC1467 https://leetcode.cn/problems/probability-of-a-two-boxes-having-the-same-number-of-distinct-balls/
	// Fiecare număr poate fi selectat cel mult upper[i] ori, selectăm aleatoriu m numere (m<=∑upper), calculăm probabilitatea de a îndeplini condițiile problemei
	// Enumerăm câte numere selectăm din fiecare, calculăm numărul unei combinații după regula înmulțirii (ex: upper=[4,3,1], m=4, selectăm 2 de 0, 2 de 1 avem C(4,2)*C(3,2) moduri)
	// Totalul este C(∑upper,m) moduri
	searchCombinations := func(upper []int) float64 {
		const mx = 48
		C := [mx + 1][mx + 1]int{}
		for i := 0; i <= mx; i++ {
			C[i][0], C[i][i] = 1, 1
			for j := 1; j < i; j++ {
				C[i][j] = C[i-1][j-1] + C[i-1][j]
			}
		}

		n := len(upper)
		sum := 0
		for _, v := range upper {
			sum += v
		}
		sum /= 2

		okWays := 0
		var f func(p, s, cntL, cntR, ways int)
		f = func(p, s, cntL, cntR, ways int) {
			//if s > sum {
			//	return
			//}
			if p == n {
				// do...
				if s == sum && cntL == cntR {
					okWays += ways
				}
				return
			}
			for i := 0; i <= upper[p] && s+i <= sum; i++ {
				cl, cr := cntL, cntR
				if i > 0 {
					cl++
				}
				if i < upper[p] {
					cr++
				}
				f(p+1, s+i, cl, cr, ways*C[upper[p]][i]) // Regula înmulțirii
			}
		}
		f(0, 0, 0, 0, 1)
		return float64(okWays) / float64(C[2*sum][sum])
	}

	// Enumerăm toate arborii de acoperire ai unui graf neorientat
	// https://atcoder.jp/contests/abc328/tasks/abc328_e
	searchMST := func(g [][]struct{ to, wt int }) {
		n := len(g)
		// Alegem arbitrar un nod ca rădăcină
		mst := 1 // 0 ca nod rădăcină
		var dfs func(int, int)
		dfs = func(i, sum int) { // În timpul enumerării, menținem suma ponderilor muchiilor arborelui de acoperire
			if i == n {
				// ...
				return
			}
			// Selectăm un nod v care este în MST
			for v := range n {
				if mst>>v&1 == 0 {
					continue
				}
				// Selectăm un nod w care nu este în MST
				for _, e := range g[v] {
					w := e.to
					if mst>>w&1 == 0 {
						mst |= 1 << w
						dfs(i+1, sum+e.wt)
						mst ^= 1 << w
					}
				}
			}
		}
		dfs(1, 0)
	}

	// Implementare mai rapidă
	searchMST2 := func(g [][]int, mask []int) {
		mst := 1
		var dfs func(int, int)
		dfs = func(i, s int) {
			if i == len(g) {
				// ...
				return
			}
			for v, msk := range mask {
				if mst>>v&1 == 0 {
					continue
				}
				for j := uint(msk &^ mst); j > 0; j &= j - 1 {
					w := bits.TrailingZeros(j)
					mst |= 1 << w
					dfs(i+1, s+g[v][w])
					mst ^= 1 << w
				}
			}
		}
		dfs(1, 0)
	}

	//

	// Generează toate substringurile nevide ale lui s cu lungime cel mult m (eliminate duplicatele, returnează în ordine lexicografică)
	// https://codeforces.com/problemset/problem/120/H
	genSubStrings := func(s string, m int) []string {
		ss := []string{}
		var f func(s, sub string)
		f = func(s, sub string) {
			ss = append(ss, sub)
			if len(sub) == m {
				return
			}
			for i, b := range s {
				f(s[i+1:], sub+string(b))
			}
		}
		f(s, "")
		ss = ss[1:] // Elimină șirul vid
		slices.Sort(ss)
		j := 0
		for i := 1; i < len(ss); i++ {
			if ss[j] != ss[i] {
				j++
				ss[j] = ss[i]
			}
		}
		return ss[:j+1]
	}

	//

	// 每个位置独立，枚举 [0,limits[i]] 范围内的数
	iterWithLimits := func(limits []int, do func(upp []int) bool) {
		n := len(limits)
		upp := make([]int, n)
		var f func(p int) bool
		f = func(p int) bool {
			if p == n {
				return do(upp)
			}
			for upp[p] = 0; upp[p] <= limits[p]; upp[p]++ {
				if f(p + 1) {
					return true
				}
			}
			return false
		}
		f(0)
	}

	// Fiecare poziție este independentă, enumerăm numerele în intervalul [0,limits[i]], cu suma egală cu sum
	iterWithLimitsAndSum := func(sum int, limits []int, do func(a []int) bool) {
		n := len(limits)
		a := make([]int, n)
		var f func(int, int) bool
		f = func(p, s int) bool {
			if s > sum {
				return false
			}
			if p == n {
				if s < sum {
					return false
				}
				return do(a)
			}
			for a[p] = 0; a[p] <= limits[p]; a[p]++ {
				if f(p+1, s+a[p]) {
					return true
				}
			}
			return false
		}
		f(0, 0)
	}

	//

	// Selectează r elemente din n elemente, generează toate combinările în ordine lexicografică, fiecare combinare reprezentată prin indecși  r <= n
	// Deoarece implementarea transmite direct indexes, nu se pot modifica ids în do. Dacă trebuie modificat, codul trebuie să facă o copie înainte de a transmite
	// Truc: transformă ids[i] în n-1-ids[i] pentru a enumera în ordine inversă
	// 参考 https://docs.python.org/3/library/itertools.html#itertools.combinations
	// https://stackoverflow.com/questions/41694722/algorithm-for-itertools-combinations-in-python
	combinations := func(n, r int, do func(ids []int) (Break bool)) {
		ids := make([]int, r)
		for i := range ids {
			ids[i] = i
		}
		if do(ids) {
			return
		}
		for {
			i := r - 1
			for ; i >= 0; i-- {
				if ids[i] != i+n-r {
					break
				}
			}
			if i == -1 {
				return
			}
			ids[i]++
			for j := i + 1; j < r; j++ {
				ids[j] = ids[j-1] + 1
			}
			if do(ids) {
				return
			}
		}
	}

	// Selectează k elemente din n elemente, permite selectarea repetată a aceluiași element, generează toate combinările în ordine lexicografică, fiecare combinare reprezentată prin indecși
	// Deoarece implementarea transmite direct indexes, nu se pot modifica ids în do. Dacă trebuie modificat, codul trebuie să facă o copie înainte de a transmite
	// Referință https://docs.python.org/3/library/itertools.html#itertools.combinations_with_replacement
	// https://en.wikipedia.org/wiki/Combination#Number_of_combinations_with_repetition
	// Număr de soluții H(n,k)=C(n+k-1,k) https://oeis.org/A059481
	// Echivalent cu numărul de secvențe nedescrescătoare de lungime k cu elemente în intervalul [0,n-1]
	combinationsWithRepetition := func(n, k int, do func(ids []int) (Break bool)) {
		ids := make([]int, k)
		if do(ids) {
			return
		}
		for {
			i := k - 1
			for ; i >= 0; i-- {
				if ids[i] != n-1 {
					break
				}
			}
			if i == -1 {
				return
			}
			ids[i]++
			for j := i + 1; j < k; j++ {
				ids[j] = ids[i]
			}
			if do(ids) {
				return
			}
		}
	}

	// Selectează r elemente dintr-un array de lungime n, generează toate permutările în ordine lexicografică, fiecare permutare reprezentată prin indecși  r <= n
	// Deoarece implementarea transmite direct indexes, nu se pot modifica ids în do. Dacă trebuie modificat, codul trebuie să facă o copie înainte de a transmite
	// Truc: transformă ids[i] în n-1-ids[i] pentru a enumera în ordine inversă
	// 参考 https://docs.python.org/3/library/itertools.html#itertools.permutations
	permutations := func(n, r int, do func(ids []int) (Break bool)) {
		ids := make([]int, n)
		for i := range ids {
			ids[i] = i
		}
		if do(ids[:r]) {
			return
		}
		cycles := make([]int, r)
		for i := range cycles {
			cycles[i] = n - i
		}
		for {
			i := r - 1
			for ; i >= 0; i-- {
				cycles[i]--
				if cycles[i] == 0 {
					tmp := ids[i]
					copy(ids[i:], ids[i+1:])
					ids[n-1] = tmp
					cycles[i] = n - i
				} else {
					j := cycles[i]
					ids[i], ids[n-j] = ids[n-j], ids[i]
					if do(ids[:r]) {
						return
					}
					break
				}
			}
			if i == -1 {
				return
			}
		}
	}

	// Generează toate permutările (nu garantează ordine lexicografică, pentru ordine lexicografică vezi permutations)
	// Va modifica array-ul original
	// Permută valorile de la indexul i la len(arr)-1.
	// https://codeforces.com/problemset/problem/910/C
	var _permute func([]int, int, func())
	_permute = func(a []int, i int, do func()) {
		if i == len(a) {
			do()
			return
		}
		_permute(a, i+1, do)
		for j := i + 1; j < len(a); j++ {
			a[i], a[j] = a[j], a[i]
			_permute(a, i+1, do)
			a[i], a[j] = a[j], a[i]
		}
	}
	permuteAll := func(a []int, do func()) { _permute(a, 0, do) }

	// După apel
	// Returnează true: a este modificat la permutarea următoare (adică permutarea mai mare decât a și cu ordinea lexicografică minimă)
	// Returnează false: a este modificat la permutarea cu ordinea lexicografică minimă (adică a sortat)
	// - [31. 下一个排列](https://leetcode.cn/problems/next-permutation/)
	// - [1850. 邻位交换的最小次数](https://leetcode.cn/problems/minimum-adjacent-swaps-to-reach-the-kth-smallest-number/) 2073
	nextPermutation := func(a []int) bool {
		n := len(a)
		i := n - 2
		for i >= 0 && a[i] >= a[i+1] {
			i--
		}
		defer slices.Reverse(a[i+1:])
		if i < 0 {
			return false
		}
		j := n - 1
		for j >= 0 && a[i] >= a[j] {
			j--
		}
		a[i], a[j] = a[j], a[i]
		return true
	}

	// Expansiune Cantor Cantor Expansion
	// Returnează rangul lexicografic al permutării date perm (elemente în [1,n]) (poate începe de la 0 sau de la 1, vezi sfârșitul codului)
	// Ideea principală: Pentru poziția i, dacă numărul de pe această poziție este al k-lea cel mai mare dintre numerele care nu au apărut la stânga sa, atunci există (k−1)×(N−i)! soluții mai mici decât această permutare pe această poziție
	// Combinând expansiunea Cantor și inversul expansiunii Cantor, putem găsi următoarele k permutări ale unei permutări
	// https://zh.wikipedia.org/wiki/%E5%BA%B7%E6%89%98%E5%B1%95%E5%BC%80
	// https://oi-wiki.org/math/cantor/
	// https://www.luogu.com.cn/problem/P5367
	// LC60 https://leetcode.cn/problems/permutation-sequence/
	// LC3109 https://leetcode.cn/problems/find-the-index-of-permutation/
	// 有重复元素 LC1830 https://leetcode.cn/problems/minimum-number-of-operations-to-make-string-sorted/
	// https://codeforces.com/problemset/problem/1443/E
	rankPermutation := func(perm []int) int {
		n := len(perm)
		F := make([]int, n)
		F[0] = 1
		for i := 1; i < n; i++ {
			F[i] = F[i-1] * i % mod
		}

		tree := make([]int, n+1)
		add := func(i, val int) {
			for ; i <= n; i += i & -i {
				tree[i] += val
			}
		}
		sum := func(i int) (res int) {
			for ; i > 0; i &= i - 1 {
				res += tree[i]
			}
			return
		}
		for i := 1; i <= n; i++ {
			add(i, 1)
		}

		ans := 0
		for i, v := range perm {
			ans += sum(v-1) * F[n-1-i] % mod
			add(v, -1)
		}
		ans++ // Rang începând de la 1
		ans %= mod
		return ans
	}

	// Inversa expansiunii Cantor Inverse Cantor Expansion
	// Returnează a k-a permutare lexicografică a lui [1,2,...,n], k începe de la 1
	// LC60 https://leetcode.cn/problems/permutation-sequence/
	// https://codeforces.com/problemset/problem/1443/E 2400
	// https://projecteuler.net/problem=24
	kthPermutation := func(n, k int) []int {
		fac := make([]int, n)
		fac[0] = 1
		for i := 1; i < n; i++ {
			fac[i] = fac[i-1] * i
		}

		k-- // Dacă inputul începe de la 1, îl schimbăm să înceapă de la 0
		perm := make([]int, n)
		valid := make([]int, n+1)
		for i := 1; i <= n; i++ {
			valid[i] = 1
		}
		for i := 1; i <= n; i++ {
			order := k/fac[n-i] + 1
			k %= fac[n-i]
			for j := 1; j <= n; j++ { // Permutare începând de la 1    TODO optimizează cu arbore de segmente
				order -= valid[j]
				if order == 0 {
					perm[i-1] = j
					valid[j] = 0
					break
				}
			}
		}
		return perm
	}

	// Partiții de mulțimi (numere Bell) https://oeis.org/A000110
	// Suma de prefixe este numărul de recursii  https://oeis.org/A005001 vezi termenul n+1

	// Varianta 1: grupare concretă
	// https://atcoder.jp/contests/abc390/tasks/abc390_d
	// https://pe-cn.github.io/88/
	partitionSet := func(a []int) (ans int) {
		groupRes := []int{}
		var dfs func(int)
		dfs = func(i int) {
			if i == len(a) {
				// Modifică în funcție de problemă
				tot := 0
				for _, res := range groupRes {
					tot += res * res
				}
				ans = max(ans, tot)
				return
			}

			// v formează o mulțime separată
			v := a[i]
			groupRes = append(groupRes, v)
			dfs(i + 1)
			groupRes = groupRes[:len(groupRes)-1]

			// v este adăugat la o mulțime existentă
			for j := range groupRes {
				old := groupRes[j]
				groupRes[j] += v // Modifică în funcție de problemă
				dfs(i + 1)
				groupRes[j] = old
			}
		}
		dfs(0)
		return
	}

	// Varianta 2: înregistrează mulțimea (ID-ul) la care aparține fiecare index
	// https://codeforces.com/problemset/problem/954/I 2200
	partitionSet2 := func(limit int) {
		roots := make([]int, limit)
		var dfs func(int, int)
		dfs = func(i, numOfSets int) {
			if i == limit {
				// ...
				return
			}
			roots[i] = numOfSets // Indexul i formează o mulțime separată
			dfs(i+1, numOfSets+1)
			for j := range numOfSets {
				roots[i] = j // Indexul i este adăugat la mulțimea cu ID-ul j
				dfs(i+1, numOfSets)
			}
		}
		dfs(0, 0)
	}

	// Căutare cu adâncire iterativă
	// Limitează adâncimea DFS (crește treptat adâncimea căutării)
	// http://poj.org/problem?id=2248

	// Enumerare pe jumătăți/căutare bidirecțională Meet in the middle
	// https://codeforces.com/problemset/problem/525/E 2100
	// https://codeforces.com/problemset/problem/1006/F 2100
	// https://codeforces.com/problemset/problem/327/E 2300
	// https://codeforces.com/problemset/problem/31/E 2400 也可以 DP
	// https://codeforces.com/problemset/problem/912/E 2400
	// https://atcoder.jp/contests/abc271/tasks/abc271_f 
	// https://atcoder.jp/contests/abc184/tasks/abc184_f
	// NEERC 2003 https://codeforces.com/gym/101388 J
	// https://www.luogu.com.cn/problem/P3067 O(3^(n/2)) 放A组/放B组/不选
	// - https://www.luogu.com.cn/record/88785388
	// https://www.luogu.com.cn/problem/P9234 O(3^(n/2)) [蓝桥杯 2023 省 A] 买瓜
	// https://www.luogu.com.cn/problem/P5194
	// https://www.luogu.com.cn/problem/P4799
	// https://leetcode.cn/problems/count-almost-equal-pairs-ii/solutions/2892259/on-log2-ufen-lei-tao-lun-meet-in-the-mid-ysyy/
	// https://leetcode.com/discuss/interview-question/2324457/Google-Online-Assessment-Question
	meetInTheMiddle := func() {}

	// Enumerare pe jumătăți - problema rucsacului foarte mare
	// https://atcoder.jp/contests/abc184/tasks/abc184_f
	bigKnapsack := func(a []int, size int) (ans int) {
		n := len(a)
		if n == 1 {
			if a[0] > size {
				return
			}
			return a[0]
		}

		sumW, ws, end := 0, []int{}, n/2
		var f func(int)
		f = func(p int) {
			if p == end {
				if sumW <= size {
					ws = append(ws, sumW)
				}
				return
			}
			f(p + 1)
			sumW += a[p]
			f(p + 1)
			sumW -= a[p]
		}
		f(0)
		l := ws
		slices.Sort(l)
		// eliminare duplicate l omis

		ws, end = nil, n
		f(n / 2)
		for _, w := range ws {
			// Primul număr <= size-w (deoarece l[0]==0, p este sigur nenegativ)
			p := sort.SearchInts(l, size-w+1) - 1
			if l[p]+w > ans {
				ans = l[p] + w
			}
		}
		return
	}

	type pair struct{ w, v int }
	bigKnapsack2 := func(items []pair, size int) (ans int) {
		n := len(items)
		if n == 1 {
			if items[0].w > size {
				return
			}
			return items[0].v
		}

		sumW, sumV, ps, end := 0, 0, []pair{}, n/2
		var f func(int)
		f = func(p int) {
			if p == end {
				ps = append(ps, pair{sumW, sumV})
				return
			}
			f(p + 1)
			it := items[p]
			sumW += it.w
			sumV += it.v
			f(p + 1)
			sumV -= it.v
			sumW -= it.w
		}
		f(0)

		// Elimină duplicate, asigură că greutatea mai mare înseamnă valoare strict mai mare
		l := ps
		nl := 1
		for i := 1; i < len(l); i++ {
			if l[nl-1].v < l[i].v {
				l[nl] = l[i]
				nl++
			}
		}
		l = l[:nl]

		ps, end = nil, n
		f(n / 2)
		for _, p := range ps {
			// Primul număr <= size-p.w (deoarece l[0].w==0, i este sigur nenegativ)
			i := sort.Search(len(l), func(i int) bool { return l[i].w+p.w > size }) - 1
			if l[i].v+p.v > ans {
				ans = l[i].v + p.v
			}
		}
		return
	}

	// Tăieri (pruning)
	// https://blog.csdn.net/weixin_43914593/article/details/104613920 算法竞赛专题解析（7）：搜索进阶(2)--剪枝

	// A* (A star)
	// https://www.youtube.com/watch?v=CgW0HPHqFE8
	// https://blog.csdn.net/weixin_43914593/article/details/104935011 算法竞赛专题解析（9）：搜索进阶(4)--A*搜索
	// https://www.redblobgames.com/pathfinding/a-star/introduction.html
	// Problemă simplă https://leetcode.cn/problems/shortest-path-in-binary-matrix/
	// - Deoarece este conectivitate de 8, funcția euristică (funcția de estimare) este distanța Chebyshev, adică h(x,y) = max(n-1-x,n-1-y) = n-1-min(x,y)

	// Dancing Links pentru problema de acoperire exactă
	// https://en.wikipedia.org/wiki/Dancing_Links
	// TODO: https://oi-wiki.org/search/dlx/
	//       https://leverimmy.blog.luogu.org/dlx-xiang-xi-jiang-jie
	//       https://www.luogu.com.cn/blog/Parabola/qian-tan-shen-xian-suan-fa-dlx
	//       https://www.cnblogs.com/grenet/p/3145800.html
	//       https://www.cnblogs.com/grenet/p/3163550.html
	//   https://lsr2002.blog.luogu.org/wu-dao-lian
	// Problemă template + explicație
	//       todo http://hihocoder.com/contest/hiho101/problem/1
	//       http://hihocoder.com/contest/hiho102/problem/1
	//       https://www.luogu.com.cn/problem/P4929

	// Căutare adversarială și tăiere Alpha-Beta
	// https://www.luogu.com.cn/blog/pks-LOVING/zhun-bei-tou-ri-bao-di-fou-qi-yan-di-blog

	_ = []interface{}{
		loopAny, chooseAny, chooseAtMost, subsetsUnique, // 可重子集
		searchPermutations, permuteUnique, // Permutări cu repetiție
		searchCombinations, searchMST, searchMST2,
		genSubStrings,
		iterWithLimits, iterWithLimitsAndSum,
		combinations, combinationsWithRepetition,
		permutations, permuteAll, nextPermutation, rankPermutation, kthPermutation,
		partitionSet, partitionSet2, // Partiții de mulțimi
		meetInTheMiddle,
		bigKnapsack, bigKnapsack2,
	}
}

/* Enumerare
Enumeră toate cele 2^n submulțimi
Enumeră toate submulțimile unei submulțimi
Enumeră submulțimi de dimensiune k
Enumeră în jurul punctelor din grilă (distanță Manhattan, distanță Chebyshev)
*/
func loop() {
	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}

	// Enumeră toate submulțimile lui {0,1,...,n-1}
	loopSet := func(a []int) {
		n := len(a)
		f := func(sub int) (res int) {
			for i, v := range a {
				if sub>>i&1 == 1 {
					// do(v)...
					_ = v

				}
			}
			return
		}
		for sub := 0; sub < 1<<n; sub++ {
			f(sub)
		}
	}

	// Enumeră toate submulțimile lui set
	// Ca condiție de terminare, după procesarea lui 0, va fi -1&set == set
	//
	// S-ar putea să te întrebi, de ce sub = (sub - 1) & set scris astfel poate sigur "sări la" următoarea submulțime? Nu va lipsi vreuna?
	// Motivul corectitudinii vezi https://leetcode.cn/circle/discuss/CaOJ45/
	loopSubset := func(n, set int) {
		// 所有子集
		for sub, ok := set, true; ok; ok = sub != set {
			// do(sub)...

			sub = (sub - 1) & set
		}

		// Toate submulțimile (varianta 2)
		for sub := set; ; sub = (sub - 1) & set {
			// do(sub)...

			if sub == 0 {
				break
			}
		}

		// Submulțimi nevide
		for sub := set; sub > 0; sub = (sub - 1) & set {
			// do(sub)...

		}

		// Submulțimi proprii
		for sub := (set - 1) & set; sub != set; sub = (sub - 1) & set {
			// do(sub)...

		}

		// Submulțimi proprii nevide
		for sub := (set - 1) & set; sub > 0; sub = (sub - 1) & set {
			// do(sub)...

		}

		{
			// EXTRA: Calculează mulțimea tuturor submulțimilor nevide ale mai multor mulțimi (comprimate pe stări)
			// https://ac.nowcoder.com/acm/contest/7607/B
			has := [1e6 + 1]bool{0: true}
			var f func(uint)
			f = func(v uint) {
				if has[v] {
					return
				}
				has[v] = true
				for w := v; w > 0; w &= w - 1 {
					f(v ^ w&-w)
				}
			}
			//for _, v := range a {
			//	f(v)
			//}
		}
	}

	// Enumeră toate supermulțimile (mulțimile părinte) ss ale lui set
	loopSuperset := func(n, set int) {
		for ss := set; ss < 1<<n; ss = (ss + 1) | set {
			// do(ss)...

		}
	}

	// Gosper's Hack: enumeră submulțimile de dimensiune k ale unei mulțimi de dimensiune n (în ordine lexicografică)
	// Explicația mea video https://www.bilibili.com/video/BV1na41137jv?t=15m43s
	// https://en.wikipedia.org/wiki/Combinatorial_number_system#Applications
	// De exemplu, pentru a găsi cea mai mare submulțime care satisface o anumită proprietate din n numere, se poate enumera invers dimensiunea submulțimii începând de la n, până când se găsește o submulțime care satisface proprietatea
	// 例题（TS1）GCJ 2018 R2 Costume Change https://codingcompetitions.withgoogle.com/codejam/round/0000000000007706/0000000000045875
	// LC2397 https://leetcode.cn/problems/maximum-rows-covered-by-columns/
	// https://leetcode.cn/problems/closed-number-lcci/
	loopSubsetK := func(a []int, k int) {
		n := len(a)
		for sub := 1<<k - 1; sub < 1<<n; {
			// do(a, sub) ...
			lb := sub & -sub
			x := sub + lb
			// Formula de mai jos este echivalentă cu sub = (sub^x)/lb>>2 | x
			// Schimbarea împărțirii cu shift la dreapta bits.TrailingZeros poate fi de câteva ori mai rapid
			sub = (sub^x)>>bits.TrailingZeros(uint(lb))>>2 | x
		}
	}

	// O altă metodă de a enumera fiecare bit de 1
	// De fiecare dată numără biții de 0 de la coadă, apoi elimină cel mai din dreapta bit de 1
	// Am făcut benchmark, este mai rapid decât verificarea bit cu bit dacă este 1
	{
		var mask uint
		for ; mask > 0; mask &= mask - 1 {
			p := bits.TrailingZeros(mask)
			_ = p
		}
	}

	//

	// Obține toate coordonatele pentru traversare spirală         Matrice spirală Spiral Matrix
	// LC54 https://leetcode.cn/problems/spiral-matrix/
	// LC59 https://leetcode.cn/problems/spiral-matrix-ii/
	// LC885 https://leetcode.cn/problems/spiral-matrix-iii/
	// LC2326 https://leetcode.cn/problems/spiral-matrix-iv/
	// https://ac.nowcoder.com/acm/contest/6489/C
	type pair struct{ x, y int }
	loopSpiralMatrix := func(n, m int) []pair { // n rânduri m coloane
		dir4 := []struct{ x, y int }{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} // dreapta jos stânga sus
		mat := make([][]int, n)
		for i := range mat {
			mat[i] = make([]int, m)
			for j := range mat[i] {
				mat[i][j] = -1
			}
		}
		pos := make([]pair, n*m)
		i, j, di := 0, 0, 0
		for id := 0; id < n*m; id++ {
			pos[id] = pair{i, j}
			mat[i][j] = id
			d := dir4[di]
			if x, y := i+d.x, j+d.y; x < 0 || x >= n || y < 0 || y >= m || mat[x][y] != -1 {
				di = (di + 1) % 4
				d = dir4[di]
			}
			i += d.x
			j += d.y
		}
		return pos
	}

	// Traversează în sens orar cercul d al matricei de la exterior spre interior (garantat fără autointersecție)
	// LC1914 https://leetcode.cn/problems/cyclically-rotating-a-grid/
	loopAround := func(a [][]int, d int) []int {
		n, m := len(a), len(a[0])
		b := make([]int, 0, (n+m-d*4-2)*2)
		for j := d; j < m-d; j++ { // →
			b = append(b, a[d][j])
		}
		for i := d + 1; i < n-d; i++ { // ↓
			b = append(b, a[i][m-1-d])
		}
		for j := m - d - 2; j >= d; j-- { // ←
			b = append(b, a[n-1-d][j])
		}
		for i := n - d - 2; i > d; i-- { // ↑
			b = append(b, a[i][d])
		}
		return b
	}

	// Obține toate coordonatele pentru traversare zigzag
	loopZigZag := func(n, m int) []pair { // n rânduri m coloane
		pos := make([]pair, 0, n*m)
		for i := 0; i < n; i++ {
			for j := 0; j < m; j++ {
				pos = append(pos, pair{i, j})
			}
			i++
			if i == n {
				break
			}
			for j := m - 1; j >= 0; j-- {
				pos = append(pos, pair{i, j})
			}
		}
		return pos
	}

	/*
		Traversează punctele din grilă de pe【marginea】cu distanța Manhattan dis centrată în (ox, oy)
		De exemplu când dis=2:
		  #
		 # #
		# @ #
		 # #
		  #
	*/
	dir4r := []struct{ x, y int }{{-1, 1}, {-1, -1}, {1, -1}, {1, 1}} // sens antiorar
	loopAroundManhattan := func(n, m, ox, oy, dis int, f func(x, y int)) {
		if dis == 0 {
			f(ox, oy)
			return
		}
		x, y := ox+dis, oy // 从最右顶点出发，逆时针移动
		for _, d := range dir4r {
			for k := 0; k < dis; k++ {
				if 0 <= x && x < n && 0 <= y && y < m {
					f(x, y)
				}
				x += d.x
				y += d.y
			}
		}
	}

	{
		// De sus în jos, traversează【toate】punctele din grilă cu distanța Manhattan <= dis centrată în (ox, oy)
		var n, m, ox, oy, dis int
		for i := max(ox-dis, 0); i <= ox+dis && i < n; i++ {
			d := dis - abs(ox-i)
			for j := max(oy-d, 0); j <= oy+d && j < m; j++ {
				if i == ox && j == oy {
					continue
				}
				// f(i, j)

			}
		}
	}

	// Traversare pe cercuri Manhattan
	// LC1030 https://leetcode.cn/problems/matrix-cells-in-distance-order/
	loopAllManhattan := func(n, m, ox, oy int, f func(x, y int)) {
		f(ox, oy)
		maxDist := max(ox, n-1-ox) + max(oy, m-1-oy)
		for dis := 1; dis <= maxDist; dis++ {
			x, y := ox+dis, oy // Pornește din vârful cel mai din dreapta, se mișcă în sens antiorar
			for _, d := range dir4r {
				for k := 0; k < dis; k++ {
					if 0 <= x && x < n && 0 <= y && y < m {
						f(x, y)
					}
					x += d.x
					y += d.y
				}
			}
		}
	}

	/*
		Traversează punctele din grilă de pe【marginea】cu distanța Chebyshev dis centrată în (ox, oy)
		#####
		#   #
		# @ #
		#   #
		#####
	*/
	loopAroundChebyshev := func(n, m, ox, oy, dis int) {
		// Sus jos
		for _, x := range []int{ox - dis, ox + dis} {
			if 0 <= x && x < n {
				for y := max(oy-dis, 0); y <= min(oy+dis, m-1); y++ {
					// do ...
				}
			}
		}
		// Stânga dreapta (notează că cele patru colțuri au fost deja enumerate în bucla de mai sus)
		for _, y := range []int{oy - dis, oy + dis} {
			if 0 <= y && y < m {
				for x := max(ox-dis, 0) + 1; x <= min(ox+dis, n-1)-1; x++ {
					// do ...
				}
			}
		}
	}

	// Diagonala principală ↘
	// Primul rând în dreapta-sus, ultimul rând în stânga-jos
	// - [3446. 按对角线进行矩阵排序](https://leetcode.cn/problems/sort-matrix-by-diagonals/) 1373
	// - [2711. 对角线上不同值的数量差](https://leetcode.cn/problems/difference-of-number-of-distinct-values-on-diagonals/) 1429
	// - [1329. 将矩阵按对角线排序](https://leetcode.cn/problems/sort-the-matrix-diagonally/) 1548
	// - [562. 矩阵中最长的连续1线段](https://leetcode.cn/problems/longest-line-of-consecutive-one-in-matrix/)(problemă premium)
	// Notează că mai jos loopAntiDiagonal mai are câteva probleme
	loopDiagonal := func(n, m int) {
		for K := 1; K < n+m; K++ {
			minJ := max(m-K, 0)
			maxJ := min(n+m-1-K, m-1)
			for j := minJ; j <= maxJ; j++ {
				i := K + j - m
				_ = i

			}
		}
	}

	// Diagonala secundară ↗
	// Primul rând în stânga-sus, ultimul rând în dreapta-jos
	// - [498. 对角线遍历](https://leetcode.cn/problems/diagonal-traverse/)，[我的题解](https://leetcode.cn/problems/diagonal-traverse/solutions/3762798/mo-ban-bian-li-dui-jiao-xian-pythonjavac-jnky/)
	// - [562. 矩阵中最长的连续1线段](https://leetcode.cn/problems/longest-line-of-consecutive-one-in-matrix/)(problemă premium) principală+secundară
	// https://codeforces.com/problemset/problem/628/E 2300
	// - https://leetcode.cn/problems/max-black-square-lcci/
	loopAntiDiagonal := func(n, m int) {
		for K := range n + m - 1 {
			minJ := max(K-n+1, 0)
			maxJ := min(K, m-1)
			for j := minJ; j <= maxJ; j++ {
				i := K - j
				_ = i

			}
		}
	}

	// Folosește diagonala principală ca prima coloană (rând), apoi traversează prin translație la dreapta (jos)
	// De exemplu
	// 0 3 6 9
	// 10 1 4 7
	// 8 11 2 5
	// https://codeforces.com/problemset/problem/1276/C
	circleLoopDiagonal := func(n, m int) {
		if n <= m {
			// Translație la dreapta
			for rc := 0; rc < n*m; rc++ {
				_c, _r := rc/n, rc%n
				i, j := _r, (_c+_r)%m
				_, _ = i, j

			}
		} else {
			// Translație în jos
			for rc := 0; rc < n*m; rc++ {
				_r, _c := rc/m, rc%m
				i, j := (_r+_c)%n, _c
				_, _ = i, j

			}
		}
	}

	// Garantează că marginile sunt în interval și x0 <= x1 și y0 <= y1
	loopBorder := func(x0, y0, x1, y1 int) {
		if y0 == y1 {
			for i := x0; i <= x1; i++ {
				// do(i, y0) ...

			}
			return
		}
		for i := x0; i <= x1; i++ {
			for j := y0; j <= y1; {
				// do(i, j) ...

				if i == x0 || i == x1 {
					j++
				} else {
					j += y1 - y0
				}
			}
		}
	}

	_ = []interface{}{
		loopSet, loopSubset, loopSuperset, loopSubsetK,
		loopSpiralMatrix, loopAround, loopZigZag,
		loopAroundManhattan, loopAllManhattan, loopAroundChebyshev,
		loopDiagonal, loopAntiDiagonal, circleLoopDiagonal,
		loopBorder,
	}
}
