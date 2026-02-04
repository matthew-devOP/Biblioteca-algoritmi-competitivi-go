package copypasta

import (
	. "fmt"
	"io"
	"math"
	"slices"
)

// 3B1B Esența algebrei liniare https://www.bilibili.com/video/BV1ys411472E

/* Matrice
https://zh.wikipedia.org/wiki/%E6%96%90%E6%B3%A2%E9%82%A3%E5%A5%91%E6%95%B0%E5%88%97#%E7%B7%9A%E6%80%A7%E4%BB%A3%E6%95%B8%E8%A7%A3%E6%B3%95
https://zhuanlan.zhihu.com/p/56444434
https://codeforces.com/blog/entry/80195 Matrix Exponentiation video + training contest
Introducere în aplicarea înmulțirii de matrice în competiții algoritmice https://zhuanlan.zhihu.com/p/631804105
Matricele F2 pot fi inversabile, iar matricele 01 cu operații de AND sau OR par a fi neapărat neinversabile, matricea inversă are uneori scenarii de aplicare
Pe lângă înmulțirea directă de matrice, adunarea de matrice este uneori utilă, uneori putem exprima sumele prin matrice în bloc sau matrice inversă ca exponențiere de matrice
https://atcoder.jp/contests/abc299/tasks/abc299_h
Această problemă de comutare a luminilor implică și matricea inversă F2 (sau eliminare Gaussiană) https://github.com/tdzl2003/leetcode_live/blob/master/poj/1222_1753_3279.md
Matricele F2 int64 la int64 hash (inversabilitatea înseamnă mapare unu-la-unu, înseamnă fără coliziuni) https://github.com/tdzl2003/leetcode_live/blob/master/other/int64_hash.md

Advanced Matrix Multiplication Optimization on Modern Multi-Core Processors
https://salykova.github.io/gemm-cpu

Algoritm pentru matrice tridiagonală (algoritmul Thomas) https://en.wikipedia.org/wiki/Tridiagonal_matrix_algorithm
https://codeforces.com/contest/24/problem/D

Introducere în relația dintre matricea inversă Vandermonde și interpolarea Lagrange, precum și principiul IDFT în transformata Fourier rapidă (FFT) https://www.cnblogs.com/gzy-cjoier/p/9741950.html

Optimizarea DP cu exponențiere rapidă de matrice
Explicație video: https://www.bilibili.com/video/BV1hn1MYhEtC/?t=21m27s
Explicație text: https://leetcode.cn/problems/student-attendance-record-ii/solutions/2885136/jiao-ni-yi-bu-bu-si-kao-dpcong-ji-yi-hua-a8kj/

Filtrând după matrices & dp & 1900+ poți găsi cu probabilitate mare probleme de DP optimizat cu exponențiere rapidă de matrice (unele probleme folosesc arbori de segmente pentru a menține matrice etc.)
https://codeforces.com/problemset?order=BY_SOLVED_DESC&tags=dp%2Cmatrices%2C1900-
https://codeforces.com/problemset/problem/450/B 1300 se poate și prin găsirea unui tipar
https://codeforces.com/problemset/problem/166/E 1500
https://codeforces.com/problemset/problem/222/E 1900
https://codeforces.com/problemset/problem/691/E 1900
https://codeforces.com/problemset/problem/621/E 2000
https://codeforces.com/problemset/problem/821/E 2100 segmentare
https://codeforces.com/problemset/problem/954/F 2100 grilă 3xM cu obstacole, găsește numărul de moduri de a merge de la stânga rândului doi la dreapta rândului doi, fiecare pas poate merge la dreapta/dreapta-sus/dreapta-jos
https://codeforces.com/problemset/problem/1117/D 2100 f(n) = f(n-1) + f(n-m)
https://codeforces.com/problemset/problem/514/E 2200 termen constant
https://codeforces.com/problemset/problem/1970/E3 2200
https://codeforces.com/problemset/problem/1182/E 2300 focalizare pe exponent
https://codeforces.com/problemset/problem/107/D 2400
https://codeforces.com/problemset/problem/226/C 2400 https://www.luogu.com.cn/problem/P1306
https://codeforces.com/problemset/problem/593/E 2400 segmentare
https://codeforces.com/problemset/problem/93/D 2500 suma primelor n termeni
https://codeforces.com/problemset/problem/351/C 2500 min + există și soluție O(nlogn)
https://codeforces.com/problemset/problem/60/E 2600
https://codeforces.com/problemset/problem/1895/F 2600 cum să aplicăm principiul incluziune-excluziune (dacă direct e greu, gândește invers)
https://codeforces.com/problemset/problem/498/E 2700 segmentare DP în DP
https://codeforces.com/problemset/problem/575/A 2700 segmentare exponențiere binară
https://codeforces.com/problemset/problem/1511/F 2700 arbore trie todo în ce situație ordinul matricei coeficienților este maxim?
https://codeforces.com/problemset/problem/497/E 2900 DP pe cifre
https://codeforces.com/problemset/problem/917/C 2900 segmentare min +
https://codeforces.com/problemset/problem/1152/F2 3000 proiectare stări
https://codeforces.com/problemset/problem/618/G 3300 DP cu valori așteptate
https://qoj.ac/contest/2567/problem/14707 2025 ICPC 成都 B
https://atcoder.jp/contests/abc232/tasks/abc232_e
https://atcoder.jp/contests/abc236/tasks/abc236_g max min
https://atcoder.jp/contests/dp/tasks/dp_r 有向图中长为 k 的路径数
https://atcoder.jp/contests/fps-24/tasks/fps_24_f
https://www.luogu.com.cn/problem/P1939 https://ac.nowcoder.com/acm/contest/6357/A
https://www.luogu.com.cn/problem/P3216 (12345678910111213...n) % m
https://www.luogu.com.cn/problem/P5364
https://www.luogu.com.cn/problem/P10310
https://ac.nowcoder.com/acm/contest/9247/A
https://blog.csdn.net/zyz_bz/article/details/88993616 Șirul lui TR
http://poj.org/problem?id=3734 Provocare P202 colorare blocuri unidimensionale

https://www.luogu.com.cn/problem/P9777
Cunoscut f(1) = x + 1/x = k, calculează f(n) = x^n + 1/x^n
Deoarece f(n) * f(1) = f(n+1) + f(n-1)
Deci f(n+1) = k*f(n) - f(n-1), rezolvat cu exponențiere rapidă de matrice

Exponențiere rapidă de matrice cu operații & și xor
https://atcoder.jp/contests/abc009/tasks/abc009_4

todo poj 2345 3532 3526
*/
type matrix [][]int

