package copypasta

import (
	"bytes"
	"runtime/debug"
)

/* Arbore de prefixe (Trie)/Arbore de cuvinte
Aplicabil pentru potrivirea prefixelor/sufixelor între mai multe șiruri
Interpretare alternativă: dacă lungimea șirului este considerată o valoare fixă L, Trie este o structură de date cu sortare O(nL) și interogare O(L)
https://oi-wiki.org/string/trie/
https://www.quora.com/q/threadsiiithyderabad/Tutorial-on-Trie-and-example-problems
https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/TrieST.java.html
https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/TrieSET.java.html
https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/TST.java.html

Problemă șablon LC208 https://leetcode.cn/problems/implement-trie-prefix-tree/
Cel mai lung sufix comun https://leetcode.cn/problems/longest-common-suffix-queries/
Potrivire simultană prefix-sufix LC745 https://leetcode.cn/problems/prefix-and-suffix-search/
            LC3045 https://leetcode.cn/problems/count-prefix-and-suffix-pairs-ii/
- Inserează (s[i], s[n-1-i]) în Trie
LC527 https://leetcode.cn/problems/word-abbreviation/
LC336 https://leetcode.cn/problems/palindrome-pairs/ Perechi palindrom (cu Manacher se poate obține complexitate liniară)
https://leetcode.cn/problems/re-space-lcci/ Combinat cu DP
https://codeforces.com/problemset/problem/271/D 1800 Numărul de subșiruri distinct esențiale care satisfac anumite condiții
https://codeforces.com/problemset/problem/455/B 1900
https://codeforces.com/problemset/problem/113/B 2000 Numărul de subșiruri distinct esențiale care satisfac anumite condiții
https://codeforces.com/problemset/problem/514/C 2000
https://codeforces.com/problemset/problem/965/E 2200 Combinat cu heap greedy
https://codeforces.com/problemset/problem/557/E 2300
https://codeforces.com/problemset/problem/778/C 2500
https://codeforces.com/problemset/problem/1312/G 2600 Notă: inputul este deja un Trie
https://codeforces.com/problemset/problem/1511/F 2700 DP optimizat cu ridicare la putere rapidă a matricelor
https://atcoder.jp/contests/abc273/tasks/abc273_e Înțelegere profundă
https://atcoder.jp/contests/abc353/tasks/abc353_e
*/

// Dezactivarea GC pentru implementarea cu pointeri poate obține accelerare semnificativă
func init() { debug.SetGCPercent(-1) }

type trieNode struct {
	son [26]*trieNode
	cnt int // Numărul de șiruri complete corespunzătoare trieNode
	sum int // Suma cnt din subarbore (șirul corespunzător trieNode este prefix pentru câte șiruri complete)
	val int // Informații suplimentare stocate
}

func (o *trieNode) empty() bool {
	return o.sum == 0
	// Dacă nu menținem sum, trebuie să scriem un ciclu
	//for _, son := range o.son {
	//	if son != nil {
	//		return false
	//	}
	//}
	//return true
}

type trie struct{ root *trieNode }

func newTrie() *trie {
	return &trie{&trieNode{}}
}

func (trie) ord(c rune) rune { return c - 'a' }
func (trie) chr(v byte) byte { return v + 'a' }

// Inserează șirul s cu valoarea val, returnează nodul corespunzător sfârșitului șirului după inserare
func (t *trie) put(s string, val int) *trieNode {
	o := t.root
	for _, b := range s {
		b = t.ord(b)
		if o.son[b] == nil {
			o.son[b] = &trieNode{}
		}
		o = o.son[b]
		o.sum++ // Suma cnt din subarbore (șirul corespunzător lui o este prefix pentru câte șiruri complete)
	}
	o.cnt++ // Numărul de șiruri complete corespunzătoare lui o
	o.val = val
	return o
}

// DFS pe Trie (șablon)
// LC2416 https://leetcode.cn/problems/sum-of-prefix-scores-of-strings/
func (t *trie) dfs() {
	var f func(*trieNode, int)
	f = func(o *trieNode, sum int) {
		if o == nil {
			return
		}
		// Calculează calea de la root la o
		sum += o.cnt
		// ...
		for _, child := range o.son {
			f(child, sum)
		}
	}
	f(t.root, 0)
}

// Cel mai lung prefix comun între șirul s și șirurile din Trie
// Returnează ultimul nod potrivit (cel mai lung prefix comun) și dacă s a fost găsit
func (t *trie) find(s string) (*trieNode, bool) {
	o := t.root
	for _, b := range s {
		nxt := o.son[t.ord(b)]
		if nxt == nil {
			return o, false
		}
		o = nxt
	}
	return o, o.cnt != 0
}

// Șterge șirul s, returnează nodul corespunzător lui s (nodul unde se termină s)
// Dacă s nu este în Trie, nu face nimic, returnează nil
// LC1804 https://leetcode.cn/problems/implement-trie-ii-prefix-tree/
func (t *trie) remove(s string) *trieNode {
	// Verifică mai întâi dacă s este în Trie
	o := t.root
	for _, b := range s {
		o = o.son[t.ord(b)]
		if o == nil {
			return nil
		}
	}

	fa := make([]*trieNode, len(s))
	o = t.root
	for i, b := range s {
		fa[i] = o // Pentru ușurința ștergerii
		o = o.son[t.ord(b)]
		o.sum--
	}
	o.cnt--
	if o.cnt == 0 {
		for i := len(s) - 1; i >= 0; i-- {
			f := fa[i]
			f.son[t.ord(rune(s[i]))] = nil // Șterge complet nodul
			if !f.empty() {
				break
			}
		}
	}
	return o
}

