package copypasta

import (
	"slices"
	"sort"
)

/* Stivă Monotonă (Monotone Stack)

Explicație video
https://www.bilibili.com/video/BV1VN411J7S7/

Exemplu: Returnează pozițiile elementelor strict mai mari decât fiecare element, pe ambele părți (dacă nu există, -1 sau n)

Cum să înțelegem:
Imaginați-vă array-ul ca o șir de vârfuri muntoase. Stând pe vârful a[i] și privind spre vârfurile mai înalte de a[i] de pe ambele părți, nu poți vedea munții mai mici din spatele munților înalți, poți vedea doar vârfurile din ce în ce mai înalte.
În plus, dacă un vârf nu poate fi văzut, atunci în parcurgerile ulterioare nu va mai fi niciodată vizibil.
De exemplu, la parcurgerea de la dreapta la stânga, munții care nu pot fi văzuți acum în dreapta nu vor putea fi văzuți nici continuând spre stânga. (Atenție, privim doar vârfurile mai înalte decât a[i])
Aceasta ne inspiră să introducem o stivă monotonă cu baza mare și vârful mic (departe mare, aproape mic). La introducere, scoatem continuu elementul din vârful stivei până când vârful devine mai mare decât elementul curent. Elementele scoase sunt ascunse de a[i] și nu vor putea fi niciodată văzute.

【Ilustrație Stivă Monotonă】Două metode, două imagini pentru înțelegere rapidă
https://leetcode.cn/problems/next-greater-node-in-linked-list/solution/tu-jie-dan-diao-zhan-liang-chong-fang-fa-v9ab/

【Listă de Probleme】Stivă Monotonă (Aria dreptunghiului/Metoda contribuției/Ordine lexicografică minimă)
https://leetcode.cn/circle/discuss/9oZFK9/

Truc: Introducem în prealabil un element de frontieră la baza stivei, astfel încât să garantăm că stiva nu va fi niciodată goală în timpul iterației, simplificând logica
Câteva conversii:
    Dacă valoarea maximă a intervalului [l,r] este egală cu a[r], atunci l trebuie să fie > left[r]
    Dacă valoarea maximă a intervalului [l,r] este egală cu a[l], atunci r trebuie să fie < right[l]
    Această concluzie poate fi folosită pentru a gândi la probleme cu două variabile

https://oi-wiki.org/ds/monotonous-stack/
https://cp-algorithms.com/data_structures/stack_queue_modification.html

- [3113. 边界元素是最大值的子数组数目](https://leetcode.cn/problems/find-the-number-of-subarrays-where-boundary-elements-are-maximum/)
    - 相似题目 [2421. 好路径的数目](https://leetcode.cn/problems/number-of-good-paths/)
- [1944. 队列中可以看到的人数](https://leetcode.cn/problems/number-of-visible-people-in-a-queue/)
    - 中间的人可以和 i j 身高相等 https://www.luogu.com.cn/problem/P1823
    - 环形数组 https://codeforces.com/problemset/problem/5/E 2400
- [2454. Următorul Element Mai Mare IV](https://leetcode.cn/problems/next-greater-element-iv/) Stivă Monotonă Dublă
    - https://atcoder.jp/contests/abc140/tasks/abc140_e
    - https://codeforces.com/problemset/problem/1736/C2 2400 用的是队列，但思路是一样的
    - https://codeforces.com/problemset/problem/1827/B2 2400 Range Sorting
https://codeforces.com/problemset/problem/2171/F 1600 Dată permutarea p, construiește un arbore astfel încât fiecare muchie să satisfacă pos[capăt_mic] < pos[capăt_mare]
https://codeforces.com/problemset/problem/631/C 1700
https://codeforces.com/problemset/problem/280/B 1800 Conversie
https://codeforces.com/problemset/problem/1691/D 1800 max >= sumă
https://codeforces.com/problemset/problem/1919/D 2100 Concluzie
https://codeforces.com/problemset/problem/1117/G 2500 Suma Maximă a Subarray-ului
https://codeforces.com/problemset/problem/1827/C 2600 Manacher DP
https://codeforces.com/problemset/problem/2064/F 2600
https://codeforces.com/problemset/problem/1422/E 2700
https://atcoder.jp/contests/arc189/tasks/arc189_d 2006=CF2228
https://atcoder.jp/contests/agc029/tasks/agc029_c 2103=CF2302
https://www.luogu.com.cn/problem/P7167 Exponențiere Binară
https://www.luogu.com.cn/problem/P9290
https://ac.nowcoder.com/acm/contest/116002/F

Stivă Monotonă cu Căutare Binară
LC2940 https://leetcode.cn/problems/find-building-where-alice-and-bob-can-meet/ Mai multe metode posibile
LC2736 https://leetcode.cn/problems/maximum-sum-queries/
https://codeforces.com/problemset/problem/91/B 1500
https://codeforces.com/problemset/problem/2009/G2 2200
https://atcoder.jp/contests/abc379/tasks/abc379_f 1659=CF1966 Există și soluție online

Ordine Lexicografică Minimă
- [402. Elimină K Cifre](https://leetcode.cn/problems/remove-k-digits/) ~1800
   - Variantă: Nu permite eliminarea automată a zerourilor de la început https://codeforces.com/problemset/problem/1765/N 1500
https://codeforces.com/problemset/problem/1076/A 1200 Poate șterge doar unul
https://codeforces.com/problemset/problem/1730/C 1200
https://codeforces.com/problemset/problem/1905/C 1400
https://codeforces.com/problemset/problem/2046/B 1600
https://codeforces.com/problemset/problem/1870/D 1800
https://codeforces.com/problemset/problem/2001/D 1900
https://atcoder.jp/contests/arc134/tasks/arc134_d Secvență dublă

Metoda Contribuției (Calcularea sumei ... pentru toate subarray-urile)
- [907. Suma Valorilor Minime ale Subarray-urilor](https://leetcode.cn/problems/sum-of-subarray-minimums/)
   - https://atcoder.jp/contests/agc057/tasks/agc057_b
- [2104. Suma Intervalelor Subarray-urilor (Valoare Maximă - Valoare Minimă)](https://leetcode.cn/problems/sum-of-subarray-ranges/)
   - https://codeforces.com/contest/817/problem/D 1900
- [1856. Valoarea Maximă a Produsului Minim al Subarray-ului](https://leetcode.cn/problems/maximum-subarray-min-product/)
   - https://atcoder.jp/contests/abc311/tasks/abc311_g Enumerare limite superioare și inferioare
https://codeforces.com/problemset/problem/1750/E 2400 Suma totală a numărului minim de operații pentru ca toate substring-urile de paranteze să devină echilibrate
https://codeforces.com/problemset/problem/1827/B2 2400 Range Sorting Stivă Monotonă Dublă
https://codeforces.com/problemset/problem/1730/E 2700 Valoarea Maximă este multiplu al Valorii Minime
https://atcoder.jp/contests/abc140/tasks/abc140_e Suma celui de-al doilea cel mai mare număr din subarray
Pentru mai multe subiecte despre "Contribuție", vezi common.go

Optimizare DP cu Stivă Monotonă
- [2866. Turnuri Frumoase II](https://leetcode.cn/problems/beautiful-towers-ii/)
    - https://codeforces.com/problemset/problem/1313/C2 1900
https://codeforces.com/problemset/problem/1483/C 2100 Combinație cu Arbore de Intervale sau menținere ingenioasă a valorii extreme în stiva monotonă
https://codeforces.com/problemset/problem/1913/D 2100
- 原题 https://tlx.toki.id/problems/ksn-2021/2A
https://codeforces.com/problemset/problem/1407/D 2200
https://codeforces.com/problemset/problem/5/E 2400

Altele
LC42 Colectare Apă de Ploaie https://leetcode.cn/problems/trapping-rain-water/
Comentariu: Problema apei de ploaie are trei soluții diferite (descompunere prefix-sufix, doi pointeri convergenti și stivă monotonă)
     Dintre acestea, doi pointeri convergenti este o optimizare de spațiu a descompunerii prefix-sufix, explicație video la https://www.bilibili.com/video/BV1Qg411q7ia/
     Explicație video pentru stiva monotonă la https://www.bilibili.com/video/BV1VN411J7S7/
     În esență sunt două strategii de calcul: 1. Acumulare verticală: presupunem că fiecare index are o găleată cu apă
                       2. Acumulare orizontală: vezi metoda cu stivă monotonă (căutare element mai mare anterior, umplere gropi în procesul căutării)
LC2735 https://leetcode.cn/problems/collecting-chocolates/solutions/2305119/xian-xing-zuo-fa-by-heltion-ypdx/
Array de sufixe + suma soluțiilor pentru dreptunghiuri diferite https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/D
Reconstituire right complet din right parțial; reconstituire a din right https://codeforces.com/problemset/problem/1158/C 2100
Combinație cu bitOpTrickCnt (vezi bits.go) https://codeforces.com/problemset/problem/875/D 2200
https://www.luogu.com.cn/problem/P5788
https://www.luogu.com.cn/problem/P2866 http://poj.org/problem?id=3250
NEERC05，UVa 1619 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=825&page=show_problem&problem=4494
*/
func monotoneStack(a []int) (ans int) {
	// Analizăm minime locale
	// Dacă există elemente identice, trebuie să schimbăm simbolul într-o parte a buclei în mai mic sau egal

	// Căutăm cea mai apropiată poziție left[i] strict mai mică decât a[i] în stânga, astfel a[i] este elementul minim (unul dintre) din intervalul [left[i]+1,i]
	// Dacă schimbăm în mai mic sau egal în stânga, atunci a[i] devine elementul minim unic din intervalul [left[i]+1,i]
	// Când nu există, left[i] = -1
	// Deși am scris o buclă dublă, din perspectiva fiecărui element, acesta va intra și ieși din stivă cel mult o dată în bucla dublă, deci complexitatea timpului pentru întreaga buclă dublă este O(n)
	left := make([]int, len(a))
	st := []int{-1} // Santinelă la baza stivei, astfel putem atribui direct left[i] = -1 când stiva este goală
	for i, v := range a {
		for len(st) > 1 && a[st[len(st)-1]] >= v {
			st = st[:len(st)-1]
		}
		// Scoatem continuu elementele >= v, astfel după buclă vârful stivei este < v
		left[i] = st[len(st)-1]
		st = append(st, i)
	}

	// Căutăm cea mai apropiată poziție right[i] strict mai mică decât a[i] în dreapta, astfel a[i] este elementul minim (unul dintre) din intervalul [i,right[i]-1]
	// Dacă schimbăm în mai mic sau egal în dreapta, atunci a[i] devine elementul minim unic din intervalul [i,right[i]-1]
	// Când nu există, right[i] = n
	right := make([]int, len(a))
	st = []int{len(a)} // Santinelă la baza stivei, astfel putem atribui direct right[i] = len(a) când stiva este goală
	for i, v := range slices.Backward(a) {
		for len(st) > 1 && a[st[len(st)-1]] >= v {
			st = st[:len(st)-1]
		}
		// Scoatem continuu elementele >= v, astfel după buclă vârful stivei este < v
		right[i] = st[len(st)-1]
		st = append(st, i)
	}

	{
		// TIPS: Dacă o parte este definită ca mai mic sau egal, putem calcula left și right într-o singură parcurgere
		leftL := make([]int, len(a))   // a[leftL[i]] < a[i]
		rightLE := make([]int, len(a)) // a[rightLE[i]] <= a[i]
		st := []int{-1}
		for i, v := range a {
			for len(st) > 1 && v <= a[st[len(st)-1]] {
				rightLE[st[len(st)-1]] = i
				st = st[:len(st)-1]
			}
			// După buclă, vârful stivei este cel mai apropiat element < v din stânga
			leftL[i] = st[len(st)-1]
			st = append(st, i)
		}
		for _, i := range st[1:] { // În alte limbaje, inițializarea se face la crearea array-ului right
			rightLE[i] = len(rightLE)
		}
	}

	{
		// Colecție: strict mai mic decât a[i] pe ambele părți, și strict mai mare decât a[i] pe ambele părți
		leftL := make([]int, len(a))
		leftG := make([]int, len(a))
		st := []int{-1}
		st2 := []int{-1}
		for i, v := range a {
			for len(st) > 1 && a[st[len(st)-1]] >= v {
				st = st[:len(st)-1]
			}
			leftL[i] = st[len(st)-1]
			st = append(st, i)

			for len(st2) > 1 && a[st2[len(st2)-1]] <= v {
				st2 = st2[:len(st2)-1]
			}
			leftG[i] = st2[len(st2)-1]
			st2 = append(st2, i)
		}

		rightL := make([]int, len(a))
		rightG := make([]int, len(a))
		st = []int{len(a)}
		st2 = []int{len(a)}
		for i, v := range slices.Backward(a) {
			for len(st) > 1 && a[st[len(st)-1]] >= v {
				st = st[:len(st)-1]
			}
			rightL[i] = st[len(st)-1]
			st = append(st, i)

			for len(st2) > 1 && a[st2[len(st2)-1]] <= v {
				st2 = st2[:len(st2)-1]
			}
			rightG[i] = st2[len(st2)-1]
			st2 = append(st2, i)
		}
	}

	// EXTRA: Calcularea contribuției (atenție la evitarea numerelor negative când luăm modulul)
	// Nu este nevoie de preprocesarea de mai sus, doar o singură parcurgere, vezi https://leetcode.cn/problems/sum-of-subarray-minimums/solution/gong-xian-fa-dan-diao-zhan-san-chong-shi-gxa5/
	for i, v := range a {
		l, r := left[i], right[i] // (l,r) deschis pe ambele părți
		cnt := (i - l) * (r - i)
		ans += v * cnt // Există cnt subarray-uri având v ca valoare extremă
	}

	{
		n := len(a)
		// Metodă fără stivă!
		// left[i] este poziția celui mai apropiat element strict mai mic decât a[i] din stânga (când nu există, este -1)
		left := make([]int, n)
		for i, v := range a {
			j := i - 1
			for j >= 0 && a[j] >= v { // Simboluri inversate
				j = left[j]
			}
			left[i] = j
		}

		// right[i] este poziția celui mai apropiat element mai mic sau egal cu a[i] din dreapta (când nu există, este n)
		right := make([]int, n)
		for i := n - 1; i >= 0; i-- {
			v := a[i]
			j := i + 1
			for j < n && a[j] > v { // Simboluri inversate
				j = right[j]
			}
			right[i] = j
		}

		{
			// Pot fi combinate!
			left := make([]int, n)
			right := make([]int, n)
			for i := range right {
				right[i] = n
			}
			for i, v := range a {
				j := i - 1
				for j >= 0 && a[j] >= v {
					right[j] = i
					j = left[j]
				}
				left[i] = j
			}
			// TODO: Care right[i]=n pot fi găsite ca în stiva monotonă?
		}
	}

	// EXTRA: Găsirea valorii maxime a minimelor pentru toate subintervalele de lungime i
	// https://codeforces.com/problemset/problem/547/B 
	// LC1950 https://leetcode.cn/problems/maximum-of-minimum-values-in-all-subarrays/（会员题）
	{
		ans := make([]int, len(a)+1)
		for i := range ans {
			ans[i] = -2e9
		}
		for i, v := range a {
			sz := right[i] - left[i] - 1
			ans[sz] = max(ans[sz], v)
		}
		for i := len(a) - 1; i > 0; i-- {
			ans[i] = max(ans[i], ans[i+1])
		}
		// ans[1:]
	}

	return
}

