package copypasta

import (
	. "fmt"
	"sort"
	"strings"
)

/* Automat de Sufixe (Suffix Automaton, SAM)

Dacă cunoaștem atât informații despre prefixe, cât și despre sufixe, putem face potrivirea de șiruri

Rezultatul comprimării tuturor subșirurilor unui șir de caractere
【Recomandat】https://oi-wiki.org/string/sam/ demonstrează că numărul de stări SAM nu va depăși 2n-1 (n>=2), cazul cel mai rău fiind abbb...bbb
【Recomandat】Instrument de vizualizare: SAM Drawer https://yutong.site/sam/ https://mivik.gitee.io/sam-visualizer/
https://en.wikipedia.org/wiki/Suffix_automaton
https://www.bilibili.com/video/av756051240/
https://baobaobear.github.io/post/20200220-sam/
https://ouuan.github.io/post/%E5%90%8E%E7%BC%80%E8%87%AA%E5%8A%A8%E6%9C%BAsam%E5%AD%A6%E4%B9%A0%E7%AC%94%E8%AE%B0/
https://codeforces.com/blog/entry/20861
《Automat de Sufixe》, Chen Lijie
《Extinderea Automatului de Sufixe pe Trie》, Liu Yanyi
《Automatul de Sufixe și Aplicațiile Sale》, Zhang Tianyang
Magie cool cu arbori de sufixe https://eternalalexander.github.io/2019/10/31/%E5%90%8E%E7%BC%80%E6%A0%91%E7%AE%80%E4%BB%8B/
Arbore Echilibrat de Sufixe https://www.luogu.com.cn/blog/CHiCO/CHiCO-Suffix-Balance-Tree

【Recomandat】Automat de Sufixe 1 - Concepte de Bază http://hihocoder.com/problemset/problem/1441
Automat de Sufixe 2 - Melodie Repetitivă 5 http://hihocoder.com/problemset/problem/1445
Automat de Sufixe 3 - Melodie Repetitivă 6 http://hihocoder.com/problemset/problem/1449
    SPOJ NSUBSTR https://www.luogu.com.cn/problem/SP8222
    Pentru fiecare i, găsește numărul de apariții al subșirului de lungime i care apare cel mai des, se poate calcula în dfs rev prin maxCnt[o.len].max(o.cnt), apoi actualizează maxCnt în ordine descrescătoare
Automat de Sufixe 4 - Melodie Repetitivă 7 http://hihocoder.com/problemset/problem/1457
Automat de Sufixe 5 - Melodie Repetitivă 8 http://hihocoder.com/problemset/problem/1465
Automat de Sufixe 6 - Melodie Repetitivă 9 http://hihocoder.com/problemset/problem/1466
https://ac.nowcoder.com/acm/contest/37092#question

todo Listă de probleme https://www.luogu.com.cn/training/3202
Problemă șablon: număr de apariții subșir * lungime subșir (valoarea maximă) https://www.luogu.com.cn/problem/P3804
Cel mai lung subșir comun pentru mai multe șiruri (vezi și array de sufixe) SPOJ LCS2 https://www.luogu.com.cn/problem/SP1812
- https://loj.ac/p/171
- LC1923 https://leetcode.cn/problems/longest-common-subpath/
Al k-lea cel mai mic subșir (se poate face și cu array de sufixe, vezi secțiunea soluții) SPOJ SUBLEX https://www.luogu.com.cn/problem/SP7258
- TJOI15 Teoria șirurilor https://www.luogu.com.cn/problem/P3975
https://www.luogu.com.cn/problem/P4070 Număr dinamic de subșiruri esențial diferite (se poate face și cu array de sufixe, vezi secțiunea soluții)
https://www.luogu.com.cn/problem/P6292 Număr de subșiruri esențial diferite pe interval (combinat cu LCT)
SPOJ NSUBSTR2 https://www.luogu.com.cn/problem/SP8747 Număr dinamic de apariții ale subșirurilor (combinat cu LCT)
todo https://codeforces.com/problemset/problem/235/C 2700 Izomorfism ciclic (se poate face și cu array de sufixe)
todo LC2730 Variație: caractere adiacente transformate în subșiruri adiacente (subșiruri repetitive consecutive) https://leetcode.cn/problems/find-the-longest-semi-repetitive-substring/
https://codeforces.com/problemset/problem/452/E 2400
*/

// Dacă se depășește timpul/memoria, folosește pool de memorie pre-alocat + func init() { debug.SetGCPercent(-1) } (ca mai jos)
// Dacă tot depășește memoria și mediul este pe 64 biți, trebuie să schimbi pointerii în indici uint32 https://www.luogu.com.cn/record/76046834 https://www.luogu.com.cn/record/76047438
//const mx int = 1e7
//var samNodes [2 * mx]*node