func newMatrix(n, m int) matrix {
	a := make(matrix, n)
	for i := range a {
		a[i] = make([]int, m)
	}
	return a
}

func (a matrix) mul(b matrix) matrix {
	c := newMatrix(len(a), len(b[0]))
	for i, row := range a {
		for k, x := range row {
			if x == 0 {
				continue
			}
			for j, y := range b[k] {
				c[i][j] = (c[i][j] + x*y) % mod
			}
		}
	}
	return c
}

// a^n * f0
func (a matrix) powMul(n int, f0 matrix) matrix {
	res := f0
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			res = a.mul(res)
		}
		a = a.mul(a)
	}
	return res
}

// Există două tipuri de optimizare DP cu exponențiere rapidă de matrice
// Una este DP multidimensional / DP cu mașină de stări, coeficienții de tranziție scrisi ca o matrice size*size, vezi solveDP mai jos
// Cealaltă este DP liniar, coeficienții de tranziție scrisi pe primul rând, celelalte rânduri m[i+1][i] = 1, vezi calcFibonacci mai jos
// - Algoritm mai rapid vezi kitamasa mai jos
//
// În special, pentru DP multidimensional, dacă vrem să calculăm suma primelor n termeni (suma prefixelor), putem adăuga un termen de sumă prefix s[i] la sfârșitul vectorului coloană
// Formula de recurență s[i] = sum(f[i]) + s[i-1] = sum(M @ f[i-1]) + s[i-1]
// Pentru matricea coeficienților corespunzătoare, adaugă un rând nou jos și o coloană nouă la dreapta
// Rândul nou de jos: suma fiecărei coloane din matricea M, plus un 1, adică [sum(M[i][0]), sum(M[i][1]), ..., sum(M[i][-1]), 1]
// Coloana nouă de dreapta: totul 0 cu excepția lui 1 de jos
//
// Pentru cazul cu termen constant vezi comentariul la calcFibonacci mai jos
func solveDP(N int) (ans int) {
	const size = 26

	// Matricea coeficienților
	// De exemplu, în formula de recurență f[i][j] += f[i-1][k] * 2, extragem coeficientul obținând m[j][k] = 2
	m := newMatrix(size, size)
	for j := range m {
		// Modifică în funcție de problemă
		for k := 0; k < j; k++ {
			m[j][k] = 1
		}
	}

	// Valori inițiale
	// De obicei un vector coloană cu toate valorile 1, corespunzând f[0][j]=1 sau condiția limită recursivă dfs(0,j)=1
	f0 := newMatrix(size, 1)
	for j := range f0 {
		f0[j][0] = 1
	}

	// Răspuns
	// În general trebuie să iterăm N-1 ori sau N ori
	// fn[j][0] corespunde lui f[-1][j]
	fn := m.powMul(N-1, f0)
	for _, row := range fn {
		ans += row[0]
	}
	ans %= mod
	return
}

// -----------------------------------------------------------------------------

