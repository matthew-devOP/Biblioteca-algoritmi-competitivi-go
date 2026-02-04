package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
)

// https://github.com/EndlessCheng
type node struct {
	ch  [2]*node
	sz  int
	key int
}

// Setam urmatoarele valori de returnare pentru a folosi usor array-ul ch din node
func (o *node) cmpKth(k int) int {
	d := k - o.ch[0].size() - 1
	switch {
	case d < 0:
		return 0 // Fiul stang
	case d > 0:
		return 1 // Fiul drept
	default:
		return -1
	}
}

func (o *node) size() int {
	if o != nil {
		return o.sz
	}
	return 0
}

func (o *node) maintain() {
	o.sz = 1 + o.ch[0].size() + o.ch[1].size()
}

// Rotire si mentinere dimensiune subarbore
// d=0: rotire la stanga, returneaza fiul drept al lui o
// d=1: rotire la dreapta, returneaza fiul stang al lui o
func (o *node) rotate(d int) *node {
	x := o.ch[d^1]
	o.ch[d^1] = x.ch[d]
	x.ch[d] = o
	o.maintain()
	x.maintain()
	return x
}

// Extinde nodul k din subarborele o (traversare in ordine) la o si returneaza acel nod
// 1 <= k <= o.size()
func (o *node) splay(k int) (kth *node) {
	d := o.cmpKth(k)
	if d < 0 {
		return o
	}
	k -= d * (o.ch[0].size() + 1)
	c := o.ch[d]
	if d2 := c.cmpKth(k); d2 >= 0 {
		c.ch[d2] = c.ch[d2].splay(k - d2*(c.ch[0].size()+1))
		if d2 == d {
			o = o.rotate(d ^ 1)
		} else {
			o.ch[d] = c.rotate(d)
		}
	}
	return o.rotate(d ^ 1)
}

// Desparte subarborele o, pune primele k noduri din o (traversare in ordine) in subarborele lo, restul in ro
// Nodul lo returnat este al k-lea nod din o (traversare in ordine)
// 1 <= k <= o.size()
// In special, cand k = o.size(), ro este nil
func (o *node) split(k int) (lo, ro *node) {
	lo = o.splay(k)
	ro = lo.ch[1]
	lo.ch[1] = nil
	lo.maintain()
	return
}

// Combina subarborele ro in subarborele o, returneaza ultimul nod din o (traversare in ordine) inainte de combinare
// Echivalent cu append-ul traversarii in ordine a lui ro dupa traversarea in ordine a lui o
// ro poate fi nil, dar o nu poate fi nil
func (o *node) merge(ro *node) *node {
	// Extindem nodul maxim in sus, astfel eliberam un fiu drept pentru a combina ro
	o = o.splay(o.size())
	o.ch[1] = ro
	o.maintain()
	return o
}

var root *node

func add(i, v int) {
	o := &node{key: v, sz: 1}
	if i == 0 {
		root = o.merge(root)
	} else {
		lo, ro := root.split(i)
		root = lo.merge(o).merge(ro)
	}
}

func run(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var n, p int
	Fscan(in, &n)
	for i := 1; i <= n; i++ {
		Fscan(in, &p)
		add(p-1, i)
	}
	var inorder func(*node)
	inorder = func(o *node) {
		if o == nil {
			return
		}
		inorder(o.ch[0])
		Fprint(out, o.key, " ")
		inorder(o.ch[1])
	}
	inorder(root)
}

func main() { run(bufio.NewReader(os.Stdin), os.Stdout) }
