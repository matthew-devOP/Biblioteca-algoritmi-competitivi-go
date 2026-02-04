package copypasta

import (
	"math"
	"math/bits"
	"runtime/debug"
)

// Trie Binar pentru XOR (01 Trie)
// Un arbore binar (cu toate nodurile frunză la aceeași adâncime)
// Problemă șablon LC421 https://leetcode.cn/problems/maximum-xor-of-two-numbers-in-an-array/
// LC1707 https://leetcode.cn/problems/maximum-xor-with-an-element-from-array/
// LC1803 https://leetcode.cn/problems/count-pairs-with-xor-in-a-range/
// LC2479 folosind caracteristicile parcurgerii în preordine https://leetcode.cn/problems/maximum-xor-of-two-non-overlapping-subtrees/
// https://codeforces.com/problemset/problem/1847/C 1400
// https://codeforces.com/problemset/problem/706/D 1800
// https://codeforces.com/problemset/problem/923/C 1800 lexicografic minim
// https://codeforces.com/problemset/problem/2093/G 1900
// https://codeforces.com/problemset/problem/817/E 2000
// https://codeforces.com/problemset/problem/842/D 2000
// https://codeforces.com/problemset/problem/665/E 2100
// - LC3632 https://leetcode.cn/problems/subarrays-with-xor-at-least-k/ (problemă premium)
// https://codeforces.com/problemset/problem/1446/C 2100
// https://codeforces.com/problemset/problem/282/E 2200 XOR maxim între prefix de array și sufix de array (prefix și sufix nu se suprapun, dar această restricție poate fi ignorată)
// https://codeforces.com/problemset/problem/979/D 2200
// https://codeforces.com/problemset/problem/888/G 2300
// https://codeforces.com/problemset/problem/1720/D2 2400 transformare 
// https://codeforces.com/problemset/problem/1777/F 2400 unire euristică
// https://codeforces.com/problemset/problem/1983/F 2500
// https://codeforces.com/problemset/problem/241/B 2700 calculare număr și sumă
// https://codeforces.com/problemset/problem/1849/F 2700
// https://codeforces.com/problemset/problem/1055/F 2900
// https://codeforces.com/problemset/problem/1616/H 3000
// https://www.luogu.com.cn/problem/P10218
// https://acm.hdu.edu.cn/showproblem.php?pid=6955 cel mai scurt interval cu suma XOR ≥k

// Implementare cu pointeri, dezactivarea GC poate accelera semnificativ
func init() { debug.SetGCPercent(-1) }

/* Dacă tot depășește timpul, se poate schimba în implementare cu array

var nodes [n * (trieBitLen + 3 - lungimea binară a lui n)]node
var cur uint

func newNode() *node {
	cur++
	nodes[cur] = node{} // resetare
	return &nodes[cur]
}

*/

type trie01Node struct {
	son [2]*trie01Node
	cnt int // numărul de frunze din subarbore (număr de elemente)
	min int // valoarea minimă din subarbore
}

type trie01 struct{ root *trie01Node }

func newTrie01() *trie01 { return &trie01{&trie01Node{min: math.MaxInt}} }

const trieBitLen = 31 // 30 for 1e9, 63 for int64, or bits.Len(MAX_VAL)

func (trie01) bin(v int) []byte {
	s := make([]byte, trieBitLen)
	for i := range s {
		s[i] = byte(v >> (trieBitLen - 1 - i) & 1)
	}
	return s
}

func (t *trie01) put(v int) *trie01Node {
	o := t.root
	if v < o.min {
		o.min = v
	}
	for i := trieBitLen - 1; i >= 0; i-- {
		b := v >> i & 1
		if o.son[b] == nil {
			o.son[b] = &trie01Node{min: math.MaxInt}
		}
		o = o.son[b]
		o.cnt++
		if v < o.min {
			o.min = v
		}
	}
	//o.val = v
	return o
}

// https://codeforces.com/problemset/problem/282/E 2200
// LC1938 https://leetcode.cn/problems/maximum-genetic-difference-query/
func (t *trie01) del(v int) *trie01Node {
	o := t.root
	for i := trieBitLen - 1; i >= 0; i-- {
		o = o.son[v>>i&1]
		o.cnt--
	}
	return o
}

