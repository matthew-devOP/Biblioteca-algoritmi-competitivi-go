package copypasta

import (
	. "fmt"
	"strings"
)

/* AC Automat (Potrivire Multi-Pattern)   Aho–Corasick Automaton (ACAM) / Deterministic Finite Automaton (DFA)

Implementare Python/Java/C++ vezi (metoda trei) https://leetcode.cn/problems/construct-string-with-minimum-cost/solution/hou-zhui-shu-zu-by-endlesscheng-32h9/

Vizualizare https://wiomoc.github.io/aho-corasick-viz/ albastru = pointer fail, verde = pointer last
      https://brunorb.com/aho-corasick/
      https://daniel.lawrence.lu/blog/y2014m03d25/

Dacă cunoaștem atât informația de prefix (trie), cât și informația de sufix (fail), putem face potrivire de șiruri:
Sufixul unui prefix este un substring. Parcurgând toate prefixele și făcând "potrivire sufix" pentru fiecare, completăm potrivirea (numărarea apariților substring-urilor)
Recomandat pentru înțelegere https://codeforces.com/problemset/problem/547/E
Exemplu: Pentru "ababab", incrementăm fiecare nod prefix cu +1. Din perspectiva arborelui fail, aceasta înseamnă incrementarea cu +1 pe lanțuri complet "a" și complet "b"
Numărarea apariților de substring-uri ca "ab" / "ba" (nr. de potriviri sufix reușite) necesită calcularea sumei nodurilor din subarborele fail pentru "ab" / "ba"
Acest lucru poate fi menținut cu un Arbore Indexat Binar

https://en.wikipedia.org/wiki/Aho%E2%80%93Corasick_algorithm
https://en.wikipedia.org/wiki/Deterministic_finite_automaton
https://oi-wiki.org/string/ac-automaton/
Aplicații https://cp-algorithms.com/string/aho_corasick.html
https://ac.nowcoder.com/study/live/738/4/1
https://zhuanlan.zhihu.com/p/533603249
https://www.cnblogs.com/sclbgw7/p/9260756.html
todo Probleme https://www.luogu.com.cn/training/9372
         https://www.luogu.com.cn/training/53971
         https://www.cnblogs.com/alex-wei/p/Common_String_Theory_Theory_automaton_related.html
         https://ac.nowcoder.com/acm/contest/29086

Graf Trie: Fuzionează arborele trie și arborele fail (reuniune)
DFS din root, sărind nodurile cu end=true. Dacă găsești un ciclu, poți construi un text infinit care nu conține niciun pattern
Atenție: în buildFail adaugă o.end = o.end || f.end
Pentru că un pattern poate conține alte pattern-uri, ex: "abcd" și "bc" - trebuie să marchezi end=true și pe "c" din "abc"
Detectare ciclu: DFS + marcaj tricolor, vezi graph.go - Cicluri în Graf Orientat
[POI2000] Virus https://www.luogu.com.cn/problem/P2444

TIPS: Adăugare/ștergere dinamică de pattern-uri cu interogări «numărul de apariții ale tuturor pattern-urilor în text» poate fi rezolvat offline (adaugă toate pattern-urile în AC automat mai întâi)
Când adaugi/ștergi marcaj end pe un nod, dacă modifici doar acel nod, interogarea necesită parcurgerea întregului lanț fail - prea lent
Alternativă: Marcajul end modifică întreg subarborele fail cu +1/-1, astfel încât interogările devin punctuale la parcurgerea textului
Implementare cu Ordonare DFS + Arbore Indexat Binar cu Diferențe, vezi graph_tree.go și fenwick_tree.go
https://codeforces.com/problemset/problem/163/E 2800
- Versiune simplificată https://ac.nowcoder.com/acm/problem/14612
- Această problemă poate fi rezolvată și cu divide and conquer https://ac.nowcoder.com/acm/contest/view-submission?submissionId=53548785
Soluție online: Grupare binară https://codeforces.com/problemset/problem/710/F 2400

https://www.luogu.com.cn/problem/P3808
https://www.luogu.com.cn/problem/P3796
Numărul de apariții ale fiecărui pattern în text https://www.luogu.com.cn/problem/P5357 Problemă duplicat https://www.luogu.com.cn/problem/P3966
LC1032 https://leetcode.cn/problems/stream-of-characters/
https://leetcode.cn/problems/construct-string-with-minimum-cost/
- https://ac.nowcoder.com/acm/contest/58568/F
todo LC1408 Relații de includere între pattern-uri https://leetcode.cn/problems/string-matching-in-an-array/
- https://leetcode.cn/problems/string-matching-in-an-array/submissions/484231678/
Combinat cu Arbore de Segmente pentru optimizare DP https://www.luogu.com.cn/problem/P7456
Combinat cu DP pe Cifre https://ac.nowcoder.com/acm/problem/20366
- În dfs parametrul este node *acamNode, la memorizare folosește node.nodeID în schimb, astfel putem folosi array în loc de map pentru memorizare, eficiență crescută de 10 ori
AC automat arbore fail DFS cu Arbore de Segmente Persistent https://codeforces.com/problemset/problem/547/E 2800
- De fapt nu e nevoie de Arbore de Segmente Persistent, Arbore Indexat Binar cu Diferențe este suficient: fiecare prefix al s[i] poate fi în toate pattern-urile din subarborele fail
- Nodurile stare care conțin s[k] sunt cu siguranță în subarborele nodului final al s[k]
- Notă: Automat de Sufix cu pointer next pe DAG cu funcția SG https://www.jisuanke.com/contest/1209/problems A String Game https://www.jisuanke.com/problem/A1623
- Notă: Lou Tiancheng - New Manhood Eight Problems https://www.zhihu.com/question/269890748
- Notă: https://codeforces.com/blog/entry/68292?#comment-526002
todo Interogare cel mai lung prefix https://www.luogu.com.cn/problem/P5231
 NOI11 Mașina de scris a lui Ahri https://www.luogu.com.cn/problem/P2414
 https://www.luogu.com.cn/problem/P3121
 https://www.luogu.com.cn/problem/P3041
 https://www.luogu.com.cn/problem/P4052
 https://www.luogu.com.cn/problem/P3311
 https://www.luogu.com.cn/problem/P2292
 https://www.luogu.com.cn/problem/P5840
 Grupare binară https://codeforces.com/problemset/problem/710/F 2400
 https://codeforces.com/problemset/problem/1202/E 2400
 https://codeforces.com/problemset/problem/86/C 2500
 https://codeforces.com/problemset/problem/696/D 2500
 https://codeforces.com/problemset/problem/963/D 2500
 https://codeforces.com/problemset/problem/1437/G 2600
 https://codeforces.com/problemset/problem/1739/F 2600
 https://codeforces.com/problemset/problem/1207/G 2700
 https://codeforces.com/problemset/problem/163/E 2800
 https://codeforces.com/problemset/problem/1400/F 2800
 https://codeforces.com/problemset/problem/1801/G 3400
 https://codeforces.com/gym/102511/problem/G ICPC Final 2019 G
 LC30 Substring cu concatenarea tuturor cuvintelor https://leetcode.cn/problems/substring-with-concatenation-of-all-words/
 ? LC616 Adăugare tag bold la string https://leetcode.cn/problems/add-bold-tag-in-string/
 LC2781 Lungimea celui mai lung substring valid https://leetcode.cn/problems/length-of-the-longest-valid-substring/solution/aczi-dong-ji-onjie-fa-wu-shi-chang-du-10-47dy/
 https://www.acwing.com/solution/content/25473/
 https://www.acwing.com/solution/content/54646/
*/