// Găsirea indexului celui de-al doilea element mai mare din dreapta (nu următorul element mai mare al următorului element mai mare)
// Dacă nu există, rezultatul este n
// Explicație https://leetcode.cn/problems/next-greater-element-iv/solutions/1935877/by-endlesscheng-q6t5/
// LC2454 https://leetcode.cn/problems/next-greater-element-iv/ 2175
// https://atcoder.jp/contests/abc140/tasks/abc140_e
// https://codeforces.com/problemset/problem/1736/C2 2400 Folosește coadă, dar ideea este aceeași
func next2Greater(a []int) ([]int, []int) {
	n := len(a)
	right := make([]int, n) // Următorul element mai mare (poate fi omis)
	for i := range right {
		right[i] = n
	}
	right2 := make([]int, n)
	for i := range right2 {
		right2[i] = n
	}
	var s, t []int // Stivă Monotonă Dublă
	for i, x := range a {
		for len(t) > 0 && a[t[len(t)-1]] < x {
			right2[t[len(t)-1]] = i // Al doilea următorul element mai mare al vârfului stivei t este a[i]
			t = t[:len(t)-1]
		}
		j := len(s) - 1
		for j >= 0 && a[s[j]] < x {
			right[s[j]] = i // Următorul element mai mare al vârfului stivei s este a[i]
			j--
		}
		t = append(t, s[j+1:]...) // Adaugă întregul segment scos din s la t
		s = append(s[:j+1], i)
	}
	return right, right2
}