// Șir Fibonacci generalizat
// a(n) = p*a(n-1) + q*a(n-2)
// Formula de recurență [f[n], f[n-1]]^T = [[p, q], [1, 0]] * [f[n-1], f[n-2]]^T
// Dacă are termen constant, de exemplu a(n) = p*a(n-1) + q*a(n-2) + C
// Formula de recurență [f[n], f[n-1], C]^T = [[p, q, 1], [1, 0, 0], [0, 0, 1]] * [f[n-1], f[n-2], C]^T
// Valori inițiale [..., ..., C]^T
// ! Indicii șirului încep de la 1, n începe de la 1
// https://www.luogu.com.cn/problem/P1349
// https://www.luogu.com.cn/problem/P1939
// https://www.luogu.com.cn/problem/P1306
func calcFibonacci(p, q, a1, a2, n int) int {
	if n == 1 {
		return a1 % mod
	}
	// Transformând obținem [f[n], f[n-1]]^T = [[p, q], [1, 0]] * [f[n-1], f[n-2]]^T
	// Poate fi înțeles și cu abordarea mașinii de stări din problema House Robber, unde f[i][0] înseamnă că i poate fi ales sau nu, f[i][1] înseamnă că i nu poate fi ales
	// f[i][0] += p*f[i-1][0] nu alegem i
	// f[i][0] += q*f[i-1][1] alegem i, atunci i-1 nu poate fi ales
	// f[i][1] = f[i-1][0]
	// Extragem coeficienții obținând m[0][0] = p, m[0][1] = q, m[1][0] = 1
	m := matrix{
		{p, q},
		{1, 0},
	}
	f2 := matrix{
		{a2},
		{a1},
	}
	// Rezultatul este vectorul coloană [f[n], f[n-1]], luăm primul termen
	fn := m.powMul(n-2, f2)
	return fn[0][0]
}

// Notă: Dacă formula de recurență conține termen constant, se poate folosi algoritmul Berlekamp-Massey pentru a o transforma într-o formulă de recurență fără termen constant
// O astfel de formulă de recurență există întotdeauna, deoarece putem scădea an = ... + C din a_{n-1} = ... + C, eliminând C
// Vezi https://codeforces.com/problemset/problem/514/E 2200

// Algoritmul Berlekamp-Massey
// Dați primii m termeni ai șirului a, returnează coeficienții coef ai celei mai scurte relații de recurență liniară omogenă cu coeficienți constanți care se potrivește cu a (modulo mod)
// Fie coef de lungime k, când n >= k, avem formula de recurență f(n) = coef[0] * f(n-1) + coef[1] * f(n-2) + ... + coef[k-1] * f(n-k)  (atenție la ordinea lui coef)
// Valori inițiale f(n) = a[n]  (0 <= n < k)
// Complexitate temporală O(mk), unde m este lungimea lui a, k este lungimea finală a lui coef
// Idee cheie: folosește eșecurile trecute pentru a corecta eșecurile prezente
// ! Dacă modulul nu este prim, trebuie să folosești exgcd sau altă metodă pentru a calcula inversul modular
// Articolul meu de popularizare https://zhuanlan.zhihu.com/p/1966417899825665440 Cum să prezici următorul termen al unui șir? Algoritmul Berlekamp-Massey
// https://en.wikipedia.org/wiki/Berlekamp%E2%80%93Massey_algorithm
// https://oi-wiki.org/math/berlekamp-massey/
// https://codeforces.com/blog/entry/61306
// Notă: O perspectivă de înțelegere este eliminarea Gaussiană online bazată pe matricea Hankel
// Notă: Folosind teorema Cayley-Hamilton se poate demonstra că, pentru DP optimizat cu exponențiere rapidă de matrice, calculând primii 2k termeni, se poate obține ecuația de recurență (k este numărul de rânduri și coloane al matricei)
//    Vezi de asemenea https://www.luogu.com/paste/ytpmeswf articolul 88
//
// https://www.luogu.com.cn/problem/P5487 模板题
// - https://www.luogu.com.cn/problem/U228146 数据加强版
// https://www.luogu.com.cn/problem/P7820
// https://www.luogu.com.cn/problem/P5364
// https://codeforces.com/problemset/problem/93/D 2500
// https://codeforces.com/problemset/problem/1511/F 2700
// https://codeforces.com/problemset/problem/506/E 3000
// https://leetcode.cn/problems/total-characters-in-string-after-transformations-ii/
func berlekampMassey(a []int) (coef []int) {
	var preC []int
	preI, preD := -1, 0
	for i, v := range a {
		d := v
		for j, c := range coef {
			d = (d - c*a[i-1-j]) % mod
		}
		if d == 0 {
			continue
		}

		if preI < 0 {
			coef = make([]int, i+1)
			preI, preD = i, d
			continue
		}

		bias := i - preI
		oldLen := len(coef)
		newLen := bias + len(preC)
		var tmp []int
		if newLen > oldLen {
			tmp = slices.Clone(coef)
			coef = slices.Grow(coef, newLen-oldLen)[:newLen]
		}

		// Eroarea istorică este preD = a[preI] - sum_j preC[j]*a[preI-1-j]
		// Acum a[i] = sum_j coef[j]*a[i-1-j] + d
		// Combinând obținem a[i] = sum_j coef[j]*a[i-1-j] + d/preD * (a[preI] - sum_j preC[j]*a[preI-1-j])
		// Coeficientul lui a[preI] d/preD se află la poziția bias-1 = i-preI-1 din curent (i)
		// Notă: datele înainte de preI respectă formula veche, adică a[(<preI)] = sum_j preC[j]*a[(<preI)-1-j]
		//      Pentru noua formulă, fiecare formulă înaintea lui i a adăugat d/preD * (a[(<preI)] - sum_j preC[j]*a[(<preI)-1-j]) = d/preD * 0 = 0, deci respectă și noua formulă
		delta := d * pow(preD, mod-2) % mod
		coef[bias-1] = (coef[bias-1] + delta) % mod
		for j, c := range preC {
			coef[bias+j] = (coef[bias+j] - delta*c) % mod
		}

		if newLen > oldLen {
			preC = tmp
			preI, preD = i, d
		}
	}

	// După calculare, e posibil ca sfârșitul lui coef să aibă 0-uri, aceste 0-uri nu pot fi eliminate
	// De exemplu șirul (1,2,4,2,4,2,4,...) are coeficienții [0,1,0], reprezentând f(n) = 0*f(n-1) + 1*f(n-2) + 0*f(n-3) = f(n-2)   (n >= 3)
	// Dacă eliminăm 0-urile de la sfârșit, devine [0,1], reprezentând f(n) = 0*f(n-1) + f(n-2) = f(n-2)   (n >= 2)
	// Arată la fel, dar șirul calculat după această formulă este greșit (1,2,1,2,1,2,...)

	// Pentru găsirea manuală a tiparelor
	for i, c := range coef {
		if c < -mod/2 {
			c += mod
		} else if c > mod/2 {
			c -= mod
		}
		coef[i] = c
	}

	return
}