// Dacă apare MLE (Memory Limit Exceeded), înlocuiește pointerii cu uint32, vezi cod la https://codeforces.com/contest/163/submission/233981400

// Atenție, în AC automat există două tipuri de "potrivire":
// fail: La eșec, se mută la un nod din trie, dar acest nod nu este neapărat sfârșitul unui pattern
// last: Se mută la sfârșitul unui pattern

const acamNodeSize = 26

type acamNode struct {
	son [acamNodeSize]*acamNode
	// Când o.son[i] nu poate potrivi un caracter din textul text, o.fail.son[i] este următorul nod de potrivit
	// În special, dacă fail == root, înseamnă că nu s-a găsit niciun pattern potrivit
	fail *acamNode
	last *acamNode // Link sufix (suffix link), pentru salt rapid la un nod care este sigur un final de pattern

	idx int // Informația salvată poate fi și isEnd, lungimea șirului (adâncimea nodului), etc.
	cnt int // Numărul de șiruri complete (în subarbore)

	nodeID int // Utilizat pentru construirea arborelui fail
}

type gInfo struct{ l, r int } // [l,r]

type acam struct {
	patterns []string // Salvat suplimentar pentru depanare

	root    *acamNode
	nodeCnt int

	g     [][]int // Arborele fail
	gInfo []gInfo
	dfn   int

	inDeg map[*acamNode]int // Folosit pentru calculul sortării topologice
}

