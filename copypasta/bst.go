package copypasta

import (
	. "fmt"
	"strings"
)

// Funcții comune pentru arbori binari

type bstNode struct {
	lr    [2]*bstNode
	sz    int
	msz   int
	key   int
	value int

	l, r int // key, value
}

// Setăm valoarea de retur astfel pentru a facilita utilizarea array-ului lr din bstNode
func (o *bstNode) cmp(a int) int {
	b := o.key
	if a == b {
		return -1
	}
	if a < b {
		return 0 // Fiu stâng
	}
	return 1 // Fiu drept
}

func (o *bstNode) size() int {
	if o != nil {
		return o.sz
	}
	return 0
}

func (o *bstNode) mSize() int {
	if o != nil {
		return o.msz
	}
	return 0
}

func (o *bstNode) maintain() {
	o.sz = 1 + o.lr[0].size() + o.lr[1].size()
	o.msz = int(o.value) + o.lr[0].mSize() + o.lr[1].mSize()
}

func (o *bstNode) pushDown() {
	// ...
}

type bst struct {
	root *bstNode
}

func newBST() *bst {
	return &bst{}
}

func buildBST(a []int) *bstNode {
	if len(a) == 0 {
		return nil
	}
	m := len(a) / 2
	o := &bstNode{key: a[m]} // De asemenea, se poate pre-aloca un []bstNode, cu pointeri către elementele array-ului
	o.lr[0] = buildBST(a[:m])
	o.lr[1] = buildBST(a[m+1:])
	o.maintain()
	return o
}

// a trebuie să fie sortat, astfel încât să putem trata construcția BST ca o parcurgere inordine
func newBSTWithArray(a []int) *bst {
	return &bst{buildBST(a)}
}

func (t *bst) size() int   { return t.root.size() }
func (t *bst) empty() bool { return t.root == nil }

func (t *bst) find(key int) *bstNode {
	for o := t.root; o != nil; {
		if c := o.cmp(key); c >= 0 {
			o = o.lr[c]
		} else {
			return o
		}
	}
	return nil
}

// max <= key
// return nil if not found
func (t *bst) floor(key int) (floor *bstNode) {
	for o := t.root; o != nil; {
		switch c := o.cmp(key); {
		case c == 0:
			o = o.lr[0]
		case c > 0:
			floor = o
			o = o.lr[1]
		default:
			return o
		}
	}
	return
}

// min >= key
// return nil if not found
func (t *bst) lowerBound(key int) (lb *bstNode) {
	for o := t.root; o != nil; {
		switch c := o.cmp(key); {
		case c == 0:
			lb = o
			o = o.lr[0]
		case c > 0:
			o = o.lr[1]
		default:
			return o
		}
	}
	return
}

// Predecesor (mai mic decât key, și cel mai mare număr)
// Echivalent cu floor(key-1)
func (t *bst) prev(key int) (prev *bstNode) {
	// Altă variantă, aplicabilă pentru BST cu lazy delete, cum ar fi Scapegoat Tree
	// rk, _ := t.mRank(key)
	// return t.mSelect(rk - 1)
	for o := t.root; o != nil; {
		if o.cmp(key) <= 0 {
			o = o.lr[0]
		} else {
			prev = o
			o = o.lr[1]
		}
	}
	return
}

// Succesor (mai mare decât key, și cel mai mic număr)
// Echivalent cu lowerBound(key+1)
func (t *bst) next(key int) (next *bstNode) {
	// Altă variantă, aplicabilă pentru BST cu lazy delete, cum ar fi Scapegoat Tree
	// rk, o := t.mRank(key)
	// if o != nil {
	// 	 rk += o.value
	// }
	// return t.mSelect(rk)
	for o := t.root; o != nil; {
		if o.cmp(key) != 0 {
			o = o.lr[1]
		} else {
			next = o
			o = o.lr[0]
		}
	}
	return
}

func (*bst) put(int, int) {}
func (*bst) delete(int)   {}

// bst stochează intervale disjuncte [key,value), încercăm să inserăm intervalul [l,r)
// Dacă se suprapune cu un interval existent, returnează false, altfel îmbină sau adaugă intervalul, returnează true
func (t *bst) tryPut(l, r int) bool {
	prev, next := t.prev(l), t.lowerBound(l)
	if prev != nil && l < prev.r || next != nil && r > next.l {
		return false
	}
	cl := prev != nil && l == prev.r // Dacă este adiacent cu intervalul din stânga
	cr := next != nil && r == next.l // Dacă este adiacent cu intervalul din dreapta
	if cl && cr {
		prev.r = next.r
		t.delete(next.l)
	} else if cl {
		prev.r = r
	} else if cr {
		next.l = l
	} else {
		t.put(l, r)
	}
	return true
}

// bst stochează intervale disjuncte [key,value), verificăm dacă conține intervalul [l,r)
func (t *bst) contain(l, r int) bool {
	o := t.prev(r)
	return o != nil && o.l <= l && r <= o.r
}

// bst stochează intervale disjuncte [key,value), încercăm să ștergem intervalul [l,r)
// Dacă nu se află în niciun interval, returnează false, altfel șterge, modifică sau desparte intervalul
func (t *bst) tryDelete(l, r int) bool {
	o := t.prev(r)
	if o == nil || l < o.l || r > o.r {
		return false
	}
	if l == o.l && r == o.r {
		t.delete(o.l)
	} else if l == o.l {
		o.l = r
	} else if r == o.r {
		o.r = l
	} else {
		or := o.r
		o.r = l
		t.put(r, or)
	}
	return true
}