// Returnează valoarea minimă XOR între v și toate numerele din trie, trie nu poate fi gol
// Notă: dacă se cere valoarea minimă XOR între a[i] și elementele din array-ul a, se poate șterge mai întâi a[i] din trie01, se calculează, apoi se reinserează a[i]
// https://codeforces.com/problemset/problem/888/G 2300
func (t *trie01) minXor(v int) (ans int) {
	o := t.root
	for i := trieBitLen - 1; i >= 0; i-- {
		b := v >> i & 1
		if o.son[b] == nil {
			ans |= 1 << i
			b ^= 1
		}
		o = o.son[b]
	}
	return
}

// Graf complet, ponderea muchiei este a[v]^a[w], calculează MST
// Algoritmul Boruvka, conectare muchii prin divide et impera
// O(nlognlogU)
// https://codeforces.com/problemset/problem/888/G 2300
func xorMST(a []int) (ans int) {
	var f func([]int, int)
	f = func(a []int, p int) {
		if a == nil || p < 0 {
			return
		}
		b := [2][]int{}
		for _, v := range a {
			k := v >> p & 1
			b[k] = append(b[k], v)
		}
		if b[0] != nil && b[1] != nil {
			// o muchie cu pondere minimă între b[0] și b[1]
			t := newTrie01()
			for _, v := range b[0] {
				t.put(v)
			}
			minXor := math.MaxInt
			for _, v := range b[1] {
				minXor = min(minXor, t.minXor(v))
			}
			ans += minXor
		}
		f(b[0], p-1)
		f(b[1], p-1)
	}
	f(a, trieBitLen-1)
	return
}

// Returnează valoarea maximă XOR între v și toate numerele din trie, trie nu poate fi gol
// Problemă șablon LC421 https://leetcode.cn/problems/maximum-xor-of-two-numbers-in-an-array/
// Cu constrângeri LC2935 https://leetcode.cn/problems/maximum-strong-pair-xor-ii/
// Offline LC1707 https://leetcode.cn/problems/maximum-xor-with-an-element-from-array/ Notă: se poate interoga online prin înregistrarea valorii minime din subarbore
// https://codeforces.com/problemset/problem/1847/C 1400
// https://codeforces.com/problemset/problem/2093/G 1900
// todo Problemă șablon: cel mai lung drum XOR în arbore https://www.luogu.com.cn/problem/P4551
func (t *trie01) maxXor(v int) (ans int) {
	o := t.root
	for i := trieBitLen - 1; i >= 0; i-- {
		b := v >> i & 1
		if o.son[b^1] != nil {
			ans |= 1 << i
			b ^= 1
		}
		o = o.son[b]
	}
	return
}

// Returnează a k-a cea mai mare valoare XOR între v și toate numerele din trie
// k începe de la 1
// Dacă k depășește numărul de elemente din trie, returnează 0
// https://www.luogu.com.cn/problem/P5283 [Examen 12 Provincii 2019] XOR Zongzi (heap)
// https://atcoder.jp/contests/abc252/tasks/abc252_h
func (t *trie01) maxXorKth(v, k int) (ans int) {
	o := t.root
	for i := trieBitLen - 1; i >= 0; i-- {
		b := v >> i & 1
		if o.son[b^1] != nil {
			if k <= o.son[b^1].cnt {
				ans |= 1 << i
				b ^= 1
			} else {
				k -= o.son[b^1].cnt
			}
		}
		o = o.son[b]
	}
	return
}

// Menținere dinamică a valorii minime XOR între oricare două numere https://atcoder.jp/contests/abc308/tasks/abc308_g https://ac.nowcoder.com/acm/contest/53485/F
// Necesită utilizarea unui arbore echilibrat

// maxXor poate fi implementat și cu tabel hash
// https://leetcode.cn/problems/maximum-xor-of-two-numbers-in-an-array/solution/tu-jie-jian-ji-gao-xiao-yi-tu-miao-dong-1427d/
// Abordare cu spațiu O(1) https://leetcode.cn/problems/maximum-xor-of-two-numbers-in-an-array/solution/lei-si-kuai-su-pai-xu-de-fen-zhi-suan-fa-9eqx/
func findMaximumXOR(a []int) (ans int) {
	highBit := trieBitLen - 1
	//highBit := bits.Len(uint(slices.Max(a))) - 1
	seen := map[int]bool{}
	for i := highBit; i >= 0; i-- {
		clear(seen)
		mask := ans | 1<<i
		for _, v := range a {
			v &= mask
			if seen[v^mask] { // Pentru fiecare v' = v&mask, verifică dacă există w' care satisface v' ^ w' = mask
				ans = mask
				break
			}
			seen[v] = true
		}
	}
	return
}