// Notă: Dacă inputul este o permutare 1~n, găsirea pozițiilor mai mari/mai mici de ambele părți are o metodă mai simplă
// Gândind cu listă dublu înlănțuită (implementarea codului folosește array):
// - Convertim perm într-o listă dublu înlănțuită, parcurgem perm[i] **în ordine crescătoare** după valoarea elementului, astfel elementele de pe ambele părți ale perm[i] sunt cele mai mari decât perm[i]
// - După calcularea perm[i], ștergem perm[i] din listă
// Pentru a evita verificarea limitelor de indice, deși perm primit are indecși de la 0, îl considerăm de la 1 (când nu există, reprezentat ca 0 sau n+1)
// https://codeforces.com/contest/1156/problem/E
// https://atcoder.jp/contests/abc140/tasks/abc140_e
// https://leetcode.cn/problems/minimum-time-to-activate-string/
// https://leetcode.cn/problems/minimum-pair-removal-to-sort-array-ii/
func permLR(perm []int) ([]int, []int) {
	// Notă: Metoda simplă este să folosim un set ordonat pentru a menține "indicii rămași neeliminați" sau union-find (se aplică în mai multe scenarii)
	n := len(perm)
	pos := make([]int, n+1)
	left := make([]int, n+2)
	right := make([]int, n+1)
	for i := 1; i <= n; i++ {
		pos[perm[i-1]] = i
		left[i], right[i] = i-1, i+1
	}
	right[0] = 1
	left[n+1] = n // Santinelă
	del := func(i int) {
		// Notă: nu putem accesa left și right ale elementelor eliminate, în acest scenariu folosiți union-find sau set ordonat
		l, r := left[i], right[i]
		right[l] = r
		left[r] = l
	}

	// Parcurgerea în ordine crescătoare găsește pozițiile mai mari de ambele părți
	// Parcurgerea în ordine descrescătoare găsește pozițiile mai mici de ambele părți
	for v := 1; v <= n; v++ {
		i := pos[v]
		l, r := left[i], right[i]
		// do ...
		_, _ = l, r

		del(i) // Șterge v din listă
	}
	return left, right
}

