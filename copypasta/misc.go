package copypasta

import (
	"bytes"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

/* Alte algoritme care nu pot fi clasificate ad-hoc

- [764. 最大加号标志](https://leetcode.cn/problems/largest-plus-sign/) 1753
最大子矩形 https://www.luogu.com.cn/problem/P1578

倒数平方根 https://www.bilibili.com/video/BV17N41167dR/

小奥
https://codeforces.com/problemset/problem/700/A

消消乐
- [954. 二倍数对数组](https://leetcode.cn/problems/array-of-doubled-pairs/) 1548
- [2007. 从双倍数组中还原原数组](https://leetcode.cn/problems/find-original-array-from-doubled-array/) 1557

原地哈希
LC442 https://leetcode.cn/problems/find-all-duplicates-in-an-array/

三维 n 皇后 https://oeis.org/A068940
Maximal number of chess queens that can be placed on a 3-dimensional chessboard of order n so that no two queens attack each other

Smallest positive integer k such that n = +-1+-2+-...+-k for some choice of +'s and -'s https://oeis.org/A140358
https://codeforces.com/problemset/problem/11/B
https://codeforces.com/problemset/problem/1278/B
LC754 https://leetcode.cn/problems/reach-a-number/ 1880

Numbers n such that n is the substring identical to the least significant bits of its base 2 representation.
https://oeis.org/A181891
https://oeis.org/A181929 前缀
https://oeis.org/A038102 子串

Maximal number of regions obtained by joining n points around a circle by straight lines.
Also number of regions in 4-space formed by n-1 hyperplanes.
a(n) = n*(n-1)*(n*n-5*n+18)/24+1 https://oeis.org/A000127

https://oeis.org/A001069 Log2*(n) (version 2): take log_2 of n this many times to get a number < 2
https://oeis.org/A211667 Number of iterations sqrt(sqrt(sqrt(...(n)...))) such that the result is < 2
    a(n) = 1, 2, 3, 4, 5, ... for n = 2^1, 2^2, 2^4, 2^8, 2^16, ..., i.e., n = 2, 4, 16, 256, 65536, ... = https://oeis.org/A001146

https://oeis.org/A002024 n appears n times; a(n) = floor(sqrt(2n) + 1/2) https://www.zhihu.com/question/25045244

找规律 https://codeforces.com/problemset/problem/1034/B

长度为 n 的所有二进制串，最多能划分出的 11 的个数之和 https://oeis.org/A045883
相关题目 https://codeforces.com/contest/1511/problem/E

https://oeis.org/A007302 Optimal cost function between two processors at distance n
bits.OnesCount(3*n ^ n)
LC2571 https://leetcode.cn/problems/minimum-operations-to-reduce-an-integer-to-0/
解释 https://leetcode.cn/problems/minimum-operations-to-reduce-an-integer-to-0/solution/ji-yi-hua-sou-suo-by-endlesscheng-cm6l/

4 汉诺塔 https://oeis.org/A007664
Reve's puzzle: number of moves needed to solve the Towers of Hanoi puzzle with 4 pegs and n disks, according to the Frame-Stewart algorithm
https://www.acwing.com/problem/content/description/98/

麻将
2021·昆明 https://ac.nowcoder.com/acm/contest/12548/K

五子棋
https://codeforces.com/contest/825/problem/B

调度场算法 shunting-yard algorithm
中缀转后缀
https://en.wikipedia.org/wiki/Shunting-yard_algorithm
*/
func miscCollection() {
	// pentru debug
	toArray := func(a []int) (res [100]int) {
		for i, v := range a {
			res[i] = v
		}
		return
	}

	// Preprocesare partea întreagă a lui log
	logInit := func() {
		const mx int = 1e6
		log := [mx + 1]int{} // log[0] nedefinit, nu accesați
		for i := 2; i <= mx; i++ {
			log[i] = log[i>>1] + 1
		}
	}

	// Găsire ciclu
	// 1<=next[i]<=n
	// 相关题目 https://atcoder.jp/contests/abc167/tasks/abc167_d
	// EXTRA: 周期追逐 https://codeforces.com/problemset/problem/547/A
	getCycle := func(next []int, n, st int) (beforeCycle, cycle []int) {
		vis := make([]int8, n+1)
		for v := st; vis[v] < 2; v = next[v] {
			if vis[v] == 1 {
				cycle = append(cycle, v)
			}
			vis[v]++
		}
		for v := st; vis[v] == 1; v = next[v] {
			beforeCycle = append(beforeCycle, v)
		}
		return
	}

	// Algoritmul Floyd de detectare a ciclurilor
	// https://zh.wikipedia.org/wiki/Floyd%E5%88%A4%E5%9C%88%E7%AE%97%E6%B3%95
	// https://en.wikipedia.org/wiki/Cycle_detection
	// https://codeforces.com/problemset/problem/1137/D
	// Fie lungimea ciclului c și lungimea lanțului t, atunci când pointer-ii rapid și lent se întâlnesc, pointer-ul lent a parcurs distanța c-t%c pe ciclu (vezi soluția la CF1137D pentru demonstrație)

	// Poziții maxime înregistrate
	// Problemă similară (aceasta este o problemă bună) https://codeforces.com/problemset/problem/1381/B
	recordPos := func(a []int) []int {
		pos := []int{0}
		for i, v := range a {
			if v > a[pos[len(pos)-1]] {
				pos = append(pos, i)
			}
		}
		//pos = append(pos, len(a))
		return pos
	}

	// Concluzie mică: împărțind n în m părți egale, obținem m-n%m bucăți de n/m și n%m bucăți de n/m+1
	// Problemă similară https://codeforces.com/problemset/problem/663/A
	partition := func(n, m int) (q, cntQ, cntQ1 int) {
		// m must > 0
		return n / m, m - n%m, n % m
	}

	// Găsire cele mai mici k elemente folosind heap
	smallK := func(a []int, k int) []int {
		k++
		q := hp{} // heap maxim
		for _, v := range a {
			if q.Len() < k || v < q.IntSlice[0] {
				q.push(v)
			}
			if q.Len() > k {
				q.pop() // scoatem continuu elementele mai mari, rămân cele mai mici
			}
		}
		return q.IntSlice // atenție, nu returnează un array sortat
	}

	// floatStr must contain a .
	// all decimal part must have same length
	// floatToInt("3.000100", 1e6) => 3000100
	// "3.0001" is not allowed
	floatToInt := func(floatStr string, shift10 int) int {
		splits := strings.SplitN(floatStr, ".", 2)
		i, _ := strconv.Atoi(splits[0])
		d, _ := strconv.Atoi(splits[1])
		return i*shift10 + d
	}

	// floatToRat("1.2", 1e1) => (6, 5)
	// https://www.luogu.com.cn/problem/UVA10555
	floatToRat := func(floatStr string, shift10 int) (m, n int) {
		m = floatToInt(floatStr, shift10)
		n = shift10
		var g int // g := gcd(m, n)
		m /= g
		n /= g
		return
	}

	isInt := func(x float64) bool {
		const eps = 1e-8
		return math.Abs(x-math.Round(x)) < eps
	}

	// Aplicabil pentru situații când trebuie să citim frecvent elemente din a într-un map
	// După apelarea quickHashMapRead(a)
	// Operații similare cu cnt[a[i]]++ pot transforma cnt din map[int]int în make([]int, len(rk))
	// Dacă trebuie să accesăm elementul original a[i], putem accesa origin[a[i]]
	// Astfel operațiile ulterioare nu mai depind de map
	quickHashMapRead := func(a []int) ([]int, int) {
		origin := make([]int, len(a))
		rk := map[int]int{}
		for i, v := range a {
			if _, has := rk[v]; !has {
				rk[v] = len(rk)
				origin[rk[v]] = v
			}
			a[i] = rk[v]
		}
		return origin, len(rk)
	}

	// Concatenare paranteze
	// Codul provine de la https://codeforces.com/gym/101341/problem/A
	// Probleme similare https://atcoder.jp/contests/abc167/tasks/abc167_f
	//         https://codeforces.com/problemset/problem/1203/F1
	concatBrackets := func(ss [][]byte) (ids []int) {
		type pair struct{ x, y, i int }

		d := 0
		var ls, rs []pair
		for i, s := range ss {
			l, r := 0, 0
			for _, b := range s {
				if b == '(' {
					l++
				} else if l > 0 {
					l--
				} else {
					r++
				}
			}
			if r < l {
				ls = append(ls, pair{r, l, i})
			} else {
				rs = append(rs, pair{l, r, i})
			}
			d += l - r
		}

		sort.Slice(ls, func(i, j int) bool { return ls[i].x < ls[j].x })
		sort.Slice(rs, func(i, j int) bool { return rs[i].x < rs[j].x })
		f := func(ps []pair) []int {
			_ids := []int{}
			s := 0
			for _, p := range ps {
				if s < p.x {
					return nil
				}
				s += p.y - p.x
				_ids = append(_ids, p.i)
			}
			return _ids
		}
		idsL := f(ls)
		idsR := f(rs)
		if d != 0 || idsL == nil || idsR == nil {
			return
		}
		for _, id := range idsL {
			ids = append(ids, id)
		}
		for i := len(idsR) - 1; i >= 0; i-- {
			ids = append(ids, idsR[i])
		}
		return
	}

	sliceToStr := func(a []int) []byte {
		b := bytes.Buffer{}
		b.WriteByte('{')
		for i, v := range a {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strconv.Itoa(v))
		}
		b.WriteString("}\n")
		return b.Bytes()
	}

	getMapRangeValues := func(m map[int]int, l, r int) (a []int) {
		for i := l; i <= r; i++ {
			v, ok := m[i]
			if !ok {
				v = -1
			}
			a = append(a, v)
		}
		return
	}

	// Matrice 01, pentru fiecare poziție cu 1 distanța maximă de extindere a 1-urilor consecutive în cele patru direcții
	// Kick Start 2021 Round A L Shaped Plots https://codingcompetitions.withgoogle.com/kickstart/round/0000000000436140/000000000068c509
	max1dir4 := func(a [][]int) (ls, rs, us, ds [][]int) {
		n, m := len(a), len(a[0])
		ls, rs = make([][]int, n), make([][]int, n)
		for i, row := range a {
			ls[i] = make([]int, m)
			for j, v := range row {
				if v == 0 {
					continue
				}
				if j == 0 || row[j-1] == 0 {
					ls[i][j] = j
				} else {
					ls[i][j] = ls[i][j-1]
				}
			}
			rs[i] = make([]int, m)
			for j := m - 1; j >= 0; j-- {
				if row[j] == 0 {
					continue
				}
				if j == m-1 || row[j+1] == 0 {
					rs[i][j] = j
				} else {
					rs[i][j] = rs[i][j+1]
				}
			}
		}

		us, ds = make([][]int, n), make([][]int, n)
		for i := range us {
			us[i] = make([]int, m)
			ds[i] = make([]int, m)
		}
		for j := 0; j < m; j++ {
			for i, row := range a {
				if row[j] == 0 {
					continue
				}
				if i == 0 || a[i-1][j] == 0 {
					us[i][j] = i
				} else {
					us[i][j] = us[i-1][j]
				}
			}
			for i := n - 1; i >= 0; i-- {
				if a[i][j] == 0 {
					continue
				}
				if i == n-1 || a[i+1][j] == 0 {
					ds[i][j] = i
				} else {
					ds[i][j] = ds[i+1][j]
				}
			}
		}

		return
	}

	// a este circular, dacă elementele adiacente (v,w) îndeplinesc o anumită condiție, le îmbinăm și ștergem w
	// Pe a facem îmbinări ciclice până când nu mai există elemente adiacente care pot fi îmbinate, returnăm elementele șterse
	// Problemă similară https://codeforces.com/problemset/problem/1483/B
	loopMergeOnRing := func(a []int, canMerge func(v, w int) bool) (deletedElements []int) {
		n := len(a)
		r := make([]int, n)
		for i := 0; i < n-1; i++ {
			r[i] = i + 1
		}

		q := []int{}
		for i, v := range a {
			if canMerge(v, a[r[i]]) {
				q = append(q, i)
			}
		}
		del := make([]bool, n)
		for len(q) > 0 {
			i := q[0]
			q = q[1:]
			if del[i] {
				continue
			}
			if !del[r[i]] {
				deletedElements = append(deletedElements, r[i]) // +1
				del[r[i]] = true
			}
			r[i] = r[r[i]]
			if canMerge(a[i], a[r[i]]) {
				q = append(q, i)
			}
		}
		return
	}

	// Stivă minimă, suportă push pop dinamic, interogare element minim din stivă
	// Ideea este să folosim o altă stivă, sincronizăm push pop, la push adăugăm min(element curent, element vârf stivă), atenție când stiva este goală adăugăm direct elementul
	// https://ac.nowcoder.com/acm/contest/1055/A
	// https://blog.nowcoder.net/n/ceb3214b89594af481ef9b794c75a929

	_ = []interface{}{
		toArray,
		logInit,
		getCycle,
		recordPos,
		partition,
		smallK,
		floatToRat,
		isInt,
		quickHashMapRead,
		concatBrackets,
		sliceToStr,
		getMapRangeValues,
		max1dir4,
		loopMergeOnRing,
	}
}

