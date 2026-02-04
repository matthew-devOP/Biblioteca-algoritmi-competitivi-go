package copypasta

import (
	"index/suffixarray"
	"math/rand"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"
	"unsafe"
)

/*
Probleme cu aplicații de funcții din bibliotecă
https://codeforces.com/problemset/problem/600/A 1600
https://atcoder.jp/contests/abc381/tasks/abc381_c split

Particularitatea problemelor cu șiruri de caractere:
Subșirurile diferite vor împărtăși informații locale, și folosind inteligent aceste informații locale putem proiecta algoritmi mai eficienți.

Proprietăți LCP și demonstrația lor
https://leetcode.cn/problems/longest-common-prefix-of-k-strings-after-removal/solutions/3613732/pai-xu-lcp-xing-zhi-jian-ji-xie-fa-pytho-6p8e/

todo NOI Recapitulare runda I: Șiruri de caractere https://www.luogu.com.cn/blog/ix-35/noi-yi-lun-fu-xi-ii-zi-fu-chuan
Prezentare algoritmi pe șiruri - Jin Ce https://www.bilibili.com/video/BV11K4y1p7a5 https://www.bilibili.com/video/BV19541177KU
    PDF vezi https://github.com/EndlessCheng/cp-pdf

SFATURI: Dacă procesarea șirului original este dificilă, ia în considerare șirul inversat https://codeforces.com/contest/873/problem/F

Palindroame diferite în esență
https://codeforces.com/problemset/problem/1823/D https://codeforces.com/blog/entry/115465

Șiruri Fibonacci: s(1) = "a", s(2) = "b", s(n) = s(n-1) + s(n-2), n>=3

https://en.wikipedia.org/wiki/Bitap_algorithm shift-or / shift-and / Baeza-Yates–Gonnet algorithm

Ți se dau două șiruri s și t, întreabă câte subșiruri ale lui s sunt similare cu t
Similar: dacă cel mult interschimbând o dată două litere adiacente în șirul S, astfel încât S = T, atunci S și T sunt similare.

// Optimal trade-offs for pattern matching with k mismatches
// https://arxiv.org/abs/1704.01311

*/