// Subsecvența fără caractere duplicate cu ordinea lexicografică minimă, care conține toate caracterele din șirul original
// LC316 https://leetcode.cn/problems/remove-duplicate-letters/
//       https://atcoder.jp/contests/abc299/tasks/abc299_g
// EXTRA: 重复个数不超过 limit https://leetcode.cn/contest/tianchi2022/problems/ev2bru/
// https://codeforces.com/problemset/problem/1886/C 1600
// https://codeforces.com/problemset/problem/2001/D 1900
func removeDuplicateLetters(s string) string {
	left := ['z' + 1]int{}
	for _, c := range s {
		left[c]++
	}
	st := []rune{}
	inSt := ['z' + 1]bool{}
	for _, c := range s {
		left[c]--
		if inSt[c] {
			continue
		}
		for len(st) > 0 && c < st[len(st)-1] && left[st[len(st)-1]] > 0 {
			top := st[len(st)-1]
			st = st[:len(st)-1]
			inSt[top] = false // top > c, și mai există top în continuare, poate fi adăugat din nou mai târziu
		}
		st = append(st, c)
		inSt[c] = true
	}
	return string(st)
}

// Găsește cel mai lung subarray al lui a cu suma elementelor mai mare decât lowerSum
// Returnează capetele stânga-dreapta (interval închis) ale oricărui subarray care îndeplinește cerința
// Dacă nu există, returnează [-1,-1]
// Explicație: https://leetcode.cn/problems/longest-well-performing-interval/solution/liang-chong-zuo-fa-liang-zhang-tu-miao-d-hysl/
// LC962 https://leetcode.cn/problems/maximum-width-ramp/
// LC1124 https://leetcode.cn/problems/longest-well-performing-interval/
// Oarecum legat https://codeforces.com/problemset/problem/1788/E
func longestSubarrayWithLowerSum(a []int, lowerSum int) (int, int) {
	n := len(a)
	sum := make([]int, n+1)
	st := []int{0}
	for j, v := range a {
		j++
		sum[j] = sum[j-1] + v
		if sum[j] < sum[st[len(st)-1]] {
			st = append(st, j)
		}
	}

	l, r := -1, 0
	for i := n; i > 0; i-- {
		for len(st) > 0 && sum[i]-sum[st[len(st)-1]] > lowerSum {
			j := st[len(st)-1]
			st = st[:len(st)-1]
			if l < 0 || i-j < r-l {
				l, r = j, i
			}
		}
	}
	r-- // Interval închis

	return l, r
}

