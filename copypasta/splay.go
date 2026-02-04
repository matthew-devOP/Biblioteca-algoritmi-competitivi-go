package copypasta

import (
	. "fmt"
	"strings"
)

/*
Arbore Splay (Splay Tree)
https://en.wikipedia.org/wiki/Splay_tree
https://oi-wiki.org/ds/splay/
https://www.cnblogs.com/cjyyb/p/7499020.html
Analiză de complexitate https://www.bilibili.com/video/BV1q7421K7yu/

Arbore echilibrat obișnuit https://www.luogu.com.cn/problem/P3369 https://www.luogu.com.cn/problem/P6136
LC2296 https://leetcode.cn/problems/design-a-text-editor
Inversare interval https://www.luogu.com.cn/problem/P3391 Arbore echilibrat artistic
- LC3526 https://leetcode.cn/problems/range-xor-queries-with-subarray-reversals/
https://atcoder.jp/contests/abc392/tasks/abc392_f
LC1825 https://leetcode.cn/problems/finding-mk-average/ https://leetcode.cn/problems/finding-mk-average/solutions/2067232/by-jessechan-19j2/
todo https://codeforces.com/problemset/problem/702/F

Pentru Link Cut Tree vezi link_cut_tree.go
*/

// Codul de mai jos se bazează pe implementarea lui Liu Rujia, adică varianta fără pointeri la nodul părinte
// Dacă vrei să vezi varianta cu pointeri la nodul părinte, vezi link_cut_tree.go

type spKeyType int
type spValueType int

type spNode struct {
	lr  [2]*spNode
	sz  int
	key spKeyType
	val spValueType

	flipTodo bool
}

// Setează următoarea valoare returnată pentru a facilita utilizarea array-ului lr din spNode
func (o *spNode) cmpKth(k int) int {
	switch d := k - o.lr[0].size() - 1; {
	case d < 0:
		return 0 // fiu stâng
	case d > 0:
		return 1 // fiu drept
	default:
		return -1
	}
}

func (o *spNode) size() int {
	if o != nil {
		return o.sz
	}
	return 0
}

// Pentru denumirea maintain sau pushUp, deoarece obiectul operației este nodul curent, consider că maintain este mai precis
func (o *spNode) maintain() {
	o.sz = 1 + o.lr[0].size() + o.lr[1].size()
}

func (o *spNode) apply() {
	if o != nil {
		o.flipTodo = !o.flipTodo // exemplu
	}
}

func (o *spNode) pushDown() {
	if !o.flipTodo { // exemplu
		return
	}
	o.lr[0].apply()
	o.lr[1].apply()
	o.lr[0], o.lr[1] = o.lr[1], o.lr[0]
	o.flipTodo = false
}

// Construiește un arbore splay cu traversare în ordine [l,r]
// De exemplu, dacă ai o secvență și operații de modificare, fiecare operație extrage un subinterval, îl taie și îl adaugă la final, afișează secvența finală după toate operațiile:
//     Putem buildSplay(1,n), fiecare operație apelează split de două ori pentru a tăia intervalul, obținând trei subarbori a b c
//     După append ar trebui să fie a c b, atunci putem a.merge(c.merge(b)) pentru a finaliza această operație
//     Notă: după merge ar putea să nu mai satisfacă proprietatea arborelui de căutare, dar nu contează, rezultatul traversării în ordine este tot corect, trebuie doar să garantăm acest lucru pentru a obține corect secvența finală după toate operațiile
// Problemă relevantă HDU3487
func buildSplay(l, r int) *spNode {
	if l > r {
		return nil
	}
	m := (l + r) >> 1
	o := &spNode{key: spKeyType(m)}
	o.lr[0] = buildSplay(l, m-1)
	o.lr[1] = buildSplay(m+1, r)
	o.maintain()
	return o
}

// Rotație, menținând dimensiunea subarborelui
// d=0: rotație stânga, returnează fiul drept al lui o
// d=1: rotație dreapta, returnează fiul stâng al lui o
func (o *spNode) rotate(d int) *spNode {
	x := o.lr[d^1]
	o.lr[d^1] = x.lr[d]
	x.lr[d] = o
	// Varianta mai rapidă pentru următoarele două linii este x.sz = o.sz (copiază și alte informații de menținere); o.maintain()
	o.maintain()
	x.maintain()
	return x
}

// Extinde al k-lea nod al subarborelui o (traversare în ordine) la o și returnează acel nod
// 1 <= k <= o.size()
func (o *spNode) splay(k int) (kth *spNode) {
	o.pushDown()
	d := o.cmpKth(k)
	if d < 0 {
		return o
	}
	k -= d * (o.lr[0].size() + 1)
	c := o.lr[d]
	c.pushDown()
	if d2 := c.cmpKth(k); d2 >= 0 {
		c.lr[d2] = c.lr[d2].splay(k - d2*(c.lr[0].size()+1))
		if d2 == d {
			o = o.rotate(d ^ 1)
		} else {
			o.lr[d] = c.rotate(d)
		}
	}
	return o.rotate(d ^ 1)
}
func (o *spNode) splayMin() *spNode { return o.splay(1) }
func (o *spNode) splayMax() *spNode { return o.splay(o.size()) }