// b este o permutare a lui a (permite elemente duplicate)
// Returnează indicii fiecărui element din b în a (ordinea elementelor duplicate este păstrată)
// Poate fi folosit pentru a calcula numărul minim de interschimbări de elemente adiacente necesare pentru a transforma a în b, adică numărul de inversiuni din rezultat
// LC1850 https://leetcode.cn/problems/minimum-adjacent-swaps-to-reach-the-kth-smallest-number/
func mapPos(a, b []int) []int {
	pos := map[int][]int{}
	for i, v := range a {
		pos[v] = append(pos[v], i)
	}
	ids := make([]int, len(b))
	for i, v := range b {
		ids[i] = pos[v][0]
		pos[v] = pos[v][1:]
	}
	return ids
}

/* Merge Sort și perechi de inversiuni
O diagramă bună despre merge sort https://www.cnblogs.com/chengxiao/p/6194356.html
- 归并排序：[912. 排序数组](https://leetcode.cn/problems/sort-an-array/)
- [LCR 170. 交易逆序对的总数](https://leetcode.cn/problems/shu-zu-zhong-de-ni-xu-dui-lcof/)
- [327. 区间和的个数](https://leetcode.cn/problems/count-of-smaller-numbers-after-self/)
- [327. 区间和的个数](https://leetcode.cn/problems/count-of-range-sum/)
- [493. 翻转对](https://leetcode.cn/problems/reverse-pairs/)
https://atcoder.jp/contests/arc075/tasks/arc075_c
https://atcoder.jp/contests/abc378/tasks/abc378_e
*/
func mergeCount(a []int) int {
	n := len(a)
	if n <= 1 {
		return 0
	}
	left := slices.Clone(a[:n/2])
	right := slices.Clone(a[n/2:])
	cnt := mergeCount(left) + mergeCount(right)
	l, r := 0, 0
	for i := range a {
		// Calculăm inversiunile în timpul merge sort
		if l < len(left) && (r == len(right) || left[l] <= right[r]) {
			a[i] = left[l]
			l++
		} else {
			cnt += n/2 - l
			a[i] = right[r]
			r++
		}
	}
	return cnt
}

