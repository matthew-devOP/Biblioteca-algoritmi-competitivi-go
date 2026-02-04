package treap

import (
	"cmp"
	"time"
)

/*
Bazat pe multiset
Tratează treap-ul ca un array ordonat
Menține suplimentar suma prefixelor acestui array ordonat

Poate interoga în O(log n) indexul primei chei >= x
Poate interoga în O(log n) indexul primei sume prefix >= s, precum și valoarea acestei sume prefix (Notă: suma prefix se referă la suma prefix a cheilor)

Dacă vrei să adaugi perechi cheie-valoare în treap, poți seta tipul cheii ca pair { key, value }

LC3013 https://leetcode.cn/problems/divide-an-array-into-subarrays-with-minimum-cost-ii/
LC3321 https://leetcode.cn/problems/find-x-sum-of-all-k-long-subarrays-ii/
https://www.codechef.com/problems/OKLAMA
https://atcoder.jp/contests/abc306/tasks/abc306_e
https://atcoder.jp/contests/abc287/tasks/abc287_g
*/

type node[K comparable] struct {
	son      [2]*node[K]
	priority uint
	key      K
	keyCnt   int
	subSize  int
	keySum   int
	subSum   int
}

func (o *node[K]) size() int {
	if o != nil {
		return o.subSize
	}
	return 0
}

func (o *node[K]) getSum() int {
	if o != nil {
		return o.subSum
	}
	return 0
}

func (o *node[K]) maintain() {
	o.subSize = o.keyCnt + o.son[0].size() + o.son[1].size()
	o.subSum = o.keySum + o.son[0].getSum() + o.son[1].getSum()
}

func (o *node[K]) rotate(d int) *node[K] {
	x := o.son[d^1]
	o.son[d^1] = x.son[d]
	x.son[d] = o
	o.maintain()
	x.maintain()
	return x
}

type treap[K comparable] struct {
	rd         uint
	root       *node[K]
	comparator func(a, b K) int
	keyToInt   func(key K) int
}

func (t *treap[K]) fastRand() uint {
	t.rd ^= t.rd << 13
	t.rd ^= t.rd >> 17
	t.rd ^= t.rd << 5
	return t.rd
}

func (t *treap[K]) size() int   { return t.root.size() }
func (t *treap[K]) empty() bool { return t.size() == 0 }

func (t *treap[K]) _put(o *node[K], key K, num int) *node[K] {
	if o == nil {
		if num < 0 {
			panic(num)
		}
		o = &node[K]{priority: t.fastRand(), key: key, keyCnt: num, keySum: t.keyToInt(key) * num}
	} else {
		c := t.comparator(key, o.key)
		if c == 0 { // egal
			o.keyCnt += num
			if o.keyCnt < 0 {
				panic(o.keyCnt)
			}
			o.keySum += t.keyToInt(key) * num
		} else {
			// < 0 mergi la stânga, > 0 mergi la dreapta
			d := 0
			if c > 0 {
				d = 1
			}
			o.son[d] = t._put(o.son[d], key, num)
			if o.son[d].priority > o.priority {
				o = o.rotate(d ^ 1)
			}
		}
	}
	o.maintain()
	return o
}

// num=1 înseamnă adaugă o cheie
// num=-1 înseamnă elimină o cheie
func (t *treap[K]) put(key K, num int) { t.root = t._put(t.root, key, num) }

func (t *treap[K]) min() *node[K] { return t.kth(0) }
func (t *treap[K]) max() *node[K] { return t.kth(t.size() - 1) }

// Tratează treap-ul ca un array ordonat, returnează indexul primului număr >= key, dacă nu există, returnează size()
// Echivalent cu numărul de elemente < key
func (t *treap[K]) lowerBoundIndex(key K) (kth int) {
	for o := t.root; o != nil; {
		c := t.comparator(key, o.key)
		if c < 0 {
			o = o.son[0]
		} else if c > 0 {
			kth += o.son[0].size() + o.keyCnt
			o = o.son[1]
		} else { // egal
			kth += o.son[0].size()
			break
		}
	}
	return
}

// Tratează treap-ul ca un array ordonat, returnează indexul primului număr > key, dacă nu există, returnează size()
// Echivalent cu numărul de elemente <= key
func (t *treap[K]) upperBoundIndex(key K) (kth int) {
	for o := t.root; o != nil; {
		c := t.comparator(key, o.key)
		if c < 0 {
			o = o.son[0]
		} else if c > 0 {
			kth += o.son[0].size() + o.keyCnt
			o = o.son[1]
		} else { // egal
			kth += o.son[0].size() + o.keyCnt
			break
		}
	}
	return
}