// Dată relația de recurență liniară omogenă cu coeficienți constanți f(n) = coef[k-1] * f(n-1) + coef[k-2] * f(n-2) + ... + coef[0] * f(n-k)
// și valorile inițiale f(i) = a[i] (0 <= i < k)
// Returnează f(n) % mod, unde parametrul n începe de la 0
// Atenție la ordinea parametrilor a și coef
// Algoritmul Kitamasa: dacă calculăm doar termenul n-lea, se poate realiza în O(k^2 log n) sau O(k log k log n), unde k este ordinul relației de recurență liniare, și de asemenea lungimea lui coef
// Notă: Kitamasa se traduce ca「北正」, coincidență fonetică cu「倍增」(exponențiere binară)
// Vezi de asemenea algoritmul Bostan-Mori din math_ntt.go
// Articolul meu de popularizare https://zhuanlan.zhihu.com/p/1964051212304364939 Algoritmul Kitamasa: calcul mai rapid al termenului n-lea al unei recurențe liniare
// https://codeforces.com/blog/entry/88760 Legătura cu modulul polinoamelor
// https://codeforces.com/blog/entry/97627
// https://misawa.github.io/others/fast_kitamasa_method.html
//
// https://codeforces.com/problemset/problem/1117/D 2100
// https://atcoder.jp/contests/tdpc/tasks/tdpc_fibonacci
// https://www.luogu.com.cn/problem/P5487
func kitamasa(coef, a []int, n int) (ans int) {
	defer func() { ans = (ans%mod + mod) % mod }()
	if n < len(a) {
		return a[n]
	}

	k := len(coef)
	if k == 0 {
		return
	}
	if k == 1 {
		return a[0] * pow(coef[0], n)
	}

	// Cunoscut că coeficienții fiecărui termen al lui f(n) sunt a, coeficienții fiecărui termen al lui f(m) sunt b
	// Calculează și returnează coeficienții fiecărui termen al lui f(n+m) c
	compose := func(a, b []int) []int {
		c := make([]int, k)
		for _, v := range a {
			// Acumulează coeficienții fiecărui termen din a[i] * f(m+i)
			for j, w := range b {
				c[j] = (c[j] + v*w) % mod
			}
			// De la f(m+i) la f(m+i+1)
			bk1 := b[k-1]
			for j := k - 1; j > 0; j-- {
				b[j] = (b[j-1] + bk1*coef[j]) % mod
			}
			b[0] = bk1 * coef[0] % mod
		}
		return c
	}

	// Calculează resC, pentru a exprima f(n) = resC[k-1] * a[k-1] + resC[k-2] * a[k-2] + ... + resC[0] * a[0]
	resC := make([]int, k)
	resC[0] = 1
	c := make([]int, k)
	c[1] = 1
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			resC = compose(c, resC)
		}
		c = compose(c, slices.Clone(c))
	}

	for i, c := range resC {
		ans = (ans + c*a[i]) % mod
	}
	return
}

// Cunoscând primii m termeni ai șirului a, returnează termenul n-lea care respectă cea mai scurtă relație de recurență liniară (n începe de la 0)
// https://www.luogu.com.cn/problem/P5487
// https://www.luogu.com.cn/problem/P5364
func guessNth(a []int, n int) int {
	coef := berlekampMassey(a)
	slices.Reverse(coef) // Atenție la ordinea parametrilor pentru kitamasa
	return kitamasa(coef, a, n)
}

