package main

import (
	"bufio"
	"cmp"
	. "fmt"
	"io"
	"time"
)

// https://space.bilibili.com/206214
type node369 struct {
	son      [2]*node369
	priority uint
	key      int32
	keyCnt   int
	subSize  int
}

func (o *node369) size() int {
	if o != nil {
		return o.subSize
	}
	return 0
}

func (o *node369) maintain() { o.subSize = o.keyCnt + o.son[0].size() + o.son[1].size() }

func (o *node369) rotate(d int) *node369 {
	x := o.son[d^1]
	o.son[d^1] = x.son[d]
	x.son[d] = o
	o.maintain()
	x.maintain()
	return x
}

type treap369 struct {
	rd   uint
	root *node369
}

func (t *treap369) fastRand() uint {
	t.rd ^= t.rd << 13
	t.rd ^= t.rd >> 17
	t.rd ^= t.rd << 5
	return t.rd
}

func (t *treap369) size() int { return t.root.size() }

func (t *treap369) _put(o *node369, key int32) *node369 {
	if o == nil {
		return &node369{priority: t.fastRand(), key: key, keyCnt: 1, subSize: 1}
	}
	if c := o.cmp(key); c != 0 {
		d := (c + 1) / 2
		o.son[d] = t._put(o.son[d], key)
		if o.son[d].priority > o.priority {
			o = o.rotate(d ^ 1)
		}
	} else { // egal
		o.keyCnt++
	}
	o.maintain()
	return o
}

func (t *treap369) put(key int32) { t.root = t._put(t.root, key) }

func (t *treap369) _delete(o *node369, key int32) *node369 {
	if o == nil {
		return nil
	}
	if c := o.cmp(key); c != 0 {
		d := (c + 1) / 2
		o.son[d] = t._delete(o.son[d], key)
	} else { // egal
		if o.keyCnt > 1 {
			o.keyCnt--
		} else { // ștergere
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
	}
	o.maintain()
	return o
}

func (t *treap369) delete(key int32) { t.root = t._delete(t.root, key) }

func newTreap3369() *treap369 { return &treap369{rd: uint(time.Now().UnixNano())/2 + 1} }

func (t *treap369) min() *node369 { return t.kth(0) }
func (t *treap369) max() *node369 { return t.kth(t.size() - 1) }

// număr de elemente < key
// dacă numărăm > modifică cmp
func (t *treap369) lowerBoundIndex(key int32) (kth int) {
	for o := t.root; o != nil; {
		c := o.cmp(key)
		if c == -1 {
			o = o.son[0]
		} else if c == 1 {
			kth += o.son[0].size() + o.keyCnt // 1 <-> o.keyCnt
			o = o.son[1]
		} else { // egal
			kth += o.son[0].size()
			break
		}
	}
	return
}

// al k-lea cel mai mic: k elemente mai mici decât o.key (k de la 0)
// putem trata treap ca array sortat, returnând nodul cu index k
// dacă numărăm > modifică cmp
func (t *treap369) kth(k int) (o *node369) {
	if k < 0 || k >= t.root.size() {
		return // NOTE: verifică nil
	}
	for o = t.root; o != nil; {
		leftSize := o.son[0].size()
		if k < leftSize {
			o = o.son[0]
		} else {
			k -= leftSize + o.keyCnt // 1 <-> o.keyCnt
			if k < 0 {
				break
			}
			o = o.son[1]
		}
	}
	return // NOTE: verifică nil
}

// -1 mergi la stânga, 1 mergi la dreapta
func (o *node369) cmp(key int32) int {
	return cmp.Compare(key, o.key)
}

func p3369(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var q, op int
	var v int32
	Fscan(in, &q)

	t := newTreap3369()
	for range q {
		Fscan(in, &op, &v)
		switch op {
		case 1:
			t.put(v)
		case 2:
			t.delete(v)
		case 3:
			Fprintln(out, t.lowerBoundIndex(v)+1)
		case 4:
			Fprintln(out, t.kth(int(v-1)).key)
		case 5:
			Fprintln(out, t.kth(t.lowerBoundIndex(v)-1).key)
		default:
			Fprintln(out, t.kth(t.lowerBoundIndex(v+1)).key)
		}
	}
}

//func main() { p3369(bufio.NewReader(os.Stdin), os.Stdout) }