type next [26]*node // map[int]*node

type node struct { // numit și stare (state)
	//      len este lungimea celui mai lung subșir din acest nod (clasa de echivalență endpos)
	// fa.len+1 este lungimea celui mai scurt subșir din acest nod (clasa de echivalență endpos)
	// Dimensiunea clasei de echivalență este len-fa.len
	// Fiecare subșir din clasa de echivalență este o serie de sufixe consecutive ale celui mai lung subșir, adică lungimile formează intervalul [fa.len+1,len]
	// Sufixele mai scurte ale acestei serii de sufixe consecutive trebuie căutate în fa, fa.fa, fa.fa.fa, ...
	fa  *node
	ch  next
	len int
	i   int // Indexul caracterului în șirul original

	// EXTRA: Toate muchiile inverse node->node.fa ale rev formează un arbore cu rădăcina în sam.nodes[0] (sam.nodes[0] reprezintă șirul vid)
	// Proprietăți: (înțelege cu rev al AABABA https://public.noi.top/image/1583315246012.png)
	// 1. Subșirurile din fiecare nod sunt sufixe ale subșirurilor din nodurile copil【imediat urmăroare】
	// 2. Subșirurile din fiecare nod sunt sufixe ale tuturor subșirurilor din subarborele cu rădăcina în acel nod
	// 3. LCA a două noduri corespunde celui mai lung sufix comun al subșirurilor acestor două noduri
	// 4. Nodurile frunză conțin cu siguranță prefixe ale șirului original (se poate demonstra prin reducere la absurd folosind proprietatea 1), dar prefixele șirului original nu sunt neapărat în noduri frunză (de exemplu, prefixul A este sufix al prefixului AA)
	// 5. Deoarece【subșir】este echivalent cu【sufix al unui prefix】, pentru a găsi numărul de apariții ale unui subșir în șirul original,
	//    putem mai întâi găsi nodul unde se află subșirul pe SAM, apoi calculăm câte noduri conțin prefixe ale șirului original în subarborele cu rădăcina în acel nod (proprietatea 2)
	//    Acest lucru poate fi pre-procesat prin calcularea informațiilor despre subarbore pe rev
	rev []*node

	// Pentru debug
	cnt           int
	debugSuffixes []string
}

type sam struct {
	nodes []*node
	last  *node

	originS string // opțional
}

// Construiește automatul de sufixe pentru șirul s
// Utilizare de bază vezi index mai jos
func newSam(s string) *sam {
	m := &sam{}
	m.originS = s
	m.last = m.newNode(nil, next{}, 0, -1)
	m.buildSam(s)
	m.buildRev()
	return m
}

func (m *sam) newNode(fa *node, ch next, length, i int) *node {
	// Dacă next este map, trebuie clonat
	// ch = maps.Clone(ch)
	o := &node{fa: fa, ch: ch, len: length, i: i}
	m.nodes = append(m.nodes, o)
	return o
}

// Notă: aici se poate să nu transmiți i, schimbă i de mai jos în m.last.i+1
func (m *sam) append(i, c int) {
	last := m.newNode(m.nodes[0], next{}, m.last.len+1, i)
	last.cnt = 1 // sau marchează că acesta este un nod prefix
	for o := m.last; o != nil; o = o.fa {
		p := o.ch[c]
		if p == nil {
			o.ch[c] = last
			continue
		}
		if o.len+1 == p.len {
			last.fa = p
		} else {
			np := m.newNode(p.fa, p.ch, o.len+1, p.i)
			p.fa = np
			for ; o != nil && o.ch[c] == p; o = o.fa {
				o.ch[c] = np
			}
			last.fa = np
		}
		break
	}
	m.last = last
}

func (sam) ord(c byte) byte { return c - 'a' } // 'A'
func (sam) chr(v byte) byte { return v + 'a' }

func (m *sam) buildSam(s string) {
	for i, b := range s {
		m.append(i, int(m.ord(byte(b))))
	}
}

func (m *sam) buildRev() {
	for _, o := range m.nodes[1:] {
		o.fa.rev = append(o.fa.rev, o)
	}
}

// Returnează cel mai lung subșir, cu produsul lungime × număr de apariții maxim
// Dacă există mai multe subșiruri cu același produs lungime × număr de apariții, returnează cel cu ordinea lexicografică cea mai mică
func (m *sam) example() (ans string) {
	mx := -1
	var dfs func(*node) int
	dfs = func(v *node) int {
		for _, w := range v.rev {
			v.cnt += dfs(w)
		}
		res := v.len * v.cnt
		sub := m.originS[v.i+1-v.len : v.i+1]   // subșirul corespunzător
		if res > mx || res == mx && sub < ans { // compararea șirurilor poate fi optimizată cu array de sufixe
			mx = res
			ans = sub
		}
		return v.cnt
	}
	dfs(m.nodes[0])
	return
}