// Numărul de elemente < key
func (t *bst) mRank(key int) (cnt int) {
	for o := t.root; o != nil; {
		switch c := o.cmp(key); {
		case c == 0:
			o = o.lr[0]
		case c > 0:
			cnt += o.value + o.lr[0].mSize()
			o = o.lr[1]
		default:
			cnt += o.lr[0].mSize()
			// Adăugând suplimentar 1 sau o.dupCnt obținem numărul de elemente <= key
			return
		}
	}
	return
}

// Numărul de elemente >= key
// Echivalent cu t.root.size() - t.mRank(key)
func (t *bst) lowerCount(key int) (cnt int) {
	for o := t.root; o != nil; {
		switch c := o.cmp(key); {
		case c == 0:
			cnt += o.value + o.lr[1].mSize()
			o = o.lr[0]
		case c > 0:
			o = o.lr[1]
		default:
			cnt += o.value + o.lr[1].mSize()
			return
		}
	}
	return
}

// kth: nodul o cu rangul k (adică există k chei mai mici decât o.key)
// Pentru menținerea sumei subarborelui, vezi https://codeforces.com/contest/1398/submission/119651187
func (t *bst) mSelect(k int) (o *bstNode) {
	//if k < 0 {
	//	return
	//}
	for o = t.root; o != nil; {
		if ls := o.lr[0].mSize(); k < ls {
			o = o.lr[0]
		} else {
			k -= ls + o.value
			if k < 0 {
				return
			}
			o = o.lr[1]
		}
	}
	return
}

func (t *bst) min() (min *bstNode) {
	for o := t.root; o != nil; o = o.lr[0] {
		min = o
	}
	return
}

func (t *bst) max() (max *bstNode) {
	for o := t.root; o != nil; o = o.lr[1] {
		max = o
	}
	return
}

// Parcurgere inordine, returnează toate cheile
func (t *bst) keys() []int {
	keys := make([]int, 0, t.size())
	var f func(*bstNode)
	f = func(o *bstNode) {
		if o == nil {
			return
		}
		o.pushDown()
		f(o.lr[0])
		keys = append(keys, o.key)
		// Dacă este multiset, trebuie inserate de mai multe ori
		//for i := 0; i < o.value; i++ {
		//	keys = append(keys, o.key)
		//}
		f(o.lr[1])
	}
	f(t.root)
	return keys
}

// Parcurgere inordine (dacă este multiset, folosește foreachM de mai jos)
func (t *bst) foreach(do func(o *bstNode) (Break bool)) {
	var f func(*bstNode) bool
	f = func(o *bstNode) bool {
		if o == nil {
			return false
		}
		o.pushDown()
		return f(o.lr[0]) || do(o) || f(o.lr[1])
	}
	f(t.root)
}

// Parcurgere inordine, pentru multiset
func (t *bst) foreachM(do func(o *bstNode) (Break bool)) {
	var f func(*bstNode) bool
	f = func(o *bstNode) bool {
		if o == nil {
			return false
		}
		o.pushDown()
		if f(o.lr[0]) {
			return true
		}
		for i := 0; i < o.value; i++ {
			if do(o) {
				return true
			}
		}
		return f(o.lr[1])
	}
	f(t.root)
}

//

func (o *bstNode) String() (s string) {
	//return strconv.Itoa(o.key)
	if o.value == 1 {
		s = Sprintf("%v", o.key)
	} else {
		s = Sprintf("%v(%v)", o.key, o.value)
	}
	s += Sprintf("[sz:%d,msz:%d]", o.sz, o.msz)
	return
}

/* Afișează arborele rotit cu 90° în sens antiorar: rădăcina în stânga, subarborele drept sus, subarborele stâng jos

Efectul este următorul (afișează doar key)

Root
│           ┌── 95
│       ┌── 94
│   ┌── 90
│   │   │           ┌── 89
│   │   │       ┌── 88
│   │   │       │   └── 87
│   │   │       │       └── 81
│   │   │   ┌── 74
│   │   └── 66
└── 62
    │           ┌── 59
    │       ┌── 58
    │       │   └── 56
    │       │       └── 47
    │   ┌── 45
    └── 40
        │       ┌── 37
        │   ┌── 28
        └── 25
            │           ┌── 18
            │       ┌── 15
            │   ┌── 11
            └── 6
                └── 0

*/
func (o *bstNode) draw(treeSB, prefixSB *strings.Builder, isTail bool) {
	prefix := prefixSB.String()
	if o.lr[1] != nil {
		newPrefixSB := &strings.Builder{}
		newPrefixSB.WriteString(prefix)
		if isTail {
			newPrefixSB.WriteString("│   ")
		} else {
			newPrefixSB.WriteString("    ")
		}
		o.lr[1].draw(treeSB, newPrefixSB, false)
	}
	treeSB.WriteString(prefix)
	if isTail {
		treeSB.WriteString("└── ")
	} else {
		treeSB.WriteString("┌── ")
	}
	treeSB.WriteString(o.String())
	treeSB.WriteByte('\n')
	if o.lr[0] != nil {
		newPrefixSB := &strings.Builder{}
		newPrefixSB.WriteString(prefix)
		if isTail {
			newPrefixSB.WriteString("    ")
		} else {
			newPrefixSB.WriteString("│   ")
		}
		o.lr[0].draw(treeSB, newPrefixSB, true)
	}
}

func (t *bst) String() string {
	if t.root == nil {
		return "Empty\n"
	}
	treeSB := &strings.Builder{}
	treeSB.WriteString("Root\n")
	t.root.draw(treeSB, &strings.Builder{}, true)
	return treeSB.String()
}
