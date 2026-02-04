package copypasta

import (
	. "fmt"
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

/* Bitset
Uneori poate fi înlocuit cu big.Int
Parțial inspirat din codul sursă al bibliotecii standard C++ https://gcc.gnu.org/onlinedocs/libstdc++/libstdc++-html-USERS-3.4/bitset-source.html
NOTĂ: Dacă metoda nu trebuie să modifice b, ci să returneze o copie modificată, adaugă b = slices.Clone(b) la începutul metodei și returnează b
NOTĂ: Dacă eficiența este insuficientă, încearcă Arbore de Segmente 0-1, vezi segment_tree01.go

https://codeforces.com/problemset/problem/33/D (poate fi rezolvat și cu LCA)
https://codeforces.com/contest/1826/problem/E
https://atcoder.jp/contests/abc258/tasks/abc258_g
https://atcoder.jp/contests/arc087/tasks/arc087_b
https://atcoder.jp/contests/abc348/tasks/abc348_f

LC1942. Numărul celui mai mic scaun neocupat https://leetcode.cn/problems/the-number-of-the-smallest-unoccupied-chair/

*/
const _w = bits.UintSize

func NewBitset(n int) Bitset { return make(Bitset, (n+_w-1)/_w) } // Necesită ceil(n/_w) întregi de _w biți

type Bitset []uint

func (b Bitset) Has(p int) bool { return b[p/_w]&(1<<(p%_w)) != 0 } // get / test
func (b Bitset) Set(p int)      { b[p/_w] |= 1 << (p % _w) }        // Setează pe 1
func (b Bitset) Reset(p int)    { b[p/_w] &^= 1 << (p % _w) }       // Setează pe 0
func (b Bitset) Flip(p int)     { b[p/_w] ^= 1 << (p % _w) }        // Inversează

func (b Bitset) SetAll1() {
	for i := range b {
		b[i] = math.MaxUint
	}
}

// Parcurge toate pozițiile cu valoarea 1
// Dacă există cerințe pentru interval, poți face return p < n în f
func (b Bitset) Foreach(f func(p int) (Break bool)) {
	for i, v := range b {
		for ; v > 0; v &= v - 1 {
			j := i*_w | bits.TrailingZeros(v)
			if f(j) {
				return
			}
		}
	}
}

// Returnează indexul primului 0, dacă nu există returnează o poziție >= n
func (b Bitset) Index0() int {
	for i, v := range b {
		if ^v != 0 {
			return i*_w | bits.TrailingZeros(^v)
		}
	}
	return len(b) * _w
}

// Returnează indexul primului 1, dacă nu există returnează o poziție >= n (ca _Find_first în C++)
// Pentru a găsi toți indicii cu 1, vezi AllIndex1, este mai rapid
func (b Bitset) Index1() int {
	for i, v := range b {
		if v != 0 {
			return i*_w | bits.TrailingZeros(v)
		}
	}
	return len(b) * _w
}

// Returnează primul index cu 1 la poziție >= p, dacă nu există returnează o poziție >= n (similar cu _Find_next în C++, dar aici >=)
func (b Bitset) Next1(p int) int {
	if i := p / _w; i < len(b) {
		v := b[i] & (^uint(0) << (p % _w)) // Mască pentru a ignora biții sub limită
		if v != 0 {
			return i*_w | bits.TrailingZeros(v)
		}
		for i++; i < len(b); i++ {
			if b[i] != 0 {
				return i*_w | bits.TrailingZeros(b[i])
			}
		}
	}
	return len(b) * _w
}

// Returnează primul index cu 0 la poziție >= p, dacă nu există returnează o poziție >= n
func (b Bitset) Next0(p int) int {
	if i := p / _w; i < len(b) {
		v := b[i]
		if p%_w > 0 {
			v |= ^(^uint(0) << (p % _w))
		}
		if ^v != 0 {
			return i*_w | bits.TrailingZeros(^v)
		}
		for i++; i < len(b); i++ {
			if ^b[i] != 0 {
				return i*_w | bits.TrailingZeros(^b[i])
			}
		}
	}
	return len(b) * _w
}

// Returnează indexul ultimului 1, dacă nu există returnează -1
// Atenție la 1-ii care depășesc n după Lsh
func (b Bitset) LastIndex1() int {
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] != 0 {
			return i*_w | (bits.Len(b[i]) - 1) // Dacă adaugi +1, modifică în i*_w + bits.Len(b[i])
		}
	}
	return -1
}