// Echivalent cu strings.Index(s, substr)
// Complexitate temporală O(len(substr))
// LC2564 https://leetcode.cn/problems/substring-xor-queries/
func (m *sam) index(substr string) int {
	o := m.nodes[0]
	for _, b := range substr {
		b := m.ord(byte(b))
		if o.ch[b] == nil {
			return -1
		}
		o = o.ch[b]
	}
	return o.i - len(substr) + 1
}

// Returnează cel mai lung prefix al lui s în sam
// În special, dacă s este în sam, returnează lungimea lui s
// JSOI12 https://www.luogu.com.cn/problem/P5231
func (m *sam) longestPrefix(s string) int {
	o := m.nodes[0]
	for i, b := range s {
		b := m.ord(byte(b))
		if o.ch[b] == nil {
			return i
		}
		o = o.ch[b]
	}
	return len(s)
}

// Pentru LCS cu mai multe șiruri, elimină // din cod
// Răspunsul final este max(m.nodes[i].ans)
func (m *sam) lcs(s string) (ans int) {
	//for _, o := range m.nodes {
	//	o.maxCommon = 0
	//}
	root := m.nodes[0]
	o, common := root, 0
	for _, b := range s {
		// Structura de mai jos este foarte asemănătoare cu KMP
		b := m.ord(byte(b))
		for o != root && o.ch[b] == nil {
			o = o.fa
			common = o.len
		}
		if o.ch[b] != nil {
			o = o.ch[b]
			common++
			if common > ans {
				ans = common
			}
		}
		//o.maxCommon = max(o.maxCommon, common)
	}
	//m.dfs(root)
	//for _, o := range m.nodes {
	//	o.ans = min(o.ans, o.maxCommon) // newNode 时 ans 初始化成 len
	//}
	return
}

// Pentru debug
// Poți testa cu sam_test.go
func (m *sam) printSAM() {
	root := m.nodes[0]
	// Dacă append-ul de elemente noi a modificat structura arborelui rev, poți reconstrui direct
	for _, o := range m.nodes {
		o.rev = nil
		o.debugSuffixes = nil
	}
	m.buildRev()

	var makeSuf func(*node, string)
	makeSuf = func(v *node, s string) {
		v.debugSuffixes = append(v.debugSuffixes, s)
		for i, w := range v.ch {
			if w != nil {
				makeSuf(w, s+string(m.chr(byte(i))))
			}
		}
	}
	makeSuf(root, "")

	var dfs func(*node, int)
	dfs = func(v *node, depth int) {
		isPrefixNode := v.cnt == 1
		for _, w := range v.rev {
			dfs(w, depth+1)
			v.cnt += w.cnt
		}

		sort.Slice(v.debugSuffixes, func(i, j int) bool { return len(v.debugSuffixes[i]) > len(v.debugSuffixes[j]) })

		// Afișează toate【subșirurile esențial diferite】în forma arborelui rev (rezultatul afișării trebuie citit de jos în sus)
		// Parantezele pătrate indică prefixe ale șirului original, parantezele rotunde indică non-prefixe
		// Dacă SAM este construit corect, atunci debugSuffixes sunt cu siguranță o serie de sufixe consecutive ale debugSuffixes[0]
		if depth > 0 {
			var suf string
			if isPrefixNode { // nod prefix
				suf = Sprintf("[%s]", v.debugSuffixes[0]) // deoarece am sortat de la lung la scurt mai sus, cel mai lung este cu siguranță prefixul
				if len(v.debugSuffixes) > 1 {
					suf += Sprintf(" (%s)", strings.Join(v.debugSuffixes[1:], " "))
				}
			} else { // nod non-prefix
				suf = Sprintf("(%s)", strings.Join(v.debugSuffixes, " "))
			}
			Print(strings.Repeat("    ", depth-1))
			Println(v.cnt, suf)
		}
	}
	dfs(root, 0)
}

// SAM Generalizat
// https://oi-wiki.org/string/general-sam/
//
// todo https://www.luogu.com.cn/problem/P6139
//  https://codeforces.com/problemset/problem/1437/G
//  Dată o listă de șiruri distincte, găsește câte subșiruri din șirul dat s apar în listă. s este relativ mic, dar lista poate fi foarte mare.
//  Cel mai scurt subșir cu ordinea lexicografică minimă care nu apare în alte șiruri https://leetcode.cn/problems/shortest-uncommon-substring-in-an-array/