// Valoarea maximă XOR între v și toate numerele din trie care nu depășesc limit
// Returnează -1 dacă nu există
// https://codeforces.com/problemset/problem/979/D 2200
// LC1707 https://leetcode.cn/problems/maximum-xor-with-an-element-from-array/
func (t *trie01) maxXorWithLimitVal(v, limit int) (ans int) {
	o := t.root
	if o.min > limit {
		return -1
	}
	// Deoarece verificarea de mai sus garantează existența unei valori, nu este nevoie să verificăm dacă o este nil în continuare
	for i := trieBitLen - 1; i >= 0; i-- {
		b := v >> i & 1
		if o.son[b^1] != nil && o.son[b^1].min <= limit {
			ans |= 1 << i
			b ^= 1
		}
		o = o.son[b]
	}
	return
}

// Calculează numărul de elemente cu valoarea XOR cu v <= limit (iterând v=a[i], adunând, se poate obține rangul lui limit)
// Principiul de bază este că atunci când un anumit bit al lui limit+1 este 1, dacă valoarea XOR pe acel bit este 0, atunci biții următori pot lua orice cifră
// De ce să scriem așa? Dacă discutăm despre limit în loc de limit+1, trebuie să tratăm separat cazul când ajungem la o frunză (exact egal cu limit)
// Dacă se caută >= limit, atunci folosim numărul total de elemente din trie, minus numărul de elemente < limit
// LC1803 https://leetcode.cn/problems/count-pairs-with-xor-in-a-range/
// https://codeforces.com/problemset/problem/817/E 2000
// https://codeforces.com/problemset/problem/665/E 2100
// - LC3632 https://leetcode.cn/problems/subarrays-with-xor-at-least-k/ (problemă premium)
// https://codeforces.com/problemset/problem/1983/F 2500
// https://codeforces.com/problemset/problem/241/B 2700 calculare număr și sumă
// Vezi și maxXorKth
func (t *trie01) countLimitXOR(v, high int) (cnt int) {
	// Schimbat în high+1 (calculează numărul de elemente cu valoarea XOR cu v mai mică decât high), pentru a facilita calculul
	// Atenție: high+1 poate fi egal cu 1<<trieBitLen
	// Deci trieBitLen trebuie mărit cu unu (de exemplu, 30 devine 31)
	high++

	o := t.root
	for i := trieBitLen - 1; i >= 0; i-- {
		b := v >> i & 1
		if high>>i&1 > 0 {
			if o.son[b] != nil {
				cnt += o.son[b].cnt
			}
			b ^= 1
		}
		if o.son[b] == nil {
			break
		}
		o = o.son[b]
	}
	return
}

// Mai sus poate fi implementat și cu tabel hash
// Ilustrare grafică https://leetcode.cn/problems/count-pairs-with-xor-in-a-range/solutions/2045560/bu-hui-zi-dian-shu-zhi-yong-ha-xi-biao-y-p2pu/
func countLimitXOR(a []int, limit int) int {
	cnt := map[int]int{}
	for _, v := range a {
		cnt[v]++
	}

	ans := 0
	for limit++; limit > 0; limit /= 2 {
		tmp := cnt
		cnt = map[int]int{}
		for v, c := range tmp {
			if limit&1 > 0 {
				ans += c * tmp[(limit-1)^v]
			}
			cnt[v>>1] += c
		}
	}
	return ans / 2
}

// Implementarea a doua
// Sare peste 0-urile din limit+1
func countLimitXOR2(a []int, limit int) int {
	limit++
	p := bits.TrailingZeros(uint(limit))
	cnt := map[int]int{}
	for _, x := range a {
		cnt[x>>p]++
	}
	limit >>= p

	ans := 0
	for limit > 0 {
		limit--
		p := bits.TrailingZeros(uint(limit))
		nxt := map[int]int{}
		for x, c := range cnt {
			ans += c * cnt[x^limit]
			nxt[x>>p] += c
		}
		cnt = nxt
		limit >>= p
	}
	return ans / 2
}