// += 1 << i, simulează transport
func (b Bitset) Add(i int) { b.FlipRange(i, b.Next0(i)+1) }

// -= 1 << i, simulează împrumut
func (b Bitset) Sub(i int) { b.FlipRange(i, b.Next1(i)+1) }

// Verifică dacă toți biții din intervalul [l,r] sunt 0
// https://codeforces.com/contest/1107/problem/D (soluția standard este cu sume de prefix 2D)
func (b Bitset) All0(l, r int) bool {
	i := l / _w
	if i == r/_w {
		mask := ^uint(0)<<(l%_w) ^ ^uint(0)<<(r%_w)
		return b[i]&mask == 0
	}
	if b[i]>>(l%_w) != 0 {
		return false
	}
	for i++; i < r/_w; i++ {
		if b[i] != 0 {
			return false
		}
	}
	mask := ^uint(0) << (r % _w)
	return b[r/_w]&^mask == 0
}

// Verifică dacă toți biții din intervalul [l,r] sunt 1
func (b Bitset) All1(l, r int) bool {
	i := l / _w
	if i == r/_w {
		mask := ^uint(0)<<(l%_w) ^ ^uint(0)<<(r%_w)
		return b[i]&mask == mask
	}
	mask := ^uint(0) << (l % _w)
	if b[i]&mask != mask {
		return false
	}
	for i++; i < r/_w; i++ {
		if ^b[i] != 0 {
			return false
		}
	}
	mask = ^uint(0) << (r % _w)
	return ^(b[r/_w] | mask) == 0
}

// Numără biții cu valoarea 1 în intervalul [l,r)
// https://codeforces.com/problemset/problem/914/F 3000
func (b Bitset) OnesCountRange(l, r int) int {
	if l >= r {
		return 0
	}
	maskL := ^uint(0) << (l % _w)
	maskR := ^uint(0) << (r % _w)
	i := l / _w
	if i == r/_w {
		return bits.OnesCount(b[i] & (maskL ^ maskR))
	}
	cnt1 := bits.OnesCount(b[i] & maskL)
	for i++; i < r/_w; i++ {
		cnt1 += bits.OnesCount(b[i])
	}
	cnt1 += bits.OnesCount(b[i] &^ maskR)
	return cnt1
}

// Inversează biții din intervalul [l,r)
// https://codeforces.com/contest/1705/problem/E
func (b Bitset) FlipRange(l, r int) {
	if l >= r {
		return
	}
	maskL := ^uint(0) << (l % _w)
	maskR := ^uint(0) << (r % _w)
	i := l / _w
	if i == r/_w {
		b[i] ^= maskL ^ maskR
		return
	}
	b[i] ^= maskL
	for i++; i < r/_w; i++ {
		b[i] = ^b[i]
	}
	b[i] ^= ^maskR
}

// Setează pe 1 toți biții din intervalul [l,r)
func (b Bitset) SetRange(l, r int) {
	if l >= r {
		return
	}
	maskL := ^uint(0) << (l % _w)
	maskR := ^uint(0) << (r % _w)
	i := l / _w
	if i == r/_w {
		b[i] |= maskL ^ maskR
		return
	}
	b[i] |= maskL
	for i++; i < r/_w; i++ {
		b[i] = ^uint(0)
	}
	b[i] |= ^maskR
}

// Setează pe 0 toți biții din intervalul [l,r)
func (b Bitset) ResetRange(l, r int) {
	if l >= r {
		return
	}
	maskL := ^uint(0) << (l % _w)
	maskR := ^uint(0) << (r % _w)
	i := l / _w
	if i == r/_w {
		b[i] &= ^maskL | maskR
		return
	}
	b[i] &= ^maskL
	for i++; i < r/_w; i++ {
		b[i] = 0
	}
	b[i] &= maskR
}

// Setează pe 0 toți biții >= start
func (b Bitset) ResetFrom(start int) {
	i := start / _w
	b[i] &= ^(^uint(0) << (start % _w))
	clear(b[i+1:])
}