func newACAM(patterns []string) *acam {
	ac := &acam{
		patterns: patterns,
		root:     &acamNode{},
		nodeCnt:  1,
		inDeg:    map[*acamNode]int{},
	}
	for i, s := range patterns {
		ac.put(s, i+1) // Notă: aici +1
	}
	ac.buildFail()
	return ac
}

func (acam) ord(c rune) rune { return c - 'a' }

// Inserează șirul s cu indexul idx
func (ac *acam) put(s string, idx int) {
	o := ac.root
	for _, b := range s {
		b = ac.ord(b)
		if o.son[b] == nil {
			newNode := &acamNode{nodeID: ac.nodeCnt}
			o.son[b] = newNode
			//ac.inDeg[newNode] = 0
			ac.nodeCnt++
		}
		o = o.son[b]
		//o.cnt++ // Metoda 1: numără câte șiruri complete au ca prefix șirul corespunzător lui o
	}
	o.cnt++ // Metoda 2: numără câte șiruri complete sunt pe nodul o
	o.idx = idx
	//o.end = true
}

// Parcurgere în lățime (BFS) a arborelui trie pentru construirea arborelui fail
// BFS garantează că atunci când un nod este scos din coadă, pointerul fail indică deja poziția finală, fără a fi nevoie de un ciclu for
func (ac *acam) buildFail() {
	ac.g = make([][]int, ac.nodeCnt) // Arborele fail
	ac.root.fail = ac.root
	ac.root.last = ac.root
	q := make([]*acamNode, 0, ac.nodeCnt)
	for i, son := range ac.root.son[:] {
		if son == nil {
			ac.root.son[i] = ac.root
		} else {
			son.fail = ac.root // Primul nivel: toți pointerii fail indică către rădăcină ∅
			son.last = ac.root
			ac.g[son.fail.nodeID] = append(ac.g[son.fail.nodeID], son.nodeID) // Arborele fail
			q = append(q, son)
		}
	}
	// BFS
	for len(q) > 0 {
		o := q[0]
		q = q[1:]
		for i, son := range o.son[:] {
			if son == nil {
				// Nodul virtual o.son[i] este același cu o.fail.son[i]
				// Permite salt direct la următoarea poziție posibilă (nu neapărat ultimul caracter al unui pattern)
				// Observație: Aceasta este cheia, elimină ciclul intern din KMP, calculând direct poziția de fail
				o.son[i] = o.fail.son[i]
				continue
			}
			// Calculează poziția de fail
			son.fail = o.fail.son[i]
			ac.g[son.fail.nodeID] = append(ac.g[son.fail.nodeID], son.nodeID) // Arborele fail
			//ac.inDeg[son.fail]++
			if son.fail.cnt > 0 {
				son.last = son.fail
			} else {
				// Sărind pe last, mergi direct la un nod care este sigur sfârșitul unui pattern (root = nicio potrivire)
				son.last = son.fail.last
			}
			q = append(q, son)
		}
	}
	// După BFS, avem arborele fail, cu muchii orientate de la fii către părinți
}

func (ac *acam) _buildDFN(v int) {
	ac.dfn++
	ac.gInfo[v].l = ac.dfn
	for _, w := range ac.g[v] {
		ac._buildDFN(w)
	}
	ac.gInfo[v].r = ac.dfn
}

func (ac *acam) buildDFN() {
	ac.gInfo = make([]gInfo, len(ac.g))
	ac._buildDFN(ac.root.nodeID)

	// Folosind Arbore Indexat Binar cu Diferențe se poate implementa: adăugare/ștergere pattern-uri / interogare câte pattern-uri apar în text
	// Vezi https://codeforces.com/contest/163/submission/233925639
	//
	//bit := make(fenwick, ac.dfn+2)
	//
	//p := ac.gi[nodeIDs[i]]
	//bit.update(p.dfn, p.dfn+p.size, 1) // Interval [l,r)    1 = adaugă, -1 = șterge
	//
	//cnt := 0
	//o := ac.root
	//for _, b := range text {
	//	o = o.son[ac.ord(b)]
	//	cnt += bit.pre(ac.gi[o.nodeID].dfn)
	//}
}