// Valoarea maximă XOR între v și toate numerele din trie cu XOR care nu depășește limit
// Returnează -1 dacă nu există
// Principiul este același ca la countLimitXOR
func (t *trie01) maxXorWithLimitXor(v, limit int) (ans int) {
	limit++ // schimbat în <
	var lastO *trie01Node
	lastI, lastAns := -2, 0
	o := t.root
	for i := trieBitLen - 1; i >= 0; i-- {
		b := v >> i & 1
		if limit>>i&1 > 0 {
			if o.son[b] != nil {
				lastO, lastI, lastAns = o.son[b], i-1, ans
			}
			if o.son[b^1] != nil {
				ans |= 1 << i
			}
			b ^= 1
		}
		if o.son[b] == nil {
			break
		}
		o = o.son[b]
	}

	if lastI < -1 {
		return -1
	}

	ans = lastAns
	o = lastO
	for i := lastI; i >= 0; i-- {
		b := v >> i & 1
		if o.son[b^1] != nil {
			ans |= 1 << i
			b ^= 1
		}
		o = o.son[b]
	}
	return
}

// Calculează mex-ul tuturor elementelor din trie după aplicarea XOR cu xor
// Dacă doar calculezi mex-ul tuturor elementelor din trie, trimite xor = 0
// ! Trebuie să garantezi că nu există elemente duplicate în trie
// https://codeforces.com/problemset/problem/842/D 2000
func (t *trie01) mex(xor int) (mex int) {
	o := t.root
	for i := trieBitLen - 1; i >= 0 && o != nil; i-- {
		b := xor >> i & 1
		// cnt reprezintă numărul de frunze din subarbore, adică numărul de elemente
		if o.son[b] != nil && o.son[b].cnt == 1<<i {
			mex |= 1 << i
			b ^= 1
		}
		o = o.son[b]
	}
	return
}

// Persistență
// EXTRA: Trie Binar XOR persistabil
// Atenție: pentru a copia un trie01Node, receptorul aici nu este pointer
// roots := make([]*trie01Node, n+1)
// roots[0] = trie01Node{}.put(0, trieBitLen-1)
// roots[i+1] = roots[i].put(v, trieBitLen-1)
// Problemă șablon (suma XOR maximă) https://www.luogu.com.cn/problem/P4735
// todo https://www.luogu.com.cn/problem/P4592
// https://codeforces.com/problemset/problem/1777/F 2400 todo
// https://codeforces.com/problemset/problem/1665/E 2500 todo
func (o trie01Node) put(v, k int) *trie01Node {
	if k < 0 {
		return &o
	}
	b := v >> k & 1
	if o.son[b] == nil {
		o.son[b] = &trie01Node{}
	}
	o.son[b] = o.son[b].put(v, k-1)
	//o.maintain()
	return &o
}

// Câte noduri poate avea cel mult un Trie Binar (0-1 trie) format din n numere în intervalul [0, 2^w)?
// n*(w-logn) + 2^(logn+1) - 1, unde logn = int(log_2(n)) = bit.Len(n)-1
// În utilizarea practică, se poate folosi simplu n*(w+3-bit.Len(n)) ca înlocuitor
// O(max(n*(logU-logn),n))
// Metoda de construcție: mai întâi folosește cea mai mare putere a lui 2 care nu depășește n pentru a construi un arbore binar complet, apoi pune numerele rămase în nivelul următor al arborelui
// Se trimit n și limita superioară a intervalului de date maxV
// Returnează n numere, fiecare număr în intervalul [0, maxV]
// Când maxV = 2^30-1, numărul de noduri din Trie Binar (0-1 trie) pentru diferiți n
//   n   număr de noduri
// 1e5 1531071
// 2e5 2862143
// 3e5 4124287
// 4e5 5324287
// 5e5 6524287
// 6e5 7648575
// 7e5 8748575
// 8e5 9848575
// 9e5 10948575
// 1e6 12048575
// Când maxV = 1e9, numărul de noduri din Trie Binar (0-1 trie) pentru diferiți n
//   n   număr de noduri
// 1e5 1522076
// 2e5 2844147
// 3e5 4088288
// 4e5 5288288
// 5e5 6511723
// 6e5 7576570
// 7e5 8676570
// 8e5 9776570
// 9e5 10876570
// 1e6 12023441
func generateMaxNodes01TrieData(n, maxV int) []int {
	shift := bits.Len(uint(maxV)) - bits.Len(uint(n)) + 1
	a := make([]int, 0, n)
	// Construiește un Trie Binar (01-trie) cu partea superioară ca arbore binar complet, iar partea inferioară ca un șir de 0...0
	for i := 0; i<<shift <= maxV; i++ {
		v := i << shift
		a = append(a, v)
	}
	// Umple nivelul următor al părții superioare, deoarece partea inferioară începe cu 0, aici trebuie folosit un shift impar
	for i := 0; len(a) < n; i++ {
		v := (i<<1 | 1) << (shift - 1)
		a = append(a, v)
	}
	return a
}