// Valori extreme pe interval static (fără tabel ST)
// https://ac.nowcoder.com/acm/contest/86034/F
func rangeMaxWithSt(a []int, queries []struct{ l, r int }) []int {
	// Interogări offline
	type pair struct{ left, qid int }
	qs := make([][]pair, len(a))
	for i, q := range queries {
		l, r := q.l, q.r // Indicii l și r încep de la 0
		qs[r] = append(qs[r], pair{l, i})
	}

	ans := make([]int, len(queries))
	maxSt := []int{} // Stivă monotonă, menține maximul
	minSt := []int{} // Stivă monotonă, menține minimul
	for right, v := range a {
		for len(maxSt) > 0 && v >= a[maxSt[len(maxSt)-1]] {
			maxSt = maxSt[:len(maxSt)-1]
		}
		maxSt = append(maxSt, right)

		for len(minSt) > 0 && v <= a[minSt[len(minSt)-1]] {
			minSt = minSt[:len(minSt)-1]
		}
		minSt = append(minSt, right)

		for _, p := range qs[right] {
			ans[p.qid] = a[maxSt[sort.SearchInts(maxSt, p.left)]] // Calculează maximul pe interval
			//ans[p.qid] = a[minSt[sort.SearchInts(minSt, p.left)]] // Calculează minimul pe interval
		}
	}
	return ans
}