// N Regine cu compresie de stare
// https://oeis.org/A000170 Number of ways of placing n non-attacking queens on an n X n board
// Strong conjecture: there is a constant c around 2.54 such that a(n) is asymptotic to n!/c^n
// Weak conjecture: lim_{n -> infinity} (1/n) * log(n!/a(n)) = constant = 0.90....
// https://arxiv.org/pdf/2107.13460.pdf
// LC51 https://leetcode.cn/problems/n-queens/
// LC52 https://leetcode.cn/problems/n-queens-ii/
func totalNQueens(n int) (ans int) {
	var dfs func(int, int, int, int)
	dfs = func(row, columns, diagonals1, diagonals2 int) {
		if row == 1 {
			ans++
			return
		}
		availablePositions := (1<<n - 1) &^ (columns | diagonals1 | diagonals2)
		for availablePositions > 0 {
			position := availablePositions & -availablePositions
			dfs(row+1, columns|position, (diagonals1|position)<<1, (diagonals2|position)>>1)
			availablePositions &^= position // eliminăm acest bit
		}
	}
	dfs(0, 0, 0, 0)
	return
}

// Cod Gray https://oeis.org/A003188 https://oeis.org/A014550
// https://en.wikipedia.org/wiki/Gray_code
// LC89 https://leetcode.cn/problems/gray-code/
// LC1611 https://leetcode.cn/problems/minimum-one-bit-operations-to-make-integers-zero/
// Conversie https://codeforces.com/problemset/problem/1419/E
func grayCode(length int) []int {
	ans := make([]int, 1<<length)
	for i := range ans {
		ans[i] = i ^ i>>1
	}
	return ans
}

// Primim două secvențe fără elemente duplicate, returnăm numărul minim de interschimbări de elemente adiacente necesare pentru a transforma a în b
// Garantăm că a și b conțin aceleași elemente
func countSwap(a, b []int) int {
	// Posibil să fie nevoie să copiem a în prealabil
	// Metoda forță brută
	ans := 0
	for _, tar := range b {
		for i, v := range a {
			if v == tar {
				ans += i
				a = append(a[:i], a[i+1:]...)
				break
			}
		}
	}
	return ans
}

