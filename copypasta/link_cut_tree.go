package copypasta

/* Arbore dinamic link/cut tree (LCT)
https://en.wikipedia.org/wiki/Link/cut_tree
https://oi-wiki.org/ds/lct/

Împarte un arbore în lanțuri solide (preferred paths) formate din muchii solide, lanțurile solide sunt conectate între ele prin muchii virtuale
Un splay corespunde unui lanț solid, parcurgerea în inordine este calea de la vârful lanțului solid în jos
Astfel, părintele/copilul unui nod pe un lanț solid corespunde predecesorului/succesorului acelui nod în splay

https://www.cnblogs.com/flashhu/p/8324551.html
https://www.luogu.com.cn/blog/command-block/lct-xiao-ji
https://codeforces.com/blog/entry/80383
todo 支持子树操作的动态树(魔改LCT) https://www.luogu.com.cn/blog/Y-B-X/zhi-chi-zi-shu-cao-zuo-di-dong-tai-shu-mo-gai-lct
 https://www.luogu.com.cn/problem/P5649

SFAT: Dacă vrei să modifici un punct, poți face splay pe acel punct, îl modifici și apoi faci maintain, astfel nu trebuie să iei în considerare impactul modificării acelui punct asupra nodului părinte
SFAT: Pentru probleme care necesită optimizare de constantă, logica de verificare a conectivității folosind findRoot poate fi înlocuită cu union-find

模板题 https://www.luogu.com.cn/problem/P3690
魔法森林（维护最大边权）https://www.luogu.com.cn/problem/P2387 
- AC 代码 https://www.luogu.com.cn/record/46975435 
- 去掉 link 和 cut 的多余判断后 https://www.luogu.com.cn/record/46977629
最小差值生成树 https://www.luogu.com.cn/problem/P4234 
- https://codeforces.com/edu/course/2/lesson/7/2/practice/contest/289391/problem/F
https://codeforces.com/problemset/problem/482/E 3200 动态修改 + 任意两点 LCA 的权值的期望
https://ac.nowcoder.com/acm/contest/4643/F 
- 题解 https://ac.nowcoder.com/discuss/387703
*/

type lctNode struct {
	lr   [2]*lctNode
	fa   *lctNode
	mi   *lctNode
	id   int
	v, s int
	flip bool
}

func (o *lctNode) sum() int {
	if o != nil {
		return o.s
	}
	return 0
}

func (o *lctNode) maintain() {
	o.s = o.v ^ o.lr[0].sum() ^ o.lr[1].sum()
}

// EXTRA: 最小差值生成树（见 graph.minDiffMST）
func (o *lctNode) maintainMin() {
	var n int // 节点个数

	o.mi = o
	for _, ch := range o.lr {
		if ch != nil && ch.mi.id >= n && (o.mi.id < n || ch.mi.id < o.mi.id) {
			o.mi = ch.mi
		}
	}
}

func (o *lctNode) doFlip() {
	if o != nil {
		o.flip = !o.flip
	}
}

func (o *lctNode) pushDown() {
	if o.flip {
		o.lr[0].doFlip()
		o.lr[1].doFlip()
		o.lr[0], o.lr[1] = o.lr[1], o.lr[0]
		o.flip = false
	}
}

// true înseamnă că o este vârful lanțului solid, adică o este nodul rădăcină al arborelui sau între o și o.fa există muchie virtuală
// false înseamnă că între o și o.fa există muchie solidă
func (o *lctNode) isRoot() bool {
	return o.fa == nil || o != o.fa.lr[0] && o != o.fa.lr[1]
}

func (o *lctNode) rotate() {
	y := o.fa
	z := y.fa
	if !y.isRoot() {
		if z.lr[0] == y {
			z.lr[0] = o
		} else {
			z.lr[1] = o
		}
	}
	o.fa = z
	d := 0
	if y.lr[1] == o {
		d = 1
	}
	y.lr[d] = o.lr[d^1]
	if o.lr[d^1] != nil {
		o.lr[d^1].fa = y
	}
	o.lr[d^1] = y
	y.fa = o
	y.maintain()
	o.maintain()
}

// Rotește o la rădăcina splay-ului
// Deoarece rotim direct de la o către rădăcină, trebuie mai întâi să transmitem marcajele de la rădăcină către fiii lui o (notează că nu este o), apoi rotim
func (o *lctNode) splay() {
	s := []*lctNode{o}
	for x := o; !x.isRoot(); x = x.fa {
		s = append(s, x.fa)
	}
	for i := len(s) - 1; i >= 0; i-- {
		s[i].pushDown()
	}
	for !o.isRoot() {
		// Linie dreaptă: rotește y apoi rotește o
		// Linie frântă: rotește o de două ori
		if y := o.fa; !y.isRoot() {
			if y.lr[0] == o == (y.fa.lr[0] == y) {
				y.rotate()
			} else {
				o.rotate()
			}
		}
		o.rotate()
	}
}

// Construiește un lanț solid de la rădăcina arborelui la o (lanț solid maximal, adică o este la sfârșitul lanțului solid, la fel în continuare), apoi rotește o la rădăcina splay-ului
func (o *lctNode) access() {
	x := o
	for y := (*lctNode)(nil); o != nil; o = o.fa {
		o.splay()
		o.lr[1] = y // Prima iterație: o stabilește muchie virtuală cu ce urmează; iterațiile rămase: muchiile virtuale de pe cale devin solide
		o.maintain()
		y = o
	}
	x.splay()
}

// Construiește un lanț solid de la rădăcina arborelui la o, apoi transformă o în nodul rădăcină al arborelui
func (o *lctNode) makeRoot() {
	o.access()
	o.flip = !o.flip // Inversează întregul lanț solid, o devine nodul rădăcină al arborelui
}

// Construiește un lanț solid de la rădăcina arborelui la o, apoi rotește rădăcina arborelui la rădăcina splay-ului și returnează rădăcina arborelui
func (o *lctNode) findRoot() *lctNode {
	o.access()
	for o.lr[0] != nil {
		//o.pushDown() // Poate fi omis, marcajele vor fi transmise la splay ulterior
		o = o.lr[0]
	}
	o.splay()
	return o
}

// Transformă o în nodul rădăcină al arborelui, apoi construiește (separă, adică split) un lanț solid de la o la p, și rotește p la rădăcina splay-ului
// Convenabil pentru operații pe interval
func (o *lctNode) split(p *lctNode) {
	o.makeRoot()
	p.access()
}

// Transformă o în nodul rădăcină al arborelui, dacă o și p nu sunt conectați, conectează o muchie virtuală între o și p
func (o *lctNode) link(p *lctNode) {
	o.makeRoot()
	if p.findRoot() != o { // Poate fi eliminat când garantăm că nu sunt conectați, sau înlocuit cu union-find
		o.fa = p
	}
}

// Transformă o în nodul rădăcină al arborelui, dacă există muchie între o și p, șterge acea muchie
func (o *lctNode) cut(p *lctNode) {
	o.makeRoot()
	// Deoarece o este nodul rădăcină, dacă p este succesorul lui o, p nu trebuie să aibă subarbore stâng
	if p.findRoot() == o && p.lr[0] == nil && p.fa == o {
		p.fa = nil
		o.lr[1] = nil
		//o.maintain() // Poate fi omis, valorile corecte vor fi menținute la splay ulterior, la fel în continuare
	}
}

// Scriere când problema garantează că o și p sunt conectați
func (o *lctNode) mustCut(p *lctNode) {
	o.split(p)
	o.fa = nil
	p.lr[0] = nil
	//p.maintain()
}