//

func newIdentityMatrix(n int) matrix {
	a := make(matrix, n)
	for i := range a {
		a[i] = make([]int, n)
		a[i][i] = 1
	}
	return a
}

func (a matrix) pow(n int) matrix {
	res := newIdentityMatrix(len(a))
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			res = res.mul(a)
		}
		a = a.mul(a)
	}
	return res
}

// De exemplu, pentru un cal de șah pe o tablă n*n, de la (sx,sy) mergând k pași la (tx,ty), câte moduri există
// Aici putem preprocesa în O(n^2) tranzițiile pentru un pas, construind matricea a
// Apoi folosim o matrice inițială [1 * (n^2)] înmulțită cu a^k
// Obținem o matrice rezultat [1 * (n^2)] res
// res[0][tx*n+ty] este răspunsul
func (a matrix) solve(n, sx, sy, tx, ty, k int) int {
	b := matrix{make([]int, n*n)}
	b[0][sx*n+sy] = 1
	res := b.mul(a.pow(k))
	return res[0][tx*n+ty]
}

//

func readMatrix(in io.Reader, n, m int) matrix {
	a := make(matrix, n)
	for i := range a {
		a[i] = make([]int, m)
		//a[i] = make([]int, m, m+1) // Convenabil pentru eliminare Gaussiană
		for j := range a[i] {
			Fscan(in, &a[i][j])
		}
	}
	return a
}

func copyMatrix(a matrix) matrix {
	b := make(matrix, len(a))
	for i, row := range a {
		b[i] = slices.Clone(row)
	}
	return b
}

// Rotește 90° în sens orar
func rotateMatrix(a matrix) matrix {
	b := make(matrix, len(a[0]))
	for j := range b {
		b[j] = make([]int, len(a))
		for i, row := range a {
			b[j][len(a)-1-i] = row[j]
		}
	}
	return b
}

func (a matrix) add(b matrix) matrix {
	c := newMatrix(len(a), len(a[0]))
	for i, row := range a {
		for j, aij := range row {
			c[i][j] = aij + b[i][j] // % mod
		}
	}
	return c
}

func (a matrix) sub(b matrix) matrix {
	c := newMatrix(len(a), len(a[0]))
	for i, row := range a {
		for j, aij := range row {
			c[i][j] = aij - b[i][j] // % mod) + mod) % mod
		}
	}
	return c
}

func (a matrix) swapRows(i, j int) {
	a[i], a[j] = a[j], a[i]
}

func (a matrix) swapCols(i, j int) {
	for k := range a {
		a[k][i], a[k][j] = a[k][j], a[k][i]
	}
}

func (a matrix) mulRow(i, k int) {
	for j := range a[i] {
		a[i][j] *= k // % mod
	}
}

func (a matrix) trace() (sum int) {
	for i, row := range a {
		sum += row[i]
	}
	return
}

// Inversarea matricei NxN
// Problemă șablon https://www.luogu.com.cn/problem/P4783
func (matrix) inv(A matrix) matrix {
	// Augmentăm cu o matrice identitate
	n := len(A)
	m := 2 * n
	a := make(matrix, n)
	for i := range a {
		a[i] = make([]int, m)
		for j := range a {
			a[i][j] = A[i][j] // or read
		}
		a[i][n+i] = 1
	}

	for i := range a {
		for j := i; j < n; j++ {
			if a[j][i] != 0 {
				a[i], a[j] = a[j], a[i]
				break
			}
		}
		if a[i][i] == 0 {
			// Matricea nu are rang complet
			return nil
		}
		inv := pow(a[i][i], mod-2)
		for j := i; j < m; j++ {
			a[i][j] = a[i][j] * inv % mod
		}
		for j := range a {
			if j != i {
				inv := a[j][i]
				for k := i; k < m; k++ {
					a[j][k] = (a[j][k] - inv*a[i][k]%mod + mod) % mod
				}
			}
		}
	}

	// Rezultatul este salvat în partea dreaptă a lui a
	res := make(matrix, n)
	for i, row := range a {
		res[i] = row[n:]
	}
	return res
}