// Primim un șir de paranteze care conține doar (), returnăm numărul de subșiruri nevide în care numărul de paranteze drepte este cel puțin egal cu numărul de paranteze stângi
func countValidSubstring(s string) (ans int) {
	cnt := map[int]int{0: 1}
	leSum := 1 // less equal than v
	v := 0
	for _, b := range s {
		if b == '(' {
			leSum -= cnt[v]
			v--
		} else {
			v++
			leSum += cnt[v]
		}
		ans += leSum
		cnt[v]++
		leSum++
	}
	return
}

// Adunare în baza -2
// LC1073 https://leetcode.cn/problems/adding-two-negabinary-numbers/
func addNegabinary(a1, a2 []int) []int {
	if len(a1) < len(a2) {
		a1, a2 = a2, a1
	}
	for i, j := len(a1)-1, len(a2)-1; j >= 0; {
		a1[i] += a2[j]
		i--
		j--
	}
	ans := append(make([]int, 2), a1...)
	for i := len(ans) - 1; i >= 0; i-- {
		if ans[i] >= 2 {
			ans[i] -= 2
			if ans[i-1] >= 1 {
				ans[i-1]--
			} else {
				ans[i-1]++
				ans[i-2]++
			}
		}
	}
	for i, v := range ans {
		if v != 0 {
			return ans[i:]
		}
	}
	return []int{0}
}

// Conversie în baza -2
// https://atcoder.jp/contests/abc105/tasks/abc105_c
// LC1017 https://leetcode.cn/problems/convert-to-base-2/
func toNegabinary(n int) (ans string) {
	if n == 0 {
		return "0"
	}
	for ; n != 0; n = -(n >> 1) {
		ans = string(byte('0'+n&1)) + ans
	}
	return
}

// Conversie fracție în zecimal
// https://en.wikipedia.org/wiki/Repeating_decimal
// Numărul de cifre din expansiunea zecimală a lui 1/n înainte ca partea periodică să înceapă https://oeis.org/A051628
// - Fie n=2^c2*5^c5*..., atunci A051628(n) = max(c2,c5)
// Perioada reprezentării zecimale a lui 1/n, sau 0 dacă 1/n se termină https://oeis.org/A051626
// - Dacă n are doar factorii primi 2 și 5, atunci nu există perioadă
// - Altfel, eliminăm toți factorii primi 2 și 5 din n, obținem m, atunci A051626(n) = n_order(10, m) vezi „ordinul" în math.go
// - Referință https://zhuanlan.zhihu.com/p/346536813 https://www.zhihu.com/question/462266812
// Partea periodică a expansiunii zecimale a lui 1/n https://oeis.org/A036275
// De exemplu (2, -3) => ("-0.", "6")
// b must not be zero
//
// https://oeis.org/A007732 Period of decimal representation of 1/n
// https://oeis.org/A084680 Ordinul lui 10 modulo n [adică cel mai mic m astfel încât 10^m = 1 (mod n)] sau 0 când nu există un astfel de număr
// https://oeis.org/A002329 Perioadele reciprocelor numerelor întregi prime cu 10
//
// LC166 https://leetcode.cn/problems/fraction-to-recurring-decimal/
// WF1990 https://www.luogu.com.cn/problem/UVA202
// Versiune întărită 1e12 https://ac.nowcoder.com/acm/contest/62622/E
// Cod Python https://ac.nowcoder.com/acm/contest/view-submission?submissionId=63288994
// Dacă este zecimal finit în baza b https://codeforces.com/problemset/problem/983/A 1700
func fractionToDecimal(a, b int) (beforeCycle, cycle []byte) {
	if a == 0 {
		return []byte{'0'}, nil
	}
	var res []byte
	if a < 0 && b > 0 || a > 0 && b < 0 {
		res = []byte{'-'}
	}
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	res = append(res, strconv.Itoa(a/b)...)

	r := a % b
	if r == 0 {
		return res, nil
	}
	res = append(res, '.')

	posMap := map[int]int{}
	for r != 0 {
		if pos, ok := posMap[r]; ok {
			return res[:pos], res[pos:]
		}
		posMap[r] = len(res)
		r *= 10
		res = append(res, '0'+byte(r/b))
		r %= b
	}
	return res, nil
}

// Conversie zecimal în fracție
// zecimal ca "2.15(376)", ceea ce înseamnă "2.15376376376..."
// https://zh.wikipedia.org/wiki/%E5%BE%AA%E7%8E%AF%E5%B0%8F%E6%95%B0#%E5%8C%96%E7%82%BA%E5%88%86%E6%95%B8%E7%9A%84%E6%96%B9%E6%B3%95
func decimalToFraction(decimal string) (a, b int) {
	r := regexp.MustCompile(`(?P<integerPart>\d+)\.?(?P<nonRepeatingPart>\d*)\(?(?P<repeatingPart>\d*)\)?`)
	match := r.FindStringSubmatch(decimal)
	integerPart, nonRepeatingPart, repeatingPart := match[1], match[2], match[3]
	intPartNum, _ := strconv.Atoi(integerPart)
	if repeatingPart == "" {
		repeatingPart = "0"
	}
	b, _ = strconv.Atoi(strings.Repeat("9", len(repeatingPart)) + strings.Repeat("0", len(nonRepeatingPart)))
	a, _ = strconv.Atoi(nonRepeatingPart + repeatingPart)
	if nonRepeatingPart != "" {
		v, _ := strconv.Atoi(nonRepeatingPart)
		a -= v
	}
	a += intPartNum * b
	// Ulterior trebuie simplificat folosind gcd
	// Sau folosim return big.NewRat(a, b)
	return
}

