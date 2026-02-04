package copypasta

/* 回文自动机（回文树）  Palindrome Automaton (PAM) / EerTree
原论文 https://arxiv.org/pdf/1506.04862.pdf
https://en.wikipedia.org/wiki/Palindrome_tree
https://oi-wiki.org/string/pam/

Dacă știm atât informații despre prefix (trie), cât și informații despre sufix (fail), putem face potrivire de șiruri
Pentru probleme de numărare a palindromurilor (de exemplu, să găsești câte subsiruri palindromice esențial distincte are un șir și de câte ori apare fiecare), Manacher nu mai este suficient
Tocmai, fiecare nod PAM reprezintă un șir palindromic esențial distinct

Teoremă: Un șir de lungime n are cel mult n șiruri palindromice esențial distincte
Cheia demonstrației: Un sufix palindromic al unui șir palindromic t este în același timp și un prefix palindromic al lui t, deci la fiecare adăugare de caracter nou, se adaugă cel mult un șir palindromic esențial distinct, subsirurile palindromice mai scurte au apărut cu siguranță anterior
详细证明：https://oi-wiki.org/string/pam/#%E5%AE%9A%E7%90%86

todo http://zhylj.cc/index.php/archives/26/
 https://baobaobear.github.io/post/20200416-pam/
 《字符串算法选讲》-金策
 https://zhuanlan.zhihu.com/p/92874690
 https://ac.nowcoder.com/courses/cover/live/738
 https://arxiv.org/pdf/1506.04862v2.pdf
 题单 https://www.luogu.com.cn/training/9372#information
https://hihocoder.com/problemset/problem/1602

模板题 https://www.luogu.com.cn/problem/P5496
本质不同回文子串的出现次数 https://www.luogu.com.cn/problem/P3649
todo 最小回文划分 https://codeforces.com/problemset/problem/932/G 2900
 能否划分成三段回文 LC1745 https://leetcode.cn/problems/palindrome-partitioning-iv/
 最长双回文串（另一种做法是 Manacher）https://www.luogu.com.cn/problem/P4555
 https://codeforces.com/gym/104787/problem/C
 [SHOI2011] 双倍回文 https://www.luogu.com.cn/problem/P4287
 https://www.luogu.com.cn/problem/P4762
*/
const pamNodeSize = 26

type pamNode struct {
	son [pamNodeSize]*pamNode
	// S(o.fail) este cea mai mare margine (border) a lui S(o), și cel mai lung prefix/sufix palindromic al lui S(o) (notează că marginea unui palindrom este de asemenea un palindrom)
	fail *pamNode
	len  int

	// Numerotarea nodurilor de la mare la mic este ordinea topologică a arborelui fail
	nodeID int
}

type pam struct {
	s []byte

	evenRoot *pamNode // len = 0
	oddRoot  *pamNode // len = -1
	last     *pamNode

	nodeCnt int
}

func newPam(s string) *pam {
	evenRoot := &pamNode{len: 0, nodeID: 0}
	oddRoot := &pamNode{len: -1, nodeID: 1} // len=-1 使得奇根不可能失配
	oddRoot.fail = evenRoot
	evenRoot.fail = oddRoot

	t := &pam{
		s:        make([]byte, 0, len(s)),
		evenRoot: evenRoot,
		oddRoot:  oddRoot,
		last:     evenRoot, // 也可以是 oddRoot
		nodeCnt:  2,
	}
	for _, b := range s {
		t.insert(byte(b))
	}
	return t
}

func (pam) ord(c byte) byte { return c - 'a' }

// Construcția PAM-ului este de fapt găsirea celui mai lung sufix palindromic pentru fiecare prefix
// Metodă: Enumerează sufixul palindromic al poziției anterioare, adică lanțul fail
func (t *pam) getFail(o *pamNode) *pamNode {
	i := len(t.s) - 1
	// Verifică dacă litera dinaintea celui mai lung sufix palindromic al lui S(o) este t.s[i]
	for i-o.len-1 < 0 || t.s[i-o.len-1] != t.s[i] {
		o = o.fail
	}
	return o
}

func (t *pam) insert(b byte) {
	t.s = append(t.s, b)
	o := t.getFail(t.last)
	j := t.ord(b)
	if o.son[j] == nil {
		newNode := &pamNode{len: o.len + 2, fail: t.getFail(o.fail).son[j], nodeID: t.nodeCnt}
		t.nodeCnt++
		if newNode.fail == nil { // Nu are sufix palindromic propriu
			newNode.fail = t.evenRoot
		}
		//newNode.num = newNode.fail.num + 1 // Numărul de subsiruri palindromice cu capătul drept în i=len(t.s)-1
		o.son[j] = newNode
	}
	t.last = o.son[j]
	// t.last.cnt++ // Numără câte poziții ale celui mai lung sufix palindromic corespund nodului curent
	// Numărul de apariții al palindromului corespunzător fiecărui nod în întregul șir = suma subarborelui fail
}