// Eliminare Gaussiană O(n^3)   Metoda eliminării cu pivot pe coloană
// Rezolvă Ax=B, A este matrice pătrată, returnează soluția (fără soluție sau cu infinit de soluții)
// https://en.wikipedia.org/wiki/Gaussian_elimination
// https://en.wikipedia.org/wiki/Pivot_element#Partial_and_complete_pivoting
// https://oi-wiki.org/math/gauss/
// Rezumat https://cloud.tencent.com/developer/article/1087352
// https://cp-algorithms.com/linear_algebra/determinant-gauss.html
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/GaussianElimination.java.html
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/GaussJordanElimination.java.html
// Probleme șablon https://www.luogu.com.cn/problem/P3389 https://www.luogu.com.cn/problem/P2455
//       https://codeforces.com/problemset/problem/21/B
// https://www.luogu.com.cn/problem/P4035
// https://www.luogu.com.cn/problem/P6030 combinat cu SCC
//
// Algoritm pentru matrice tridiagonală, algoritmul Thomas
// https://en.wikipedia.org/wiki/Tridiagonal_matrix_algorithm
// https://codeforces.com/problemset/problem/24/D 2400
func gaussJordanElimination(A matrix, B []int) (sol []float64, infSol bool) {
	const eps = 1e-8
	n := len(A)
	// Construiește matricea augmentată (sau citește)
	a := make([][]float64, n)
	for i, row := range A {
		a[i] = make([]float64, n+1)
		for j, v := range row {
			a[i][j] = float64(v)
		}
		a[i][n] = float64(B[i])
	}
	row := 0
	for col := 0; col < n; col++ {
		// Metoda pivotului pe coloană: reduce eroarea, schimbă ecuația cu valoarea absolută maximă a coeficientului necunoscutei procesate pe rândul row
		pivot := row
		for i := row; i < n; i++ {
			if math.Abs(a[i][col]) > math.Abs(a[pivot][col]) {
				pivot = i
			}
		}
		// Această coloană este toată 0, indicând fără soluție sau cu infinit de soluții, care anume se știe după completarea eliminării
		if math.Abs(a[pivot][col]) < eps {
			continue
		}
		a[row], a[pivot] = a[pivot], a[row]
		// Operație elementară pe rând: transformă coeficientul necunoscutei procesate în 1
		for j := col + 1; j <= n; j++ {
			a[row][j] /= a[row][col]
		}
		// Eliminare, construiește forma eșalonată redusă pe rânduri
		for i := range a {
			if i != row {
				// Folosește rândul curent pentru a elimina pe celelalte rânduri: elimină necunoscuta col din ecuația i
				for j := col + 1; j <= n; j++ {
					a[i][j] -= a[i][col] * a[row][j]
				}
			}
		}
		row++
	}
	if row < n {
		for _, r := range a[row:] {
			if math.Abs(r[n]) > eps {
				return nil, false
			}
		}
		return nil, true
	}
	res := make([]float64, n)
	for i, r := range a {
		res[i] = r[n]
	}
	return res, false
}

// EXTRA: Calculează determinantul (modulo mod)
// https://en.wikipedia.org/wiki/Determinant
// Referință https://www.luogu.com.cn/blog/Stormy-Rey/calculate-det
// https://www.luogu.com.cn/problem/P7112
func (a matrix) determinant(mod int) int {
	n := len(a)
	res, sign := 1, 1
	for i := range a {
		for j := i + 1; j < n; j++ {
			for a[i][i] != 0 {
				div := a[j][i] / a[i][i]
				for k := i; k < n; k++ {
					a[j][k] = (a[j][k] - a[i][k]*div%mod + mod) % mod
				}
				a[i], a[j], sign = a[j], a[i], -sign
			}
			a[i], a[j], sign = a[j], a[i], -sign
		}
	}
	for i, r := range a {
		res = res * r[i] % mod
	}
	res = (res*sign + mod) % mod
	return res
}

// Calculează polinomul caracteristic al matricei
// Teorema Cayley-Hamilton
// Polinomul caracteristic este polinom anihilator
// https://en.wikipedia.org/wiki/Cayley%E2%80%93Hamilton_theorem
// todo https://www.cnblogs.com/ywwyww/p/8522541.html
//  https://www.luogu.com.cn/problem/P7776
//  https://www.luogu.com.cn/problem/P10775