// Împarte subarborele o, pune primele k noduri din o (traversare în ordine) în subarborele lo, restul în subarborele ro
// Nodul lo returnat este al k-lea nod al lui o (traversare în ordine)
// 1 <= k <= o.size()
// În special, când k = o.size(), ro este nil
func (o *spNode) split(k int) (lo, ro *spNode) {
	lo = o.splay(k)
	ro = lo.lr[1]
	lo.lr[1] = nil
	lo.maintain()
	return
}

// Combină subarborele ro în subarborele o, returnează ultimul nod al lui o (traversare în ordine) înainte de combinare
// Echivalent cu a adăuga traversarea în ordine a lui ro după traversarea în ordine a lui o
// ro poate fi nil, dar o nu poate fi nil
func (o *spNode) merge(ro *spNode) *spNode {
	// Extinde nodul maxim sus, astfel eliberând un fiu drept pentru a combina ro
	o = o.splayMax()
	o.lr[1] = ro
	o.maintain()
	return o
}

type splay struct{ root *spNode }

// Pentru cod de inserare text vezi
// https://atcoder.jp/contests/abc392/submissions/62581499
// https://leetcode.cn/problems/design-a-text-editor/solutions/1536149/lian-biao-mo-ni-pythonjavacgo-by-endless-egw4/

const (
	splayMin spKeyType = -2e9
	splayMax spKeyType = 2e9
)

func newSplay() *splay {
	// Inserează două noduri santinelă min max, pentru a simplifica logica lui put delete
	// Atenție la impactul santinelelor asupra size()
	root := &spNode{key: splayMin}      // value: 1
	root.lr[1] = &spNode{key: splayMax} // value: 1
	t := &splay{root}
	t.maintain()
	return t
}

func (t *splay) maintain() {
	t.root.lr[1].maintain()
	t.root.maintain()
}

// Numărul de elemente <= key
func (t *splay) rank(key spKeyType) (kth int) {
	for o := t.root; o != nil; {
		switch {
		case key < o.key:
			o = o.lr[0]
		case key > o.key:
			kth += 1 + o.lr[0].size()
			o = o.lr[1]
		default:
			kth += 1 + o.lr[0].size()
			return
		}
	}
	return
}

func (t *splay) put(key spKeyType, value spValueType) {
	t.root = t.root.splay(t.rank(key))
	if t.root.key == key {
		t.root.val += value
	} else {
		// Extinde nodul minim al subarborelui drept sus, astfel eliberând un fiu stâng pentru inserare
		t.root.lr[1] = t.root.lr[1].splayMin()
		t.root.lr[1].lr[0] = &spNode{sz: 1, key: key, val: value}
	}
	t.maintain()
}

func (t *splay) delete(key spKeyType) {
	t.root = t.root.splay(t.rank(key))
	if t.root.key != key {
		return
	}
	if t.root.val > 1 {
		t.root.val--
	} else {
		// Extinde nodul minim al subarborelui drept sus, astfel eliberând un fiu stâng pentru inserare
		t.root.lr[1] = t.root.lr[1].splayMin()
		t.root.lr[1].lr[0] = t.root.lr[0]
		t.root = t.root.lr[1]
	}
	t.root.maintain()
}

// Pentru alte metode legate de BST vezi bst.go
// Atenție: înainte sau după fiecare apel trebuie executat t.root = t.root.splay(t.rank(key)), pentru a asigura complexitatea amortizată O(logn)
// Atenție la impactul santinelelor min max asupra metodelor rank() kth() etc.

//

func (o *spNode) String() (s string) {
	if o.key == splayMin {
		return "-∞"
	}
	if o.key == splayMax {
		return "+∞"
	}
	//return strconv.Itoa(int(o.key))
	if o.val == 1 {
		s = Sprintf("%v", o.key)
	} else {
		s = Sprintf("%v(%v)", o.key, o.val)
	}
	s += Sprintf("[sz:%d]", o.sz)
	return
}

/* Rotește în sens invers acelor de ceasornic cu 90° pentru a afișa acest arbore: nodul rădăcină la stânga, subarborele drept sus, subarborele stâng jos

Efectul este următorul (afișează doar key)

Root
│                           ┌── +∞
│                       ┌── 96
│                   ┌── 92
│               ┌── 90
│               │   └── 78
│           ┌── 77
│           │   └── 70
│           │       └── 62
│       ┌── 58
│       │   │   ┌── 55
│       │   └── 53
│       │       └── 51
│       │           └── 48
│   ┌── 47
└── 43
    │       ┌── 40
    │   ┌── 39
    │   │   │           ┌── 37
    │   │   │       ┌── 31
    │   │   │   ┌── 30
    │   │   └── 27
    └── 25
        │   ┌── 17
        └── 10
            │   ┌── 9
            └── 8
                └── -∞

*/
func (o *spNode) draw(treeSB, prefixSB *strings.Builder, isTail bool) {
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

func (t *splay) String() string {
	if t.root == nil {
		return "Empty\n"
	}
	treeSB := &strings.Builder{}
	treeSB.WriteString("Root\n")
	t.root.draw(treeSB, &strings.Builder{}, true)
	return treeSB.String()
}