func _() {
	// Notă: dacă s este constantă, deoarece este alocată în segmentul read-only la compilare, adresa corespunzătoare nu poate fi scrisă
	unsafeToBytes := func(s string) []byte { return *(*[]byte)(unsafe.Pointer(&s)) }
	unsafeToString := func(b []byte) string { return *(*string)(unsafe.Pointer(&b)) }

	// Returnează toate pozițiile lui t în s (permite suprapunere)
	indexAll := func(s, t []byte) []int {
		pos := suffixarray.New(s).Lookup(t, -1)
		slices.Sort(pos)
		return pos
	}

	// Hash pe Șiruri de Caractere rolling hash, Rabin–Karp algorithm
	//
	// mod și base nu trebuie să fie niciodată fixe, chiar dacă folosești double hash!
	// Vezi Anti-hash Test Generator https://heltion.github.io/anti-hash/ https://codeforces.com/blog/entry/129538
	// - Nu uita să apeși butonul reverse
	// - Pentru probleme cu palindroame bifează "ensure that two strings are the reverse of each other"
	// - https://github.com/LeetCode-Feedback/LeetCode-Feedback/issues/24862
	// Poți folosi base aleatoriu pentru a evita hack-uri
	//
	// https://en.wikipedia.org/wiki/Hash_function
	// https://en.wikipedia.org/wiki/Rolling_hash
	// https://en.wikipedia.org/wiki/Rabin%E2%80%93Karp_algorithm
	// https://oi-wiki.org/string/hash/
	// Cum să spargi overflow-ul natural (chiar și base aleatoriu poate fi spart) https://prutekoi.github.io/post/qia-zi-ran-yi-chu-ha-xi/
	// https://blog.csdn.net/weixin_45750972/article/details/107457997
	// On the mathematics behind rolling hashes and anti-hash tests https://codeforces.com/blog/entry/60442
	// Hacking a weak hash https://codeforces.com/blog/entry/113484
	// Rolling hash and 8 interesting problems https://codeforces.com/blog/entry/60445
	// Alege un număr prim potrivit https://planetmath.org/goodhashtableprimes
	// 999727999, 1070777777, 1000000007
	// Problema aniversării (Birthday problem) https://en.wikipedia.org/wiki/Birthday_problem
	// Metoda congruențială liniară (LCG) https://en.wikipedia.org/wiki/Linear_congruential_generator
	// https://rng-58.blogspot.com/2017/02/hashing-and-probability-of-collision.html
	// [RECOMANDAT] Principiile matematice ale rolling hash și anti-hash https://notes.sshwy.name/Math/Rolling-Hash-and-Hack
	// Discuție despre aplicațiile hash-ului pe șiruri https://www.luogu.com.cn/blog/Flying2018/qian-tan-zi-fu-chuan-hash
	// Despre hash-ul pe șiruri din perspectiva Hash Killer I, II, III https://www.cnblogs.com/HansBug/p/4288118.html
	// anti-hash: e mai bine să nu folosești overflow natural https://codeforces.com/blog/entry/4898
	// hash killer https://loj.ac/p/6758
	// Kapun's algorithm https://codeforces.com/blog/entry/99973
	// Comparație: alocare de coeficienți hash aleatorii pentru fiecare element + fereastră glisantă https://codeforces.com/problemset/problem/1418/G
	//
	// Implementare Python/Java/C++ vezi https://leetcode.cn/problems/construct-string-with-minimum-cost/solution/hou-zhui-shu-zu-by-endlesscheng-32h9/
	//
	// Problemă șablon https://www.luogu.com.cn/problem/P3370
	// Testare coliziuni hash https://codeforces.com/problemset/problem/514/C
	//            https://codeforces.com/problemset/problem/1200/E
	//            https://leetcode.cn/problems/count-prefix-and-suffix-pairs-ii/
	// Concatenare șiruri https://codeforces.com/problemset/problem/1800/D
	// LC3213 Construiește șir cu cost minim https://leetcode.cn/problems/construct-string-with-minimum-cost/
	// LC187 Găsește toate subșirurile repetate de lungime 10 https://leetcode.cn/problems/repeated-dna-sequences/
	// LC1044 Cel mai lung subșir duplicat (binary search + hash) https://leetcode.cn/problems/longest-duplicate-substring/
	// LC1554 Șiruri care diferă printr-un singur caracter https://leetcode.cn/problems/strings-differ-by-one-character/
	// https://codeforces.com/problemset?tags=hashing,strings
	// https://cp-algorithms.com/string/string-hashing.html#toc-tgt-7
	// Hash invers https://leetcode.cn/problems/find-substring-with-given-hash-value/solution/dao-xu-hua-dong-chuang-kou-o1-kong-jian-xpgkp/
	// todo https://ac.nowcoder.com/acm/contest/64384/D
	// Combinat cu arbore de segmente, se poate face modificare punctuală s[i]
	// - Combinare: hash(s+t) = hash(s) * base^|t| + hash(t)
	// Combinat cu arbore de segmente, se poate face actualizare pe interval
	// - [l,r] adunare interval cu 1: conform hash(s) = s[0] * base^(n-1) + s[1] * base^(n-2) + ... + s[n-2] * base + s[n-1]
	//                 Privind de la dreapta la stânga, intervalul crește cu base^(n-1-r) + ... + base^(n-1-l)
	//                 Vezi „adunare interval progresie geometrică" în segment_tree.go
	// - Înlocuire interval cu un număr: https://codeforces.com/problemset/problem/580/E 2500
	// todo Palindroame cu modificări https://atcoder.jp/contests/abc331/tasks/abc331_f
	//      Palindroame cu modificări https://ac.nowcoder.com/acm/contest/90074/E
	// todo https://www.luogu.com.cn/problem/P2757
	stringHashSingleMod := func(s string) {
		// Dacă versiunea Go a OJ-ului este mai mică de 1.20, adaugă această linie
		rand.Seed(time.Now().UnixNano())

		// Mai jos este implementat hash simplu (single mod)
		// Pentru double hash vezi mai jos

		// mod și base - aleatoriu doar unul, nu e nevoie să fie ambele aleatorii
		const mod = 1_070_777_777
		base := 9e8 - rand.Intn(1e8)

		// Hash polinomial pe șiruri (convenabil pentru calculul hash-ului subșirurilor)
		// Funcția hash hash(s) = s[0] * base^(n-1) + s[1] * base^(n-2) + ... + s[n-2] * base + s[n-1]   unde n este lungimea lui s
		powBase := make([]int, len(s)+1) // powBase[i] = base^i, folosit ca coeficient hash pentru a calcula ușor hash-ul oricărui subșir, hash concatenare șiruri etc.
		preHash := make([]int, len(s)+1) // preHash[i] = hash(s[:i]) hash prefix
		powBase[0] = 1
		for i, b := range s {
			powBase[i+1] = powBase[i] * base % mod
			preHash[i+1] = (preHash[i]*base + int(b)) % mod // Algoritmul lui Qin Jiushao pentru calculul hash polinomial
		}

		// Calculează hash-ul subșirului s[l:r], atenție interval deschis la dreapta [l,r)    0<=l<=r<=len(s)
		// Hash-ul șirului vid este 0
		// Metoda de calcul similară cu suma de prefix
		subHash := func(l, r int) int {
			return ((preHash[r]-preHash[l]*powBase[r-l])%mod + mod) % mod
		}

		// Calculează hash-ul altor șiruri (pregătite pentru potrivire cu s)
		calcHash := func(t string) (h int) {
			for _, b := range t {
				h = (h*base + int(b)) % mod
			}
			return
		}

		// Compară ordinea lexicografică a s[l1:r1] și s[l2:r2], atenție interval deschis la dreapta [l,r)
		compare := func(l1, r1, l2, r2 int) int {
			len1, len2 := r1-l1, r2-l2
			sz := min(len1, len2)
			// Binary search pe lungime pentru a găsi LCP
			lcp := sort.Search(sz, func(m int) bool {
				m++
				return subHash(l1, l1+m) != subHash(l2, l2+m)
			})
			if lcp == sz {
				// Unul este prefix al celuilalt, sau sunt complet egale
				return len1 - len2
			}
			// Compară următoarea literă după LCP
			return int(s[l1+lcp]) - int(s[l2+lcp])
		}

		// Calculează hash-ul lui s[l1:r1] + s[l2:r2], atenție interval deschis la dreapta [l,r)
		concatHash := func(l1, r1, l2, r2 int) int {
			h1 := preHash[r1] - preHash[l1]*powBase[r1-l1]
			h2 := preHash[r2] - preHash[l2]*powBase[r2-l2]
			return ((h1%mod*powBase[r2-l2]+h2)%mod + mod) % mod
		}

		_ = []any{subHash, calcHash, compare, concatHash}
	}

	// Double hash 1133ms https://leetcode.cn/problems/construct-string-with-minimum-cost/submissions/545112087/
	// Single hash  468ms https://leetcode.cn/problems/construct-string-with-minimum-cost/submissions/545112323/
	// Timp de 1-2 ori mai mare este normal (atenție ocuparea memoriei crește, cache-ul afectează și el performanța)
	stringHashDoubleMod := func(s string) {
		const mod1 = 1_070_777_777
		const mod2 = 1_000_000_007
		base1 := 9e8 - rand.Intn(1e8)
		base2 := 9e8 - rand.Intn(1e8)

		type hPair struct{ h1, h2 int }
		powBase := make([]hPair, len(s)+1)
		preHash := make([]hPair, len(s)+1)
		powBase[0] = hPair{1, 1}
		for i, b := range s {
			powBase[i+1] = hPair{powBase[i].h1 * base1 % mod1, powBase[i].h2 * base2 % mod2}
			preHash[i+1] = hPair{(preHash[i].h1*base1 + int(b)) % mod1, (preHash[i].h2*base2 + int(b)) % mod2}
		}

		// Calculează hash-ul subșirului s[l:r]
		// Hash-ul șirului vid este 0
		subHash := func(l, r int) hPair {
			h1 := ((preHash[r].h1-preHash[l].h1*powBase[r-l].h1)%mod1 + mod1) % mod1
			h2 := ((preHash[r].h2-preHash[l].h2*powBase[r-l].h2)%mod2 + mod2) % mod2
			return hPair{h1, h2}
		}

		// Calculează hash-ul altor șiruri (pregătite pentru potrivire cu s)
		calcHash := func(t string) (p hPair) {
			for _, b := range t {
				p.h1 = (p.h1*base1 + int(b)) % mod1
				p.h2 = (p.h2*base2 + int(b)) % mod2
			}
			return
		}

		// Calculează hash-ul lui s[l1:r1] + s[l2:r2]
		concatHash := func(l1, r1, l2, r2 int) hPair {
			h1 := (((preHash[r1].h1-preHash[l1].h1*powBase[r1-l1].h1)%mod1*powBase[r2-l2].h1+preHash[r2].h1-preHash[l2].h1*powBase[r2-l2].h1)%mod1 + mod1) % mod1
			h2 := (((preHash[r1].h2-preHash[l1].h2*powBase[r1-l1].h2)%mod2*powBase[r2-l2].h2+preHash[r2].h2-preHash[l2].h2*powBase[r2-l2].h2)%mod2 + mod2) % mod2
			return hPair{h1, h2}
		}

		_ = []any{subHash, calcHash, concatHash}
	}

	// todo Hash pe șiruri bidimensionale
	// https://www.luogu.com.cn/problem/solution/UVA11019
	// UVa 11019 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=22&page=show_problem&problem=1960

	//

	// KMP (Knuth–Morris–Pratt algorithm)
	// pi[i] este lungimea celei mai lungi potriviri între prefixul și sufixul propriu al lui s[:i+1]    pi[0] = 0
	// În special, pi[n-1] este lungimea celei mai lungi potriviri între prefixul și sufixul propriu al lui s
	//
	// KMP este un DFA incomplet, în timp ce AC automat este un DFA complet
	// Dacă KMP ar fi construit ca AC automat, deși ar putea elimina bucla interioară din codul de mai jos, spațiul ar trebui înmulțit cu |Σ|
	//
	// Explicația mea despre KMP pe Zhihu https://www.zhihu.com/question/21923021/answer/37475572
	// https://en.wikipedia.org/wiki/Knuth%E2%80%93Morris%E2%80%93Pratt_algorithm
	// https://oi-wiki.org/string/kmp/ todo numără apariția fiecărui prefix
	// https://cp-algorithms.com/string/prefix-function.html
	// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/KMP.java.html
	//
	// todo listă probleme https://www.luogu.com.cn/training/53971
	// Problemă șablon https://loj.ac/p/103 https://www.luogu.com.cn/problem/P3375
	//       LC28 https://leetcode.cn/problems/find-the-index-of-the-first-occurrence-in-a-string/
	//       LC1392 https://leetcode.cn/problems/longest-happy-prefix/
	//       LC3036 https://leetcode.cn/problems/number-of-subarrays-that-match-a-pattern-ii/ 
	//       LC3037 https://leetcode.cn/problems/find-pattern-in-infinite-stream-ii/
	// LC686 https://leetcode.cn/problems/repeated-string-match/
	// - a copiat de k sau k+1 ori, k=(len(b)-1)/len(a)+1
	// LC214 https://leetcode.cn/problems/shortest-palindrome/ Cel mai lung prefix palindrom
	// LC1316 https://leetcode.cn/problems/distinct-echo-substrings/
	// https://codeforces.com/problemset/problem/1137/B 1600 construcție
	// https://codeforces.com/problemset/problem/126/B 1700
	// https://codeforces.com/problemset/problem/471/D 1800
	// https://codeforces.com/problemset/problem/1269/B ~1800 realizare în O(nlogn)
	// https://codeforces.com/problemset/problem/346/B 2000 combinat cu LCS
	// https://codeforces.com/problemset/problem/494/B 2000 combinat cu counting DP
	// https://codeforces.com/problemset/problem/1200/E 2000
	// https://codeforces.com/problemset/problem/615/C 2000 număr maxim de potriviri
	// https://codeforces.com/problemset/problem/1163/D 2100 combinat cu DP
	// https://codeforces.com/problemset/problem/526/D 2200
	// https://codeforces.com/problemset/problem/954/I 2200
	// https://codeforces.com/problemset/problem/1003/F 2200
	// https://codeforces.com/problemset/problem/25/E 2200 construiește t+"#"+s
	// - Fără # vei întâlni exemple ca "cabc"+"abca", border-ul calculat fiind "cabca"
	// - LC2800 https://leetcode.cn/problems/shortest-string-that-contains-three-strings/
	// https://codeforces.com/problemset/problem/808/G 2300 combinat cu DP
	// https://codeforces.com/problemset/problem/1017/E 2400 Căutare t în șir rotații ciclice s, echivalent cu căutarea lui t în s+(s[:n-1])
	// - În special, dacă vrei să verifici dacă două șiruri sunt rotații ciclice, poți folosi reprezentarea minimă, realizând O(1) spațiu suplimentar
	// - LC2851 https://leetcode.cn/problems/string-transformation/
	// https://codeforces.com/problemset/problem/607/C 2500
	// LC1397 https://leetcode.cn/problems/find-all-good-strings/ Combinat cu digit DP
	// http://acm.hdu.edu.cn/showproblem.php?pid=2087
	// - https://oj.socoding.cn/p/1446
	// - https://github.com/tdzl2003/leetcode_live/blob/master/socoding/1446.md

	// https://www.lanqiao.cn/problems/5132/learning/?contest_id=144
	// todo https://www.luogu.com.cn/problem/P4391
	//  https://www.luogu.com.cn/problem/UVA10298
	//  https://www.luogu.com.cn/problem/P3435
	//  https://www.luogu.com.cn/problem/UVA11022
	//  https://www.luogu.com.cn/problem/P4824
	//  https://www.luogu.com.cn/problem/P7114
	//  https://www.luogu.com.cn/problem/P3426
	//  https://www.luogu.com.cn/problem/P3193
	//  https://www.luogu.com.cn/problem/P4503
	//  https://www.luogu.com.cn/problem/P3538
	//  https://www.luogu.com.cn/problem/P4036

	// Calculează funcția prefix
	// pi[i] este lungimea celei mai lungi potriviri între prefixul și sufixul propriu al lui s[:i+1]    pi[0] = 0
	// Se definește border-ul propriu maxim al lui s[:i+1] ca fiind s[:pi[i]]    Definiție completă vezi https://www.luogu.com.cn/problem/P5829
	// Notă: „propriu" înseamnă că nu este egal cu întregul șir
	kmpCalcPi := func(s string) []int {
		pi := make([]int, len(s))
		match := 0
		for i := 1; i < len(pi); i++ {
			v := s[i]
			for match > 0 && s[match] != v {
				match = pi[match-1]
			}
			if s[match] == v {
				match++
			}
			pi[i] = match
		}
		return pi
	}

	// Caută șablonul pattern în textul text, returnează toate pozițiile de potrivire reușită (indicele lui pattern[0] în text)
	kmpSearch := func(text, pattern string) (pos []int) {
		pi := kmpCalcPi(pattern)
		match := 0
		for i := range text {
			v := text[i]
			for match > 0 && pattern[match] != v {
				match = pi[match-1]
			}
			if pattern[match] == v {
				match++
			}
			if match == len(pi) {
				pos = append(pos, i-len(pi)+1)
				match = pi[match-1] // Dacă nu permitem suprapunere, setează cnt la 0
			}
		}
		return
	}

	// EXTRA: Perioadă minimă
	// Returnează perioada și numărul de cicluri
	// Dacă nu există perioadă, returnează șirul original și 1
	// https://codeforces.com/problemset/problem/182/D 1400
	// https://codeforces.com/problemset/problem/1690/F 1700
	// https://codeforces.com/problemset/problem/526/D 2200
	// https://codeforces.com/problemset/problem/825/F 2400
	// http://poj.org/problem?id=2406 https://www.luogu.com.cn/problem/UVA455
	// LC459 https://leetcode.cn/problems/repeated-substring-pattern/
	calcMinPeriod := func(s string) (string, int) {
		n := len(s)
		pi := kmpCalcPi(s)
		if m := pi[n-1]; m > 0 && n%(n-m) == 0 {
			return s[:n-m], n / (n - m)
		}
		return s, 1 // fără perioadă mai mică decât n
	}

	// Arbore fail / Arbore de nepotrivire / Arbore de border-uri
	// Părintele lui i+1 este pi[i]    Notă: i pornește de la 0
	// Proprietăți:
	// 1. Toate lungimile border-urilor lui s[:i]: toate nodurile de pe calea de la i la rădăcină
	// 2. (Consecință a lui 1) Prefixul s[:i] are un border propriu de lungime x: echivalent cu x este nod strămoș al lui i
	// 3. Cel mai lung border comun al lui s[:i] și s[:j]: s[:LCA(i,j)]
	// - Pentru cazul border-ului propriu vezi comentariul de mai jos
	// https://ac.nowcoder.com/study/live/738/3/1
	// https://www.luogu.com.cn/problem/P5829
	failTree := func(s string) {
		pi := kmpCalcPi(s)
		g := make([][]int, len(s)+1)
		for i, p := range pi {
			g[p] = append(g[p], i+1)
		}

		// Găsește cel mai lung border propriu comun al lui s[:i] și s[:j]
		// Rulează LCA pe arborele fail
		// Copiază direct LCA cu binary lifting din graph_tree.go
		// Singura modificare necesară este în getLCA când w==v, returnează pa[v][0], reprezentând border-ul propriu
		// https://www.luogu.com.cn/record/136415394
	}

	//

	// Funcția Z (KMP extins, Z-array)      exkmp
	// z[i] = LCP(s, s[i:])   Cel mai lung prefix comun dintre șir și sufixul șirului
	//
	// Ideea principală:
	// z-Box: Marginile stânga-dreapta ale ultimei potriviri brute
	// „Umbrele" z-Box sunt prefixe de aceeași lungime ale lui s, de exemplu în s=abababzabababab, umbra lui s[7:13] este s[:6], aceste două segmente sunt identice
	// Deci sufixele din z-Box sunt aceleași cu sufixele din umbră
	// Dacă i este în z-Box, atunci LCP(s, s[i:]) poate fi calculat parțial în avans (nu brut),
	// Aceasta se poate obține prin LCP(s, s[i-boxL:]) la poziția corespunzătoare în „umbră",
	// De exemplu s=abababzabababab, pentru a calcula LCP(s, s[9:]), poți privi poziția corespunzătoare în umbră LCP(s, s[2:]) = 4, obținând astfel direct că LCP(s, s[9:]) este cel puțin 4
	//
	// Video explicativ https://www.bilibili.com/video/BV1it421W7D8/
	// https://oi-wiki.org/string/z-func/
	// Vizualizare https://personal.utdallas.edu/~besp/demo/John2010/z-algorithm.htm
	// - Folosește acest exemplu: abababzabababab
	// Dacă i este în z-Box, atunci conform informațiilor z[i-boxL] și z[boxL] se poate deduce că min(z[i-boxL], boxR-i+1) este lungimea deja potrivită, fără potrivire brută
	// https://cp-algorithms.com/string/z-function.html
	// https://www.geeksforgeeks.org/z-algorithm-linear-time-pattern-searching-algorithm/
	//
	// Problemă șablon
	// https://judge.yosupo.jp/problem/zalgorithm
	// https://codeforces.com/edu/course/2/lesson/3/3/practice/contest/272263/problem/A
	// https://www.luogu.com.cn/problem/P5410
	//
	// https://www.luogu.com.cn/problem/P2375
	// https://codeforces.com/problemset/problem/2010/C2 1700
	// todo concluzie https://codeforces.com/problemset/problem/535/D 1900
	// https://codeforces.com/problemset/problem/1968/G2 2200
	// https://codeforces.com/problemset/problem/1051/E 2600 DP 
	// Perioadă minimă (permite truncare la final) https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/A
	// s și t sunt în esență aceleași, câte shift-uri https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/B
	//		adică strings.Index(s+s, t)
	// Numărul de apariții ale fiecărui prefix https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/C
	//      De exemplu z[i]=3, atunci incrementează cu 1 apariția prefixelor de lungime 1,2,3
	//		Implementare cu array de diferențe, cod https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/submission/89189534
	//		Notă: Șirul inversat dă numărul de apariții al fiecărui sufix
	// Numărul de subșiruri care sunt atât prefix cât și sufix https://codeforces.com/problemset/problem/432/D
	//		Metoda 1
	//      Calculează array-ul z și array-ul z sortat sortedZ.
	//      Fie t șirul de lungime L care este simultan prefix și sufix al lui s, atunci t trebuie să satisfacă z[n-L] == L.
	//      Dacă t apare în mijlocul lui s, atunci z[i] corespunzător lui t este cu siguranță >= L. (Prefixul sufixului este subșir.)
	//      Deci, caută binary în sortedZ primul număr >= L la indexul j, atunci numărul de apariții al lui t este n-j.
	//      Complexitate O(nlogn).
	//      https://codeforces.com/contest/432/submission/247583742
	//
	//      Metoda 2
	//      Numără apariția lui z[i], înregistrează în array-ul cnt.
	//      Calculează in-place suma de sufix a array-ului cnt, atunci cnt[L] este numărul care în metoda 1 trebuia calculat prin sortare+binary search.
	//      Complexitate O(n).
	//      https://codeforces.com/contest/432/submission/247584529
	//
	//		Alte soluții cu KMP+DP sau SA, vezi https://www.luogu.com.cn/problem/solution/CF432D
	// Cel mai lung prefix palindrom https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/D
	//		Construiește s+reverse(s)
	// Verifică dacă există i astfel încât s[i:]+reverse(s[:i]) == t https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/E
	//		Construiește t+s
	// Cel mai scurt șir care conține s și t https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/F
	// 		Construiește s+t și t+s
	// Verifică dacă un șir t este prefix+reverse(s)+suffix, unde prefix+suffix=s https://atcoder.jp/contests/abc284/tasks/abc284_f
	//      Construiește t+reverse(t) și reverse(t)+t
	calcZ := func(s string) []int {
		n := len(s)
		z := make([]int, n)
		boxL, boxR := 0, 0 // margini z-box stânga-dreapta (interval închis)
		for i := 1; i < n; i++ {
			if i <= boxR {
				z[i] = min(z[i-boxL], boxR-i+1)
			}
			for i+z[i] < n && s[z[i]] == s[i+z[i]] {
				boxL, boxR = i, i+z[i]
				z[i]++
			}
		}
		z[0] = n
		return z
	}
	// Caută toate pozițiile (primei litere) ale pattern în text
	// Truc: Lipește pattern înaintea lui text (inserează un caracter care nu apare în input), obținând șirul s,
	//      Atâta timp cât LCP(s, s[i:]) == len(pattern), înseamnă că i este o poziție de potrivire
	// Poți testa cu această problemă LC3008 https://leetcode.cn/problems/find-beautiful-indices-in-the-given-array-ii/ 2016
	zSearch := func(text, pattern string) (pos []int) {
		z := calcZ(pattern + "#" + text)
		for i, l := range z[len(pattern)+1:] {
			if l == len(pattern) {
				pos = append(pos, i)
			}
		}
		return
	}
	// Trucul din zSearch poate fi folosit și pentru a compara orice sufix text[i:] cu pattern (ordine lexicografică)
	// res[i] echivalent cu strings.Compare(text[i:], pattern)
	// https://codeforces.com/contest/1051/problem/E 2600
	zCompare := func(text, pattern string) []int {
		z := calcZ(pattern + "#" + text)
		compare := func(i int) int {
			lcp := z[len(pattern)+1+i]
			if lcp == len(pattern) { // egal
				return 0
			}
			// Compară următoarea literă după LCP
			if text[i+lcp] < pattern[lcp] {
				return -1
			}
			return 1
		}
		res := make([]int, len(text))
		for i := range res {
			res[i] = compare(i)
		}
		return res
	}

	// Algoritmul Main–Lorentz
	// https://oi-wiki.org/string/main-lorentz/
	mainLorentz := func() {
		// todo
	}
	_ = mainLorentz

	// Reprezentare Minimă - Găsește șirul cu cea mai mică ordine lexicografică dintre rotațiile ciclice ale șirului
	// Găsește poziția i, afișând de la această poziție obții șirul cu ordinea lexicografică minimă
	// https://oi-wiki.org/string/minimal-string/
	// Alte metode https://codeforces.com/blog/entry/90035
	// Complexitate: O(n)
	// Privind la cod, dacă s[i+k] < s[j+k], atunci excludem
	//
	// Problemă șablon https://www.luogu.com.cn/problem/P13270 https://www.luogu.com.cn/problem/P1368 http://poj.org/problem?id=1509 https://codeforces.com/gym/103585/problem/K
	// https://codeforces.com/problemset/problem/496/B abordare non-brută
	// Aplicație: Verifică dacă două șiruri sunt rotații ciclice
	// - Transformă ambele în reprezentare minimă, verifică dacă sunt identice
	// https://codeforces.com/problemset/problem/1017/E 2400
	// LC1163 https://leetcode.cn/problems/last-substring-in-lexicographical-order/ caz non-ciclic
	smallestRepresentation := func(s string) string {
		n := len(s)
		s += s
		// Dacă vrei să returnezi un șir diferit de original, inițializează i=1, j=2
		i := 0
		for j := 1; j < n; {
			// Comparare brută: este ordinea lexicografică de la i mai mică sau cea de la j?
			// Dacă sunt egale continuă comparația, cel mult n cicluri (dacă se face n cicluri, înseamnă că toate literele sunt identice, nu mai e nevoie de comparație)
			k := 0
			for k < n && s[i+k] == s[j+k] {
				k++
			}
			if k >= n {
				break
			}

			if s[i+k] < s[j+k] { // Schimbă în > pentru a returna ordinea lexicografică maximă
				// De exemplu de la i începe "aaab", de la j începe "aaac"
				// De la i este mai mic decât de la j, exclude j
				// În plus:
				// De la i+1 este mai mic decât de la j+1, deci de la j+1 nu poate fi răspuns, exclude
				// De la i+2 este mai mic decât de la j+2, deci de la j+2 nu poate fi răspuns, exclude
				// ...
				// De la i+k este mai mic decât de la j+k, deci de la j+k nu poate fi răspuns, exclude
				// Deci următoarea poziție „posibil răspuns" este j+k+1
				j += k + 1
			} else {
				// De la j este mai mic decât de la i, actualizează i=j
				// În plus:
				// De la j+1 este mai mic decât de la i+1, deci de la i+1 nu poate fi răspuns, exclude
				// De la j+2 este mai mic decât de la i+2, deci de la i+2 nu poate fi răspuns, exclude
				// ...
				// De la j+k este mai mic decât de la i+k, deci de la i+k nu poate fi răspuns, exclude
				// Deci sari j la i+k+1, dar aceasta poate fi mai mică decât j+1, așa că ia max cu j+1
				// În concluzie, următoarea poziție „posibil răspuns" este max(j+1,i+k+1)
				i, j = j, max(j, i+k)+1
			}
			// De fiecare dată se exclud fie k+1 poziții legate de i (cel mult n astfel de poziții), fie k+1 poziții legate de j (cel mult n astfel de poziții)
			// Deci bucla de mai sus pentru k, ∑k <= 2n, așa că numărul total de iterații al dublei bucle este O(n)
		}
		return s[i : i+n]
	}

	// Verifică Subsecvență / Lungimea celei mai lungi potriviri
	// Returnează lungimea celui mai lung prefix al lui t, astfel încât acest prefix este subsecvență a lui s
	// Vezi https://leetcode.cn/circle/discuss/0viNMK/ secțiunea [Verifică Subsecvență]
	// https://leetcode.cn/problems/is-subsequence/
	// https://leetcode.cn/problems/subsequence-with-the-minimum-score/
	// - https://leetcode.cn/problems/find-the-lexicographically-smallest-valid-sequence/
	// https://codeforces.com/problemset/problem/1989/B 1200
	// https://codeforces.com/problemset/problem/1194/C 1300
	// https://codeforces.com/problemset/problem/778/A 1700
	// https://codeforces.com/problemset/problem/223/B 1900 înregistrează fiecare literă din s la ce poziție se potrivește în t
	isSubseq := func(s, t string) int {
		if t == "" {
			return 0
		}
		cnt := 0
		for _, b := range s {
			if t[cnt] != byte(b) {
				continue
			}
			cnt++
			if cnt == len(t) {
				break
			}
		}
		return cnt
	}

	// Automat de Subsecvențe
	// Explicație https://leetcode.cn/problems/is-subsequence/solutions/2813031/jian-ji-xie-fa-pythonjavaccgojsrust-by-e-mz22/
	// Dacă domeniul de valori este mare, poți folosi hashtable/array pentru a înregistra pos apoi binary search https://www.luogu.com.cn/problem/P5826
	// LC392 https://leetcode.cn/problems/is-subsequence/
	// LC2350 Cea mai scurtă subsecvență care nu este în s https://leetcode.cn/problems/shortest-impossible-sequence-of-rolls/
	// - https://codeforces.com/problemset/problem/1845/C 1400
	// - https://codeforces.com/problemset/problem/2104/E 1700
	// https://codeforces.com/problemset/problem/91/A 1500
	// - https://www.luogu.com.cn/problem/P9572?contestId=124047
	// - [Subșir] LC686 https://leetcode.cn/problems/repeated-string-match/
	// https://codeforces.com/problemset/problem/1789/F 2700
	// - Relevant LC2350 https://leetcode.cn/problems/shortest-impossible-sequence-of-rolls/
	// https://atcoder.jp/contests/abc138/tasks/abc138_e
	subsequenceAutomaton := func(s string) {
		const base = 'a'
		n := len(s)
		// nxt[i][j] reprezintă indicele celui mai apropiat caracter j cu indice >= i
		nxt := make([][26]int, n+1)
		for j := range nxt[n] {
			nxt[n][j] = n
		}
		for i := n - 1; i >= 0; i-- {
			nxt[i] = nxt[i+1]
			nxt[i][s[i]-base] = i
		}

		// Returnează lungimea celui mai lung prefix al lui t care este subsecvență a lui s
		match := func(t string) int {
			i := -1
			for j, b := range t {
				i = nxt[i+1][b-base]
				if i == n { // Nu se găsește t[j]
					return j // i
				}
			}
			// În acest moment s[i] se potrivește cu t[-1]
			return len(t) // i
		}
		_ = match
	}

	// Scriere veche
	// nxt[i][j] reprezintă indicele celui mai apropiat caracter j cu indice > i
	subsequenceAutomaton = func(s string) {
		const base = 'a'
		// construiește nxt
		pos := [26]int{}
		for i := range pos {
			pos[i] = len(s)
		}
		nxt := make([][26]int, len(s))
		for i := len(s) - 1; i >= 0; i-- {
			nxt[i] = pos
			pos[s[i]-base] = i
		}

		// Returnează lungimea celui mai lung prefix al lui t care este subsecvență a lui s
		match := func(t string) int {
			if t == "" || s == "" {
				return 0
			}
			i, j := 0, 0
			if t[0] == s[0] {
				j = 1 // t[0] potrivire ok
			}
			for ; j < len(t); j++ {
				i = nxt[i][t[j]-base]
				if i == len(s) {
					break
				}
			}
			return j
		}
		_ = match
	}

	// Palindroame: Metoda extinderii din centru
	// Principiu vezi https://leetcode.cn/problems/palindromic-substrings/solutions/379987/hui-wen-zi-chuan-by-leetcode-solution/
	// LC647 https://leetcode.cn/problems/palindromic-substrings/
	// LC2472 https://leetcode.cn/problems/maximum-number-of-non-overlapping-palindrome-substrings/
	// https://codeforces.com/problemset/problem/557/E
	// https://ac.nowcoder.com/acm/contest/64272/D
	palindromeExpandAroundCenter := func(s string) {
		n := len(s)
		// i par reprezintă palindrom impar, extindere stânga-dreapta de la [i/2,i/2]
		// i impar reprezintă palindrom par, extindere stânga-dreapta de la [(i-1)/2,(i+1)/2]
		for i := range 2*n - 1 {
			l, r := i/2, (i+1)/2
			for l >= 0 && r < n && s[l] == s[r] {
				//
				l--
				r++
			}
		}
	}

	// Cel mai lung subșir palindrom Manacher (Algoritmul lui Manacher)
	// Video explicativ: https://www.bilibili.com/video/BV1UcyYY4EnQ/
	// https://blog.csdn.net/synapse7/article/details/18908413
	// https://www.bilibili.com/video/BV1AX4y1F79W
	// https://www.bilibili.com/video/BV1ft4y117a4
	// https://oi-wiki.org/string/manacher/
	// https://cp-algorithms.com/string/manacher.html
	// https://codeforces.com/blog/entry/12143
	// https://leetcode.cn/problems/longest-palindromic-substring/solution/zui-chang-hui-wen-zi-chuan-by-leetcode-solution/
	// https://www.zhihu.com/question/37289584
	// Vizualizare http://manacher-viz.s3-website-us-east-1.amazonaws.com
	// Despre demonstrația partiționării palindromice https://codeforces.com/blog/entry/116109 1827C - Palindrome Partition
	//
	// https://oeis.org/A002620 Număr de subșiruri palindromice impare în șir format doar din 'a': floor((n+1)^2/4)
	// https://oeis.org/A002620 Număr de subșiruri palindromice pare în șir format doar din 'a': floor(n^2/4)
	// https://oeis.org/A000217 Număr de subșiruri palindromice în șir format doar din 'a': n*(n+1)/2
	//
	// todo listă probleme https://www.luogu.com.cn/training/53971
	// Problemă șablon https://judge.yosupo.jp/problem/enumerate_palindromes
	//       https://www.luogu.com.cn/problem/P3805
	//       LC5 https://leetcode.cn/problems/longest-palindromic-substring/
	// https://atcoder.jp/contests/abc398/tasks/abc398_f
	// https://codeforces.com/problemset/problem/1326/D2 1800 după eliminarea unui subșir, partea rămasă este palindrom
	// https://codeforces.com/problemset/problem/7/D 2200
	// - https://codeforces.com/problemset/problem/835/D 1900
	// https://codeforces.com/problemset/problem/1080/E 2400
	// https://codeforces.com/problemset/problem/1827/C 2600
	// https://codeforces.com/problemset/problem/30/E 2800
	// https://codeforces.com/problemset/problem/159/D identic cu 17E    gândire: cum se face dacă alegi k
	// https://codeforces.com/problemset/problem/17/E 2900 număr de perechi de subșiruri palindromice care se intersectează
	// https://codeforces.com/problemset/problem/1081/H 3500
	// https://www.luogu.com.cn/blog/user25308/proof-cf1081h
	// https://www.luogu.com.cn/problem/P4555
	// LC1745 împarte în trei subșiruri palindromice nevide https://leetcode.cn/problems/palindrome-partitioning-iv/
	// LC2472 numărul maxim de subșiruri palindromice care nu se suprapun (lungime cel puțin k) https://leetcode.cn/problems/maximum-number-of-non-overlapping-palindrome-substrings/
	// - doar lungimile k sau k+1 trebuie considerate
	// https://www.luogu.com.cn/problem/P5018 subarbore binar simetric O(n)
	// todo https://www.luogu.com.cn/problem/P1659
	//  https://www.luogu.com.cn/problem/P3501
	//  https://www.luogu.com.cn/problem/UVA11475
	//  https://www.luogu.com.cn/problem/P6216
	//  https://www.luogu.com.cn/problem/P5446
	manacher := func(s string) {
		// Transformă s în t, astfel încât nu mai e nevoie să discutăm paritatea lui len(s), deoarece fiecare subșir palindrom din noul șir t este palindrom impar (toate au centru palindromic)
		// Relația de conversie a indicilor între s și t:
		// (si+1)*2 = ti
		// ti/2-1 = si
		// ti par (2,4,6,...) corespunde palindrom impar în s
		// ti impar (3,5,7,...) corespunde palindrom par în s
		t := append(make([]byte, 0, len(s)*2+3), '^')
		for _, c := range s {
			t = append(t, '#', byte(c))
		}
		t = append(t, '#', '$')

		// Definim raza palindromică a unui palindrom impar = (lungime+1)/2, adică lungimea șirului rămas după păstrarea centrului palindromic și eliminarea unei părți
		// halfLen[i] reprezintă raza palindromică a celui mai lung subșir palindrom cu centru t[i] în t
		// Adică intervalul închis [i-halfLen[i]+1, i+halfLen[i]-1] este un subșir palindrom în t
		halfLen := make([]int, len(t)-2)
		halfLen[1] = 1
		// boxR reprezintă marginea dreaptă+1 a subșirului palindrom cu indicele margine dreapta maxim curent (inițializat la orice număr <= 0)
		// boxM este poziția centrului acestui palindrom maxim, relația dintre ele fiind boxR = boxM + halfLen[boxM]
		boxM, boxR := 0, 0
		for i := 2; i < len(halfLen); i++ { // Pozițiile de începere și final ale buclei corespund primului și ultimului caracter din șirul original
			hl := 1 // Notă: dacă problema compară valori în sens abstract, o singură valoare poate să nu satisfacă cerințele, în acest caz inițializează hl = 0
			if i < boxR {
				// Notează poziția simetrică a lui i față de boxM: i'=boxM*2-i
				// Dacă intervalul celui mai lung subșir palindrom cu centru i' depășește intervalul palindromului cu centru boxM (adică i+halfLen[i'] >= boxR)
				// Atunci halfLen[i] trebuie inițializat mai întâi la raza palindromică cunoscută boxR-i, apoi continuă potrivirea brută
				// Altfel halfLen[i] este egal cu halfLen[i']
				hl = min(halfLen[boxM*2-i], boxR-i)
			}
			// Extindere brută
			// Complexitatea algoritmului depinde de numărul de execuții ale acestei părți
			// Deoarece după extindere boxR va fi actualizat (mutat la dreapta), și numărul de extinderi este numărul de mutări la dreapta ale boxR
			// Prin urmare complexitatea algoritmului = O(len(t)) = O(len(s))
			for t[i-hl] == t[i+hl] {
				hl++
				boxM, boxR = i, i+hl
			}
			halfLen[i] = hl
		}

		// Lungimea subșirului palindrom în t este hl*2-1
		// Deoarece numărul de '#' este întotdeauna cu 1 mai mare decât numărul de litere
		// Prin urmare lungimea subșirului palindrom corespunzător în s este hl-1
		// Această concluzie poate fi folosită în diverse coduri de mai jos

		// Verifică dacă intervalul închis [l,r] este palindrom  0<=l<=r<len(s)
		// Conform relației de conversie a indicilor, subșirul s[l:r+1] are indicele centrului palindromic în t: l+r+2
		// https://codeforces.com/problemset/problem/1326/D2
		// https://codeforces.com/problemset/problem/7/D
		// - https://codeforces.com/problemset/problem/835/D
		// LC3327 https://leetcode.cn/problems/check-if-dfs-strings-are-palindromes/
		isPal := func(l, r int) bool { return halfLen[l+r+2] > r-l+1 } // halfLen[l+r+2]-1 >= r-l+1

		// odd=true:  Lungimea celui mai lung subșir palindrom impar cu centru s[i]
		// odd=false: Lungimea celui mai lung subșir palindrom par cu centru s[i] și s[i+1]
		// Conform relației de conversie a indicilor, obținem indicele centrului palindromic corespunzător în t
		midLen := func(i int, odd bool) int {
			if odd {
				return halfLen[i*2+2] - 1
			}
			return halfLen[i*2+3] - 1
		}

		// Calculează lungimea celui mai lung subșir palindrom și indicii primei litere în s pentru TOATE cele mai lungi subșiruri palindromice
		{
			maxLen, starts := 0, []int{}
			for i := 2; i < len(halfLen); i++ {
				if hl := halfLen[i]; hl-1 > maxLen {
					// Deoarece prima și ultima literă a subșirului palindrom în t sunt cu siguranță '#', conform relației de conversie a indicilor, intervalul subșirului palindrom corespunzător în s este:
					// [(i-hl)/2, (i+hl)/2-2]
					maxLen, starts = hl-1, []int{(i - hl) / 2}
				} else if hl-1 == maxLen {
					starts = append(starts, (i-hl)/2)
				}
			}
		}

		// Calculează numărul de subșiruri palindromice în s
		// Răspunsul este ∑(halfLen[i]/2), împărțirea la 2 pentru că în setul de subșiruri palindromice corespunzătoare fiecărui halfLen[i], jumătate au ambele capete '#' și nu trebuie contorizate
		// LC647 https://leetcode.cn/problems/palindromic-substrings/
		{
			totPal := 0
			for _, hl := range halfLen {
				totPal += hl / 2
			}
		}

		// Calculează două array-uri, unde
		// startLen[i] reprezintă lungimea celui mai lung subșir palindrom cu prima literă s[i]
		// endLen[i]   reprezintă lungimea celui mai lung subșir palindrom cu ultima literă s[i]
		// [Echipa Națională] Cel mai lung dublu palindrom https://www.luogu.com.cn/problem/P4555
		// LC1960 Produsul maxim al lungimilor a două subșiruri palindromice https://leetcode.cn/problems/maximum-product-of-the-length-of-two-palindromic-substrings/
		// LC214 https://leetcode.cn/problems/shortest-palindrome/
		{
			startLen := make([]int, len(s))
			endLen := make([]int, len(s))
			for i := 2; i < len(halfLen); i++ {
				hl := halfLen[i]
				left, right := (i-hl)/2, (i+hl)/2-2 // Vezi comentariul de mai sus despre calculul maxPL
				startLen[left] = max(startLen[left], hl-1)
				endLen[right] = max(endLen[right], hl-1)
			}
			for i := 1; i < len(startLen); i++ {
				startLen[i] = max(startLen[i], startLen[i-1]-2) // startLen[i] poate fi de asemenea rezultatul scurtării unui palindrom mai lung, ia maximul celor două, facilitând și propagarea
			}
			for i := len(endLen) - 2; i >= 0; i-- {
				endLen[i] = max(endLen[i], endLen[i+1]-2) // Similar cu mai sus
			}
		}

		// Punctul stâng al celui mai scurt subșir palindrom cu capătul drept s[i]
		// Combinat cu stiva monotonă
		// Centrul palindromic crește continuu
		// https://codeforces.com/contest/1827/problem/C
		{

		}

		// Folosind array de diferențe, se poate preprocesa numărul de subșiruri palindromice care se termină în i, calculând astfel numărul de subșiruri palindromice din toate prefixele lui s
		// https://codeforces.com/problemset/problem/159/D
		// https://codeforces.com/problemset/problem/17/E Dacă direct e greu, inversează și devine CF159D
		{
			n := len(s)
			diff := make([]int, n+1)
			for i, hl := range halfLen {
				// Mapează indicele din t la indicele din s
				l, r := (i-hl)/2, (i+hl)/2-2
				if r < l { // Acest centru palindromic nu are palindrom
					continue
				}
				mid := (l + r + 1) / 2 // Dacă este palindrom par, mid este în dreapta centrului
				diff[mid]++
				diff[r+1]--
			}
			cntEnd := diff[:n]
			for i := 1; i < n; i++ {
				cntEnd[i] += cntEnd[i-1]
			}

			// EXTRA 1: Calculează din nou suma de prefix, obținând numărul de subșiruri palindromice cu capătul drept <= i (numărul de subșiruri palindromice din toate prefixele lui s)
			for i := 1; i < n; i++ {
				cntEnd[i] += cntEnd[i-1]
			}

			// EXTRA 2: Numărul de perechi de subșiruri palindromice care nu se intersectează
			sum := make([]int, n+1)
			for i, c := range cntEnd { // bazat pe EXTRA 1
				sum[i+1] = sum[i] + c
			}
			palPairs := 0
			for i, hl := range halfLen {
				l, r := (i-hl)/2, (i+hl)/2-2
				if r < l { // acest centru palindromic nu are palindrom
					continue
				}
				palPairs += sum[(l+r)/2] - sum[max(l-1, 0)]
			}
		}

		// Folosind array de diferențe, se poate preprocesa numărul de subșiruri palindromice care încep cu i, și astfel calcula numărul de subșiruri palindromice din toate sufixele lui s
		{
			n := len(s)
			diff := make([]int, n+1)
			for i, hl := range halfLen {
				// Mapează indicele din t la indicele din s
				l, r := (i-hl)/2, (i+hl)/2-2
				if r < l {
					continue
				}
				mid := (l + r) / 2 // dacă este palindrom par, mid este în stânga centrului
				diff[l]++
				diff[mid+1]--
			}
			cntBegin := diff[:n]
			for i := 1; i < n; i++ {
				cntBegin[i] += cntBegin[i-1]
			}

			// EXTRA: calculează din nou suma de sufix, obținând numărul de subșiruri palindromice cu capătul stâng >= i (numărul de subșiruri palindromice din toate sufixele lui s)
			for i := n - 2; i >= 0; i++ {
				cntBegin[i] += cntBegin[i+1]
			}
		}

		// todo număr de subșiruri palindromice în interval arbitrar

		_ = []interface{}{isPal, midLen}
	}

	// Doar palindroame impare
	// LC1960 https://leetcode.cn/problems/maximum-product-of-the-length-of-two-palindromic-substrings/
	// https://codeforces.com/problemset/problem/30/E 2800
	manacherOdd := func(s string) {
		// Atenție: nu are santinele de la capete
		n := len(s)
		// halfLen[i] reprezintă raza palindromică a celui mai lung subșir palindrom impar cu centru s[i]
		// adică intervalul închis [i-halfLen[i]+1, i+halfLen[i]-1] este un subșir palindrom impar, cu lungimea halfLen[i]*2-1
		halfLen := make([]int, n)
		// boxR reprezintă marginea dreaptă+1 a subșirului palindrom impar cu indicele margine dreapta maxim curent (inițializat la orice număr <= 0)
		// boxM este poziția centrului acestui palindrom impar maxim, relația dintre ele fiind boxR = boxM + halfLen[boxM]
		boxM, boxR := 0, 0
		for i := range halfLen {
			hl := 1
			if i < boxR {
				hl = min(halfLen[boxM*2-i], boxR-i)
			}
			for i >= hl && i+hl < n && s[i-hl] == s[i+hl] {
				hl++
				boxM, boxR = i, i+hl
			}
			halfLen[i] = hl
		}
	}

	// Doar palindroame pare
	// https://codeforces.com/problemset/problem/1827/C 2600 stivă monotonă
	manacherEven := func(s string) {
		// Atenție: nu are santinele de la capete
		n := len(s)
		// halfLen[i] reprezintă raza palindromică a celui mai lung subșir palindrom par cu centru s[i],s[i+1]
		// adică intervalul închis [i-halfLen[i]+1, i+halfLen[i]] este un subșir palindrom par, cu lungimea halfLen[i]*2
		halfLen := make([]int, n-1)
		// boxR reprezintă indicele margine dreapta al subșirului palindrom par cu indicele margine dreapta maxim curent (inițializat la orice număr <= 0)
		// boxM este poziția centrului (stânga) acestui palindrom par maxim, relația dintre ele fiind boxR = boxM + halfLen[boxM]
		boxM, boxR := 0, 0
		for i := range halfLen {
			hl := 0
			if i < boxR {
				hl = min(halfLen[boxM*2-i], boxR-i)
			}
			for i >= hl && i+hl+1 < n && s[i-hl] == s[i+hl+1] {
				hl++
				boxM, boxR = i, i+hl
			}
			halfLen[i] = hl
			// în acest moment se pot procesa palindroamele cu capătul drept în i+1
		}
	}

	/* Suffix Array (Array de Sufixe)
	https://riteme.site/blog/2016-6-19/sais.html (Include comparație eficiență SA-IS și DC3)
	https://zork.net/~st/jottings/sais.html
	https://zhuanlan.zhihu.com/p/338547483
	Notă: Go1.13 începe să folosească algoritmul SA-IS

	Vizualizare https://visualgo.net/zh/suffixarray

	Separatori comuni #(35) $(36) _(95) |(124)

	Explicație+exemple+probleme https://oi-wiki.org/string/sa/
	todo Probleme recomandate https://www.luogu.com.cn/blog/luckyblock/post-bi-ji-hou-zhui-shuo-zu
	Curs pe CF https://codeforces.com/edu/course/2
	CF tag https://codeforces.com/problemset?order=BY_RATING_ASC&tags=string+suffix+structures

	Rezumat probleme: (Referință parțială "Suffix Array - Instrument puternic pentru procesarea șirurilor", PDF vezi https://github.com/EndlessCheng/cp-pdf)
	Un singur șir
		Problemă șablon
			https://www.luogu.com.cn/problem/P3809
			https://atcoder.jp/contests/abc362/tasks/abc362_g numărare subșiruri, atenție la t duplicat
			https://judge.yosupo.jp/problem/suffixarray
			https://loj.ac/p/111
		Cel mai lung subșir repetitiv care se suprapune
			LC1044 https://leetcode.cn/problems/longest-duplicate-substring/
			LC1062 https://leetcode.cn/problems/longest-repeating-substring/
			Echivalent cu găsirea max(height), implementare vezi longestDupSubstring mai jos
		Cel mai lung subșir repetitiv care nu se suprapune
			https://atcoder.jp/contests/abc141/tasks/abc141_e
			- http://poj.org/problem?id=1743
			Vezi "Algoritmi și Implementare" p.223 și https://oi-wiki.org/string/sa/#dacă-un-șir-apare-cel-puțin-de-două-ori-fără-suprapunere-în-text
			Tehnici importante: Grupare după height, procesează pozițiile sufixelor din grup conform sa
		Cel mai lung subșir repetitiv care se suprapune și apare de cel puțin k ori
			https://www.luogu.com.cn/problem/P2852
			- http://poj.org/problem?id=3261
			Binary search răspuns, grupare după height, verifică dacă numărul de elemente din grup >= k
		Numărul de subșiruri diferite în esență
			LC1698 https://leetcode.cn/problems/number-of-distinct-substrings-in-a-string/
			https://www.luogu.com.cn/problem/P2408
			https://www.luogu.com.cn/problem/SP694
			https://judge.yosupo.jp/problem/number_of_substrings
			https://atcoder.jp/contests/practice2/tasks/practice2_i
			https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/A
			Enumerează fiecare sufix, calculează numărul total de prefixe, scade duplicatele adică height[i]
			Deci numărul este n*(n+1)/2-sum{height[i]} https://oi-wiki.org/string/sa/#_13
			Idee similară LC2261 Subarray cu maxim K elemente divizibile https://leetcode.cn/problems/k-divisible-elements-subarrays/solution/by-freeyourmind-2m6j/
		Suma lungimilor subșirurilor diferite
			https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/H
			Idee similară cu mai sus, adică n*(n+1)*(n+2)/6-sum{height[i]*(height[i]+1)/2}
		Numărul de subșiruri diferite cu restricții
			https://codeforces.com/problemset/problem/271/D
			Această problemă poate enumera fiecare sufix, sare height[i] caractere, apoi binary search pe suma de prefix
		Subșir repetitiv continuu cu cele mai multe repetiții
			https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/F
			- http://poj.org/problem?id=3693 (date slabe)
			Ideea principală este să enumeri lungimea apoi calculezi LCP(i,i+l), apoi vezi dacă mai poate repeta odată, cod specific vezi main/edu/2/suffixarray/step5/f/main.go
		Cel mai lung subșir repetitiv continuu care se repetă de două ori
			LC1316 https://leetcode.cn/problems/distinct-echo-substrings/
			Soluție https://leetcode.cn/problems/distinct-echo-substrings/solution/geng-kuai-de-onlog2n-jie-fa-hou-zhui-shu-8wby/
		Probleme de statistici pe subșiruri
			Folosește stivă monotonă pentru a calcula aria dreptunghiului + folosește stivă monotonă pentru a sări peste cele deja contorizate
			https://codeforces.com/problemset/problem/123/D 2300 Notă: această problemă este recomandată în "Provocări"
			- https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/D în esență este identic cu CF123D
			https://codeforces.com/problemset/problem/802/I 2300 cu modificări minore
			https://codeforces.com/problemset/problem/316/G3 2400
			https://codeforces.com/problemset/problem/653/F 2600
			todo https://www.luogu.com.cn/problem/P2178
			 https://www.luogu.com.cn/problem/P3804
			 AHOI13 Diferența https://www.luogu.com.cn/problem/P4248
			 - Suma LCP-urilor oricăror două sufixe
			 Pentru toate i, găsește ∑j=1..n LCP(i,j) https://atcoder.jp/contests/abc213/tasks/abc213_f
			 https://atcoder.jp/contests/abc213/tasks/abc213_f
		Extragere caractere de la începutul/sfârșitul șirului pentru a minimiza ordinea lexicografică todo
			https://oi-wiki.org/string/sa/#_10
		Al k-lea cel mai mic subșir todo
			https://www.luogu.com.cn/problem/P3975 subșiruri identice din poziții diferite considerate ca unul singur/mai multe
			https://codeforces.com/problemset/problem/128/B 2100
			https://atcoder.jp/contests/arc097/tasks/arc097_a
		A k-a literă în toate subșirurile sortate și concatenate todo
			https://qoj.ac/problem/4631 indicele literei a k-a în șirul original
			https://www.codechef.com/problems/ALG1705 subșiruri deduplicate, apoi concatenate
			https://codeforces.com/gym/103409/problem/J subșiruri deduplicate apoi concatenate, sortate mai întâi după lungime, apoi lexicografic
	Două șiruri
		Cel mai lung subșir comun LC718 https://leetcode.cn/problems/maximum-length-of-repeated-subarray/
	               LC3135 https://leetcode.cn/problems/equalize-strings-by-adding-or-removing-characters-at-ends/
	               SPOJ LCS https://www.luogu.com.cn/problem/SP1811
	               https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/B
	               http://poj.org/problem?id=2774
			Concatenează cele două șiruri cu '#', parcurge height[1:] dacă sa[i]<len(s1) != (sa[i-1]<len(s1)) actualizează maxLen
		Numărul de subșiruri comune cu lungime >= k http://poj.org/problem?id=3415
			Stivă monotonă
		Cel mai scurt subșir comun unic https://codeforces.com/contest/427/problem/D
			Unicitatea poate fi determinată prin mărimea lui height[i] față de valorile adiacente
		Subșir palindrom comun http://judge.u-aizu.ac.jp/onlinejudge/description.jsp?id=2292
			todo
		Comparații ale tuturor șirurilor ciclice https://atcoder.jp/contests/abc272/tasks/abc272_f https://atcoder.jp/contests/abc272/submissions/35520643
			Construiește s+s+"#"+t+t+"|"
		todo http://poj.org/problem?id=3729
		Altele
			https://codeforces.com/problemset/problem/822/E 2400
	Mai multe șiruri
		Cel mai lung subșir comun la mai multe șiruri SPOJ LCS2 https://www.luogu.com.cn/problem/SP1812 https://loj.ac/p/171
	        LC1923 https://leetcode.cn/problems/longest-common-subpath/ http://poj.org/problem?id=3450
			Concatenare, binary search răspuns, grupare după height, verifică dacă numărul de șiruri diferite corespunzătoare elementelor din grup este egal cu numărul de șiruri
		Cel mai lung subșir în cel puțin k șiruri http://poj.org/problem?id=3294
			Concatenare, binary search răspuns, grupare după height, verifică dacă numărul de șiruri diferite corespunzătoare elementelor din grup >= k
		Cel mai lung subșir care apare de cel puțin două ori fără suprapunere în fiecare șir https://www.luogu.com.cn/problem/SP220
			Concatenare, binary search răspuns, grupare după height, verifică dacă elementele din grup apar de cel puțin două ori în fiecare șir și diferența max-min din sa >= valoarea binary search (pentru a determina suprapunerea)
		Cel mai lung subșir care apare sau apare inversat în fiecare șir http://poj.org/problem?id=1226
			Concatenare șir inversat s[i]+="#"+reverse(s), concatenare toate șirurile, binary search răspuns, grupare după height, verifică dacă elementele din grup apar în fiecare șir sau în inversul acestuia
		Abordare suffix array pentru acSearch (https://www.luogu.com.cn/problem/P3796)
			Concatenare toate șirurile (pattern+text, separate cu #), pentru fiecare pattern p găsește intervalul stânga-dreapta, satisface height[i] >= len(p) în acel interval, poate fi calculat cu ST+binary search sau binary search pe segment tree, apoi contorizează sufixele care aparțin textului din interval
		Cel mai scurt subșir cu ordinea lexicografică minimă care nu apare în alte șiruri https://leetcode.cn/problems/shortest-uncommon-substring-in-an-array/
	Probleme inverse
		Conform sa deduce câte șiruri pot genera acel sa https://codeforces.com/problemset/problem/1526/E 2400
	todo De organizat http://poj.org/problem?id=3581
	 https://www.luogu.com.cn/problem/P5546
	 https://www.luogu.com.cn/problem/P2048
	 https://www.luogu.com.cn/problem/P4248
	 https://www.luogu.com.cn/problem/P4341
	 https://www.luogu.com.cn/problem/P6095
	 https://www.luogu.com.cn/problem/P4070
	*/
	suffixArray := func(s string) {
		// Array de sufixe sa (ordine sufixe)
		// sa[i] reprezintă poziția în s a celui de-al i-lea șir (prima sa literă) în ordinea lexicografică a sufixelor
		// În special, sufixul s[sa[0]:] are ordinea lexicografică minimă, sufixul s[sa[n-1]:] are ordinea lexicografică maximă
		type _tp struct {
			_  []byte
			sa []int32
		}
		sa := (*_tp)(unsafe.Pointer(suffixarray.New([]byte(s)))).sa // Atenție numele parametrului este s, dacă se schimbă, trebuie modificat și mai jos

		// Alte scrieri
		// sa := *(*[]int32)(unsafe.Pointer(reflect.ValueOf(suffixarray.New([]byte(s))).Elem().FieldByName("sa").Field(0).UnsafeAddr()))
		// sa := *(*[]int)(unsafe.Pointer(reflect.ValueOf(suffixarray.New([]byte(s))).Elem().FieldByName("sa").UnsafeAddr())) // versiune veche

		// Calculează array-ul de ranguri ale sufixelor
		// Sufixul s[i:] este al rank[i]-lea în ordinea lexicografică a sufixelor
		// În special, rank[0] este rangul lui s în ordinea lexicografică a sufixelor, rank[n-1] este rangul lui s[n-1:] în ordinea lexicografică
		// Echivalent cu funcția inversă a lui sa, adică rank[sa[i]] = i
		rank := make([]int, len(sa))
		for i, p := range sa {
			rank[p] = i
		}

		// Calculează array-ul de înălțimi (numit și array LCP)
		// height[0] = 0 (santinelă)
		// height[i] = LCP(s[sa[i]:], s[sa[i-1]:])   (i > 0)
		// Obține înălțimea la poziția lui s[i]: height[rank[i]]
		// Datorită proprietăților array-ului height, poate fi combinat cu binary search/stivă monotonă/coadă monotonă
		// Vezi https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/D
		// 	  https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/E
		//    https://codeforces.com/problemset/problem/873/F
		height := make([]int, len(sa)) // Notă: se poate defini și height[n]=0 ca santinelă
		h := 0
		// Calculează LCP(s, s[sa[rank[0]-1]:]) (notat LCP0)
		// Calculează LCP(s[1:], s[sa[rank[1]-1]:]) (notat LCP1)
		// Calculează LCP(s[2:], s[sa[rank[2]-1]:])
		// ...
		// Calculează LCP(s[n-1:], s[sa[rank[n-1]-1]:])
		// De la LCP0 la LCP1, eliminăm doar două caractere: s[0] și s[sa[rank[0]-1]]
		// Deci LCP1 >= LCP0 - 1
		// Astfel putem accelera calculul LCP (similar cu fereastra glisantă)
		// Notă: de fapt calculăm doar n-1 perechi LCP, pentru că sărim cazul rank[i] = 0
		for i, rk := range rank {
			if h > 0 {
				h--
			}
			if rk > 0 {
				for j := int(sa[rk-1]); i+h < len(s) && j+h < len(s) && s[i+h] == s[j+h]; h++ {
				}
			}
			height[rk] = h
		}

		st := newSparseTable(height, func(a int, b int) int { return min(a, b) })
		// Returnează LCP(s[i:], s[j:]), adică cel mai lung prefix comun al celor două sufixe
		// Notă: dacă se permite offline se poate folosi Trie+Tarjan pentru a obține complexitate liniară
		// https://codeforces.com/problemset/problem/822/E
		lcp := func(i, j int) int {
			if i == j {
				return len(sa) - i
			}
			// Mapează s[i:] și s[j:] prin array-ul rank la indici din height
			ri, rj := rank[i], rank[j]
			if ri > rj {
				ri, rj = rj, ri
			}
			// ri+1 pentru că definiția height este între sa[i] și sa[i-1]
			// rj+1 pentru că query este interval deschis la dreapta
			return st.query(ri+1, rj+1)
		}

		// EXTRA: compară două subșiruri, returnează strings.Compare(s[l1:r1], s[l2:r2]), atenție interval deschis la dreapta
		// https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/C
		// https://codeforces.com/problemset/problem/611/D
		// LC1977 https://leetcode.cn/problems/number-of-ways-to-separate-numbers/
		// https://leetcode.cn/problems/lexicographically-smallest-string-after-reverse/
		compareSubstring := func(l1, r1, l2, r2 int) int {
			len1, len2 := r1-l1, r2-l2
			l := lcp(l1, l2)
			if l >= min(len1, len2) {
				// Unul este prefix al celuilalt subșir, sau sunt complet egale
				return len1 - len2
			}
			// În acest moment cele două subșiruri cu siguranță nu sunt egale
			return rank[l1] - rank[l2] // se poate scrie și int(s[l1+l]) - int(s[l2+l])
		}

		// EXTRA: cel mai lung subșir duplicat cu suprapunere permisă
		// LC1044 https://leetcode.cn/problems/longest-duplicate-substring/
		longestDupSubstring := func() string {
			maxP, maxH := 0, 0
			for i, h := range height {
				if h > maxH {
					maxP, maxH = i, h
				}
			}
			return s[sa[maxP] : int(sa[maxP])+maxH]
		}

		// EXTRA: calculează suma de prefix conform ordinii lexicografice a sufixelor
		// vals[i] reprezintă o proprietate a lui s[i]
		vals := make([]int, len(sa))
		prefixSum := make([]int, len(sa)+1)
		for i, p := range sa {
			prefixSum[i+1] = prefixSum[i] + vals[p]
		}

		// EXTRA: găsește toate șirurile din array care sunt subșir al unui alt șir
		// Mai întâi concatenează șirurile, apoi verifică conform height dacă există potriviri înainte/după
		// NOTĂ: codul de mai jos demonstrează un truc de „marcare căruia element din array original aparține s[i]": când i>0&&s[i]=='#' incrementează cnt++, restul s[i] va indica cu cnt indicele din array-ul original
		// LC1408 https://leetcode.cn/problems/string-matching-in-an-array/ „problemă ușoară rezolvată complicat"
		findAllSubstring := func(a []string) (ans []string) {
			s := "#" + strings.Join(a, "#")
			n := len(s)
			lens := make([]int, n) // lens[i] > 0 înseamnă că s[i] este prima literă a unui șir din array-ul original, și lens[i] este lungimea acelui șir
			cnt := 0
			for i := 1; i < n; i++ {
				if s[i-1] == '#' {
					lens[i] = len(a[cnt])
					cnt++
				}
			}
			// calculează sa & height ...
			for i, p := range sa {
				if l := lens[p]; l > 0 {
					if height[i] >= l || i+1 < n && height[i+1] >= l {
						ans = append(ans, s[p:int(p)+l])
					}
				}
			}
			return
		}

		// debug
		for i, h := range height {
			suffix := s[sa[i]:]
			if h == 0 {
				println(" ", suffix)
			} else {
				println(h, suffix)
			}
		}

		// Notă: pentru optimizare extremă
		// Identic cu sa.Lookup([]byte(t), -1)
		// Dar sa.Lookup copiază slice-ul sa, codul de mai jos evită copierea
		// ！Nu modifica valoarea returnată
		lookUp := func(t string) []int32 {
			// Găsește primul sufix >= t din secvența de sufixe
			i := sort.Search(len(sa), func(i int) bool { return strings.Compare(s[sa[i]:], t) >= 0 })
			// Găsește primul sufix din secvența de sufixe al cărui prefix nu conține t
			j := i + sort.Search(len(sa)-i, func(j int) bool { return !strings.HasPrefix(s[sa[j+i]:], t) })
			return sa[i:j]
		}

		_ = []any{compareSubstring, longestDupSubstring, findAllSubstring, lookUp}
	}

	// Dacă input-ul este []int32, fiecare element se descompune în 4 bytes pentru a satisface condițiile bibliotecii
	// Dacă există numere negative și trebuie păstrată ordonarea, se poate scădea math.MinInt32 din toate pentru a converti în uint32
	suffixArrayInt := func(a []int32) []int32 {
		n := len(a)
		_s := make([]byte, 0, n*4)
		for _, v := range a {
			_s = append(_s, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
		}
		_sa := *(*[]int32)(unsafe.Pointer(reflect.ValueOf(suffixarray.New(_s)).Elem().FieldByName("sa").Field(0).UnsafeAddr()))
		sa := make([]int32, 0, n)
		for _, p := range _sa {
			if p&3 == 0 { // _sa[i] care este multiplu de 4 corespunde cu sa[i] din array-ul a
				sa = append(sa, p>>2)
			}
		}
		return sa
	}

	// Altă scriere, obține _s în O(1)
	// Atenție: datorită ordinii little-endian, _s obținut aici diferă de cel de mai sus, deci poate fi folosit doar când problema nu depinde de ordine
	suffixArrayInt = func(a []int32) []int32 {
		_sh := (*reflect.SliceHeader)(unsafe.Pointer(&a))
		_sh.Len *= 4
		_sh.Cap *= 4
		_s := *(*[]byte)(unsafe.Pointer(_sh))
		_sa := *(*[]int32)(unsafe.Pointer(reflect.ValueOf(suffixarray.New(_s)).Elem().FieldByName("sa").Field(0).UnsafeAddr()))
		sa := make([]int32, 0, len(a))
		for _, p := range _sa {
			if p&3 == 0 { // _sa[i] care este multiplu de 4 corespunde cu sa[i] din array-ul a
				sa = append(sa, p>>2)
			}
		}
		return sa
	}

	// Notă: aceasta este implementarea din "Provocări", complexitate O(nlog^2(n))
	// Idee similară https://codeforces.com/problemset/problem/1654/F 2800
	suffixArrayInt2 := func(a []int) []int {
		n := len(a)
		sa := make([]int, n+1)
		rank := make([]int, n+1)
		k := 0
		compareSA := func(i, j int) bool {
			if rank[i] != rank[j] {
				return rank[i] < rank[j]
			}
			ri, rj := -1, -1
			if i+k <= n {
				ri = rank[i+k]
			}
			if j+k <= n {
				rj = rank[j+k]
			}
			return ri < rj
		}
		for i := 0; i <= n; i++ {
			sa[i] = i
			rank[i] = -1
			if i < n {
				rank[i] = a[i]
			}
		}
		for k = 1; k <= n; k *= 2 {
			sort.Slice(sa, func(i, j int) bool { return compareSA(sa[i], sa[j]) })
			tmp := make([]int, n+1)
			tmp[sa[0]] = 0
			for i := 1; i <= n; i++ {
				tmp[sa[i]] = tmp[sa[i-1]]
				if compareSA(sa[i-1], sa[i]) {
					tmp[sa[i]]++
				}
			}
			rank = tmp
		}
		sa = sa[1:]
		return sa
	}

	// O(n^2) calculare LCP — dacă nu vrei să folosești suffix array
	// Vezi lista de probleme cu șiruri https://leetcode.cn/circle/discuss/SJFwQI/
	// https://codeforces.com/problemset/problem/1948/D 1700 există și o abordare mai simplă
	// https://codeforces.com/problemset/problem/2045/H 2200
	// https://codeforces.com/problemset/problem/1562/E 2500 LIS
	lcpArray := func(s string) {
		n := len(s)
		lcp := make([][]int, n+1)
		for i := range lcp {
			lcp[i] = make([]int, n+1)
		}
		for i := n - 1; i >= 0; i-- {
			for j := n - 1; j >= 0; j-- { // sau j >= i, sau j > i
				if s[i] == s[j] {
					lcp[i][j] = lcp[i+1][j+1] + 1
				}
			}
		}

		// O(1) calculare strings.Compare(s[l1:r1], s[l2:r2])
		// Dacă bucla interioară de mai sus este j >= 0, atunci aceste două subșiruri nu au cerințe de poziție stânga-dreapta
		compare := func(l1, r1, l2, r2 int) int {
			len1, len2 := r1-l1, r2-l2
			l := lcp[l1][l2]
			if l >= min(len1, len2) {
				if len1 == len2 { // egal
					return 0
				}
				if len1 < len2 { // <    s[l1:r1] este prefix al s[l2:r2]
					return -1
				}
				return 1 // >    s[l2:r2] este prefix al s[l1:r1]
			}
			if s[l1+l] < s[l2+l] { // <
				return -1
			}
			return 1 // >
		}

		// versiune simplificată a lui compare
		less := func(l1, r1, l2, r2 int) bool {
			len1, len2 := r1-l1, r2-l2
			l := lcp[l1][l2]
			if l >= min(len1, len2) {
				return len1 < len2
			}
			return s[l1+l] < s[l2+l]
		}

		// Verifică dacă s[l1:r1] este prefix al s[l2:r2]
		isPrefix := func(l1, r1, l2, r2 int) bool {
			len1, len2 := r1-l1, r2-l2
			return len1 <= len2 && lcp[l1][l2] >= len1
		}

		_ = []any{compare, less, isPrefix}
	}

	_ = []any{
		unsafeToBytes, unsafeToString,
		indexAll,
		stringHashSingleMod, stringHashDoubleMod,
		kmpCalcPi, kmpSearch, calcMinPeriod, failTree,
		calcZ, zSearch, zCompare, // Funcția Z
		smallestRepresentation,
		isSubseq, subsequenceAutomaton, // Automat de subsecvențe
		palindromeExpandAroundCenter, manacher, manacherOdd, manacherEven, // Metoda extinderii din centru, Manacher
		suffixArray, suffixArrayInt, suffixArrayInt2, // Suffix Array
		lcpArray,
	}
}

// Automat AC vezi trie.go
// Suffix Automaton vezi sam.go