// Bază liniară (submulțime maximă liniar independentă a spațiului XOR)
// Poate fi folosită pentru a rezolva probleme legate de「sume XOR de subsecvențe」
// https://oi-wiki.org/math/basis/
// https://en.wikipedia.org/wiki/Basis_(linear_algebra)
// https://usaco.guide/adv/xor-basis
// 【Recomandat】https://www.luogu.com.cn/blog/Marser/solution-p3812
// Note de studiu despre baza liniară https://oi.men.ci/linear-basis-notes/
// XOR basis without linear algebra https://codeforces.com/blog/entry/100066
// https://www.luogu.com.cn/blog/i207M/xian-xing-ji-xue-xi-bi-ji-xie-ti-bao-gao
// Explicații + liste de probleme https://www.cnblogs.com/UntitledCpp/p/13912602.html
// https://www.luogu.com.cn/blog/Troverld/xian-xing-ji-xue-xi-bi-ji
// todo Discută despre operația de ștergere din baza liniară https://blog.csdn.net/a_forever_dream/article/details/83654397
// Intersecția bazei liniare https://www.cnblogs.com/BakaCirno/p/11298102.html
// https://zhuanlan.zhihu.com/p/139074556
//
// Problemă șablon https://www.luogu.com.cn/problem/P3812 https://loj.ac/p/113
// Liste de probleme https://www.luogu.com.cn/training/11251
// https://codeforces.com/problemset/problem/845/G 2300 cel mai scurt/lung drum cu XOR
// - https://www.luogu.com.cn/problem/P4151
// https://codeforces.com/problemset/problem/1101/G 2300
// https://codeforces.com/problemset/problem/662/A 2400 teorie jocuri
// https://codeforces.com/problemset/problem/959/F 2400
// https://codeforces.com/problemset/problem/1163/E 2400
// https://codeforces.com/problemset/problem/1902/F 2400 LCA
// - https://www.luogu.com.cn/problem/P3292 [SCOI2016] Numere norocoase
// https://codeforces.com/problemset/problem/1100/F 2500
// https://codeforces.com/problemset/problem/1427/E 2500 construcție
// https://codeforces.com/problemset/problem/1778/E 2500
// https://codeforces.com/problemset/problem/724/G 2600 bază liniară pe graf
// https://codeforces.com/problemset/problem/251/D 2700 afișare soluție concretă
// - https://atcoder.jp/contests/abc141/tasks/abc141_f versiune simplă
// https://codeforces.com/problemset/problem/19/E 2900 bază liniară pe graf
// https://codeforces.com/problemset/problem/587/E 2900
// - https://www.luogu.com.cn/problem/P5607
// https://codeforces.com/problemset/problem/1299/D 3000
// https://codeforces.com/problemset/problem/1336/E2 3500
// https://codeforces.com/gym/102331/problem/E
// https://atcoder.jp/contests/agc045/tasks/agc045_a
// https://atcoder.jp/contests/cf16-exhibition-final/tasks/cf16_exhibition_final_h
// https://www.luogu.com.cn/problem/P3857
// https://loj.ac/p/2978
// - https://codeforces.com/problemset/problem/895/C
type xorBasis struct {
	b []int // Nucleul este doar acesta

	rightMost     []int
	rightMostZero int

	num int
	or  int

	canBeZero bool  // vezi minXor și kthXor
	basis     []int // vezi initOnce
}

func newXorBasis(a []int) *xorBasis {
	b := &xorBasis{b: make([]int, 64)}  // sau 32
	b.rightMost = make([]int, len(b.b)) // atenție aici este 0
	b.rightMostZero = -1                // atenție aici este -1
	for _, v := range a {
		b.insert(v)
	}
	return b
}

// Încearcă să insereze v, să vedem dacă putem găsi o nouă bază liniar independentă
// Scriere pentru binar rar https://leetcode.cn/problems/partition-array-for-maximum-xor-and-and/solution/shi-zi-bian-xing-xian-xing-ji-pythonjava-3e80/
func (b *xorBasis) insert(v int) bool {
	b.or |= v
	// Iterează de la mare la mic, asigurând că atunci când calculăm maxXor, bitul cel mai semnificativ (sau lungimea binară) al bazelor care participă la XOR sunt reciproc diferite
	for i := len(b.b) - 1; i >= 0; i-- {
		if v>>i == 0 { // Deoarece biții mai mari decât i au fost transformați în 0 prin XOR, rezultatul lui v>>i poate fi doar 0 sau 1
			continue
		}
		if b.b[i] == 0 { // x și bazele anterioare sunt liniar independente
			b.b[i] = v // Adaugă o nouă bază, bitul cel mai semnificativ este i
			b.num++
			return true
		}
		v ^= b.b[i] // Asigură că lungimea binară a fiecărei baze este reciproc diferită
	}
	// Bucla se termină normal, acum x=0, înseamnă că x-ul inițial poate fi exprimat prin bazele existente, nu este o bază liniar independentă
	b.canBeZero = true // Înseamnă că există o mulțime nevidă cu suma XOR egală cu 0
	return false
}

// EXTRA: De la mare la mic, pentru bazele cu aceeași lungime binară, alege cea mai din dreapta
// https://atcoder.jp/contests/abc223/tasks/abc223_h
// https://codeforces.com/problemset/problem/1902/F 2400
// https://codeforces.com/problemset/problem/1100/F 2500
// https://codeforces.com/problemset/problem/1778/E 2500
func (b *xorBasis) insertRightMost(idx, v int) bool {
	for i := len(b.b) - 1; i >= 0; i-- {
		if v>>i == 0 {
			continue
		}
		if b.b[i] == 0 {
			b.b[i] = v
			b.rightMost[i] = idx
			b.num++
			return true
		}
		// Înlocuiește baza anterioară, asigurând cât mai mult posibil că indicii bazelor sunt cei mai recenți
		// După înlocuire, poate fi inserată o nouă bază sau poate fi eliminată o bază veche
		if idx > b.rightMost[i] {
			idx, b.rightMost[i] = b.rightMost[i], idx
			v, b.b[i] = b.b[i], v
		}
		v ^= b.b[i]
	}
	b.canBeZero = true // Nu am găsit, dar asta arată că putem alege anumite numere astfel încât suma XOR să fie 0
	b.rightMostZero = max(b.rightMostZero, idx)
	return false
}

