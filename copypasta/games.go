package copypasta

import . "fmt"

/* Teoria Jocurilor - Game Theory

Vezi și "DP de Jocuri" în dp.go

https://en.wikipedia.org/wiki/Game_theory
Definim starea câștigătoare ca starea în care jucătorul care începe câștigă sigur, starea pierzătoare ca starea în care jucătorul care începe pierde sigur
Teorema 1: O stare fără stări succesoare este o stare pierzătoare
Teorema 2: O stare este câștigătoare dacă și numai dacă există cel puțin o stare pierzătoare ca succesor
Teorema 3: O stare este pierzătoare dacă și numai dacă toate starile sale succesoare sunt câștigătoare
Pentru Teorema 1, dacă jocul nu poate continua, atunci jucătorul pierde
Pentru Teorema 2, dacă starea are cel puțin un succesor pierzător, atunci jucătorul poate opera către acea stare pierzătoare;
          În acest caz, adversarul este în stare pierzătoare - adversarul va pierde cu siguranță, iar jucătorul va câștiga
Pentru Teorema 3, dacă nu există un succesor pierzător, atunci indiferent ce face, jucătorul poate opera doar către o stare câștigătoare;
          În acest caz, adversarul este în stare câștigătoare - adversarul va câștiga cu siguranță, iar jucătorul pierde
Recomandat https://blog.csdn.net/acm_cxlove/article/details/7854530
https://oi-wiki.org/math/game-theory/
Note de Studiu pentru Teoria Jocurilor https://www.luogu.com.cn/blog/368107/notes-of-Game-Theory
todo Rezumat Jocuri cu Pietre https://www.luogu.com.cn/blog/Wolfycz/qian-tan-suan-fa-bo-yi-lun-zong-ling-kai-shi-di-bo-yi-lun-post
 Joc cu Scări https://codeforces.com/blog/entry/44651
 Joc cu Ciocolată https://en.wikipedia.org/wiki/Chomp

mex = minimum excluded (cel mai mic număr exclus)
https://en.wikipedia.org/wiki/Mex_(mathematics)

https://atcoder.jp/contests/dp/tasks/dp_k
https://codeforces.com/problemset/problem/197/A 1600 Introducere
https://codeforces.com/problemset/problem/1033/C 1600 Problemă Template pentru Cele Trei Teoreme
https://codeforces.com/problemset/problem/1194/D 1700 Joc 1-2-K     Soluția mea https://www.acwing.com/file_system/file/content/whole/index/content/3179098/
https://codeforces.com/problemset/problem/78/C 2000 Discuție pe Cazuri
https://codeforces.com/problemset/problem/936/B 2100 O problemă bună de joc pe graf orientat
https://codeforces.com/problemset/problem/812/E 2300 Joc cu Scări
https://codeforces.com/problemset/problem/995/D 2500
https://codeforces.com/problemset/problem/1312/F 2500
todo https://codeforces.com/problemset/problem/138/D (Notă: aceasta este problema recomandată în Provocări)
todo poj 2484 2348 1704 2311 | 1082 2068 3688 1740 2975 3537 2315
Lista de Probleme https://blog.csdn.net/ACM_cxlove/article/details/7854526
https://www.luogu.com.cn/problem/P5363 Joc cu Scări - Mutare Monede
https://www.luogu.com.cn/problem/P2252 Joc Wythoff
https://ac.nowcoder.com/acm/contest/11166/A Filtrează stările câștigătoare prin stările pierzătoare
https://atcoder.jp/contests/dp/tasks/dp_l Problemă Luare de la Capete
- LC486 https://leetcode.cn/problems/predict-the-winner/
- LC877 https://leetcode.cn/problems/stone-game/
LC2868 https://leetcode.cn/problems/the-wording-game/
Pentru jocuri pe grafuri ciclice, se poate deduce din stările finale (stări determinate) https://leetcode.cn/problems/cat-and-mouse-ii/solution/mao-he-lao-shu-ii-bu-xu-yao-xian-zhi-bu-d2yxn/

Interactiv + Teoria Jocurilor
https://codeforces.com/problemset/problem/1934/D2 2400
todo https://codeforces.com/problemset/problem/1903/E

Echilibru Nash
https://codeforces.com/problemset/problem/98/E 2700

*/
func _() {
	{
		// Tabelă de Bază
		p, q := 3, 4

		// Dacă regulile celor doi jucători sunt identice, se poate elimina who
		// Exemplu https://www.lanqiao.cn/problems/8051/learning/?contest_id=146
		const mx int = 100
		memo := make([][2]int8, mx+1) // Număr negativ înseamnă pierdere; număr pozitiv înseamnă victorie
		var f func(int, uint8) int8
		f = func(i int, who uint8) (res int8) { // 0 înseamnă jucătorul care începe; 1 înseamnă al doilea jucător
			// Situație fără operații posibile
			if i == 0 {
				return -1
			}
			if who == 0 {
				// Verifică limita
				if i <= p {
					return 1
				}
			} else {
				// Verifică limita
				if i <= q {
					return 1
				}
			}

			dv := &memo[i][who]
			if *dv != 0 {
				return *dv
			}
			defer func() { *dv = res }()

			// Verifică dacă se poate tranziționa la o stare pierzătoare
			if who == 0 {
				for j := 1; j <= p; j++ {
					if f(i-j, who^1) < 0 {
						return 1
					}
				}
			} else {
				for j := 1; j <= q; j++ {
					if f(i-j, who^1) < 0 {
						return 1
					}
				}
			}
			return -1
		}
		for i := 1; i <= mx; i++ {
			res := f(i, 0)
			if res > 0 {
				Println(i)
			}
		}
	}

	{
		// CF 1194D Tabelă
		// Problemă de bază pentru cele trei teoreme de mai sus
		const mx = 1000
		const k = 4
		win := [mx]bool{}
		win[1] = true
		win[2] = true
		for i := 3; i < k; i++ {
			win[i] = !win[i-1] || !win[i-2]
		}
		win[k] = true
		for i := k + 1; i < mx; i++ {
			win[i] = !win[i-1] || !win[i-2] || !win[i-k]
		}
		for i := 0; i < mx; i++ {
			Println(i, win[i])
		}
	}

	// Joc Nim: Dacă suma XOR nu este zero, atunci primul jucător câștigă sigur
	// Deoarece primul jucător poate construi o situație cu suma XOR 0 (reducând o grămadă a[i] la a[i]^xorSum), apoi poate imita adversarul.
	// Mai specific, fie p bitul cel mai semnificativ al xorSum, găsește un număr a[i] care are bitul p setat la 1 (un astfel de număr trebuie să existe, altfel bitul p al xorSum ar fi 0),
	// atunci a[i]^xorSum este cu siguranță mai mic decât a[i], deci operația de reducere există.
	// De ce se poate imita adversarul? Pentru că indiferent cum operează adversarul, va obține o situație cu suma XOR diferită de 0, putem folosi aceeași metodă pentru a construi o situație cu suma XOR 0.
	// https://blog.csdn.net/weixin_44023181/article/details/85619512
	// Problemă Template https://www.luogu.com.cn/problem/P2197
	// https://codeforces.com/problemset/problem/15/C 2000
	// https://codeforces.com/problemset/problem/662/A 2400
	// https://atcoder.jp/contests/abc368/tasks/abc368_f
	// LC1908 https://leetcode.cn/problems/game-of-nim/
	nim := func(a []int) (firstWin bool) {
		sum := 0
		for _, v := range a {
			sum ^= v
		}
		return sum > 0
	}

	// Funcția SG - Teorema Sprague-Grundy
	// O situație într-un joc pe graf orientat este câștigătoare <=> valoarea funcției SG a nodului corespunzător > 0
	// O situație într-un joc pe graf orientat este pierzătoare <=> valoarea funcției SG a nodului corespunzător = 0
	// mex = minimum excluded (cel mai mic număr exclus) https://en.wikipedia.org/wiki/Mex_(mathematics)
	// Material recomandat: Competitive Programmer's Handbook Cap.25
	// https://oi-wiki.org/math/game-theory/#sg
	// https://en.wikipedia.org/wiki/Sprague%E2%80%93Grundy_theorem
	// https://cp-algorithms.com/game_theory/sprague-grundy-nim.html
	// todo https://zhuanlan.zhihu.com/p/257013159
	// todo Lucrare recomandată "Prezentare Generală a Jocurilor Combinatoriale - Discuție despre Extensii și Variante ale Jocurilor SG"
	// todo Anti-SG
	//
	// Referință: "Materiale Echipă de Antrenament ACMICPC Universitatea Fuzhou" 9.4
	// Valori SG pentru condiții comune de restricție:
	// Maxim m piese: SG(n) = n%(m+1)
	// Doar număr impar de piese: SG(n) = n%2
	// Doar puteri de 2^i piese: SG(n) = n%3
	// Doar puteri p^i piese (p prim impar): SG(n) = n%2
	//
	// - [2005. Joc de Eliminare Subarbori în Arbore Fibonacci](https://leetcode.cn/problems/subtree-removal-game-with-fibonacci-tree/) (problemă cu abonament)
	// Joc de Partiție Întregi https://codeforces.com/problemset/problem/87/C
	// Variante Joc Luare Pietre
	// - https://codeforces.com/problemset/problem/850/C
	// - https://codeforces.com/problemset/problem/1823/E
	// todo https://www.luogu.com.cn/problem/P2148
	//  https://atcoder.jp/contests/arc151/tasks/arc151_c

	// Joc Tăiere Hârtie
	// https://www.acwing.com/problem/content/description/221/ http://poj.org/problem?id=2311
	// Cerință: n >= 2, m >= 2
	cutPaperGame := func(n, m int) bool {
		_sg := make([][]int, n+5) // 简单地 +5，保证下面设置初始局面时不会越界
		for i := range _sg {
			_sg[i] = make([]int, m+5)
			for j := range _sg[i] {
				_sg[i][j] = -1
			}
		}
		var sg func(int, int) int
		sg = func(x, y int) (mex int) {
			ptr := &_sg[x][y]
			if *ptr != -1 {
				return *ptr
			}
			defer func() { *ptr = mex }()
			has := map[int]bool{} // Dacă se poate determina limita superioară a mex, se poate folosi array de bool
			for i := 2; i <= x-i; i++ {
				has[sg(i, y)^sg(x-i, y)] = true
			}
			for i := 2; i <= y-i; i++ {
				has[sg(x, i)^sg(x, y-i)] = true
			}
			for ; has[mex]; mex++ {
			}
			return
		}

		// Setează unele situații inițiale pierzătoare
		_sg[2][2] = 0
		_sg[2][3] = 0
		_sg[3][2] = 0
		// Calculează valoarea funcției SG pentru jocul pe graf orientat
		return sg(n, m) > 0
	}

	_ = []interface{}{nim, cutPaperGame}
}