// Câte pattern-uri distincte (cu indici diferiți) apar în textul text
// https://www.luogu.com.cn/problem/P3808
// https://www.luogu.com.cn/record/136447022
func (ac *acam) sumCountAllPatterns(text string) (cnt int) {
	o := ac.root
	for _, b := range text {
		o = o.son[ac.ord(b)] // Dacă nu se potrivește, sare la fail.son[t.ord(b)]
		// Parcurge lanțul fail (drumul de la o la root în arborele fail)
		for match := o; match != ac.root && match.cnt != -1; match = match.last {
			cnt += match.cnt
			match.cnt = -1 // Marchează ca vizitat
		}
	}
	return
}

// Returnează o listă pos unde pos[i] = toate pozițiile primei litere ale patterns[i] în textul text (gol dacă nu există)
// patterns = listă de pattern-uri (distincte), indexare de la 1
// Pentru doar numărul de apariții, vezi metoda mai rapidă de mai jos
func (ac *acam) acSearch(text string) [][]int {
	pos := make([][]int, len(ac.patterns))
	o := ac.root
	for i, b := range text {
		o = o.son[ac.ord(b)] // Dacă nu se potrivește, sare la fail.son[t.ord(b)]
		// Dacă intră în for, s-a găsit un pattern cât mai lung; pattern-uri mai scurte se află pe lanțul fail (last)
		for match := o; match != ac.root; match = match.last {
			if match.idx == 0 { // Notă: doar o poate intra în if, celelalte last nu
				continue
			}
			pIdx := match.idx - 1
			// Dacă înregistrezi i, obții poziția ultimei litere din patterns[pIdx] în text
			pos[pIdx] = append(pos[pIdx], i-len(ac.patterns[pIdx])+1)
		}
	}
	return pos
}

// Returnează o listă cnt unde cnt[i] = numărul de apariții ale patterns[i] în textul text (0 dacă nu există)
// patterns = listă de pattern-uri (distincte), indexare de la 1
// https://www.luogu.com.cn/problem/P5357 https://www.luogu.com.cn/problem/P3966
// https://www.luogu.com.cn/record/136429060
func (ac *acam) acSearchCount(text string) []int {
	// ATENȚIE: Înainte de apel, elimină o.cnt++ din put!
	o := ac.root
	for _, b := range text {
		o = o.son[ac.ord(b)]
		// Ar trebui să parcurgem până la t.root ca mai sus, dar este prea lent
		// Putem marca nodurile și apoi număra folosind sortare topologică pe arborele fail
		o.cnt++
	}

	cnt := make([]int, len(ac.patterns))
	deg := ac.inDeg
	q := make([]*acamNode, 0, len(deg)+1)
	for v, d := range deg {
		if d == 0 {
			q = append(q, v)
		}
	}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		// Dacă v nu este ultima literă a unui pattern, atunci v.idx = 0
		if v.idx > 0 {
			cnt[v.idx-1] = v.cnt
		}
		w := v.fail // Atenție: nu folosi last, altfel vei pierde marcajele cnt intermediare
		w.cnt += v.cnt
		if deg[w]--; deg[w] == 0 {
			q = append(q, w)
		}
	}
	return cnt
}

func (ac *acam) debug(text string) {
	Println("text:", text)
	Println("patterns (mai jos: p)")
	for i, p := range ac.patterns {
		Printf("%d: %s\n", i, p)
	}

	o := ac.root
	for i, b := range text {
		o = o.son[ac.ord(b)]
		cnt := 0
		for f := o; f != ac.root; f = f.fail {
			if f.idx > 0 {
				cnt++
			}
		}
		if cnt == 0 {
			continue
		}

		Println()
		Println(text)
		Print(strings.Repeat(" ", i))
		Printf("^ i=%d\n", i)
		Println("Găsit", cnt, "pattern-uri")

		for f := o; f != ac.root; f = f.fail {
			if f.idx == 0 {
				//Println("skip")
				continue
			}
			pIdx := f.idx - 1
			Printf("p[%d]=%s\n", pIdx, ac.patterns[pIdx])
		}
	}
}