// Deplasare la stânga cu k poziții
// Atenție la 1-ii care depășesc n după deplasare la stânga
// LC1981 https://leetcode.cn/problems/minimize-the-difference-between-target-and-chosen-elements/
// LC3181 https://leetcode.cn/problems/maximum-total-reward-using-operations-ii/
func (b Bitset) Lsh(k int) {
	if k == 0 {
		return
	}
	shift, offset := k/_w, k%_w
	if shift >= len(b) {
		clear(b)
		return
	}
	if offset == 0 {
		// Fast path
		copy(b[shift:], b)
	} else {
		for i := len(b) - 1; i > shift; i-- {
			b[i] = b[i-shift]<<offset | b[i-shift-1]>>(_w-offset)
		}
		b[shift] = b[0] << offset
	}
	clear(b[:shift]) // Completează cu 0 la pozițiile inferioare
}

// Deplasare la dreapta cu k poziții
// https://codeforces.com/problemset/problem/914/F
// Aplicații în findAllMatches de mai jos
func (b Bitset) Rsh(k int) {
	if k == 0 {
		return
	}
	shift, offset := k/_w, k%_w
	if shift >= len(b) {
		clear(b)
		return
	}
	lim := len(b) - 1 - shift
	if offset == 0 {
		// Fast path
		copy(b, b[shift:])
	} else {
		for i := 0; i < lim; i++ {
			b[i] = b[i+shift]>>offset | b[i+shift+1]<<(_w-offset)
		}
		// Notă: dacă apelezi lsh și rsh consecutiv, atenție la impactul 1-ilor care depășesc n asupra rezultatului (dacă e necesar, mărește intervalul)
		b[lim] = b[len(b)-1] >> offset
	}
	clear(b[lim+1:]) // Completează cu 0 la pozițiile superioare
}

// Următoarele metode necesită ca lungimile să fie identice
func (b Bitset) Or(c Bitset) {
	for i, v := range c {
		b[i] |= v
	}
}

func (b Bitset) And(c Bitset) {
	for i, v := range c {
		b[i] &= v
	}
}

func (b Bitset) Xor(c Bitset) {
	for i, v := range c {
		b[i] ^= v
	}
}

func (b Bitset) Equals(c Bitset) bool {
	for i, v := range b {
		if v != c[i] {
			return false
		}
	}
	return true
}

func (b Bitset) HasSubset(c Bitset) bool {
	for i, v := range b {
		if v|c[i] != v {
			return false
		}
	}
	return true
}

// Folosesc denumiri din biblioteca bits
func (b Bitset) OnesCount() (c int) {
	for _, v := range b {
		c += bits.OnesCount(v)
	}
	return
}
func (b Bitset) TrailingZeros() int { return b.Index1() }
func (b Bitset) Len() int           { return b.LastIndex1() + 1 }

// Returnează toate pozițiile cu valoarea 1
func (b Bitset) AllIndex1() (idx1 []int) {
	for i, v := range b {
		for ; v > 0; v &= v - 1 {
			j := i*_w | bits.TrailingZeros(v)
			idx1 = append(idx1, j)
		}
	}
	return
}

func (b Bitset) String() string {
	bin := &strings.Builder{}
	for i := len(b) - 1; i >= 0; i-- {
		v := b[i]
		if bin.Len() == 0 {
			if v == 0 {
				continue
			}
			bin.WriteString(strconv.FormatUint(uint64(v), 2))
		} else {
			bin.WriteString(Sprintf("%0*b", _w, v))
		}
	}
	return bin.String()
}

// Pentru fiecare t = queries[i], calculează toate pozițiile de apariție ale lui t în s (indexul lui t[0] în s)
// Fiecare calcul necesită doar O(|s| * |t| / w) timp
// Suportă și modificări dinamice ale s[i]
// https://codeforces.com/problemset/problem/963/D 2500
// https://codeforces.com/problemset/problem/914/F 3000
func findAllMatches(s string, queries []string) [][]int {
	n := len(s)
	pos := [26]Bitset{}
	for i := range pos {
		pos[i] = NewBitset(n)
	}
	for i, b := range s {
		pos[b-'a'].Set(i)
	}

	res := make([][]int, len(queries))
	matchMask := NewBitset(n)
	for qid, t := range queries {
		m := len(t)
		if m > n {
			continue
		}

		for i := range matchMask {
			matchMask[i] = math.MaxUint
		}
		for i, b := range t {
			p := slices.Clone(pos[b-'a'])
			p.Rsh(i)
			matchMask.And(p)
		}

		// Dacă doar vrei numărul de apariții
		// num := matchMask.OnesCount()
		// num := matchMask.OnesCountRange(l, r)

		// Toate pozițiile de apariție
		res[qid] = matchMask.AllIndex1()
	}
	return res
}