// Poate fi v exprimat prin baza liniară
func (b *xorBasis) decompose(v int) bool {
	for i := len(b.b) - 1; i >= 0; i-- {
		if v>>i == 0 {
			continue
		}
		// Complementar cu insertRightMost
		// b.b[i] == 0 sau b.rightMost[i] < lowerIndex
		if b.b[i] == 0 {
			return false
		}
		v ^= b.b[i]
	}
	return true
}

// Returnează valoarea maximă care poate fi exprimată prin baza liniară
// Dacă baza liniară este goală, returnează 0
// https://www.luogu.com.cn/problem/P3812
// https://loj.ac/p/113
// https://leetcode.cn/problems/partition-array-for-maximum-xor-and-and/solutions/3734850/shi-zi-bian-xing-xian-xing-ji-pythonjava-3e80/
func (b *xorBasis) maxXor() (res int) {
	for i := len(b.b) - 1; i >= 0; i-- {
		res = max(res, res^b.b[i])
	}
	return
}

func (b *xorBasis) maxXorWithVal(val int) int {
	res := val
	for i := len(b.b) - 1; i >= 0; i-- {
		res = max(res, res^b.b[i])
	}
	return res
}

// Complementar cu insertRightMost
func (b *xorBasis) maxXorWithLowerIndex(lowerIndex int) (res int) {
	for i := len(b.b) - 1; i >= 0; i-- {
		if res>>i&1 == 0 && b.rightMost[i] >= lowerIndex {
			res = max(res, res^b.b[i])
		}
	}
	return
}

// Suma XOR minimă
// Adică valoarea minimă din baza liniară
func (b *xorBasis) minXor() int {
	if b.canBeZero {
		return 0
	}
	for i := 0; ; i++ {
		if b.b[i] > 0 {
			return b.b[i]
		}
	}
}

// Asigură că fiecare coloană are doar un singur 1
func (b *xorBasis) initOnce() {
	if b.basis != nil {
		return
	}
	tmp := slices.Clone(b.b)
	for i := range tmp {
		if tmp[i] == 0 {
			continue
		}
		for j := i - 1; j >= 0; j-- {
			if tmp[i]>>j&1 > 0 {
				tmp[i] ^= tmp[j]
			}
		}
		b.basis = append(b.basis, tmp[i])
	}
}

// A k-a cea mai mică valoare dintre toate elementele diferite care pot fi exprimate prin baza liniară (nu se permite mulțimea vidă)
// k începe de la 1
// https://loj.ac/p/114 http://acm.hdu.edu.cn/showproblem.php?pid=3949
func (b *xorBasis) kthXor(k int) (xor int) {
	b.initOnce()     // Se va inițializa doar o singură dată
	if b.canBeZero { // 0 este cel mai mic
		k-- // Ocupă un număr
	}
	if k >= 1<<len(b.basis) { // Există 2^len(b.basis) - 1 submulțimi nevide
		return -1
	}
	for i, v := range b.basis {
		if k>>i&1 > 0 {
			xor ^= v
		}
	}
	return
}

// todo https://www.luogu.com.cn/problem/P4869
func (b *xorBasis) rank(xor int) (k int) {
	panic("todo")
}

// https://codeforces.com/problemset/problem/1902/F
func (b *xorBasis) merge(other *xorBasis) {
	for i := len(other.b) - 1; i >= 0; i-- {
		v := other.b[i]
		if v > 0 {
			b.insert(v)
		}
	}
}

/* Teorema matricelor arbore, Teorema lui Kirchhoff
https://oi-wiki.org/graph/matrix-tree/
https://en.wikipedia.org/wiki/Kirchhoff%27s_theorem

https://atcoder.jp/contests/jsc2021/tasks/jsc2021_g
https://atcoder.jp/contests/abc253/tasks/abc253_h
https://atcoder.jp/contests/abc323/tasks/abc323_g
*/

// Programare liniară (metoda simplex)  LP, linear programming (simplex method)
// https://en.wikipedia.org/wiki/Mathematical_optimization
// https://en.wikipedia.org/wiki/Linear_programming
// https://en.wikipedia.org/wiki/Integer_programming
// https://en.wikipedia.org/wiki/Simplex_algorithm
// todo https://oi-wiki.org/math/simplex/
//      https://zhuanlan.zhihu.com/p/31644892
//  https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/LinearProgramming.java.html
//  https://web.mit.edu/lpsolve/doc/Python.htm
//
// https://uoj.ac/problem/179
// https://codeforces.com/problemset/problem/605/C 2400 dualitate
// https://codeforces.com/problemset/problem/1430/G 2600 https://codeforces.com/blog/entry/83614?#comment-709868
// https://codeforces.com/problemset/problem/375/E 3000
// https://www.luogu.com.cn/problem/P3980 NOI08 Recrutarea voluntarilor
// Programare liniară cu numere întregi și matrice total unimodulare https://www.acwing.com/file_system/file/content/whole/index/content/2197334/
