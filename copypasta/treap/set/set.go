package treap

import (
	"cmp"
	"time"
)

/*
Echivalent cu set din C++
Nu există chei duplicate
*/

type node[K comparable] struct {
	son      [2]*node[K]
	priority uint
	key      K
	subSize  int
}

func (o *node[K]) size() int {
	if o != nil {
		return o.subSize
	}
	return 0
}

func (o *node[K]) maintain() {
	o.subSize = 1 + o.son[0].size() + o.son[1].size()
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
}

func (t *treap[K]) fastRand() uint {
	t.rd ^= t.rd << 13
	t.rd ^= t.rd >> 17
	t.rd ^= t.rd << 5
	return t.rd
}

func (t *treap[K]) size() int   { return t.root.size() }
func (t *treap[K]) empty() bool { return t.size() == 0 }

func (t *treap[K]) _put(o *node[K], key K) *node[K] {
	if o == nil {
		o = &node[K]{priority: t.fastRand(), key: key}
	} else {
		c := t.comparator(key, o.key)
		if c == 0 {
			// egal, nu face nimic
		} else {
			// c < 0 mergi la stânga, c > 0 mergi la dreapta
			d := 0
			if c > 0 {
				d = 1
			}
			o.son[d] = t._put(o.son[d], key)
			if o.son[d].priority > o.priority {
				o = o.rotate(d ^ 1)
			}
		}
	}
	o.maintain()
	return o
}

func (t *treap[K]) put(key K) { t.root = t._put(t.root, key) }

func (t *treap[K]) _delete(o *node[K], key K) *node[K] {
	if o == nil {
		return nil
	}
	if c := t.comparator(key, o.key); c != 0 {
		// < 0 mergi la stânga, > 0 mergi la dreapta
		d := 0
		if c > 0 {
			d = 1
		}
		o.son[d] = t._delete(o.son[d], key)
	} else { // egal, sterge
		if o.son[1] == nil {
			return o.son[0]
		}
		if o.son[0] == nil {
			return o.son[1]
		}
		d := 0
		if o.son[0].priority > o.son[1].priority {
			d = 1
		}
		o = o.rotate(d)
		o.son[d] = t._delete(o.son[d], key)
	}
	o.maintain()
	return o
}

func (t *treap[K]) delete(key K) { t.root = t._delete(t.root, key) }

func (t *treap[K]) min() *node[K] { return t.kth(0) }
func (t *treap[K]) max() *node[K] { return t.kth(t.size() - 1) }

// Tratează treap-ul ca un array ordonat (deduplicare automată), returnează indexul primului număr >= key, dacă nu există, returnează size()
// Echivalent cu numărul de elemente < key
func (t *treap[K]) lowerBoundIndex(key K) (kth int) {
	for o := t.root; o != nil; {
		c := t.comparator(key, o.key)
		if c < 0 {
			o = o.son[0]
		} else if c > 0 {
			kth += o.son[0].size() + 1
			o = o.son[1]
		} else { // egal
			kth += o.son[0].size()
			break
		}
	}
	return
}

// Tratează treap-ul ca un array ordonat (deduplicare automată), returnează indexul primului număr > key, dacă nu există, returnează size()
// Echivalent cu numărul de elemente <= key
func (t *treap[K]) upperBoundIndex(key K) (kth int) {
	for o := t.root; o != nil; {
		c := t.comparator(key, o.key)
		if c < 0 {
			o = o.son[0]
		} else if c > 0 {
			kth += o.son[0].size() + 1
			o = o.son[1]
		} else { // egal
			kth += o.son[0].size() + 1
			break
		}
	}
	return
}

// Tratează treap-ul ca un array ordonat (deduplicare automată), returnează nodul cu indexul k (k începe de la 0)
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
			k -= leftSize + 1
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

func newTreap[K cmp.Ordered]() *treap[K] {
	return &treap[K]{
		rd:         uint(time.Now().UnixNano()),
		comparator: cmp.Compare[K],
	}
}

func newTreapWith[K comparable](comp func(a, b K) int) *treap[K] {
	return &treap[K]{
		rd:         uint(time.Now().UnixNano()),
		comparator: comp,
	}
}

// Pentru utilizare specifică vezi fișierul test.go din acest director