// Tratează treap-ul ca un array ordonat, returnează nodul cu indexul k (k începe de la 0)
// Adică al k+1-lea cel mai mic: node.key este cel mai mic element care satisface "există cel puțin k+1 elemente <= node.key"
func (t *treap[K]) kth(k int) (o *node[K]) {
	if k < 0 || k >= t.root.size() {
		return // NOTE: check nil
	}
	for o = t.root; o != nil; {
		leftSize := o.son[0].size()
		if k < leftSize {
			o = o.son[0]
		} else {
			k -= leftSize + o.keyCnt
			if k < 0 {
				break
			}
			o = o.son[1]
		}
	}
	return // NOTE: check nil
}

// Găsește predecesorul lui v (cel mai mare element mai mic decât key)
func (t *treap[K]) prev(key K) *node[K] { return t.kth(t.lowerBoundIndex(key) - 1) }

// Găsește succesorul lui v (cel mai mic element mai mare decât key)
func (t *treap[K]) next(key K) *node[K] { return t.kth(t.upperBoundIndex(key)) }

// <= key 可以用 t.kth(t.upperBoundIndex(key)-1)
// >= key 可以用 t.kth(t.lowerBoundIndex(key))

func (t *treap[K]) find(key K) *node[K] {
	o := t.kth(t.lowerBoundIndex(key))
	if o == nil || o.key != key {
		return nil
	}
	return o
}

// Tratează treap-ul ca un array ordonat, returnează suma elementelor din intervalul închis-deschis [0,k)
// În special, k = size() reprezintă suma tuturor elementelor din arbore
func (t *treap[K]) preSum(k int) (sum int) {
	if k < 0 {
		//return
		panic(k)
	}
	if k > t.root.size() {
		//return t.root.getSum()
		panic(k)
	}
	for o := t.root; o != nil; {
		leftSize := o.son[0].size()
		if k < leftSize {
			o = o.son[0]
			continue
		}
		sum += o.son[0].getSum()
		k -= leftSize
		if k <= o.keyCnt {
			sum += t.keyToInt(o.key) * k
			break
		}
		sum += o.keySum
		k -= o.keyCnt
		o = o.son[1]
	}
	return
}

// suma elementelor < x
func (t *treap[K]) sumLess(x K) int { return t.preSum(t.lowerBoundIndex(x)) }

// suma elementelor <= x
func (t *treap[K]) sumLessEqual(x K) int { return t.preSum(t.upperBoundIndex(x)) }

// suma elementelor > x
func (t *treap[K]) sumGreater(x K) int { return t.root.getSum() - t.preSum(t.upperBoundIndex(x)) }

// suma elementelor >= x
func (t *treap[K]) sumGreaterEqual(x K) int { return t.root.getSum() - t.preSum(t.lowerBoundIndex(x)) }

// Returnează indexul primei sume prefix >= lowS, precum și valoarea acestei sume prefix (dacă vrei să calculezi sume sufix, trebuie să inversezi comparatorul)
// Atenție: indexul sumei prefix este cu 1 mai mare decât indexul din array, dacă trebuie să mapezi la indexul din array, trebuie să scazi 1 din cnt
// https://leetcode.cn/problems/smallest-palindromic-rearrangement-ii/submissions/622150575/
func (t *treap[K]) lowerBoundPreSum(lowS int) (cnt, sum int) {
	for o := t.root; o != nil; {
		if sum+o.son[0].getSum() >= lowS {
			o = o.son[0]
		} else {
			cnt += o.son[0].size() + o.keyCnt
			sum += o.son[0].getSum() + o.keySum
			if sum >= lowS {
				return
			}
			o = o.son[1]
		}
	}
	if sum < lowS {
		return -1, -1
	}
	return // cazul când need = 0
}

func newTreap() *treap[int] {
	return &treap[int]{
		rd:         uint(time.Now().UnixNano()),
		comparator: cmp.Compare[int],
		keyToInt:   func(key int) int { return key },
	}
}

func newTreapWith[K comparable](comparator func(a, b K) int, keyToInt func(key K) int) *treap[K] {
	return &treap[K]{
		rd:         uint(time.Now().UnixNano()),
		comparator: comparator,
		keyToInt:   keyToInt,
	}
}

// Pentru utilizare specifică vezi prefixsum_example.go din acest director

// Pentru versiunea veche vezi treap_kthsum.go din directorul părinte