// Calculează numărul de șiruri strict mai mici decât s în ordine lexicografică
func (t *trie) rank(s string) (k int) {
	o := t.root
	for _, b := range s {
		b = t.ord(b)
		// Acumulează dimensiunile subarborilor înaintea lui b
		for _, son := range o.son[:b] {
			if son != nil {
				k += son.sum
			}
		}
		o = o.son[b]
		if o == nil {
			return
		}
		k += o.cnt // Numărul de șiruri care se termină cu b
	}
	// Mai sus am calculat numărul de șiruri mai mici sau egale cu s
	// Pentru a calcula numărul de șiruri strict mai mici decât s, scădem numărul de șiruri exact egale cu s
	k -= o.cnt
	return
}

// Calculează al k-lea cel mai mic șir (k începe de la 0)
// Echivalent cu cel puțin k+1 șiruri <= s
// IMPORTANT: Trebuie garantat că Trie conține cel puțin k+1 șiruri
// https://codeforces.com/problemset/problem/557/E
func (t *trie) kth(k int) (s []byte) {
	o := t.root
outer:
	for {
		for i, son := range o.son {
			if son == nil {
				continue
			}
			// Toate șirurile din subarborele son sunt mai mici decât răspunsul
			if k >= son.sum {
				k -= son.sum
				continue
			}
			s = append(s, 'a'+byte(i))
			k -= son.cnt
			if k < 0 {
				return
			}
			o = son
			continue outer
		}
		panic("k is too large (make sure k starts from 0)")
	}
}

// Combinând rank și kth, se poate găsi predecesorul și succesorul unui șir
// Vezi prev și next din bst.go

// Intrare s, returnează numărul de șiruri complete p din Trie, unde p este prefix al lui s (atenție la diferența față de countStringHasPrefix de mai jos)
// https://codeforces.com/gym/101628/problem/K
// https://www.acwing.com/problem/content/144/
func (t *trie) countPrefixOfString(s string) (cnt int) {
	o := t.root
	for _, b := range s {
		o = o.son[t.ord(b)]
		if o == nil {
			return
		}
		cnt += o.cnt // Șirul p corespunzător lui o este prefix al lui s
	}
	return
}

// Intrare p, returnează numărul de șiruri complete s din Trie, unde p este prefix al lui s
// În acest caz, o.endCnt stochează numărul de șiruri din subarbore
// https://codeforces.com/gym/101628/problem/K
// LC1804 https://leetcode.cn/problems/implement-trie-ii-prefix-tree/
func (t *trie) countStringHasPrefix(p string) int {
	o := t.root
	for _, b := range p {
		o = o.son[t.ord(b)]
		if o == nil {
			return 0
		}
	}
	return o.sum // p este prefix al șirului complet s din subarborele lui o
}

// Numărul de subșiruri distinct esențiale ale lui s O(n^2)
// Metoda este să inserezi fiecare sufix și să numeri nodurile. Dar problemele adesea vin cu condiții suplimentare
// https://codeforces.com/problemset/problem/271/D
// - Notă: această problemă poate fi rezolvată și cu array de sufixe + căutare binară pe sume prefixe pentru O(nlogn)
// https://codeforces.com/problemset/problem/113/B
func (t *trie) countDistinctSubstring(s string) (cnt int) {
	for i := range s {
		o := t.root
		for _, b := range s[i:] {
			b = t.ord(b)
			if o.son[b] == nil {
				o.son[b] = &trieNode{}
				cnt++
			}
			o = o.son[b]
		}
	}
	return
}

// Construiește șir s de lungime n pentru a maximiza numărul de noduri folosite în https://codeforces.com/problemset/problem/114/D
// Numărul de noduri este aproximativ n*(n+1)/2 - n*(n-26)/52
// Notă: această metodă de construcție este pentru problema CF114D; în general, folosind maxTrieNode(n/26, 'a'~'z') combinat va da mai multe noduri
func maxTrieNode(n int, tar byte) string {
	s := make([]byte, 0, n)
	cnt := 0
	for ch := byte('a'); ch <= 'z'; ch++ {
		if ch == tar {
			continue
		}
		m := (n + 1) / 26 // Ultimul grup nu are literă la sfârșit, presupunem că are, deci lungimea virtuală este n+1
		if cnt < (n+1)%26 {
			m++
		}
		cnt++
		s = append(s, bytes.Repeat([]byte{tar}, m-1)...)
		s = append(s, ch)
	}
	s = append(s, bytes.Repeat([]byte{tar}, n-len(s))...) // Ultimul grup
	return string(s)
}

// EXTRA: Trie persistent
// Notă: pentru a copia un trieNode, receptorul aici nu este pointer
// https://oi-wiki.org/ds/persistent-trie/
// roots := make([]*trieNode, n+1)
// roots[0] = &trieNode{}
// roots[i+1] = roots[i].put(s)
func (o trieNode) put(s []byte) *trieNode {
	if len(s) == 0 {
		o.cnt++
		return &o
	}
	b := s[0] - 'a' //
	if o.son[b] == nil {
		o.son[b] = &trieNode{}
	}
	o.son[b] = o.son[b].put(s[1:])
	//o.maintain()
	return &o
}

// Extensii: vezi acam.go și pam.go