// Calculare expresie (fără paranteze)
// LC227 https://leetcode.cn/problems/basic-calculator-ii/
func calculate(s string) (ans int) {
	s = strings.ReplaceAll(s, " ", "")
	v, sign, stack := 0, '+', []int{}
	for i, b := range s {
		if '0' <= b && b <= '9' {
			v = v*10 + int(b-'0')
			if i+1 < len(s) {
				continue
			}
		}
		switch sign {
		case '+':
			stack = append(stack, v)
		case '-':
			stack = append(stack, -v)
		case '*':
			w := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			stack = append(stack, w*v)
		default: // '/'
			w := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			stack = append(stack, w/v)
		}
		v = 0
		sign = b
	}
	for _, v := range stack {
		ans += v
	}
	return
}

// Gândire inversă
// Provine de la problema C ștearsă https://ac.nowcoder.com/acm/contest/view-submission?submissionId=45798625
// Există o grilă de dimensiune n*m și o listă de poziții țintă de lungime n*m, fiecare poziție reprezintă un punct din grilă și sunt toate distincte
// Grila este inițial goală
// Conform acestei liste, un soldat intră de la marginea grilei de la orice poziție și ajunge la poziția țintă, după care soldatul rămâne în acel punct, următorul soldat începe să intre în grilă
// Fiecare soldat va evita pe cât posibil să treacă prin punctele unde sunt alți soldați
// Returnăm suma numărului de soldați prin care fiecare soldat trebuie să treacă
// n, m <= 500
// Idee:
// Transformăm problema începând cu ultimul soldat care iese invers din grilă
// Pentru o grilă plină, cea mai scurtă cale pentru fiecare soldat până la margine este distanța până la cea mai apropiată margine
// Când un soldat iese din grilă, actualizăm cu BFS cele mai scurte căi ale soldaților din jurul său până la margine (punct gol 0, punct cu om 1)
// Complexitate O((n+m)*min(n,m)^2)
func minMustPassSum(n, m int, targetCells [][2]int) int {
	dis := make([][]int, n)
	filled := make([][]int, n) // dacă celula are om
	inQ := make([][]bool, n)
	for i := range dis {
		dis[i] = make([]int, m)
		filled[i] = make([]int, m)
		for j := range dis[i] {
			dis[i][j] = min(i, n-1-i, j, m-1-j)
			filled[i][j] = 1
		}
		inQ[i] = make([]bool, m)
	}

	ans := 0
	type pair struct{ x, y int }
	dir4 := []pair{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for i := len(targetCells) - 1; i >= 0; i-- {
		p := targetCells[i]
		x, y := p[0], p[1]
		//x--
		//y--
		ans += dis[x][y]
		filled[x][y] = 0
		q := []pair{{x, y}}
		for len(q) > 0 {
			p := q[0]
			q = q[1:]
			x, y := p.x, p.y
			inQ[x][y] = false
			for _, d := range dir4 {
				if xx, yy := x+d.x, y+d.y; 0 <= xx && xx < n && 0 <= yy && yy < m && dis[x][y]+filled[x][y] < dis[xx][yy] {
					dis[xx][yy] = dis[x][y] + filled[x][y]
					if !inQ[xx][yy] {
						inQ[xx][yy] = true
						q = append(q, pair{xx, yy})
					}
				}
			}
		}
	}
	return ans
}

// Numărul minim de pași pentru mutarea calului (mutarea în L) de la (0,0) la (x,y)
// Fără limite LC1197 https://leetcode.cn/problems/minimum-knight-moves/
// http://poj.org/problem?id=1915
// Cu limite + afișare soluție https://www.acwing.com/problem/content/3527/
/*
# https://leetcode.cn/problems/maximum-number-of-moves-to-kill-all-pawns/
def minKnightMoves(self, x: int, y: int) -> int:
   x, y = abs(x), abs(y)
   x, y = min(x, y), max(x, y)  # swap
   if x == 0 and y == 1:
	   return 3
   if x == y == 2:
	   return 4
   if y > 2 * x:
	   x += (y - 2 * x + 1) // 4 * 2
   return (x + y) // 3 + (x + y) % 3
*/
func minKnightMoves(x, y int, abs func(int) int) int {
	// TODO proveniența algoritmului?
	x, y = abs(x), abs(y)
	if x == 2 && y == 2 {
		return 4
	}
	if x+y == 1 {
		return 3
	}
	ans := max((x+1)/2, (y+1)/2, (x+y+2)/3)
	ans += (ans ^ x ^ y) & 1
	return ans
}

// Grilă
// Plecăm de la (sx,sy), mergem spre dreapta-jos, la întâlnirea cu limita ricoșăm, returnăm numărul minim de pași pentru a ajunge la (tx,ty)
// Dacă nu putem ajunge, returnăm -1
func minDiagonalMove(n, m, sx, sy, tx, ty int) (step int) {
	vis := make([][][2][2]bool, n)
	for i := range vis {
		vis[i] = make([][2][2]bool, m)
	}
	dx, dy := 1, 1
	vis[sx][sy][dx][dy] = true
	x, y := sx, sy
	for x != tx || y != ty {
		step++
		xx, yy := x+dx, y+dy
		if xx < 0 || xx >= n || yy < 0 || yy >= m {
			if xx < 0 || xx >= n {
				dx = -dx
			}
			if yy < 0 || yy >= m {
				dy = -dy
			}
			//xx, yy = x+dx, y+dy // unele probleme ricoșează direct
			xx, yy = x, y // unele probleme se opresc un pas
		}
		x, y = xx, yy
		if vis[x][y][(dx+1)/2][(dy+1)/2] {
			return -1
		}
		vis[x][y][(dx+1)/2][(dy+1)/2] = true
	}
	return
}

// Determină dacă 6 dreptunghiuri sunt cele 6 fețe ale unui paralelipiped
// NEERC04 https://www.luogu.com.cn/problem/UVA1587
func isCuboid(rect [][2]int) bool {
	for i, r := range rect {
		if r[0] > r[1] {
			rect[i] = [2]int{r[1], r[0]}
		}
	}
	sort.Slice(rect, func(i, j int) bool { a, b := rect[i], rect[j]; return a[0] < b[0] || a[0] == b[0] && a[1] < b[1] })
	for i := 0; i < 6; i += 2 {
		if rect[i] != rect[i+1] { // NOTE: [2]
			return false
		}
	}
	y0, y2 := rect[0][1], rect[2][1]
	return rect[2][0] == rect[0][0] && (rect[4] == [2]int{y0, y2} || rect[4] == [2]int{y2, y0})
}

// Problema lui Josephus
// Idee: folosim formula recurentă, calculăm de jos în sus
// https://zh.wikipedia.org/wiki/%E7%BA%A6%E7%91%9F%E5%A4%AB%E6%96%AF%E9%97%AE%E9%A2%98
// https://oi-wiki.org/misc/josephus/ atenție când k este mic, există o abordare O(klogn)
// https://www.scirp.org/pdf/OJDM_2019101516120841.pdf Generalizations of the Feline and Texas Chainsaw Josephus Problems
//
// LCR187 https://leetcode.cn/problems/yuan-quan-zhong-zui-hou-sheng-xia-de-shu-zi-lcof/
// LC1823 https://leetcode.cn/problems/find-the-winner-of-the-circular-game/
// https://codeforces.com/gym/101955/problem/K
func josephusProblem(n, k int) int {
	cur := 0
	for i := 2; i <= n; i++ {
		cur = (cur + k) % i
	}
	return cur + 1 // indexare de la 1
}

// Distribuire uniformă de cărți de joc https://www.luogu.com.cn/problem/P1031
// Circular https://www.luogu.com.cn/problem/P2512
//      https://www.luogu.com.cn/problem/P3051
//      https://www.luogu.com.cn/problem/P4016
//      UVa11300 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=25&page=show_problem&problem=2275
// Circular + afișare soluție https://www.luogu.com.cn/problem/P2125
// Circular bidimensional https://www.acwing.com/problem/content/107/
func minMoveToAllSameInCircle(a []int, abs func(int) int) (ans int) {
	n := len(a)
	avg := 0
	for _, v := range a {
		avg += v
	}
	if avg%n != 0 {
		return -1
	}
	avg /= n
	sum := make([]int, n)
	sum[0] = a[0] - avg
	for i := 1; i < n; i++ {
		sum[i] = sum[i-1] + a[i] - avg
	}
	slices.Sort(sum) // se poate folosi și quick select pentru a găsi mediana
	mid := sum[n/2]
	for _, v := range sum {
		ans += abs(v - mid)
	}
	return
}

// Conversie expresie în arbore de expresie
// https://leetcode.cn/submissions/detail/186220993/
func parseExpression(s string) {
	s = strings.TrimSpace(s)
	type node struct {
		lo, ro *node
		res    int
		op     byte
	}

	n := len(s)
	left := make([]int, n)
	stk := []int{}
	for i := n - 1; i >= 0; i-- {
		if s[i] == ')' {
			stk = append(stk, i)
		} else if s[i] == '(' {
			left[stk[len(stk)-1]] = i
			stk = stk[:len(stk)-1]
		}
	}
	var parse func(l, r int) *node
	parse = func(l, r int) *node {
		o := &node{}
		// Deoarece expresia este asociativă la stânga, trebuie să construim arborele de expresie de la dreapta la stânga
		if s[r] == ')' {
			ll := left[r]
			ro := parse(ll+1, r-1)
			if ll == l {
				return ro
			}
			o.ro = ro
			o.op = s[ll-1]
			o.lo = parse(l, ll-2)
		} else {
			ro := &node{res: int(s[r] & 15)} // cifră unică
			if l == r {
				return ro
			}
			o.ro = ro
			o.op = s[r-1]
			o.lo = parse(l, r-2)
		}
		//calc(o) // calculează expresia
		return o
	}
	root := parse(0, n-1)
	_ = root
}

// Constanta Champernowne
// Returnează cifra k-a după punctul zecimal
// De exemplu k=1 este prima cifră după punctul zecimal, adică 1
// https://en.wikipedia.org/wiki/Champernowne_constant
// https://oeis.org/A033307
//
// https://leetcode.cn/contest/espressif-2021/problems/fSghVj/
// https://codeforces.com/problemset/problem/2132/D 1600 suma primelor k termeni
// - https://leetcode.cn/problems/find-products-of-elements-of-big-array/ problemă similară LC3145. Produsul elementelor unui array mare
// https://projecteuler.net/problem=40
func champernowneConstant(k int) int {
	const base = 10
	for width, pw := 1, base; ; width++ {
		if width*pw > k {
			s := strconv.FormatUint(uint64(k/width), base)
			return int(s[k%width] - '0')
		}
		k += pw
		pw *= base
	}
}

// Algoritmul de vot Boyer-Moore pentru găsirea majoritarului absolute (absolute mode, majority)
// Boyer–Moore majority vote algorithm
// https://en.wikipedia.org/wiki/Boyer%E2%80%93Moore_majority_vote_algorithm
// LC169 https://leetcode.cn/problems/majority-element/
// LC229 变形 https://leetcode.cn/problems/majority-element-ii/
// LC2780 https://leetcode.cn/problems/minimum-index-of-a-valid-split/
func majorityVote(a []int) (mode int) {
	cnt := 0
	for _, v := range a {
		if cnt == 0 {
			mode = v
		}
		if v == mode {
			cnt++
		} else {
			cnt--
		}
	}
	return
}

// Dați n puncte de coordonate în planul 2D, câte puncte poate acoperi maxim o cruce centrată în (x,y)?
// https://atcoder.jp/contests/abc176/tasks/abc176_e
// Avansat: fiecare punct are o greutate diferită https://atcoder.jp/contests/abc298/tasks/abc298_f
func maxCover(a [][3]int) (ans int) {
	type pair struct{ r, c int }
	grid := make(map[pair]int, len(a))
	rowSum := map[int]int{}
	colSum := map[int]int{}
	for _, p := range a {
		r, c, v := p[0], p[1], p[2]
		grid[pair{r, c}] = v
		rowSum[r] += v
		colSum[c] += v
	}

	type cs struct{ c, s int }
	colList := make([]cs, 0, len(colSum))
	for x, s := range colSum {
		colList = append(colList, cs{x, s})
	}
	sort.Slice(colList, func(i, j int) bool { return colList[i].s > colList[j].s })

	for r, s := range rowSum {
		for _, cs := range colList {
			v, ok := grid[pair{r, cs.c}] // fiecare punct este vizitat cel mult o dată
			if !ok {
				ans = max(ans, s+cs.s)
				break // cheia pentru a garanta complexitatea O(n): colList este sortat descrescător, următoarele vor fi doar mai mici, nu e nevoie să parcurgem
			}
			ans = max(ans, s+cs.s-v)
		}
	}
	return
}

// Cel mult k operații, fiecare operație scade un număr cu unu, obiectivul este să minimizăm maximul din array
// Nu putem face a[i] negativ
// https://codeforces.com/problemset/problem/960/B
func minMaxArray(a []int, k int) {
	sort.Sort(sort.Reverse(sort.IntSlice(a)))
	a = append(a, 0) // santinelă

	sum := 0
	for i := 0; a[i] > 0; {
		v := a[i]
		for ; a[i] == v; i++ {
			sum += v
		}
		if sum-k >= a[i]*i {
			sum -= k
			h, ex := sum/i, sum%i
			// ex bucăți de h+1, i-ex bucăți de h, restul neschimbat
			for j := 0; j < ex; j++ {
				a[j] = h + 1
			}
			for j := ex; j < i; j++ {
				a[j] = h
			}
			return
		}
	}
	// toate 0
	for i := range a {
		a[i] = 0
	}
}

// Mutăm 'b' la stânga de k ori în "aa...abb...b" (a bucăți 'a' și b bucăți 'b'), care este șirul cu ordinea lexicografică maximă?
func moveAB(a, b, k int) string {
	if k > a*b { // ilegal
		return ""
	}
	const A, B = "a", "b"
	lb, ex := k/a, k%a
	if ex == 0 {
		return strings.Repeat(B, lb) + strings.Repeat(A, a) + strings.Repeat(B, b-lb)
	}
	return strings.Repeat(B, lb) + strings.Repeat(A, a-ex) + B + strings.Repeat(A, ex) + strings.Repeat(B, b-1-lb)
}

// https://www.facebook.com/codingcompetitions/hacker-cup/2023/practice-round/problems/C
func twoApplesADay(a []int) int {
	n := len(a)
	if n == 1 {
		return 1
	}

	const low = 1
	slices.Sort(a)
o:
	for _, sum := range []int{a[0] + a[n-2], a[0] + a[n-1], a[1] + a[n-1]} {
		ans := low - 1
		l, r := 0, n-1
		for l < r {
			if a[l]+a[r] == sum {
				l++
				r--
				continue
			}
			if ans >= low {
				continue o
			}
			if a[l]+a[r] < sum {
				ans = sum - a[l]
				l++
			} else {
				ans = sum - a[r]
				r--
			}
			if ans < low {
				continue o
			}
		}
		if ans < low {
			ans = sum - a[l]
		}
		if ans >= low {
			return ans
		}
	}
	return -1
}

// Putem schimba doar cifre adiacente care diferă cu 1 (se poate schimba și 0 cu 9)
// Afișează cea mai mică ordine lexicografică
//
// Fie a=s[0], prima cifră din răspuns poate fi doar a-1 sau a (dacă a=9, se poate schimba cu 0; dacă este 0, nu e nevoie să schimbăm, cazuri speciale)
// Poate fi a-1? Verificăm dacă la stânga primului a-1 există doar a și a-2
// Apoi discutăm a=s[1], și așa mai departe
// Folosim 10 cozi pentru a stoca indicii de apariție ai fiecărei cifre, de fiecare dată luăm capul cozii pentru verificare
// Complexitate O(10n): complexitatea unui proces de verificare este O(10), în total există n verificări
//
// https://ac.nowcoder.com/acm/contest/65259/C
// Versiunea care nu permite schimbarea între 0 și 9 urmează
func makeLexicographicallySmallestStringBySwappingAdjacentElements(s string, abs func(int) int) string {
	n := len(s)
	pos := [10][]int{}
	for i, b := range s {
		b -= '0'
		pos[b] = append(pos[b], i)
	}

	check := func(b byte) bool {
		if len(pos[b]) == 0 {
			return false
		}
		for i := byte(0); i <= 9; i++ {
			if i == b {
				continue
			}
			d := abs(int(i) - int(b))
			if d != 1 && d != 9 && len(pos[i]) > 0 && pos[i][0] < pos[b][0] {
				return false
			}
		}
		return true
	}

	ans := make([]byte, 0, n)
	used := make([]bool, n+1)
	for i := 0; i < n; {
		b := s[i] - '0'
		x := (b + 9) % 10 // b-1
		y := (b + 1) % 10
		if x > y {
			x, y = y, x
		}
		if x < b && check(x) {
			b = x
		} else if y < b && check(y) {
			b = y
		}

		ans = append(ans, '0'+b)
		used[pos[b][0]] = true
		pos[b] = pos[b][1:]

		for used[i] {
			i++
		}
	}
	return string(ans)
}

// Versiunea care nu permite schimbarea între 0 și 9
func makeLexicographicallySmallestStringBySwappingAdjacentElements2(a []int) []int {
	const mx = 9
	pos := [mx + 1][]int{}
	for i, v := range a {
		pos[v] = append(pos[v], i)
	}

	check := func(v int) bool {
		if len(pos[v]) == 0 {
			return false
		}
		for i := 0; i <= mx; i++ {
			if (i < v-1 || i > v+1) && len(pos[i]) > 0 && pos[i][0] < pos[v][0] {
				return false
			}
		}
		return true
	}

	n := len(a)
	ans := make([]int, 0, n)
	used := make([]bool, n+1)
	for i := 0; i < n; {
		v := a[i]
		if v == 0 {
			continue
		}
		if check(v - 1) { // schimbăm v-1 aici
			v--
		}

		ans = append(ans, v)
		used[pos[v][0]] = true
		pos[v] = pos[v][1:]

		for used[i] {
			i++
		}
	}
	return ans
}

// Parsare oră și minut
// - [1736. Cea mai târzie oră obținută prin înlocuirea cifrelor ascunse](https://leetcode.cn/problems/latest-time-by-replacing-hidden-digits/) 1264
// - [3114. Cea mai târzie oră pe care o puteți obține după înlocuirea caracterelor](https://leetcode.cn/problems/latest-time-you-can-obtain-after-replacing-characters/) 1291
// - [2224. Numărul minim de operații pentru a converti timpul](https://leetcode.cn/problems/minimum-number-of-operations-to-convert-time/) 1296
// - [1904. Numărul de runde complete pe care le-ai jucat](https://leetcode.cn/problems/the-number-of-full-rounds-you-have-played/) 1498
// - [2933. Angajați cu acces ridicat](https://leetcode.cn/problems/high-access-employees/) 1537
// Parsare lună și zi: LC2409 https://leetcode.cn/problems/count-days-spent-together/
func parseTime(s string) (hour, minute, total int) {
	hour = int(s[0]&15)*10 + int(s[1]&15)
	minute = int(s[3]&15)*10 + int(s[4]&15)
	total = hour*60 + minute
	return
}

// Acoperire intervale
// Dați câteva intervale, alegeți cât mai puține intervale pentru a acoperi un segment specificat [s,t].
// Formulare alternativă: din i putem sări la orice punct întreg din [i,i+a[i]]
// Returnează numărul minim de sărituri pentru a ajunge de la 0 la n-1
// Dacă nu putem ajunge la n-1, returnează -1
// Notă: pentru probleme complexe transformate, folosirea ciclurilor grupate este mai puțin predispusă la erori
// - [45. Jocul de sărituri II](https://leetcode.cn/problems/jump-game-ii/)
// - [1024. Montaj video](https://leetcode.cn/problems/video-stitching/) 1746
// - [1326. Numărul minim de robinete pentru a uda grădina](https://leetcode.cn/problems/minimum-number-of-taps-to-open-to-water-a-garden/) 1885
// [Diagramă ilustrată] https://leetcode.cn/problems/minimum-number-of-taps-to-open-to-water-a-garden/solution/yi-zhang-tu-miao-dong-pythonjavacgo-by-e-wqry/
// https://codeforces.com/problemset/problem/1630/C 2200 variantă
// https://codeforces.com/problemset/problem/1066/B 1500 această problemă nu se pune, dar dacă r-ul fiecărui încălzitor este diferit, devine Jump Game II
func minJumpNumbers(a []int) (ans int) {
	curR := 0 // capătul drept al podului deja construit
	nxtR := 0 // valoarea maximă a capătului drept al următorului pod
	// aici nu parcurgem până la n-1, deoarece este deja destinația finală
	for i, d := range a[:len(a)-1] {
		r := i + d
		nxtR = max(nxtR, r)
		if i == curR { // am ajuns la capătul drept al podului deja construit
			if i == nxtR { // indiferent cum construim podul, nu putem ajunge de la i la i+1
				return -1
			}
			curR = nxtR // construim următorul pod
			ans++
		}
	}
	return
}

// Îmbinare intervale
// Îmbinăm toate intervalele închise suprapuse din a (chiar dacă se suprapune doar un capăt, se consideră suprapunere)
// Atenție [1,1] și [2,2] nu pot fi îmbinate în [1,2]
// Notă: această abordare este predispusă la erori în probleme transformate, o metodă mai stabilă este array-ul diferențiat
// LC56 https://leetcode.cn/problems/merge-intervals/
// https://codeforces.com/problemset/problem/1101/C 1500
// https://codeforces.com/problemset/problem/1626/C 1700
// - Cod de îmbinare în ordine inversă https://codeforces.com/contest/1626/submission/211306494
// https://codeforces.com/problemset/problem/1859/D 1800
// https://codeforces.com/problemset/problem/1260/D 1900
// Vezi și „Greedy pe intervale" în common.go
func mergeIntervals(a [][]int) [][]int {
	slices.SortFunc(a, func(a, b []int) int { return a[0] - b[0] }) // sortăm după capătul stâng al intervalului
	merged := [][]int{}
	l0 := a[0][0]
	maxR := a[0][1]
	for _, p := range a[1:] { // începem de la al doilea interval
		l, r := p[0], p[1]
		// Dacă vrem să îmbinăm [1,1] și [2,2], schimbăm mai jos cu if l-1 > maxR
		if l > maxR { // descoperim un interval nou
			merged = append(merged, []int{l0, maxR}) // adăugăm mai întâi cel vechi la răspuns
			l0 = l                                   // înregistrăm capătul stâng al noului interval
		}
		maxR = max(maxR, r)
	}
	merged = append(merged, []int{l0, maxR}) // ultimul interval nou descoperit adăugat la răspuns

	{
		// intervalul închis care conține x
		var x int
		i := sort.Search(len(merged), func(i int) bool { return merged[i][1] >= x })
		if i < len(merged) && merged[i][0] <= x {
			// ans[i]...
		}
	}

	return merged
}
