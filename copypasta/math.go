package copypasta

import (
	"math"
	"math/big"
	"math/bits"
	"math/rand"
	"slices"
	"sort"
)

/* Teoria Numerelor și Combinatorică

a%-b == a%b
a < b este echivalent cu a ≤ b-1
a > b este echivalent cu a ≥ b+1

Pentru numere întregi avem
ax ≤ b  =>  x ≤ ⌊b/a⌋       ax < b  =>  x < ⌈b/a⌉
ax > b  =>  x > ⌊b/a⌋       ax ≥ b  =>  x ≥ ⌈b/a⌉

Corolarii
x<<i ≤ s  =>  x ≤ s>>i      x<<i < s  =>  x ≤ (s-1)>>i     echivalent cu x<<i ≤ s-1
x<<i > s  =>  x > s>>i      x<<i ≥ s  =>  x > (s-1)>>i     echivalent cu x<<i > s-1

1<<x ≤ v  =>  x ≤ bits.Len(uint(v))-1     1<<x < v  =>  x ≤ bits.Len(uint(v-1))-1
1<<x > v  =>  x ≥ bits.Len(uint(v))       1<<x ≥ v  =>  x ≥ bits.Len(uint(v-1))
https://codeforces.com/problemset/problem/2040/B 1000

⌊log2(x)⌋ = bits.Len(x) - 1
⌈log2(x)⌉ = bits.Len(x-1)

⌊a/x⌋ = k  =>  k ≤ a/x < k+1  =>  a/(k+1) < x ≤ a/k

a < b<<k  =>  a>>k < b
https://codeforces.com/problemset/problem/2035/D 1800

p<<x ≤ q  => TODO discuție pe cazuri
https://codeforces.com/problemset/problem/1883/E 1600
- https://www.luogu.com.cn/problem/P12642
- https://www.luogu.com.cn/problem/P12836

⌊a/x⌋≤b  =>  TODO
https://leetcode.cn/problems/find-the-smallest-divisor-given-a-threshold/

⌊⌊x/n⌋/m⌋ = ⌊x/(n*m)⌋
⌈⌈x/n⌉/m⌉ = ⌈x/(n*m)⌉
Demonstrație la analiza complexității: https://leetcode.cn/problems/minimum-number-of-days-to-eat-n-oranges/solutions/2773476/liang-chong-fang-fa-ji-yi-hua-sou-suo-zu-18jv/

  cel mai mic multiplu al lui a >= x, apoi scădem x
= (a - x%a) % a
= a-1 - (x-1) % a   necesită doar o singură operație modulo
https://leetcode.cn/problems/minimum-increments-for-target-multiples-in-an-array/

1+2+...+x = x*(x+1)/2 <= k
Rezolvare: x <= (int(math.Sqrt(float64(k*8+1)) - 1)) / 2
Dacă este >= trebuie adăugat math.Ceil
Dacă în fața sqrt este semn negativ, rotunjirea în jos trebuie schimbată în rotunjire în sus
- https://leetcode.cn/problems/stone-removal-game/
- https://codeforces.com/contest/2026/problem/D

Dacă este x*(x-1)/2 <= k
Rezolvare: x <= (int(math.Sqrt(float64(k*8+1)) + 1)) / 2
Atenție la precizie

math.Log10(1e15) == 14.999999999999998

Exerciții mici de modulo
https://atcoder.jp/contests/abc298/tasks/abc298_d
https://www.luogu.com.cn/problem/P1134

Principiul cutiei poștașului / Principiul lui Dirichlet
https://en.wikipedia.org/wiki/Pigeonhole_principle
https://codeforces.com/problemset/problem/1178/E
Demonstrația formulelor de conversie rotunjire în sus/jos https://zhuanlan.zhihu.com/p/1890356682149838951
アルゴリズムと数学 演習問題集 https://atcoder.jp/contests/math-and-algorithm
Câteva inegalități și demonstrațiile lor https://www.luogu.com.cn/blog/chinesepikaync/oi-zhong-kuai-yong-dao-di-yi-suo-fou-deng-shi-ji-ji-zheng-ming
https://en.wikipedia.org/wiki/List_of_recreational_number_theory_topics
https://euler.stephan-brumme.com/toolbox/

https://oeis.org/A257212           Least d>0 such that floor(n/d) - floor(n/(d+1)) <= 1
https://oeis.org/A257213 mex(n/i); Least d>0 such that floor(n/d) = floor(n/(d+1))
Vezi și blocarea în teoria numerelor

Inegalitate de bază: care este aria maximă care poate fi închisă cu un gard de lungime totală x

AP: Sn = n*(2*a1+(n-1)*d)/2
GP: Sn = a1*(q^n-1)/(q-1), q!=1    de fapt este mai bine să derivăm singuri, folosind metoda scăderii decalate
       = a1*n, q==1
∑i*q^(i-1) = n*q^n - (q^n-1)/(q-1)

Formule pentru sumele câtorva serii infinite https://mathwords.net/mugenwa
∑^∞ r^i = 1/(1-r)
∑^∞ i*r^i = r/(1-r)^2

Sume de puteri identice - Formula lui Faulhaber
https://zh.wikipedia.org/wiki/%E7%AD%89%E5%B9%82%E6%B1%82%E5%92%8C#%E4%B8%80%E8%88%AC%E6%95%B0%E5%88%97%E7%9A%84%E7%AD%89%E5%B9%82%E5%92%8C
1^2 + ... + n^2 = n*(n+1)*(2*n+1)/6
1^3 + ... + n^3 = [n(n+1)/2]^2

Transformări de expresii
https://codeforces.com/problemset/problem/1423/J 2500 dat număr pozitiv n, calculează câte soluții întregi nenegative are x+2y+4z=n
https://codeforces.com/problemset/problem/1656/F 2600 MST parametrizat pe graf complet

Formula de sumare Abel / Formula de integrare prin părți discretă / Metoda sumării prin părți / Transformata Abel
https://en.wikipedia.org/wiki/Summation_by_parts
https://codeforces.com/problemset/problem/1175/D 1900
https://codeforces.com/gym/105385/problem/F
LC3500 https://leetcode.cn/problems/minimum-cost-to-divide-array-into-subarrays/

Suma pătratelor a două numere
https://oeis.org/A001481 Numbers that are the sum of 2 squares
LC633 https://leetcode.cn/problems/sum-of-square-numbers/

Ecuații/Inegalități pătratice cu o necunoscută
https://codeforces.com/problemset/problem/1857/F
https://atcoder.jp/contests/abc397/tasks/abc397_d căutare binară

Funcție invers proporțională
https://atcoder.jp/contests/arc158/tasks/arc158_b

Enumerarea seriei armonice (enumerarea multiplilor)
https://codeforces.com/problemset/problem/757/B 1400
https://codeforces.com/problemset/problem/1996/D 1500
https://codeforces.com/problemset/problem/1648/B 1800
https://codeforces.com/problemset/problem/731/F 1900
https://codeforces.com/problemset/problem/2171/H 2400
https://atcoder.jp/contests/abc089/tasks/abc089_d
https://atcoder.jp/contests/abc356/tasks/abc356_e
https://atcoder.jp/contests/abc391/tasks/abc391_f controlarea produsului să nu depășească k
https://atcoder.jp/contests/abc393/tasks/abc393_e GCD

Suma lungimilor tuturor sub-tablourilor unui tablou de lungime n: n*(n+1)*(n+2)/6 https://oeis.org/A000292
Suma valorilor „lungime/2 rotunjit în jos" pentru toate sub-tablourile unui tablou de lungime n
Când n este par: m=n/2, m*(m+1)*(4*m-1)/6 https://oeis.org/A002412
Când n este impar: m=n/2, m*(m+1)*(4*m+5)/6 https://oeis.org/A016061
Formula generală: m*(m+1)*(m*4+n%2*6-1)/6
- https://atcoder.jp/contests/abc290/tasks/abc290_e

Număr neted (Smooth number)
Fie u = log_p M, atunci există O(M * ρ(u)) numere p-netede <= M, unde densitatea ρ(u)=u^O(-u) este funcția Dickman, un număr în intervalul (0,1]
https://en.wikipedia.org/wiki/Smooth_number
https://en.wikipedia.org/wiki/Dickman_function
LC3509 https://leetcode.cn/problems/maximum-product-of-subsequences-with-an-alternating-sum-equal-to-k/

Tratarea valorii absolute · Conversie distanță Manhattan în distanță Chebyshev
Vezi geometry.go

Numere prime formate din permutări ale cifrelor 1~m
https://oeis.org/A216444 List of primes with property that if they have d digits, these digits are a permutation of {1..d}
1423, 2143, 2341, 4231
1234657, 1245763, 1246537, ..., 7641253, 7642513, 7652413
https://oeis.org/A216444/b216444.txt toate datele, în total 538 numere

Câte numere diferite există în tabla înmulțirii N×N?
https://oeis.org/A027424 Number of distinct products ij with 1 <= i, j <= n (number of distinct terms in n X n multiplication table)
https://mathoverflow.net/questions/31663/distinct-numbers-in-multiplication-table

Triplete pitagoreice https://oeis.org/A008846
Ipotenuză https://oeis.org/A004613 Numere divizibile doar de numere prime congruente cu 1 mod 4
https://en.wikipedia.org/wiki/Pythagorean_triple https://zh.wikipedia.org/wiki/%E5%8B%BE%E8%82%A1%E6%95%B0
Tripletul 3-4-5: formula pentru generarea tripletelor pitagoreice https://zhuanlan.zhihu.com/p/1978057341963368012
LC1925 https://leetcode.cn/problems/count-square-sum-triples/
https://codeforces.com/gym/106215/problem/L

https://oeis.org/A000328 Number of points of norm <= n^2 in square lattice
sum(isqrt(n*n-y*y) for y in range(1, n)) * 4 + 4*n + 1
https://oeis.org/A051132 Number of ordered pairs of integers (x,y) with x^2+y^2 < n^2
https://oeis.org/A046109 Number of lattice points (x,y) on the circumference of a circle of radius n with center at (0,0)
a(n) = 8*A046080(n) + 4 for n > 0
https://oeis.org/A046080 Number of integer-sided right triangles with hypotenuse n
                         Number of ways n^2 can be written as the sum of two positive squares
Let n = 2^e_2 * product_i p_i^f_i * product_j q_j^g_j where p_i == 1 mod 4, q_j == 3 mod 4; then a(n) = (1/2)*(product_i (2*f_i + 1) - 1)

https://oeis.org/A000079 2^n
Deși este o secvență foarte obișnuită, poate apărea în locuri neașteptate
De exemplu, căutând „permutation" pe această pagină putem găsi probleme de numărare interesante
a(n) is the number of permutations on [n+1] such that every initial segment is an interval of integers. (fiecare prefix corespunde unui interval de numere întregi consecutive)
Example: a(3) counts 1234, 2134, 2314, 2341, 3214, 3241, 3421, 4321.
The map "p -> ascents of p" is a bijection from these permutations to subsets of [n].
An ascent of a permutation p is a position i such that p(i) < p(i+1).
The permutations shown map to 123, 23, 13, 12, 3, 2, 1 and the empty set respectively.
Probleme conexe https://codeforces.com/problemset/problem/1515/E

https://oeis.org/A001787 n*2^(n-1) = ∑i*C(n,i)   number of ones in binary numbers 1 to 111...1 (n bits)
https://oeis.org/A000337 ∑i*2^(i-1) = (n-1)*2^n+1
https://oeis.org/A036799 ∑i*2^i = (n-1)*2^(n+1)+2 = A000337(n)*2

https://oeis.org/A027992 a(n) = 2^n*(3n-1)+2 = The total sum of squares of parts in all compositions of n (secvență găsită rezolvând https://codeforces.com/problemset/problem/235/B)
https://oeis.org/A271638 a(n) = (13*n-36)*2^(n-1)+6*n+18 = 	The total sum of the cubes of all parts of all compositions of n

https://oeis.org/A014217 a(n) = floor(phi^n), where phi = (1+sqrt(5))/2 = 1.618...
a(n) = a(n-1) + 2*a(n-2) - a(n-3) - a(n-4)
Demonstrație https://www.luogu.com.cn/discuss/show/318570

https://en.wikipedia.org/wiki/Faulhaber%27s_formula
https://oeis.org/A000330 Suma pătratelor = n*(n+1)*(2*n+1)/6
https://oeis.org/A000537 Suma cuburilor = (n*(n+1)/2)^2

https://oeis.org/A061168 ∑floor(log2(i)) = ∑(bits.Len(i)-1)

∑∑|ai-aj|
= 2*∑(i*ai-preSum(i-1)), i=[0,n-1], a trebuie sortat
https://www.luogu.com.cn/blog/DPair2005/solution-cf340c
https://codeforces.com/problemset/problem/340/C

https://oeis.org/A005326 Number of permutations p of (1,2,3,...,n) such that k and p(k) are relatively prime for all k in (1,2,3,...,n)
https://oeis.org/A009679 Number of partitions of {1, ..., 2n} into coprime pairs

https://oeis.org/A333885 Number of triples (i,j,k) with 1 <= i < j < k <= n such that i divides j divides k https://ac.nowcoder.com/acm/contest/7613/A

https://oeis.org/A000295 Eulerian numbers: Sum_{k=0..n} (n-k)*2^k = 2^n - n - 1
	Number of permutations of {1,2,...,n} with exactly one descent
	Number of partitions of an n-set having exactly one block of size > 1
	a(n-1) is the number of subsets of {1..n} in which the largest element of the set exceeds by at least 2 the next largest element
		For example, for n = 5, a(4) = 11 and the 11 sets are {1,3}, {1,4}, {1,5}, {2,4}, {2,5}, {3,5}, {1,2,4}, {1,2,5}, {1,3,5}, {2,3,5}, {1,2,3,5}
	a(n-1) is also the number of subsets of {1..n} in which the second smallest element of the set exceeds by at least 2 the smallest element
		For example, for n = 5, a(4) = 11 and the 11 sets are {1,3}, {1,4}, {1,5}, {2,4}, {2,5}, {3,5}, {1,3,4}, {1,3,5}, {1,4,5}, {2,4,5}, {1,3,4,5}

https://oeis.org/A064413 EKG sequence (or ECG sequence)
a(1) = 1; a(2) = 2; for n > 2, a(n) = smallest number not already used which shares a factor with a(n-1)

https://oeis.org/A002326 least m > 0 such that 2n+1 divides 2^m-1
LC1806 https://leetcode.cn/problems/minimum-number-of-operations-to-reinitialize-a-permutation/

https://oeis.org/A003136 Loeschian number: numbers of the form x^2 + xy + y^2
https://en.wikipedia.org/wiki/Loeschian_number
https://www.bilibili.com/video/BV1or4y1A76q

Persistența unui număr https://en.wikipedia.org/wiki/Persistence_of_a_number multiplicativ: https://oeis.org/A003001 aditiv: https://oeis.org/A006050

Smallest number h such that n*h is a repunit (111...1), or 0 if no such h exists
https://oeis.org/A190301 111...1
https://oeis.org/A216485 222...2
Probleme conexe https://atcoder.jp/contests/abc174/tasks/abc174_c  algoritm rapid vezi https://img.atcoder.jp/abc174/editorial.pdf

	Least k such that the decimal representation of k*n contains only 1's and 0's
	https://oeis.org/A079339
	0's and d's (2~9): A096681-A096688

	a(n) is the least value of k such that k*n uses only digits 1 and 2. a(n) = -1 if no such multiple exists
	https://oeis.org/A216482

	a(n) is the smallest positive number such that the decimal digits of n*a(n) are all 0, 1 or 2
	https://oeis.org/A181061

Gaussian integer https://en.wikipedia.org/wiki/Gaussian_integer
Eisenstein integer https://en.wikipedia.org/wiki/Eisenstein_integer
Eisenstein prime https://en.wikipedia.org/wiki/Eisenstein_prime

https://oeis.org/A054710 Number of powers of 10 mod n https://codeforces.com/problemset/problem/1070/A

https://oeis.org/A050295 Number of strongly triple-free subsets of {1, 2, ..., n}
    https://leetcode.cn/circle/discuss/QH0XWr/

https://oeis.org/A005245 The (Mahler-Popken) complexity of n: minimal number of 1's required to build n using + and *
	3 log_3 n <= a(n) <= 3 log_2 n

https://oeis.org/A001108 a(n)-th triangular number is a square: a(n+1) = 6*a(n) - a(n-1) + 2, with a(0) = 0, a(1) = 1
https://oeis.org/A001109 a(n)^2 is a triangular number: a(n) = 6*a(n-1) - a(n-2) with a(0)=0, a(1)=1
https://oeis.org/A001110 Square triangular numbers: numbers that are both triangular and square

https://oeis.org/A034836 Number of ways to write n as n = x*y*z with 1 <= x <= y <= z
https://oeis.org/A331072 Suma prefixelor A034836 O(n^(2/3))
	https://atcoder.jp/contests/abc227/tasks/abc227_c

https://oeis.org/A244478 a(0)=2, a(1)=0, a(2)=2; thereafter a(n) = a(n-1-a(n-1))+a(n-2-a(n-2)) unless a(n-1) <= n-1 or a(n-2) <= n-2 in which case the sequence terminates
https://oeis.org/A244479
LC1140 https://leetcode.cn/problems/stone-game-ii/ limita superioară a lui M care necesită memorizare

Conjectura Collatz / Conjectura gheții (3n+1)
https://en.wikipedia.org/wiki/Collatz_conjecture
https://oeis.org/A006577 Number of halving and tripling steps to reach 1 in '3x+1' problem, or -1 if 1 is never reached
https://oeis.org/A058633 Suma prefixelor
https://oeis.org/A006877 record index
https://oeis.org/A006878 record steps
https://oeis.org/A284668 record index < 10^n
https://oeis.org/A008884 3x+1 sequence starting at 27
LC1387 https://leetcode.cn/problems/sort-integers-by-the-power-value/

Algoritm de criptare cu curbe eliptice https://ac.nowcoder.com/acm/contest/6916/C
Funny sum https://codeforces.com/blog/entry/125796?#comment-1116197
todo https://ac.nowcoder.com/acm/contest/85687/F
- https://ac.nowcoder.com/acm/discuss/blogs?tagId=270235

Exerciții din secțiunea 2.6 a cărții Challenge
2429 Descompune LCM/GCD = a*b cu gcd(a,b)=1 și a+b minim
1930 https://www.luogu.com.cn/problem/UVA10555 https://www.luogu.com.cn/problem/SP1166 floatToRat
3126 https://www.luogu.com.cn/problem/UVA12101 https://www.luogu.com.cn/problem/SP1841 BFS
3421 Suma puterilor factorilor primi, permutări cu repetiții
3292 https://www.luogu.com.cn/problem/UVA11105 Ciurul pentru numere prime în Z={4k+1}
3641 https://www.luogu.com.cn/problem/UVA11287 Carmichael Numbers https://oeis.org/A002997 https://en.wikipedia.org/wiki/Carmichael_number
Exerciții din secțiunea 4.1 (Lumea operațiilor modulo)
1150 https://www.luogu.com.cn/problem/UVA10212
1284
2115
3708
2720
GCJ Japan 2011 Final B

CF tag https://codeforces.com/problemset?order=BY_RATING_ASC&tags=number+theory
CF tag https://codeforces.com/problemset?order=BY_RATING_ASC&tags=combinatorics

*/
const mod = 1_000_000_007 // 998244353

// https://en.wikipedia.org/wiki/Exponentiation_by_squaring
// Cunoscut x + 1/x = k, calculează x^n + 1/x^n https://www.luogu.com.cn/problem/P9777
// Metoda standard vezi math.matrix.go
// Alte concluzii
// x^2n + 1/x^2n = (x^n + 1/x^n)^2 - 2
// x^(2n+1) + 1/x^(2n+1) = (x^n + 1/x^n) * (x^(n+1) + 1/x^(n+1)) - (x+1/x)
func pow(x, n int) int {
	x %= mod
	res := 1 % mod
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			res = res * x % mod
		}
		x = x * x % mod
	}
	return res
}

func powM(x, n, p int) (res int) {
	x %= p
	res = 1 % p
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			res = res * x % p
		}
		x = x * x % p
	}
	return
}

// Exponențiere la viteza luminii
// https://loj.ac/p/162
func fixedBasePow(x int) func(int) int {
	const B = 1 << 16 // lungimea blocului
	px := [B]int{1}
	for i := 1; i < B; i++ {
		px[i] = px[i-1] * x % mod
	}

	x2 := px[B-1] * x % mod
	px2 := [B]int{1}
	for i := 1; i < B; i++ {
		px2[i] = px2[i-1] * x2 % mod
	}

	// Calculează x^n % mod în O(1)
	pow := func(n int) int {
		return px2[n/B] * px[n%B] % mod
	}
	return pow
}

// Suma progresiei geometrice modulo
// Returnează (x^0 + x^1 + ... + x^n) % mod
// https://atcoder.jp/contests/abc293/tasks/abc293_e
func gp(x, n int) int {
	if n == 0 {
		return 1 % mod
	}
	res := (1 + pow(x, (n+1)/2)) * gp(x, (n-1)/2)
	if n%2 == 0 {
		res += pow(x, n)
	}
	return res % mod
}

// Înmulțire lentă a*b % mod
// Aplicabil când mod depășește intervalul int32
// Există și o variantă cu numere în virgulă mobilă, omisă aici
// https://projecteuler.net/problem=48
func mul(a, b int) (res int) {
	for ; b > 0; b /= 2 {
		if b%2 > 0 {
			res = (res + a) % mod
		}
		a = (a + a) % mod
	}
	return
}

// Returnează floor(log(n) / log(k)), unde k >= 2
// Dacă n < k, returnează 0
// Echivalent cu calculul celui mai mare res care satisface pow(k, res) <= n
func floorLog(n, k int) (res int) {
	for p := 1; p <= n/k; p *= k {
		res++
	}
	return
}

// Returnează ceil(log(n) / log(k)), unde k >= 2
// Dacă n < k, returnează 1
// Echivalent cu calculul celui mai mic res care satisface pow(k, res) >= n
// Notă: log(81) / log(3) = 4.000000000000001
// https://codeforces.com/problemset/problem/1583/F
func ceilLog(n, k int) (res int) {
	for p := 1; p < n; p *= k {
		res++
	}
	return
}

// O altă variantă, poate evita overflow-ul la p*k
func ceilLogSafe(n, k int) (res int) {
	if n == 1 {
		return // sau conform problemei, tratează cazul special n=1
	}
	for p := 1; ; p *= k {
		res++
		if p > (n-1)/k { // p*k >= n (evită overflow)
			return
		}
	}
}

func _(abs func(int) int) {
	/* CMMDC CMMMC conexe
	https://mathworld.wolfram.com/EuclideanAlgorithm.html
	https://en.wikipedia.org/wiki/Euclidean_algorithm
	https://stackoverflow.com/questions/3980416/time-complexity-of-euclids-algorithm
	https://codeforces.com/blog/entry/63771 Tighter time complexity for GCD
	https://codeforces.com/blog/entry/92720 Runtime of finding the GCD of an array
	https://oeis.org/A051010 Triangle T(m,n) giving of number of steps in the Euclidean algorithm for gcd(m,n) with 0<=m<n
	https://oeis.org/A034883 Maximum length of Euclidean algorithm starting with n and any nonnegative i<n
	https://oeis.org/A049826 Suma numărului de iterații pentru GCD(n,i), O(nlogn)

	Probleme de bază
	https://codeforces.com/problemset/problem/1736/B 1200
	https://codeforces.com/problemset/problem/2126/E 1400
	https://codeforces.com/problemset/problem/1920/C 1600

	Factori și CMMDC
	https://codeforces.com/problemset/problem/1034/A 1800

	Divizibilitate și CMMDC
	https://codeforces.com/problemset/problem/1967/B1 1400
	https://codeforces.com/problemset/problem/2126/E 1400 problemă de demonstrație
	https://codeforces.com/problemset/problem/1967/B2 2200

	Metoda scăderii succesive (algoritmul chinezesc GCD)
	GCD(x,y) = GCD(x,y-x)   x<=y
	https://codeforces.com/problemset/problem/1458/A 1600
	https://codeforces.com/problemset/problem/1766/D 1600
	https://codeforces.com/problemset/problem/1295/D 1800
	https://codeforces.com/problemset/problem/2008/G 1800
	https://www.luogu.com.cn/problem/P10031

	De la (1,1) la (n,m), la fiecare pas putem face x += y sau y += x
	Proprietate cheie:
	Dacă x > y, atunci pasul anterior este sigur x += y
	Dacă x < y, atunci pasul anterior este sigur y += x
	Dacă x = y, nu există soluție
	https://codeforces.com/problemset/problem/134/B 1900
	https://leetcode.cn/problems/reaching-points/
	https://leetcode.cn/problems/check-if-point-is-reachable/
	https://leetcode.cn/problems/minimum-moves-to-reach-target-in-grid/

	Tehnici CMMDC: enumerare multipli (complexitate serie armonică)
	https://codeforces.com/problemset/problem/264/B 1500 CMMDC și factori primi
	https://codeforces.com/problemset/problem/1110/C 1500 GCD(x,x+y) = GCD(x,y)
	https://codeforces.com/problemset/problem/1154/G 2200 cel mai mic LCM(ai,aj) din tablou
	https://ac.nowcoder.com/acm/contest/5961/D https://ac.nowcoder.com/discuss/439005 partiții și CMMMC
	SFAT: în general problemele cu CMMMC necesită folosirea CMMMC=x*y/CMMDC pentru a studia proprietățile CMMDC
	todo https://atcoder.jp/contests/abc162/tasks/abc162_e
	     https://atcoder.jp/contests/abc206/tasks/abc206_e

	Construcție
	https://codeforces.com/problemset/problem/1366/D 2000

	todo https://www.luogu.com.cn/problem/P5435 CMMDC rapid bazat pe preprocesarea domeniului de valori

	Numărul de subsecvențe cu CMMDC = 1 https://codeforces.com/problemset/problem/803/F https://ac.nowcoder.com/acm/problem/112055
	Vezi mai jos secțiunea mu

	Oricare două numere din a sunt prime între ele <=> fiecare număr prim divide cel mult un a[i]
	https://codeforces.com/contest/1770/problem/C

	LCM
	https://codeforces.com/problemset/problem/678/C 1600
	https://codeforces.com/gym/105139/problem/L discuție pe cazuri

	todo https://codeforces.com/contest/1462/problem/D soluție O(nlogn)

	Problema Frobenius / Problema monedelor / Teorema Chicken McNugget
	Două monede cu valori a și b, prime între ele, cantitate infinită, cea mai mare valoare care nu poate fi obținută este a*b-a-b
	https://artofproblemsolving.com/wiki/index.php/Chicken_McNugget_Theorem
	https://en.wikipedia.org/wiki/Coin_problem
	https://www.luogu.com.cn/problem/P3951
	https://codeforces.com/contest/1526/problem/B
	- [2979. Cel mai scump produs care nu poate fi cumpărat](https://leetcode.cn/problems/most-expensive-item-that-can-not-be-bought/) (problemă pentru membri)

	Identitatea lui Bézout (Teorema lui Bézout)
	https://en.wikipedia.org/wiki/B%C3%A9zout%27s_identity
	https://codeforces.com/problemset/problem/1982/D 1700
	LC1250 https://leetcode.cn/problems/check-if-it-is-a-good-array/
	https://www.codechef.com/problems/SJ1

	Convoluția CMMDC (GCD Convolution)
	https://codeforces.com/blog/entry/112346
	https://judge.yosupo.jp/problem/gcd_convolution
	https://atcoder.jp/contests/agc038/tasks/agc038_c
	https://codeforces.com/gym/103688/problem/E
	https://codeforces.com/problemset/problem/1884/D
	https://ac.nowcoder.com/acm/contest/73854/G

	*/

	gcd := func(a, b int) int {
		for a != 0 {
			a, b = b%a, a
		}
		return b
	}

	lcm := func(a, b int) int { return a / gcd(a, b) * b }

	// CMMMC-ul primelor n numere https://oeis.org/A003418 a(n) = lcm(1,...,n) ~ exp(n)
	// https://codeforces.com/problemset/problem/1485/D
	// https://codeforces.com/problemset/problem/1542/C
	// https://codeforces.com/problemset/problem/1603/A
	// https://codeforces.com/problemset/problem/2167/D estimarea complexității temporale
	// https://atcoder.jp/contests/arc110/tasks/arc110_a
	// 
	// a(n)/a(n-1) = https://oeis.org/A014963
	//     Suma prefixelor https://oeis.org/A072107 https://ac.nowcoder.com/acm/contest/7607/A
	// LCM(2, 4, 6, ..., 2n) https://oeis.org/A051426
	// Mangoldt Function https://mathworld.wolfram.com/MangoldtFunction.html
	// Numărul de factori ai lui a(n): d(lcm(1,...,n)) https://oeis.org/A056793
	//     Aceasta este și numărul de tipuri diferite de CMMMC-uri ale submulțimilor lui 1~n
	// O altă metodă de aducere la același numitor: o altă soluție pentru „Sistemul de drenaj" https://zxshetzy.blog.luogu.org/ling-yi-zhong-tong-fen
	// https://oeis.org/A000793	Landau's function g(n): largest order of permutation of n elements
	//                          Equivalently, largest LCM of partitions of n
	lcms := []int{
		0, 1, 2, 6, 12, 60, 60, 420, 840, 2520, 2520, // 10
		27720, 27720, 360360, 360360, 360360, 720720, 12252240, 12252240, 232792560, 232792560, // 20
		232792560, 232792560, // 22 (int32)
		5354228880, 5354228880, 26771144400, 26771144400, 80313433200, 80313433200, 2329089562800, 2329089562800, // 30
		72201776446800, 144403552893600, 144403552893600, 144403552893600, 144403552893600, 144403552893600, 5342931457063200, 5342931457063200, 5342931457063200, 5342931457063200, // 40
		219060189739591200, 219060189739591200, // 9419588158802421600,
	}

	// Statistici privind proprietățile CMMDC
	// NOTĂ: Pentru orice secvență ne-negativă, CMMDC-ul primelor i numere este o secvență descrescătoare și are cel mult O(logMax) valori distincte
	//       Aplicație: https://codeforces.com/problemset/problem/1210/C
	// #{(a,b) | 1<=a<=b<=n, gcd(a,b)=1}   https://oeis.org/A002088
	//     = ∑phi(i)
	// #{(a,b) | 1<=a,b<=n, gcd(a,b)=1}   https://oeis.org/A018805
	//     = 2*(∑phi(i))-1
	//     = 2*A002088(n)-1
	// #{(a,b) | 1<=a,b<=n, gcd(a,b) is prime}  https://www.luogu.com.cn/problem/P2568 conversie în phi
	// #{(a,b,c) | 1<=a,b,c<=n, gcd(a,b,c)=1}   https://oeis.org/A071778
	//     = ∑mu(i)*floor(n/i)^3
	// #{(a,b,c,d) | 1<=a,b,c,d<=n, gcd(a,b,c,d)=1}   https://oeis.org/A082540
	//     = ∑mu(i)*floor(n/i)^4
	// Demonstrație vezi mai jos [Inversiunea Möbius]

	// Sume legate de CMMDC
	// Demonstrația necesită funcția Möbius, vezi trucurile din apropierea secțiunii [Inversiunea Möbius]
	// ∑gcd(n,i) = ∑{d|n}d*phi(n/d)          https://oeis.org/A018804 https://www.luogu.com.cn/problem/P2303
	//     Formula mai simplificată vezi blogul PinkRabbit https://www.cnblogs.com/PinkRabbit/p/8278728.html
	// ∑n/gcd(n,i) = ∑{d|n}d*phi(d)          https://oeis.org/A057660
	// ∑∑gcd(i,j) = ∑phi(i)*(floor(n/i))^2   https://oeis.org/A018806   https://www.luogu.com.cn/problem/P2398
	// ∑∑gcd(i,j) j<=i   = (1/2)∑phi(i)*floor(n/i)*(floor(n/i)+1)    https://oeis.org/A272718
	// ∑∑gcd(i,j) j<i    = (A018806(n) - n*(n+1)/2) / 2    https://oeis.org/A178881
	//     https://www.luogu.com.cn/problem/P1390
	//     Exemplul 2-9 din Ghidul de Antrenament, UVa11426 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=26&page=show_problem&problem=2421
	// ∑∑∑gcd(i,j,k) = ∑phi(i)*(floor(n/i))^3   https://ac.nowcoder.com/acm/contest/7608/B
	// Demonstrație vezi mai jos [Inversiunea Möbius]

	// Statistici privind proprietățile CMMMC
	// https://oeis.org/A048691 #{(a,b) | lcm(a,b)=n}, echivalent cu #{(x,y) | x|n, y|n, gcd(x,y)=1}
	//     = d(n^2)
	//     = (2*e1+1)(2*e2+1)...(2*ek+1), unde ei este puterea celui de-al i-lea număr prim în descompunerea în factori primi a lui n
	// https://oeis.org/A018892 #{(a,b) | a<=b, lcm(a,b)=n}, echivalent cu #{(x,y) | x|n, y|n, x<=y, gcd(x,y)=1}
	//     = (d(n^2)+1)/2
	//     = ((2*e1+1)(2*e2+1)...(2*ek+1) + 1) / 2, unde ei este puterea celui de-al i-lea număr prim în descompunerea în factori primi a lui n
	//     Number of ways to write 1/n as a sum of exactly 2 unit fractions
	//     Number of divisors of n^2 less than or equal to n
	//     Exercițiul 2.10 din Ghidul de Antrenament, UVa10892 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=20&page=show_problem&problem=1833
	// https://oeis.org/A182082 Suma prefixelor lui A018892
	//     https://projecteuler.net/problem=379
	//     https://zhenweiliu.gitee.io/blog/2019/08/05/Project-Euler-Problem-379-Least-common-multiple-count/

	// Sume legate de CMMMC
	// ∑lcm(n,i) = n*(1+∑{d|n}d*phi(d))/2 = n*(1+A057660(n))/2   https://oeis.org/A051193
	// ∑lcm(n,i)/n = A051193(n)/n = (1+∑{d|n}d*phi(d))/2 = (1+A057660(n))/2   https://oeis.org/A057661
	// ∑∑lcm(i,j)   https://oeis.org/A064951

	// Principiul includerii-excluderii pentru multipli
	// O(n + UlogU), U=max(a)
	// LC3312 https://leetcode.cn/problems/sorted-gcd-pair-queries/ numără apariția CMMDC-ului tuturor perechilor din a
	// - https://www.codechef.com/problems/KGCD 3056 dificultatea constă în afișarea soluției
	// - https://discuss.codechef.com/t/KGCD-editorial/
	// https://codeforces.com/problemset/problem/803/F 2000 subsecvențe EDU20
	// https://codeforces.com/problemset/problem/990/G 2400 căi în arbore EDU45
	// https://codeforces.com/problemset/problem/1043/F 2500 numără apariția CMMDC-ului tuturor subsecvențelor de mărime k din a
	countGCD := func(a []int) []int {
		mx := slices.Max(a)
		cntX := make([]int, mx+1)
		for _, x := range a {
			cntX[x]++
		}

		// Mai jos se calculează numărul de apariții ale CMMDC-ului tuturor subsecvențelor de mărime k=2 din a
		cntG := make([]int, mx+1)
		for i := mx; i > 0; i-- {
			c := 0
			for j := i; j <= mx; j += i {
				c += cntX[j]
				cntG[i] -= cntG[j] // perechile cu CMMDC 2i, 3i, 4i,... nu trebuie contorizate
			}
			cntG[i] += c * (c - 1) / 2 // alegem 2 din c numere, formând c*(c-1)/2 perechi
		}

		return cntG
	}

	// Numără câte valori distincte de CMMDC există în sub-tablouri
	// Cod și probleme vezi bitOpTrick din bits.go

	// Numără câte valori distincte de CMMDC există în toate subsecvențele tabloului, complexitate O(Clog^2C)
	// LC1819 https://leetcode.cn/problems/number-of-different-subsequences-gcds/
	// Soluția mea https://leetcode.cn/problems/number-of-different-subsequences-gcds/solution/ji-bai-100mei-ju-gcdxun-huan-you-hua-pyt-get7/
	countDifferentSubsequenceGCDs := func(a []int) (ans int) {
		const mx int = 4e5 //
		has := [mx + 1]bool{}
		for _, v := range a {
			has[v] = true
		}
		for i := 1; i <= mx; i++ {
			g := 0
			for j := i; j <= mx && g != i; j += i { // enumerăm multiplii lui i: j
				if has[j] { // dacă j există în nums
					g = gcd(g, j) // actualizăm cel mai mare divizor comun
				}
			}
			if g == i { // am găsit un răspuns
				ans++
			}
		}
		return
	}

	// Triplete pitagoreice primitive (Primitive Pythagorean Triples)
	// https://en.wikipedia.org/wiki/Pythagorean_triple
	// Tripletul 3-4-5: formula pentru generarea tripletelor pitagoreice https://zhuanlan.zhihu.com/p/1978057341963368012
	//
	// https://leetcode.cn/problems/count-square-sum-triples/
	// https://codeforces.com/gym/106215/problem/L
	// https://codeforces.com/problemset/problem/60/D 2500
	ppt := func(n int) {
		for i := 1; i*(i+2) <= n; i += 2 {
			// Notă: este mai bine să enumerăm întâi i, apoi j mai mare, în acest caz și a și b sunt crescătoare
			// Dacă enumerăm întâi j mare, apoi i mic, atunci a și b au monotonicități opuse, condiția de buclă de mai jos e greu de scris
			// Condiția de buclă: a <= n și b <= n, c fără limitare
			// Dacă c <= n, devine i*i+j*j <= n*2
			for j := i + 2; i*j <= n && j*j-i*i <= n*2; j += 2 {
				if gcd(i, j) > 1 {
					continue
				}
				a := i * j           // cateta impară
				b := (j*j - i*i) / 2 // cateta pară
				c := (i*i + j*j) / 2 // ipotenuză

				_ = []any{a, b, c}
			}
		}
	}

	//

	// Fracții în forma cea mai simplă
	// https://codeforces.com/problemset/problem/1468/F
	type frac struct{ num, den int }

	// Dacă există numere negative, trebuie să luăm valoarea absolută a lui g
	makeFrac := func(a, b int) frac { g := gcd(a, b); return frac{a / g, b / g} }

	// Compară două fracții (în formă simplificată)
	// Fără a folosi precizie mare, numere în virgulă mobilă etc.
	// Ideea centrală este să scriem a și b ca fracții continue și să le comparăm pas cu pas
	// Complexitate O(log)
	lessFrac := func(a, b frac) bool {
		// Dacă se garantează că a și b sunt pozitive, aceste if-uri dinaintea for pot fi eliminate
		if a == b {
			return false
		}
		if a.num == 0 {
			return b.num > 0
		}
		if b.num == 0 {
			return a.num < 0
		}
		if a.num > 0 != (b.num > 0) {
			return a.num < b.num
		}
		if a.num < 0 { // b.num < 0
			a, b = frac{-b.num, b.den}, frac{-a.num, a.den}
		}
		for {
			if a.den == 0 {
				return false
			}
			if b.den == 0 {
				return true
			}
			da, db := a.num/a.den, b.num/b.den
			if da != db {
				return da < db
			}
			a, b = frac{b.den, b.num - db*b.den}, frac{a.den, a.num - da*a.den}
		}
	}

	// 类欧几里得算法
	// ∑⌊(ai+b)/m⌋, i in [0,n-1]
	// https://oi-wiki.org/math/euclidean/
	// todo https://www.luogu.com.cn/blog/AlanWalkerWilson/Akin-Euclidean-algorithm-Basis
	//      https://www.luogu.com.cn/blog/Shuchong/qian-tan-lei-ou-ji-li-dei-suan-fa
	//      万能欧几里得算法 https://www.luogu.com.cn/blog/ILikeDuck/mo-neng-ou-ji-li-dei-suan-fa
	//
	// 模板题 https://atcoder.jp/contests/practice2/tasks/practice2_c
	//       https://www.luogu.com.cn/problem/P5170
	//       https://loj.ac/p/138
	// todo https://codeforces.com/problemset/problem/1182/F
	//  https://codeforces.com/problemset/problem/1098/E
	floorSum := func(n, m, a, b int) (res int) {
		if a < 0 {
			a2 := a%m + m
			res -= n * (n - 1) / 2 * ((a2 - a) / m)
			a = a2
		}
		if b < 0 {
			b2 := b%m + m
			res -= n * ((b2 - b) / m)
			b = b2
		}
		for {
			if a >= m {
				res += n * (n - 1) / 2 * (a / m)
				a %= m
			}
			if b >= m {
				res += n * (b / m)
				b %= m
			}
			yMax := a*n + b
			if yMax < m {
				break
			}
			n = yMax / m
			b = yMax % m
			m, a = a, m
		}
		return
	}

	sqCheck := func(a int) bool { r := int(math.Round(math.Sqrt(float64(a)))); return r*r == a }
	cubeCheck := func(a int) bool { r := int(math.Round(math.Cbrt(float64(a)))); return r*r*r == a }
	// 平方数开平方
	sqrt := func(a int) int {
		r := int(math.Round(math.Sqrt(float64(a))))
		if r*r == a {
			return r
		}
		return -1
	}
	// 立方数开立方
	cbrt := func(a int) int {
		r := int(math.Round(math.Cbrt(float64(a))))
		if r*r*r == a {
			return r
		}
		return -1
	}

	// Returnează ultima intrare din tabelul de diferențe
	// return the bottom entry in the difference table
	// O altă metodă este să folosești formula ∑(-1)^i * C(n,i) * a_i, i=0..n-1
	bottomDiff := func(a []int) int {
		for ; len(a) > 1; a = a[:len(a)-1] {
			for i := 0; i+1 < len(a); i++ {
				a[i] = a[i+1] - a[i]
			}
		}
		return a[0]
	}

	/* Numere Prime și Descompunerea în Factori Primi */

	// n/2^k https://oeis.org/A000265
	// Suma prefixelor lui A000265 https://oeis.org/A135013
	// a(n) = Sum_{k>=1} (round(n/2^k))^2

	// Tabel de numere prime https://oeis.org/A000040
	// primes[i]%10 https://oeis.org/A007652
	// 10-primes[i]%10 https://oeis.org/A072003
	// p-1 https://oeis.org/A006093
	// p+1 https://oeis.org/A008864
	// p^2+p+1 https://oeis.org/A060800 = sigma(p^2)
	// prime index prime https://oeis.org/A006450
	primes := []int{ // preprocesarea măștii vezi mai jos
		2, 3, 5, 7, 11,
		13, 17, 19, 23, 29,
		31, 37, 41, 43, 47,
		53, 59, 61, 67, 71,
		73, 79, 83, 89, 97, // între 1~100 există 25 de numere prime
		101, 103, 107, 109, 113,
		127, 131, 137, 139, 149,
		151, 157, 163, 167, 173,
		179, 181, 191, 193, 197,
		199, // între 1~200 există 46 de numere prime
		211, 223, 227, 229,
		233, 239, 241, 251, 257,
		263, 269, 271, 277, 281,
		283, 293, // între 1~300 există 62 de numere prime
		// Aceasta înseamnă că numerele prime (indicii lor) din intervalul 1~300 pot fi comprimate într-un întreg de 64 de biți
		307, 311, 313, 317, 331, 337, 347, 349, 353, 359, 367, 373, 379, 383, 389, 397,
		401, 409, 419, 421, 431, 433, 439, 443, 449, 457, 461, 463, 467, 479, 487, 491, 499,
		503, 509, 521, 523, 541, 547, 557, 563, 569, 571, 577, 587, 593, 599,
		601, 607, 613, 617, 619, 631, 641, 643, 647, 653, 659, 661, 673, 677, 683, 691,
		701, 709, 719, 727, 733, 739, 743, 751, 757, 761, 769, 773, 787, 797,
		809, 811, 821, 823, 827, 829, 839, 853, 857, 859, 863, 877, 881, 883, 887,
		907, 911, 919, 929, 937, 941, 947, 953, 967, 971, 977, 983, 991, 997, /* #=168 */
		1009, 1013, 1019, 1021, 1031, 1033, 1039, 1049, 1051, 1061, 1063, 1069, 1087, 1091, 1093, 1097,
		1103, 1109, 1117, 1123, 1129, 1151, 1153, 1163, 1171, 1181, 1187, 1193,
		1201, 1213, 1217, 1223, 1229, 1231, 1237, 1249, 1259, 1277, 1279, 1283, 1289, 1291, 1297,
		1301, 1303, 1307, 1319, 1321, 1327, 1361, 1367, 1373, 1381, 1399,
		1409, 1423, 1427, 1429, 1433, 1439, 1447, 1451, 1453, 1459, 1471, 1481, 1483, 1487, 1489, 1493, 1499,
		1511, 1523, 1531, 1543, 1549, 1553, 1559, 1567, 1571, 1579, 1583, 1597,
		1601, 1607, 1609, 1613, 1619, 1621, 1627, 1637, 1657, 1663, 1667, 1669, 1693, 1697, 1699,
		1709, 1721, 1723, 1733, 1741, 1747, 1753, 1759, 1777, 1783, 1787, 1789,
		1801, 1811, 1823, 1831, 1847, 1861, 1867, 1871, 1873, 1877, 1879, 1889,
		1901, 1907, 1913, 1931, 1933, 1949, 1951, 1973, 1979, 1987, 1993, 1997, 1999, /* #=303 */
	}

	{
		// Comprimarea numerelor prime dintr-un interval mic
		// Squarefree numbers https://oeis.org/A005117
		const mx = 30
		primeMask := [mx + 1]int{}
		for i := 2; i <= mx; i++ {
			for j, p := range primes {
				if i%p == 0 {
					//if i%(p*p) == 0 { primeMask[i] = -1; break } // are factor pătrat
					primeMask[i] |= 1 << j // adaugă j la mulțime
				}
			}

			// Varianta care păstrează doar factorii primi cu exponent impar
			// https://codeforces.com/problemset/problem/895/C 2000
			x := i
			for j, p := range primes {
				for ; x%p == 0; x /= p {
					primeMask[i] ^= 1 << j
				}
			}
		}
	}

	// Al 10^k-lea număr prim
	// https://oeis.org/A006988
	// Suplimentar: numerele prime de pe pozițiile 1e5, 2e5, 3e5, ..., 1e6
	// 1299709, 2750159, 4256233, 5800079, 7368787, 8960453, 10570841, 12195257, 13834103, 15485863
	primes10k := []int{
		2, 29, 541, 7919, // k=3
		104729, 1299709, 15485863, // k=6
		179424673, 2038074743, 22801763489, // k=9
		252097800623, 2760727302517, 29996224275833, // k=12
		323780508946331, 3475385758524527, 37124508045065437, // k=15
		394906913903735329, 4185296581467695669,
	}

	// map{numărul de prime < 10^n: cel mai mare prim < 10^n} https://oeis.org/A006880 https://oeis.org/A003618   10^n-a(n): https://oeis.org/A033874
	primes10 := map[int]int{
		4:         7,
		25:        97,
		168:       997, // 1e3
		1229:      9973,
		9592:      99991,
		78498:     999983, // 1e6
		664579:    9999991,
		5761455:   99999989,
		50847534:  999999937, // 1e9
		455052511: 9999999967,
	}

	// Cel mai mic prim > 10^n https://oeis.org/A090226 https://oeis.org/A003617    a(n)-10^n: https://oeis.org/A033873
	primes10_ := []int{
		2,
		11,
		101,
		1009, // 1e3
		10007,
		100003,
		1000003, // 1e6
		10000019,
		100000007,
		1000000007, // 1e9
		10000000019,
		100000000003,
		1000000000039, // 1e12
		10000000000037,
		100000000000031,
		1000000000000037, // 1e15
		10000000000000061,
		100000000000000003,
		1000000000000000003, // 1e18
		//10000000000000000051,
	}

	/* Statistici privind proprietățile numerelor prime

	Counting primes
	https://en.wikipedia.org/wiki/Meissel%E2%80%93Lehmer_algorithm
	https://oi-wiki.org/math/meissel-lehmer/
	https://www.zhihu.com/question/29580448
	O(n^(2/3)log^(1/3)(n)) https://codeforces.com/blog/entry/91632

	Mulțimea puterilor numerelor prime {p^k} https://oeis.org/A000961
	Complement https://oeis.org/A024619
	Exponential of Mangoldt function https://oeis.org/A014963

	Suma prefixelor numerelor prime https://oeis.org/A007504
	a(n) ~ n^2 * log(n) / 2
	a(n)^2 - a(n-1)^2 = A034960(n)
	EXTRA: divide odd numbers into groups with prime(n) elements and add together https://oeis.org/A034960
		Suma prefixelor care sunt tot numere prime https://oeis.org/A013918 indicii corespunzători ai sumelor prefixelor https://oeis.org/A013916
	Sumă alternată https://oeis.org/A008347

	Produsul prefixelor numerelor prime prime(n)# https://oeis.org/A002110
	the least number with n distinct prime factors
	2, 6, 30, 210, 2310, 30030, 510510, 9699690, 223092870, /9/
	6469693230, 200560490130, 7420738134810, 304250263527210, 13082761331670030, 614889782588491410

	Distanța dintre numere prime prime gap https://en.wikipedia.org/wiki/Prime_gap https://oeis.org/A001223
	Positions of records https://oeis.org/A002386 https://oeis.org/A005669
	Values of records https://oeis.org/A005250
	Gap medie https://oeis.org/A286888 a(n)= floor((prime(n) - 2)/(n - 1))
	Probleme conexe https://www.luogu.com.cn/problem/P6104 https://class.luogu.com.cn/classroom/lgr69
	Kick Start 2021 Round B Consecutive Primes https://codingcompetitions.withgoogle.com/kickstart/round/0000000000435a5b/000000000077a8e6
	Numbers whose distance to the closest prime number is a prime number https://oeis.org/A160666

	Numere prime gemene https://en.wikipedia.org/wiki/Twin_prime https://oeis.org/A001359 https://oeis.org/A006512 https://oeis.org/A077800
	https://oeis.org/A113274 Record gaps between twin primes
		Upper bound: gaps between twin primes are smaller than 0.76*(log p)^3, where p is the prime at the end of the gap.
	https://oeis.org/A113275 Lesser of twin primes for which the gap before the following twin primes is a record

	Prime k-tuple https://en.wikipedia.org/wiki/Prime_k-tuple
	Prime constellations / diameter https://en.wikipedia.org/wiki/Prime_k-tuple#Prime_constellations https://oeis.org/A008407
	Cousin prime https://en.wikipedia.org/wiki/Cousin_prime https://oeis.org/A023200
	Sexy prime https://en.wikipedia.org/wiki/Sexy_prime https://oeis.org/A023201
	Prime triplet https://en.wikipedia.org/wiki/Prime_triplet https://oeis.org/A098420
	Primes in arithmetic progression https://en.wikipedia.org/wiki/Primes_in_arithmetic_progression

	First Hardy–Littlewood conjecture https://en.wikipedia.org/wiki/First_Hardy%E2%80%93Littlewood_conjecture
	Second Hardy–Littlewood conjecture https://en.wikipedia.org/wiki/Second_Hardy%E2%80%93Littlewood_conjecture A doua conjectură Hardy-Littlewood

	https://oeis.org/A007918 Least prime >= n (version 1 of the "next prime" function)
	https://oeis.org/A007920 Smallest number k such that n + k is prime

	Orice diferență dintre numere prime https://oeis.org/A030173
	非Orice diferență dintre numere prime https://oeis.org/A007921

	Transformata binomială inversă a numerelor prime Inverse binomial transform of primes https://oeis.org/A007442

	Suma prefixelor numerelor compuse https://oeis.org/A053767

	Produsul prefixelor numerelor compuse Compositorial number https://oeis.org/A036691

	Numere compuse neadiacente cu numere prime https://oeis.org/A079364

	Semi-prime https://oeis.org/A001358 numite și numere prime duble / numere cvasi-prime de gradul doi Semiprimes (or biprimes): products of two primes
	https://en.wikipedia.org/wiki/Semiprime
	https://en.wikipedia.org/wiki/Almost_prime
	非平方Semi-prime https://oeis.org/A006881 Squarefree semiprimes: Numbers that are the product of two distinct primes.

	Numere prime absolute https://oeis.org/A003459 cifrele pot fi permutate în orice ordine, rezultatul fiind tot număr prim
	https://en.wikipedia.org/wiki/Permutable_prime

	Conjectura lui Goldbach: orice număr par mai mare decât 2 poate fi exprimat ca suma a două numere prime.
	Cel mai mic număr prim în descompunerea unui număr par Goldbach’s conjecture https://oeis.org/A020481
	Conjecture: a(n) ~ O(√n)
	https://en.wikipedia.org/wiki/Goldbach%27s_conjecture
		Positions of records https://oeis.org/A025018
		Values of records https://oeis.org/A025019
		1e9 cel mai mare fiind a(721013438) = 1789
		2e9 cel mai mare fiind a(1847133842) = 1861
	https://codeforces.com/problemset/problem/735/D
	Împarte numerele 1~n în grupuri astfel încât suma fiecărui grup să fie număr prim https://codeforces.com/problemset/problem/45/G
		Această problemă necesită a(n) ~ O(√n)

	Conjectura lui Legendre - între două pătrate consecutive există cel puțin un număr prim Legendre’s conjecture
	https://en.wikipedia.org/wiki/Legendre%27s_conjecture
	Number of primes between n^2 and (n+1)^2 https://oeis.org/A014085
	Number of primes between n^3 and (n+1)^3 https://oeis.org/A060199

	伯特兰-切比雪夫定理 - n ~ 2n 之间至少有一个质数 Bertrand's postulate
	https://en.wikipedia.org/wiki/Bertrand%27s_postulate
	Number of primes between n and 2n (inclusive) https://oeis.org/A035250
	Number of primes between n and 2n exclusive https://oeis.org/A060715
	n ~ 1.5n https://codeforces.com/contest/1178/problem/D

	Least k such that H(k) > n, where H(k) is the harmonic number ∑{i=1..k} 1/i
	https://oeis.org/A002387
	https://oeis.org/A004080

		a(n) = smallest prime p such that ∑{primes q = 2, ..., p} 1/q exceeds n
		5, 277, 5_195_977, 1801241230056600523
		https://oeis.org/A016088 pi
		https://oeis.org/A046024 i

	a(n) = largest m such that the harmonic number H(m)= ∑{i=1..m} 1/i is < n
	https://oeis.org/A115515

		a(n) = largest prime p such that ∑{primes q = 2, ..., p} 1/q does not exceed n
		3, 271, 5_195_969, 1801241230056600467
		https://oeis.org/A223037

	https://oeis.org/A000043 Mersenne exponents: primes p such that 2^p - 1 is prime. Then 2^p - 1 is called a Mersenne prime

	*/

	// Verifică dacă un număr este prim
	isPrime := func(n int) bool {
		for i := 2; i*i <= n; i++ {
			if n%i == 0 {
				return false
			}
		}
		return n >= 2
	}
	// https://www.luogu.com.cn/problem/U82118
	isPrime = func(n int) bool { return big.NewInt(int64(n)).ProbablyPrime(0) }

	// O(sqrt n / log n)
	// Necesită preprocesare sqrt U din numere prime
	// https://leetcode.cn/problems/sum-of-largest-prime-substrings/solutions/3685356/pan-duan-zhi-shu-pythonjavacgo-by-endles-0w8f/
	isPrimeFaster := func(n int, mx int, isP []bool, primes []int) bool {
		if n <= mx {
			return isP[n]
		}
		for _, p := range primes {
			if p*p > n {
				break
			}
			if n%p == 0 {
				return false
			}
		}
		return true
	}

	// Verifică primalitate + calculează cel mai mare factor prim
	// Mai întâi folosește algoritmul Pollard-Rho pentru a găsi un factor, apoi calculează recursiv cel mai mare factor prim
	// https://zhuanlan.zhihu.com/p/267884783
	// https://www.luogu.com.cn/problem/P4718
	pollardRho := func(n int) int {
		if n == 4 {
			return 2
		}
		if isPrime(n) {
			return n
		}
		mul := func(a, b int) (res int) {
			for ; b > 0; b >>= 1 {
				if b&1 == 1 {
					res = (res + a) % n
				}
				a = (a + a) % n
			}
			return
		}
		for {
			c := 1 + rand.Intn(n-1)
			f := func(x int) int { return (mul(x, x) + c) % n }
			for t, r := f(0), f(f(0)); t != r; t, r = f(t), f(f(r)) {
				if d := gcd(abs(t-r), n); d > 1 {
					return d
				}
			}
		}
	}
	{
		cacheGPF := map[int]int{}
		var gpf func(int) int
		gpf = func(x int) (res int) {
			if cacheGPF[x] > 0 {
				return cacheGPF[x]
			}
			defer func() { cacheGPF[x] = res }()
			p := pollardRho(x)
			if p == x {
				return p
			}
			return max(gpf(p), gpf(x/p))
		}
	}

	// Preprocesare: numerele prime din intervalul [2,mx]
	// Ciurul lui Eratostene Sieve of Eratosthenes
	// Acest algoritm arată că: numărul mediu de factori primi ai primelor n numere este de ordinul O(loglogn)
	// https://en.wikipedia.org/wiki/Sieve_of_Eratosthenes
	// https://oeis.org/A055399 Number of stages of sieve of Eratosthenes needed to identify n as prime or composite
	// https://oeis.org/A230773 Minimum number of steps in an alternate definition of the Sieve of Eratosthenes needed to identify n as prime or composite
	// Numărul de numere prime π(n) https://oeis.org/A000720
	//         π(10^n) https://oeis.org/A006880
	//         4, 25, 168, 1229, 9592, 78498, 664579, 5761455, 50847534, /* 1e9 */
	//         455052511, 4118054813, 37607912018, 346065536839, 3204941750802, 29844570422669, 279238341033925, 2623557157654233, 24739954287740860, 234057667276344607,
	// https://codeforces.com/problemset/problem/2104/D 1400
	// https://codeforces.com/problemset/problem/576/A 1500
	// https://codeforces.com/problemset/problem/1646/E 2200
	// https://codeforces.com/problemset/problem/73/E 2400 transformare
	sieve := func() {
		const mx int = 1e6
		primes := []int{}
		pid := [mx + 1]int{-1, -1}
		for i := 2; i <= mx; i++ {
			if pid[i] == 0 {
				primes = append(primes, i)
				pid[i] = len(primes)
				for j := i * i; j <= mx; j += i {
					pid[j] = -1
				}
			}
		}

		// După preprocesarea numerelor prime, se poate folosi O(√x/logx) pentru descompunerea în factori primi    factorizeFast
		// 预处理 sqrt(mx) din numere prime
		// https://codeforces.com/problemset/problem/1771/C 1600
		// https://www.lanqiao.cn/problems/6281/learning/?contest_id=146
		primeDivisors := func(x int) (ps []int) {
			// Dacă depășește timpul, încearcă să schimbi în int32
			for _, p := range primes {
				//if x == 1 {
				//	break
				//}
				if x%p > 0 {
					continue
				}
				//e := 1
				for x /= p; x%p == 0; x /= p {
					//e++
				}
				ps = append(ps, p)
			}
			if x > 1 {
				//e := 1
				ps = append(ps, x)
			}
			return
		}
		_ = primeDivisors

		// Sau, dacă doar vrei să marchezi
		np := [mx + 1]bool{true, true}
		for i := 2; i*i <= mx; i++ {
			if !np[i] {
				for j := i * i; j <= mx; j += i {
					np[j] = true
				}
			}
		}

		// EXTRA: pi(n), the number of primes <= n https://oeis.org/A000720
		pi := [mx + 1]int{}
		for i := 2; i <= mx; i++ {
			pi[i] = pi[i-1]
			if pid[i] > 0 {
				pi[i]++
			}
		}
	}

	// Poate fi calculat și direct
	// https://leetcode.cn/problems/find-the-count-of-numbers-which-are-not-special/
	allPi := func() {
		const mx int = 1e6
		pi := [mx + 1]int{}
		for i := 2; i <= mx; i++ {
			if pi[i] == 0 {
				pi[i] = pi[i-1] + 1
				for j := i * i; j <= mx; j += i {
					pi[j] = -1
				}
			} else {
				pi[i] = pi[i-1]
			}
		}
	}

	// Ciur liniar / Ciurul lui Euler
	// Fiecare număr compus este marcat de LPF-ul său (când ajungem la i = număr compus/LPF, marcăm aceste numere compuse)
	// 参考 https://oi-wiki.org/math/sieve/ 以及进阶指南 pp.136-137
	// mx = 3e7 时比埃氏筛大约快 100ms https://codeforces.com/problemset/submission/986/206447142
	//                              https://codeforces.com/problemset/submission/986/206445786
	// https://www.luogu.com.cn/problem/P3383
	sieveEuler := func() {
		const mx int = 1e7
		primes := []int{}
		pid := [mx + 1]int{-1, -1}
		for i := 2; i <= mx; i++ {
			if pid[i] == 0 {
				pid[i] = len(primes) + 1
				primes = append(primes, i)
			}
			for _, p := range primes {
				if p*i > mx {
					break
				}
				pid[p*i] = -1
				if i%p == 0 { // Numerele compuse marcate de "prim*i" de mai târziu, LPF-ul lor nu este acel prim, trebuie să ieși la timp pentru a evita marcarea repetată
					break
				}
			}
		}
	}

	// Șablonul general al sitei liniare (Euler)
	// Notează f(n) ca funcție multiplicativă
	// Care satisface: 1. f(p) = p ...
	//                2. f(p^(k+1)) = f(p^k) ... p
	//                3. f(x*p) = f(x) ... p (p nu este factor al lui x)
	// Un exemplu tipic vezi mai jos metoda de calculare a lui σ(n) cu sita liniară
	// https://codeforces.com/contest/1512/problem/G
	// https://codeforces.com/gym/103107/problem/F
	// i^N 的异或和 https://ac.nowcoder.com/acm/problem/112055
	// 
	// O proprietate utilă: funcția sumă a unei funcții multiplicative este de asemenea o funcție multiplicativă
	// https://codeforces.com/problemset/problem/757/E 2500
	sieveEulerTemplate := func() []int {
		const mx int = 1e7
		f := make([]int, mx+1)
		f[1] = 1 //
		vis := make([]bool, mx+1)
		primes := []int{}
		for i := 2; i <= mx; i++ {
			if !vis[i] {
				// 1: p
				f[i] = i
				primes = append(primes, i)
			}
			for _, p := range primes {
				v := p * i
				if v > mx {
					break
				}
				vis[v] = true
				if i%p == 0 {
					// 2: p^(k+1) <- p^k
					f[v] = f[i] * p
					break
				}
				// 3: x*p <- x și factorii primi ai lui x nu conțin p
				f[v] = f[i] * p
			}
		}
		return f
	}

	// Metoda sitei pe interval
	// Preprocesează toate numerele prime din [2,√R], pentru a sita numerele prime din intervalul [L,R]
	// https://www.luogu.com.cn/problem/P1835 http://poj.org/problem?id=2689
	// https://atcoder.jp/contests/abc412/tasks/abc412_e

	// todo 多组数据下的记忆化质因数分解 https://codeforces.com/contest/1512/submission/112590495

	// Descompunerea în factori primi (versiune completă) prime factorization
	// Returnează numerele prime descompuse și exponenții lor
	// Preprocesarea numerelor prime din [2,√MX] poate accelera acest proces
	// https://mathworld.wolfram.com/PrimeFactorization.html
	// todo 更高效的算法 - Pollard's Rho
	// https://oeis.org/A007814 Puterea lui 2 în descompunerea în factori primi a lui n
	// https://oeis.org/A087436 Suma puterilor altor factori decât 2 în descompunerea în factori primi a lui n
	// https://oeis.org/A052409 GCD-ul tuturor exponenților e
	// - https://codeforces.com/problemset/problem/1646/E 2200
	// https://oeis.org/A028234 If n = p_1^e_1 * ... * p_k^e_k, p_1 < ... < p_k primes, then a(n) = n/p_1^e_1 (with a(1) = 1)
	type factor struct {
		p  int
		e  int
		pe int // p^e
	}
	factorize := func(x int) (factors []factor) {
		for i := 2; i*i <= x; i++ {
			if x%i > 0 {
				continue
			}
			e := 1
			pe := i
			for x /= i; x%i == 0; x /= i {
				e++
				pe *= i
			}
			factors = append(factors, factor{i, e, pe})
		}
		if x > 1 {
			factors = append(factors, factor{x, 1, x})
		}
		return
	}

	// 利用质数加速分解
	// 见 primeDivisors

	// 质因数分解（质数及其幂次）prime factorization
	// LC2507 https://leetcode.cn/problems/smallest-value-after-replacing-with-sum-of-prime-factors/
	// LC2584 https://leetcode.cn/problems/split-the-array-to-make-coprime-products/
	// https://codeforces.com/problemset/problem/1881/D 1300
	// https://codeforces.com/problemset/problem/1228/C 1700
	// https://codeforces.com/problemset/problem/1878/F 1900
	primeDivisors := func(x int) (primes []int) {
		for i := 2; i*i <= x; i++ {
			if x%i > 0 {
				continue
			}
			//e := 1
			for x /= i; x%i == 0; x /= i {
				//e++
			}
			primes = append(primes, i)
		}
		if x > 1 {
			//e := 1
			primes = append(primes, x)
		}
		return
	}

	// 质因数分解（加速：跳过偶数）prime factorization
	// 在 1e15 下比上面快大概 150ms
	// https://codeforces.com/contest/1334/submission/143919621
	// https://codeforces.com/contest/1334/submission/143919683
	primeDivisors2 := func(x int) (primes []int) {
		if x&1 == 0 {
			primes = append(primes, 2)
			x /= x & -x // Elimină toți factorii 2
		}
		for i := 3; i*i <= x; i += 2 {
			if x%i > 0 {
				continue
			}
			for x /= i; x%i == 0; x /= i {
			}
			primes = append(primes, i)
		}
		if x > 1 {
			primes = append(primes, x)
		}
		return
	}

	// Puterea lui p în descompunerea în factori primi a factorialului
	// https://cp-algorithms.com/algebra/factorial-divisors.html
	// https://codeforces.com/problemset/problem/633/B
	// https://codeforces.com/problemset/problem/1114/C
	// https://oeis.org/A027868 Când p=5 este numărul de zerouri la sfârșitul lui n!
	// https://oeis.org/A191610 Possible number of trailing zeros in n!
	// https://oeis.org/A000966 n! never ends in this many 0's
	//    The simplest way to obtain this sequence is by constructing a power series
	//       A(x) = Sum_{k >= 1} x^a(k) whose exponents give the terms of the sequence.
	//    Define e(n) = (5^n-1)/4, f(n) = (1-x^(e(n)-1))/(1-x^e(n-1)), t(n) = x^(e(n)-6).
	//    Probleme conexe LC793 https://leetcode.cn/problems/preimage-size-of-factorial-zeroes-function/
	//       数学解法 https://leetcode.cn/problems/preimage-size-of-factorial-zeroes-function/solution/shu-xue-tui-dao-by-jriver/
	// Căutarea binară poate obține cât de mare trebuie să fie n pentru ca puterea să fie cel puțin p
	// - https://atcoder.jp/contests/abc280/tasks/abc280_d
	powerOfFactorialPrimeDivisor := func(n, p int) (k int) {
		for n > 0 {
			n /= p
			k += n
		}
		return
	}

	// Preprocesare: Suma coeficienților descompunerii în factori primi pentru [2,mx], bigomega(n) sau Omega(n) https://oeis.org/A001222
	// https://en.wikipedia.org/wiki/Prime_omega_function
	// a(n) depends only on prime signature of n (cf. https://oeis.org/A025487)
	// So a(24) = a(375) since 24 = 2^3 * 3 and 375 = 3 * 5^3 both have prime signature (3, 1)
	//
	// 		Omega(n) - omega(n) https://oeis.org/A046660
	//
	// https://atcoder.jp/contests/abc368/tasks/abc368_f
	// 另一种写法 https://math.stackexchange.com/questions/1955105/corectness-of-prime-factorization-over-a-range
	// Proprietate: Omega(nm)=Omega(n)+Omega(m)
	// Suma prefixelor https://oeis.org/A022559 = Omega(n!) ~ O(nloglogn)
	// EXTRA: https://oeis.org/A005361 Product of exponents of prime factorization of n
	//        https://oeis.org/A135291 Product of exponents of prime factorization of n!
	primeExponentsCountAll := func() {
		// Notă: Dacă nu vrei să folosești sita liniară, poți folosi și LPF
		const mx int = 1e6
		Omega := [mx + 1]int{} // int8
		primes := []int{}
		for i := 2; i <= mx; i++ {
			if Omega[i] == 0 {
				Omega[i] = 1
				primes = append(primes, i)
			}
			for _, p := range primes {
				if p*i > mx {
					break
				}
				Omega[p*i] = Omega[i] + 1
			}
		}

		// EXTRA: Sumă prefixă, adică Omega(n!) https://oeis.org/A022559
		for i := 3; i <= mx; i++ {
			Omega[i] += Omega[i-1]
		}
	}

	// Omega pentru un singur număr
	// https://codeforces.com/contest/1538/problem/D
	primeExponentsCount := func(x int) (c int) {
		for i := 2; i*i <= x; i++ {
			for ; x%i == 0; x /= i {
				c++
			}
		}
		if x > 1 {
			c++
		}
		return
	}

	/* Factori/Divizori

	Numărul de factori ai lui n: d(n) = Π(ei+1), ei este coeficientul celui de-al i-lea număr prim https://oeis.org/A000005 d(n) se mai scrie τ(n) sau tau(n)
		Positions of records (numere foarte compuse, antiprime) https://oeis.org/A002182
		Values of records https://oeis.org/A002183
		Probleme conexe: numărul maxim de divizori într-un interval https://www.luogu.com.cn/problem/P1221 https://www.luogu.com.cn/problem/U103401
	             versiune îmbunătățită https://ac.nowcoder.com/acm/contest/82/A

		Demonstrație https://math.stackexchange.com/questions/4526920/an-upper-bound-for-the-number-of-divisors
		https://math.stackexchange.com/a/1053070
		max(d(i)), i=1..10^n https://oeis.org/A066150
			Util pentru estimarea complexității - aproximativ rădăcină cubică
			4, 12, 32,
			64, /1e4/
			128, /1e5/
			240, /1e6/
			448, 768, 1344, /1e9/
			2304, 4032, 6720, 10752, 17280, 26880, 41472, 64512, 103680, 161280, /1e19/

			Cel mai mic n corespunzător numerelor de mai sus https://oeis.org/A066151
			6, 60, 840, 7560, 83160,
			720720, 8648640, 73513440, 735134400,
			6983776800, 97772875200, 963761198400, 9316358251200, 97821761637600, 866421317361600, 8086598962041600, 74801040398884800, 897612484786617600

			Altele: 183783600 are 960 factori    294053760 are 1024 factori      when hack https://leetcode.cn/problems/binary-trees-with-factors/

		Suma prefixă d(n) = ∑{k=1..n} floor(n/k) https://oeis.org/A006218
	               = Vezi mai jos «împărțirea în blocuri aritmetice»

		n+d(n) https://oeis.org/A062249
		n-d(n) https://oeis.org/A049820   count https://oeis.org/A060990   sumă prefixă https://oeis.org/A161664
		n*d(n) https://oeis.org/A038040   sumă prefixă https://oeis.org/A143127 = Sum_{i=1..floor(√n)}i*(i+floor(n/i))*(floor(n/i)+1-i) - suma de pătrate(floor(√n))
												https://atcoder.jp/contests/abc172/tasks/abc172_d
		n*n*d(n) https://oeis.org/A034714   sumă prefixă https://oeis.org/A319085
		d(n)|n https://oeis.org/A033950 refactorable numbers / tau numbers
	        https://codeforces.com/problemset/problem/1878/F 1900
			n/d(n) https://oeis.org/A036762
		n%d(n) https://oeis.org/A054008
		a(1)=1, a(n+1)=a(n)+d(a(n)) https://oeis.org/A064491
		Smallest k such that d(k) = n https://oeis.org/A005179
			a(p) = 2^(p-1) for primes p
			Probleme conexe https://codeforces.com/problemset/problem/27/E https://www.luogu.com.cn/problem/P1128
			Cazul numerelor prime https://oeis.org/A061286
	    Number of divisors of n^2 less than n https://oeis.org/A063647 Also number of ways to write 1/n as a difference of exactly 2 unit fractions
	        a(n) = (d(n^2)-1)/2

	Suma factorilor lui n: σ(n) = Π(pi^(ei+1)-1)/(pi-1) https://oeis.org/A000203 todo Probleme conexe https://www.luogu.com.cn/problem/P1593
	    Metoda cu ciur liniar vezi mai jos
	    max(σ(i)), i=1..10^n https://oeis.org/A066410
	         n corespunzător https://oeis.org/A066424
	    Smallest k such that sigma(k) = n https://oeis.org/A051444
		Suma prefixă σ(n) = ∑{k=1..n} k*floor(n/k) https://oeis.org/A024916
		https://oeis.org/A001157 sigma_2(n): sum of squares of divisors of n
		https://oeis.org/A064602 suma prefixă sigma_2 = Sum_{i=1..n} i^2 * floor(n/i)
		Suma divizorilor proprii https://oeis.org/A001065 σ(n)-n
		Numere perfecte https://oeis.org/A000396 Perfect numbers (σ(n) = 2n)
			https://en.wikipedia.org/wiki/Perfect_number
			https://en.wikipedia.org/wiki/Euclid%E2%80%93Euler_theorem
			LC507 https://leetcode.cn/problems/perfect-number/
		Numere abundente https://oeis.org/A005101 Abundant numbers (σ(n) > 2n)
			https://en.wikipedia.org/wiki/Abundant_number
		Numere deficiente https://oeis.org/A005100 Deficient numbers (σ(n) < 2n)
			https://en.wikipedia.org/wiki/Deficient_number
			https://ac.nowcoder.com/acm/contest/10322/A O(nlogn) se pot preprocesa factorii
	Suma inverselor factorilor lui n https://www.quora.com/What-is-the-formula-for-the-sum-of-the-reciprocal-of-the-positive-integral-divisors-of-a-number

	Produsul factorilor lui n: μ(n) = n^(d(n)/2) https://oeis.org/A007955
	Atenție: /2 dă un rezultat zecimal
	because we can form d(n)/2 pairs from the factors, each with product n
		Dacă n este pătrat perfect, atunci toate ei+1 sunt impare, astfel se poate calcula [n^(1/2)]^d(n)
		Altfel, printre ei+1 există cel puțin un număr par, împarte-l la doi
		Probleme conexe https://codeforces.com/problemset/problem/615/D 2000

	Ultimul număr din tabelul de diferențe al factorilor lui n https://oeis.org/A187202 https://oeis.org/A187203
	NOTE: a(2^k) = 1

		Pozitiv https://oeis.org/A193671
		Zero   https://oeis.org/A187204
		Negativ https://oeis.org/A193672

	Numărul de iterații necesare pentru d(d(...d(n))) până ajunge la 2
	0,0,1,0,2,0,2,1,2,0,3,0,2,2,1,0,3,0,3,2,2,0,3,1,2,2,3

	Numere foarte compuse/Antiprime Highly Composite Numbers https://oeis.org/A002182
	https://oi-wiki.org/math/prime/#_7
	Proprietate: un număr foarte compus se obține prin înmulțirea altui număr foarte compus cu un număr prim
	Vezi ghidul avansat pp.140-141
	Number of divisors of n-th highly composite number https://oeis.org/A002183
	Number of highly composite numbers not divisible by n https://oeis.org/A199337
	Găsește cel mai mare antiprim care nu depășește n https://www.luogu.com.cn/problem/P1463

	Largest divisor of n having the form 2^i*5^j https://oeis.org/A132741
	a(n) = A006519(n)*A060904(n) = 2^A007814(n)*5^A112765(n)

	Squarefree numbers https://oeis.org/A005117 (introduce un tip de ciur)
	Numbers that are not divisible by a square greater than 1
	https://en.wikipedia.org/wiki/Square-free_integer
	Lim_{n->infinity} a(n)/n = Pi^2/6, adică densitatea este 6/(Pi^2) ≈ 0.608

		Numbers that are not squarefree https://oeis.org/A013929
		Numbers that are divisible by a square greater than 1

	a(n) = Min {m>n | m has same prime factors as n ignoring multiplicity} https://oeis.org/A065642
		Numbers such that a(n)/n is not an integer are listed in https://oeis.org/A284342

	https://oeis.org/A006446 Numbers k such that floor(sqrt(k)) divides k
	- https://codeforces.com/problemset/problem/1737/B

	*/

	// Numărul maxim de divizori mxc până la n și cel mai mic număr corespunzător ans
	// n <= 1e9
	// https://www.luogu.com.cn/problem/P1221
	maxDivisorNum := func(n int) (mxc, ans int) {
		primes := []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29} // Luăm un număr prim în plus pentru a face produsul să depășească n
		var dfs func(int, int, int, int)
		dfs = func(i, mxE, c, v int) {
			if c > mxc || c == mxc && v < ans {
				mxc, ans = c, v
			}
			for e := 1; e <= mxE; e++ {
				v *= primes[i]
				if v > n {
					break
				}
				dfs(i+1, e, c*(e+1), v)
			}
		}
		dfs(0, 30, 1, 1)
		return
	}

	// Cu limita mxcLimit (limită pe numărul de divizori), care este valoarea maximă a mxc și cel mai mic număr corespunzător ans
	maxDivisorNumWithLimit := func(mxcLimit int) (mxc, ans int) {
		rawAns := sort.Search(1e9, func(n int) bool {
			c, _ := maxDivisorNum(n + 1)
			return c > mxcLimit
		})
		return maxDivisorNum(rawAns)
	}

	// Cel mai mic întreg pozitiv cu exact tarD factori
	// tarD <= 1000, garantat răspunsul nu depășește 1e18
	minNumOfTargetDivisors := func(tarD int) int {
		primes := []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43}
		ans := math.MaxInt
		var dfs func(int, int, int, int)
		dfs = func(i, res, leftD, preE int) {
			if leftD == 1 {
				ans = min(ans, res)
				return
			}
			for e := 1; e <= preE && res <= ans/primes[i]; e++ {
				res *= primes[i]
				if leftD%(e+1) == 0 {
					dfs(i+1, res, leftD/(e+1), e)
				}
			}
		}
		dfs(0, 1, tarD, math.MaxInt)
		return ans
	}

	// https://codeforces.com/problemset/problem/1372/B 1300

	// Enumerarea tuturor factorilor unui număr
	// https://codeforces.com/problemset/problem/2114/F 2000
	divisors := func(n int) (ds []int) {
		for d := 1; d*d <= n; d++ {
			if n%d == 0 {
				ds = append(ds, d)
				if d*d < n {
					ds = append(ds, n/d)
				}
			}
		}
		//sortare
		return
	}

	// Metodă fără nevoie de sortare
	// https://codeforces.com/contest/1955/problem/G
	divisors = func(n int) (ds []int) {
		ds2 := []int{}
		for d := 1; d*d <= n; d++ {
			if n%d == 0 {
				ds = append(ds, d)
				if d*d < n {
					ds2 = append(ds2, n/d)
				}
			}
		}
		for i := len(ds2) - 1; i >= 0; i-- {
			ds = append(ds, ds2[i])
		}
		return
	}

	// Metodă fără spațiu suplimentar
	// https://leetcode.cn/problems/smallest-integer-divisible-by-k/solution/san-chong-suan-fa-you-hua-pythonjavacgo-tk4cj/
	divisorsO1Space := func(n int) {
		// Enumerare crescătoare a factorilor care nu depășesc sqrt(n)
		i := 1
		for ; i*i <= n; i++ {
			if n%i == 0 {
				// do i ...
			}
		}
		// Enumerare crescătoare a factorilor mai mari decât sqrt(n)
		i--
		if i*i == n {
			i-- // Evită numărarea dublă
		}
		for ; i > 0; i-- {
			if n%i == 0 {
				// do m/i ...
			}
		}
	}

	// Numărul de divizori impari ai lui n https://oeis.org/A001227
	// a(n) = d(2*n) - d(n)
	// Este și numărul de modalități de a descompune întregul n ca sumă de întregi consecutivi
	// Number of partitions of n into consecutive positive integers including the trivial partition of length 1
	// de ex. 9 = 2+3+4 sau 4+5 sau 9 deci a(9)=3
	// Probleme conexe LC829 https://leetcode.cn/problems/consecutive-numbers-sum/
	// Kick Start 2021 Round C Alien Generator https://codingcompetitions.withgoogle.com/kickstart/round/0000000000435c44/00000000007ec1cb
	oddDivisorsNum := func(n int) (ans int) {
		for i := 1; i*i <= n; i++ {
			if n%i == 0 {
				if i&1 == 1 {
					ans++
				}
				if i*i < n && n/i&1 == 1 {
					ans++
				}
			}
		}
		return
	}

	// Mediana factorilor (când sunt în număr par, luăm cel mai mic dintre cei doi din mijloc)
	// Lower central (median) divisor of n https://oeis.org/A060775
	// EXTRA: Cel mai mare divizor al lui n <= sqrt(n) https://oeis.org/A033676
	maxSqrtDivisor := func(n int) int {
		for d := int(math.Sqrt(float64(n))); ; d-- {
			if n%d == 0 {
				return d
			}
		}
	}

	// Preprocesare: toți factorii pentru întregii din [1,N]
	// Complexitate O(NlogN)
	// NOTE: divisors[x] este impar => x este pătrat perfect https://oeis.org/A000290
	// NOTE: halfDivisors(x) este mulțimea divizorilor ≤√x https://oeis.org/A161906
	// https://codeforces.com/problemset/problem/1777/C 1700
	// https://codeforces.com/problemset/problem/2094/H 1900
	// https://codeforces.com/problemset/problem/2123/G 2100
	// https://codeforces.com/problemset/problem/1986/G2 2500
	// https://codeforces.com/problemset/problem/1730/E 2700
	initDivisors := func() {
		const mx = 1_000_001
		divisors := [mx][]int32{} // Dacă mx este foarte mare, va da MLE, schimbă în int32
		for i := int32(1); i < mx; i++ {
			for j := i; j < mx; j += i {
				divisors[j] = append(divisors[j], i)
			}
		}

		{
			// https://oeis.org/A038548 Number of divisors of n that are at most sqrt(n)
			// https://oeis.org/A094820 Partial sums of A038548
			// Optimizare mai fină: d și x/d au aceeași paritate https://codeforces.com/contest/1081/problem/E
			divisors := [mx][]int{}
			for i := 1; i*i < mx; i++ {
				for j := i * i; j < mx; j += i {
					divisors[j] = append(divisors[j], i)
				}
			}
		}

		{
			// Numărarea factorilor d(n)
			// Se poate calcula și suma factorilor σ(n), schimbând d[j]++ în d[j] += i
			// NOTE: Complexitatea poate fi făcută liniară https://codeforces.com/contest/920/submission/76859782
			// https://oeis.org/A055507 Convoluție Sum_{k=1..n} d(k)*d(n+1-k)
			// https://atcoder.jp/contests/abc292/tasks/abc292_c
			const mx int = 1e6
			d := [mx + 1]int{}
			for i := 1; i <= mx; i++ {
				for j := i; j <= mx; j += i {
					d[j]++
				}
			}
		}

		{
			// Eliminare 1 ca factor
			const mx = 1e6
			divisors := [mx + 1][]int{1: {1}} // Păstrăm doar factorul 1 al lui 1
			for i := 2; i <= mx; i++ {
				for j := i; j <= mx; j += i {
					divisors[j] = append(divisors[j], i)
				}
			}
		}

		{
			// Ciur liniar pentru suma factorilor σ(n)
			// https://codeforces.com/contest/1512/problem/G
			const mx int = 1e7
			d := make([]int, mx+1)
			d[1] = 1 // σ(n), atenție include și n
			s := make([]int, mx+1)
			primes := []int{}
			for i := 2; i <= mx; i++ {
				if d[i] == 0 {
					s[i] = 1 + i
					d[i] = s[i]
					primes = append(primes, i)
				}
				for _, p := range primes {
					if p*i > mx {
						break
					}
					if i%p == 0 {
						s[p*i] = s[i]*p + 1
						d[p*i] = d[i] / s[i] * s[p*i]
						break
					}
					s[p*i] = 1 + p
					d[p*i] = d[i] * s[p*i]
				}
			}
		}

		isSquareNumber := func(x int) bool { return len(divisors[x])&1 == 1 }
		halfDivisors := func(x int) []int32 { d := divisors[x]; return d[:(len(d)-1)/2+1] }

		_, _ = isSquareNumber, halfDivisors
	}

	// Preprocesare Squarefree numbers
	// https://oeis.org/A005117
	// https://oeis.org/wiki/Squarefree_numbers
	// Densitatea (vezi comentariul pentru calcMu mai jos) este 6/Pi^2 ≈ 0.6079
	initSquarefreeNumbers := func() []int {
		const mx int = 1e6
		free := make([]bool, mx+1)
		for i := 1; i <= mx; i++ {
			free[i] = true
		}
		for i := 2; i*i <= mx; i++ {
			for j := 1; i*i*j <= mx; j++ {
				free[i*i*j] = false
			}
		}
		// Atenție la cazul special 1
		sf := []int{}
		for i, f := range free {
			if f {
				sf = append(sf, i)
			}
		}
		return sf
	}

	// Inițializare nucleu fără factor pătrat, vezi core mai jos
	// Complexitate temporală O(mx), deoarece fiecare număr este marcat exact o dată de core-ul său (similar cu ciurul lui Euler)
	// Sau sum(sqrt(n/i)) = sqrt(n) * sum(1/sqrt(i)) = sqrt(n) * sqrt(n) = n
	// https://atcoder.jp/contests/abc342/tasks/abc342_d
	// https://codeforces.com/problemset/problem/1470/B 1900
	// https://leetcode.cn/problems/maximum-element-sum-of-a-complete-subset-of-indices/
	// https://leetcode.cn/problems/sum-of-perfect-square-ancestors/
	initAllCore := func() {
		const mx int = 1e6
		core := [mx + 1]int{}
		for i := 1; i <= mx; i++ {
			if core[i] == 0 { // i nu conține factori pătrați perfecți
				for j := 1; i*j*j <= mx; j++ {
					core[i*j*j] = i
				}
			}
		}
	}

	// core naiv
	core := func(n int) int {
		for i := 2; i*i <= n; i++ {
			for n%(i*i) == 0 {
				n /= i * i
			}
		}
		return n
	}

	// LPF(n): least prime dividing n (when n > 1); a(1) = 1 https://oeis.org/A020639
	// Uneori intervalul de date este destul de mare, folosind primeDivisorsAll pentru preprocesare va da MLE, în acest caz trebuie să folosești LPF (tot preprocesare dar cu ocupare mai mică de memorie)
	// Mai întâi preprocesează LPF, apoi pentru numărul v de procesat împarte continuu la LPF(v) până devine 1
	// 		LPF 前缀和 https://oeis.org/A046669 https://oeis.org/A088821 前缀积 https://oeis.org/A072486
	//      - a(n) ~ n^2/(2 log n)
	//		n+LPF(n) https://oeis.org/A061228 the smallest number greater than n which is not coprime to n
	// 		n-LPF(n) https://oeis.org/A046666
	// 			迭代至 0 的次数 https://oeis.org/A175126 Probleme conexe https://codeforces.com/contest/1076/problem/B
	//		n*LPF(n) https://oeis.org/A285109
	// 		n/LPF(n) https://oeis.org/A032742 adică cel mai mare divizor al lui n = Max{gcd(n,j); j=n+1..2n-1}
	//
	//		只考虑奇质数 https://oeis.org/A078701
	//
	// GPF(n): greatest prime dividing n, for n >= 2; a(1)=1 https://oeis.org/A006530
	//		GPF(p-1) https://oeis.org/A023503
	//		GPF(p+1) https://oeis.org/A023509
	// 		GPF 前缀和 https://oeis.org/A046670 前缀积 https://oeis.org/A104350
	//		n+GPF(n) https://oeis.org/A070229 the next m>n such that GPF(n)|m
	// 		n-GPF(n) https://oeis.org/A076563
	// 			Numărul de iterații până la 0 https://oeis.org/A309892
	// 		n*GPF(n) https://oeis.org/A253560
	// 		n/GPF(n) https://oeis.org/A052126
	//      a(1)=1, a(n+1)=a(n)+GPF(a(n)) https://oeis.org/A076271
	//
	// 		n/LPF(n)*GPF(n) https://oeis.org/A130064
	// 		n/GPF(n)*LPF(n) https://oeis.org/A130065
	//
	// - [2709. 最大公约数遍历](https://leetcode.cn/problems/greatest-common-divisor-traversal/) 2172
	// - [1998. 数组的最大公因数排序](https://leetcode.cn/problems/gcd-sort-of-an-array/) 2429
	// - [1735. 生成乘积数组的方案数](https://leetcode.cn/problems/count-ways-to-make-array-with-product/) 2500
	// https://codeforces.com/problemset/problem/1766/D 1600
	// https://codeforces.com/problemset/problem/385/C 1700
	// https://codeforces.com/problemset/problem/594/D 2500
	// https://codeforces.com/problemset/problem/1028/H 2900
	// https://codeforces.com/gym/103107/problem/F 另一种做法是欧拉筛
	lpfAll := func() {
		const mx int = 1e6
		lpf := [mx + 1]int{1: 1}
		for i := 2; i <= mx; i++ {
			if lpf[i] == 0 {
				for j := i; j <= mx; j += i {
					// Elimină if lpf[j] == 0 devine calculul GPF, poate fi folosit pentru descompunerea în factori primi [de la mare la mic]
					if lpf[j] == 0 {
						lpf[j] = i
					}
				}
			}
		}

		{
			// Poate fi calculat și cu sita Euler, testele practice arată că timpul este similar cu cel de mai sus
			lpf := [mx + 1]int{1: 1}
			primes := []int{} // 可以提前确定空间
			for i := 2; i <= mx; i++ {
				if lpf[i] == 0 {
					lpf[i] = i
					primes = append(primes, i)
				}
				for _, p := range primes {
					if p*i > mx {
						break
					}
					lpf[p*i] = p
					if i%p == 0 {
						break
					}
				}
			}
		}

		// EXTRA: 分解 x
		factorize := func(x int) {
			for x > 1 {
				p := lpf[x]
				e := 1
				for x /= p; x%p == 0; x /= p {
					e++
				}
				// do(p, e) ...

			}
		}

		// x 的质因子分解中，每个质数的幂次 e 改成 ceil(e/2) = (e+1)/2
		// https://oeis.org/A019554 Smallest number whose square is divisible by n
		// LC2949 https://leetcode.cn/problems/count-beautiful-substrings-ii/ 2445
		// https://codeforces.com/problemset/problem/1778/F 2600
		ceilSqrt := func(x int) int {
			res := 1
			for x > 1 {
				p := lpf[x]
				for p2 := p * p; x%p2 == 0; x /= p2 {
					res *= p
				}
				if x%p == 0 {
					res *= p
					x /= p
				}
			}
			return res
		}

		// x 的质因子分解中，每个质数的幂次 e 改成 floor(e/2)
		// https://oeis.org/A000188 square root of largest square dividing n
		// https://oeis.org/A120486 Partial sums of A000188  a(n) = Sum_{k=1..n} phi(k)*floor(n/k^2)
		floorSqrt := func(x int) int {
			res := 1
			for x > 1 {
				p := lpf[x]
				for p2 := p * p; x%p2 == 0; x /= p2 {
					res *= p
				}
				if x%p == 0 {
					x /= p
				}
			}
			return res
		}

		// EXTRA: 最长子序列 GCD > 1
		{
			var nums []int
			cnt := map[int]int{}
			for _, x := range nums {
				for x > 1 {
					p := lpf[x]
					for x /= p; x%p == 0; x /= p {
					}
					cnt[p]++
				}
			}
			res := 0
			for _, c := range cnt {
				res = max(res, c)
			}
			// res
		}

		// 求 x 的所有因子
		// https://codeforces.com/problemset/problem/1614/D2
		// 简单的质因子分解 https://codeforces.com/problemset/problem/762/A
		//     在因子个数比较多时，效率比试除法高
		_ds := [1024]int{1} // 复用，避免反复扩容和 GC
		divisors := func(x int) []int {
			ds := _ds[:1]
			for x > 1 {
				p := lpf[x]
				e := 1
				for x /= p; x%p == 0; x /= p {
					e++
				}
				d := ds
				for powP := p; e > 0; e-- {
					for _, d := range d {
						ds = append(ds, d*powP)
					}
					powP *= p
				}
			}
			return ds // slices.Clone(ds)
		}

		// 求 x 的所有平方因子的平方根
		// https://oeis.org/A046951 the number of squares dividing n
		// https://codeforces.com/contest/1822/problem/G2 2200
		squareDivisors := func(x int) []int {
			ds := _ds[:1]
			// 至多是 p^2 * q，因为 pq 没有平方因子，p^2 下面的 if x > 1 又包括了
			// 所以 p <= U^(1/3)
			for _, p := range primes { // 预处理 U^(1/3) 内的质数
				p2 := p * p
				if p2 > x {
					break
				}
				if x%p2 == 0 {
					e := 1
					for x /= p2; x%p2 == 0; x /= p2 {
						e++
					}
					d := ds
					for pp := p; e > 0; e-- {
						for _, d := range d {
							ds = append(ds, d*pp)
						}
						pp *= p
					}
				}
				if x%p == 0 {
					x /= p
				}
			}
			if x > 1 {
				rt := int(math.Sqrt(float64(x)))
				if rt*rt == x {
					for _, d := range ds {
						ds = append(ds, d*rt)
					}
				}
			}
			// 上面结束后，得到的是 x 的所有平方因子的【平方根】
			for i := range ds {
				ds[i] *= ds[i]
			}
			return ds
		}

		// 无平方因子核 square-free core
		// 另见 initAllCore
		// EXTRA: https://oeis.org/A007913 Squarefree part of n (also called core(n))
		// a(n) is the smallest positive number m such that n/m is a square
		// https://oeis.org/A013928 Number of (positive) squarefree numbers < n
		// https://oeis.org/A055204 core(n!)
		//     log a(n) ~ n log 2
		//     Square root of largest square dividing n! https://oeis.org/A055772
		// https://oeis.org/A008833 n/core(n)   Largest square dividing n
		// https://oeis.org/A055071 n!/core(n!) Largest square dividing n!
		// https://codeforces.com/contest/1470/problem/B
		// https://codeforces.com/contest/1497/problem/E2
		// https://codeforces.com/problemset/problem/1028/H 2900
		core := func(x int) int {
			res := 1
			for x > 1 {
				p := lpf[x]
				for x%(p*p) == 0 {
					x /= p * p
				}
				if x%p == 0 {
					x /= p
					res *= p
				}
			}
			return res
		}

		coreAll := func() {
			symDiff := func(a, b []int) []int { // 对称差
				i, n := 0, len(a)
				j, m := 0, len(b)
				res := make([]int, 0, n+m)
				for {
					if i == n {
						return append(res, b[j:]...)
					}
					if j == m {
						return append(res, a[i:]...)
					}
					if a[i] < b[j] {
						res = append(res, a[i])
						i++
					} else if a[i] > b[j] {
						res = append(res, b[j])
						j++
					} else {
						i++
						j++
					}
				}
			}

			const mx int = 1e6
			core := [mx + 1][]int{}
			np := [mx + 1]bool{}
			primes := []int{}
			for i := 2; i <= mx; i++ {
				if !np[i] {
					core[i] = []int{i} // len(primes)
					primes = append(primes, i)
				}
				for _, p := range primes {
					if p*i > mx {
						break
					}
					np[p*i] = true
					core[p*i] = symDiff(core[i], core[p])
					if i%p == 0 {
						break
					}
				}
			}

			// EXTRA: 配合 bitset 可以求最长乘积为平方数的子数组
			// 也可以用 xor hashing（附题单）https://codeforces.com/blog/entry/85900
			maxLenSquare := func(a []int) (ans int) {
				const w = bits.UintSize
				mul := [9592/w + 1]uint{} // 9592 是 mx=1e5 下的Numărul de numere prime
				pos := map[[9592/w + 1]uint]int{mul: -1}
				for i, v := range a {
					for _, pi := range core[v] {
						mul[pi/w] ^= 1 << (pi % w)
					}
					if j, ok := pos[mul]; !ok {
						pos[mul] = i
					} else if i-j > ans {
						ans = i - j
					}
				}
				return ans
			}

			_ = maxLenSquare
		}

		// EXTRA: https://oeis.org/A007947 Largest squarefree number dividing n: the squarefree kernel of n, rad(n), radical of n
		// https://oeis.org/A034386 rad(n!) Primorial numbers (second definition): n# = product of primes <= n
		//                                  = rad(LCM(1,...,n))
		//                                  = LCM(core(1), core(2), core(3), ..., core(n))
		// https://oeis.org/A003557 n/rad(n)  n divided by largest squarefree divisor of n
		// https://oeis.org/A049614 n!/rad(n!)
		rad := func(x int) int {
			r := 1
			for x > 1 {
				p := lpf[x]
				r *= p
				for x /= p; x%p == 0; x /= p {
				}
			}
			return r
		}

		// EXTRA: https://oeis.org/A008475 质因数分解中，各个 p^e 项之和

		// EXTRA: https://oeis.org/A001414 Integer log of n: sum of primes dividing n (with repetition)
		// 质因子分解，因子之和
		// https://oeis.org/A029908 不动点
		sopfr := func(x int) (s int) {
			for x > 1 {
				for p := lpf[x]; x%p == 0; x /= p {
					s += p
				}
			}
			return
		}

		// EXTRA: https://oeis.org/A008472 Sum of the distinct primes dividing n
		sopf := func(x int) (s int) {
			for x > 1 {
				p := lpf[x]
				s += p
				for x /= p; x%p == 0; x /= p {
				}
			}
			return
		}

		_ = []interface{}{factorize, ceilSqrt, floorSqrt, divisors, squareDivisors, core, coreAll, rad, sopfr, sopf}
	}

	// 预处理质因子
	// 例如 pf[12] = [2,3]
	// for i>=2, pf[i][0] == i means i is prime
	// https://codeforces.com/problemset/problem/2065/G
	initPrimeDivisors := func() {
		const mx int = 1e6
		pf := [mx + 1][]int{}
		for i := 2; i <= mx; i++ {
			if pf[i] == nil {
				for j := i; j <= mx; j += i {
					pf[j] = append(pf[j], i)
				}
			}
		}
	}

	// 预处理: [2,mx] 的不同的质因子个数 omega(n) https://oeis.org/A001221
	// https://en.wikipedia.org/wiki/Prime_omega_function
	// omega(n) = O(log n / log log n)  相关：质数阶乘 Primorial numbers https://oeis.org/A002110
	//
	// https://codeforces.com/problemset/problem/2091/E 1300
	//
	// 莫比乌斯反演 https://oeis.org/A062799 = Sum_{d|n} omega(d)
	// https://oeis.org/A007875 Number of ways of writing n as p*q, with p <= q, gcd(p, q) = 1
	//                          a(n) = 2^(omega(n)-1)
	//                          Probleme conexe https://www.luogu.com.cn/problem/T192681?contestId=38351 https://www.luogu.com.cn/blog/LonecharmRiver/Elevator
	// max omega(<10^n)
	// 2,3,4,5,6,7,8,8,9             1~9
	// 10,10,11,12,12,13,13,14,15    10~18
	distinctPrimesCountAll := func() {
		const mx int = 1e6
		omega := make([]int, mx+1) // int8
		for i := 2; i <= mx; i++ {
			if omega[i] == 0 {
				for j := i; j <= mx; j += i {
					omega[j]++
				}
			}
		}

		{
			// 线性筛
			omega := make([]int, mx+1) // int8
			primes := []int{}
			for i := 2; i <= mx; i++ {
				if omega[i] == 0 {
					omega[i] = 1
					primes = append(primes, i)
				}
				for _, p := range primes {
					if p*i > mx {
						break
					}
					if i%p == 0 {
						omega[p*i] = omega[i]
						break
					}
					omega[p*i] = omega[i] + 1
				}
			}
		}

		// EXTRA: 前缀和，即 omega(n!) https://oeis.org/A013939
		for i := 3; i <= mx; i++ {
			omega[i] += omega[i-1]
		}

		// EXTRA:
		// https://oeis.org/A034444 Number of unitary divisors of n (d such that d divides n, gcd(d, n/d) = 1)
		// a(n) = 1<<omega[n]
		// 另一种说法是，已知 LCM(x,y) 和 GCD(x,y)，求 (x,y) 的数量
		// 由于 (x/GCD) * (y/GCD) = LCM/GCD，且 x/GCD 和 y/GCD 互质
		// 所以相当于是在求 a(LCM/GCD) = 1<<omega[LCM/GCD]
		// Probleme conexe https://codeforces.com/problemset/problem/1499/D

		// EXTRA:
		// https://oeis.org/A007875 Number of ways of writing n as p*q, with p <= q, gcd(p, q) = 1
		// a(n) = 1<<(omega[n]-1)
	}

	// 欧拉函数（互质的数的个数）Euler totient function
	// φ(n) = n * (1 - 1/p1) * (1 - 1/p2) * ... * (1 - 1/pr)，其中 p1,p2,...,pr 是 n 的质因子
	// φ(p^k) = p^k - p^(k-1)，即减去 [1,p^k] 中的 p 的倍数，这有 p^k / p = p^(k-1) 个
	// ∑_{i=0..k} φ(p^i) = p^k
	//
	// 哪些 φ(m) 是奇数？
	// 如果 m 含有奇质数 p，那么 φ(m) 式子包含 p-1，φ(m) 为偶数
	// 如果 m = 2^k 且 k >= 2，那么 φ(2^k) = 2^(k-1) 是偶数
	// 所以只有 φ(1) = φ(2) = 1 是奇数
	//
	// https://oeis.org/A000010 https://oeis.org/A000010/list
	// https://en.wikipedia.org/wiki/Euler%27s_totient_function
	// 下界 https://en.wikipedia.org/wiki/Euler%27s_totient_function#Growth_rate
	// 比较松的下界 φ(n) >= √(n/2)
	// https://oi-wiki.org/math/euler/
	//
	// https://codeforces.com/problemset/problem/594/D 2500
	//
	// 前缀和见下面的「phi 求和相关」
	// φ(φ...(n)) 收敛到 1 的迭代次数是 log 级别的：奇数减一，偶数减半 https://oeis.org/A003434
	//      https://codeforces.com/problemset/problem/1797/E 2300
	// φ(n!) https://oeis.org/A048855
	//      If n is prime, then a(n) = a(n-1)*(n-1)
	//      If n is composite, then a(n) = a(n-1)*n
	//      紫书例题 10-26，UVa11440 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=26&page=show_problem&problem=2435
	// GCD(n, φ(n)) https://oeis.org/A009195
	// n+φ(n) https://oeis.org/A121048
	// n-φ(n) https://oeis.org/A051953 called Cototient
	// n*φ(n) https://oeis.org/A002618 = φ(n^2)
	// φ(n)|n https://oeis.org/A007694 iff n = 1 or n = 2^w * 3^u for w > 0 and u >= 0
	// 		n/φ(n) https://oeis.org/A049237
	//      the quotients can take only 3 distinct values:
	//			n/φ(n) = 1 iff n = 1
	//			n/φ(n) = 2 iff n = 2^w, w >= 1
	//			n/φ(n) = 3 iff n = 2^w * 3^u, w >= 1, u >= 1
	// n%φ(n) https://oeis.org/A068494
	// https://oeis.org/A074693 a(1)=1; a(n+1)=a(n)+φ(a(n))
	// https://oeis.org/A345965 a(1)=1; a(n)=φ(n)+a(n/lpf(n))
	// - Probleme conexe https://codeforces.com/problemset/problem/772/C
	// Least number k such that phi(k) = n https://oeis.org/A002181    Inverse of Euler totient function
	// Number of values of k such that phi(k) = n https://oeis.org/A058277
	// φ集合 https://oeis.org/A002202
	// φComplement https://oeis.org/A007617
	// https://oeis.org/A023900 Dirichlet inverse of Euler totient function
	// https://oeis.org/A070194 小于 n 且与 n 互质的数的最大间隔
	// https://oeis.org/A023896 小于 n 且与 n 互质的数之和 a(n) = phi(n^2)/2 = n*phi(n)/2
	// https://oeis.org/A053818 小于 n 且与 n 互质的数的平方之和 If n = p_1^e_1 * ... *p_r^e_r then a(n) = n^2*phi(n)/3 + (-1)^r*p_1*..._p_r*phi(n)/6 = n^2*A000010(n)/3 + n*A023900(n)/6, n>1
	// https://oeis.org/A053819 小于 n 且与 n 互质的数的立方之和 a(n) = n^2/4*(n*A000010(n) + A023900(n)), n>1
	// https://oeis.org/A069213 第 n 个与 n 互质的数

	// phi 求和相关
	// ∑φ(i) https://oeis.org/A002088 #{(x,y): 1<=x<=y<=n, gcd(x,y)=1}
	// a(n) = (3*n^2)/(Pi^2) + O(nlogn)，近似看成 n^2 / 3
	//      = (1/2)*Sum_{k>=1} mu(k)*floor(n/k)*floor(1+n/k)
	//     Probleme conexe https://codeforces.com/problemset/problem/1009/D
	// 1, 2, 4, 6, 10, 12, 18, 22, 28, 32, 42, 46, 58, 64, 72, 80, 96, 102
	// ∑φ(i)-1 https://oeis.org/A015614 #{(x,y): 1<=x<y<=n, gcd(x,y)=1}
	// 0, 1, 3, 5, 9, 11, 17, 21, 27, 31, 41, 45, 57, 63, 71, 79, 95, 101

	// Number of numbers "unrelated to n" https://oeis.org/A045763
	// m < n such that m is neither a divisor of n nor relatively prime to n
	// a(n) = n + 1 - d(n) - phi(n); where d(n) is the number of divisors of n

	// Unitary totient (or unitary phi) function uphi(n) https://oeis.org/A047994

	// 计算单个数 n 的欧拉函数（互质的数的个数）Euler totient function
	calcPhi := func(n int) int {
		phi := n
		for i := 2; i*i <= n; i++ {
			if n%i > 0 {
				continue
			}
			for n /= i; n%i == 0; n /= i {
			}
			phi = phi / i * (i - 1)
		}
		if n > 1 {
			phi = phi / n * (n - 1)
		}
		return phi
	}

	// 预处理 [1,mx] 欧拉函数
	// O(UloglogU) 的写法
	initPhi := func() {
		const mx int = 1e6
		phi := [mx + 1]int{}
		for i := 1; i <= mx; i++ {
			phi[i] = i
		}
		for i := 2; i <= mx; i++ {
			if phi[i] == i {
				for j := i; j <= mx; j += i {
					phi[j] = phi[j] / i * (i - 1)
				}
			}
		}
	}

	// O(UlogU) 的写法
	initPhi = func() {
		const mx int = 1e6
		phi := [mx + 1]int{}
		for i := 1; i <= mx; i++ {
			phi[i] = i
		}
		for i := 1; i <= mx; i++ {
			for j := i * 2; j <= mx; j += i {
				phi[j] -= phi[i]
			}
		}
	}

	// O(U) 的写法
	// https://oi-wiki.org/math/sieve/#_8
	// https://www.luogu.com.cn/discuss/show/213297
	sievePhi := func() {
		const mx int = 1e6
		phi := [mx + 1]int{1: 1}
		primes := []int{}
		vis := [mx + 1]bool{}
		for i := 2; i <= mx; i++ {
			if !vis[i] {
				phi[i] = i - 1
				primes = append(primes, i)
			}
			for _, p := range primes {
				v := p * i
				if v > mx {
					break
				}
				vis[v] = true
				if i%p == 0 {
					phi[v] = phi[i] * p
					break
				}
				phi[v] = phi[i] * (p - 1)
			}
		}
	}

	// 欧拉定理
	// 如果 gcd(a,n) = 1，则 a^φ(n) ≡ 1(mod n)
	// 推论：如果 gcd(a,n) = 1，则 a^x ≡ 1(mod n) 的最小正整数解是 φ(n) 的因子（证明见《算法竞赛进阶指南》）
	// LC1015 https://leetcode.cn/problems/smallest-integer-divisible-by-k/ http://poj.org/problem?id=3696
	// https://atcoder.jp/contests/abc222/tasks/abc222_g
	// https://oj.socoding.cn/p/1981

	// 扩展欧拉定理（欧拉降幂公式）
	// https://oi-wiki.org/math/fermat/#_5
	// https://zhuanlan.zhihu.com/p/42632291
	// https://blog.csdn.net/synapse7/article/details/19610361
	// a^b ≡ a^(b mod φ(m)) (mod m), gcd(a,m)=1
	// a^b ≡ a^(b mod φ(m) + φ(m)) (mod m), gcd(a,m)!=1 且 b>φ(m)
	//
	// https://www.luogu.com.cn/problem/P5091 模板题
	// https://codeforces.com/problemset/problem/615/D 2000 例题
	// https://codeforces.com/problemset/problem/17/D 2400
	// https://codeforces.com/problemset/problem/906/D 2700
	// https://atcoder.jp/contests/abc228/tasks/abc228_e
	// https://cses.fi/problemset/task/1712
	exPhi := func(a, b, m int) int {
		phi := calcPhi(m)
		if b >= phi {
			b = b%phi + phi
		}
		return powM(a, b, m)
	}

	// 原根
	// https://en.wikipedia.org/wiki/Primitive_root_modulo_n
	// https://oi-wiki.org/math/primitive-root/
	// https://cp-algorithms.com/algebra/primitive-root.html
	// todo 原根&离散对数相关 https://www.luogu.com.cn/blog/command-block/yuan-gen-li-san-dui-shuo-xiang-guan
	//      浅谈离散对数问题 https://www.luogu.com.cn/blog/328405/qian-tan-li-san-dui-shuo-wen-ti
	// https://oeis.org/A033948 Numbers that have a primitive root (the multiplicative group modulo n is cyclic)
	//     The sequence consists of 1, 2, 4 and numbers of the form p^i and 2p^i, where p is an odd prime and i > 0
	// https://oeis.org/A046144 Number of primitive roots modulo n
	//    https://oeis.org/A010554 a(n) = phi(phi(n))
	// https://oeis.org/A008330 Number of primitive roots of n-th prime = phi(p-1)
	// https://oeis.org/A046145 Smallest primitive root modulo n, or 0 if no root exists
	// https://oeis.org/A001918 Smallest primitive root of n-th prime
	// https://oeis.org/A046146 Largest primitive root (<n) modulo n, or 0 if no root exists
	// https://oeis.org/A071894 Largest primitive root (<p) of n-th prime p
	// https://oeis.org/A056619 Smallest prime with primitive root of n or 0 if no such prime exists
	// https://oeis.org/A023049 Smallest prime > n having primitive root n, or 0 if no such prime exists
	//
	// 从威尔逊定理到 Gauss's generalization: 与 n 互质的数的乘积模 n 的值
	// https://en.wikipedia.org/wiki/Wilson%27s_theorem#Gauss's_generalization
	// https://math.stackexchange.com/questions/441667/the-product-of-integers-relatively-prime-to-n-congruent-to-pm-1-pmod-n
	// Probleme conexe https://codeforces.com/contest/1514/problem/C 1600
	//
	// 模板题 https://www.luogu.com.cn/problem/U125141
	// https://codeforces.com/problemset/problem/284/A 1400
	//
	// 返回 n 的最小的原根, n >= 2
	// 不存在时返回 -1
	// 由于有 phi(phi(n)) 个原根，密度足够大，最小原根可以很快找到，复杂度约为 O(n^0.25logn)
	primitiveRoot := func(n int) int {
		if n != 2 && n != 4 {
			x := n
			if x&1 == 0 {
				x /= 2
			}
			if x&1 == 0 || len(primeDivisors(x)) > 1 {
				return -1
			}
		}

		pn := calcPhi(n)
		ps := primeDivisors(pn)
	o:
		for g := 1; ; g++ {
			if gcd(g, n) > 1 {
				continue
			}
			for _, p := range ps {
				if powM(g, pn/p, n) == 1 {
					continue o
				}
			}
			return g
		}
	}

	// 返回 n 的所有原根
	// n 没有原根时返回空切片
	// 模板题 https://www.luogu.com.cn/problem/P6091
	primitiveRootsAll := func(n int, primitiveRoot func(int) int, gcd func(int, int) int) []int {
		rt0 := primitiveRoot(n)
		if rt0 < 0 {
			return nil
		}
		pn := calcPhi(n)
		ppn := calcPhi(pn)
		roots := make([]int, 0, ppn)
		for i, rtPow := 1, 1; len(roots) < ppn; i++ {
			rtPow = rtPow * rt0 % n
			if gcd(i, pn) == 1 {
				roots = append(roots, rtPow)
			}
		}
		slices.Sort(roots)
		return roots
	}

	/* 同余 逆元
	https://oeis.org/A006254 a(n) = 2^-1 mod p         Numbers n such that 2n-1 is prime
	https://oeis.org/A283419 3^-1 mod p
	https://oeis.org/A006093 (p-1)^-1 mod p     prime(n) - 1
	https://oeis.org/A040976 (p/2)^-1 mod p     prime(n) - 2
	https://oeis.org/A090938 Least multiple of n == 1 (mod prime(n))
	https://oeis.org/A090939 Least multiple of n == -1 (mod prime(n))
	https://oeis.org/A091185 a(n) = A090938(n)/n      n^-1 mod prime(n)
	*/
	{
		/* 涉及到 0 与逆元的题目（mod 为质数）
		使用场景：计算过程中会有 mod^k * x % mod，但是后面又要除掉 mod^k，得到 x
		        如果直接取模，会得到 0，没法保留 x 的信息
		解决方案：把取模结果用二元组 (k, x) 表示（这里 k>=0，x 与 mod 互质）
		        如果 k>0 那么取模结果是 0
		        如果 k=0 那么取模结果是 x
		乘法运算 (k1, x1) * (k2, x2) = (k1+k2, x1*x2%mod)
		除法运算 (k1, x1) / (k2, x2) = (k1-k2, x1*inv(x2)%mod)  这里 k1>=k2
		加法运算见下面的 add1
		https://codeforces.com/contest/1848/problem/E
		https://codeforces.com/problemset/problem/543/D
		https://ac.nowcoder.com/acm/contest/39759/D

		注：如果 mod 是合数，例如 mod=p*q，可以用三元组 (k1,k2,x) 表示 p^k1 * q^k2 * x % mod，其中 x 与 mod 互质
		如果 k1>0 && k2>0，那么取模结果是 0
		如果 k1==0 || k2==0，那么取模结果是 x*pow(p,k1)%mod*pow(q,k2)%mod
		乘法运算 (k1,k2,x) * (k1',k2',x') = (k1+k1',k2+k2',x*x'%mod)
		除法运算 (k1,k2,x) / (k1',k2',x') = (k1-k1',k2-k2',x*inv(x')%mod)  这里 k1>=k1' && k2>=k2'
		LC2906 https://leetcode.cn/problems/construct-product-matrix/

		进一步地，如果 mod 是合数，例如 mod=p1^e1*p2^e2，可以用三元组 (k1,k2,x) 表示 p1^k1 * p2^k2 * x % mod，其中 x 与 mod 互质
		如果 k1>=e1 && k2>=e2，那么取模结果是 0
		如果 k1<e1 || k2<e2，那么取模结果是 x*pow(p1,k1)%mod*pow(p2,k2)%mod
		乘法除法运算规则同上
		*/
		type pair struct{ k, x int }
		toPair := func(x int) (p pair) {
			k := 0
			for ; x%mod == 0; x /= mod {
				k++
			}
			return pair{k, x}
		}
		// 计算 (k,x) + (0,1)
		// https://codeforces.com/problemset/problem/543/D
		add1 := func(p pair) pair {
			if p.k > 0 {
				return pair{0, 1}
			}
			if p.x == mod-1 {
				return pair{1, 1}
			}
			return pair{0, p.x + 1}
		}
		mul := func(p, q pair) pair { return pair{p.k + q.k, p.x * q.x % mod} }
		div := func(p, q pair) pair { return pair{p.k - q.k, p.x * pow(q.x, mod-2) % mod} }
		// p%mod 的实际值
		val := func(p pair) int {
			if p.k > 0 {
				return 0
			}
			return p.x
		}

		_ = []any{toPair, add1, mul, div, val}
	}

	// 二元一次不定方程（线性丢番图方程中的一种）https://en.wikipedia.org/wiki/Diophantine_equation
	// 详细解法见下面的 solveLinearDiophantineEquations
	// 带你手算 exgcd https://www.bilibili.com/video/BV1Ga4y1M72A/
	// exgcd solve equation ax+by=gcd(a,b)
	// 特解满足 |x|<=|b|, |y|<=|a|
	// https://cp-algorithms.com/algebra/extended-euclid-algorithm.html
	// 迭代写法 https://emthrm.github.io/cp-library/include/emthrm/math/ext_gcd.hpp
	// https://atcoder.jp/contests/abc315/tasks/abc315_g
	var exgcd func(int, int) (int, int, int)
	exgcd = func(a, b int) (gcd, x, y int) {
		if b == 0 {
			return a, 1, 0
		}
		gcd, y, x = exgcd(b, a%b)
		y -= a / b * x
		return
	}

	// 任意非零模数逆元 ax ≡ 1 (mod m)，要求 |gcd(a,m)| = 1     注：不要求 m 为质数
	// 返回最小正整数解
	// 模板题 https://www.luogu.com.cn/problem/P1082
	// https://codeforces.com/problemset/problem/772/C
	invM := func(a, m int) int {
		g, x, _ := exgcd(a, m)
		if g != 1 && g != -1 {
			return -1
		}
		return (x%m + m) % m
	}

	// ax ≡ b (mod m)，要求 gcd(a,m) | b       注：不要求 m 为质数
	// 或者，ax-b 是 m 的倍数，求最小非负整数 x
	// 或者，求 ax-km = b 的一个最小非负整数解
	// 示例代码 https://codeforces.com/contest/1748/submission/205834351
	invM2 := func(a, b, m int) int {
		g, x, _ := exgcd(a, m)
		if b%g != 0 {
			return -1
		}
		x *= b / g
		m /= g
		return (x%m + m) % m
	}

	// a*x + b*y = c 的通解为
	// x = (c/g)*x0 + (b/g)*k
	// y = (c/g)*y0 - (a/g)*k
	// 其中 g = gcd(a,b) 且需要满足 g|c
	// x0 和 y0 是 ax+by=g 的一组特解（即 exgcd(a,b) 的返回值）
	//
	// 为方便讨论，这里要求输入的 a b c 必须为正整数
	// 注意若输入超过 1e9 可能要用高精
	// 返回：n 为正整数解的个数（无解时 n=-1，无正整数解时 n=0）
	// - 当 n > 0 时：(x1, y1) 为 x 取最小正整数时的解，此时 y1 是最大正整数解
	// - 当 n > 0 时：(x2, y2) 为 y 取最小正整数时的解，此时 x2 是最大正整数解
	// 可以改成非负整数解（见代码注释）
	//
	// 相关论文 THE NUMBER OF SOLUTIONS TO ax + by = n http://citeseerx.ist.psu.edu/viewdoc/summary?doi=10.1.1.376.403
	//
	// 模板题 https://www.luogu.com.cn/problem/P5656
	// https://atcoder.jp/contests/abc340/tasks/abc340_f 1516 简单求解
	// https://codeforces.com/problemset/problem/1244/C 使非负解 x+y 尽量小
	// - 最简单的做法就是 min(x1+y1, x2+y2)
	// https://codeforces.com/problemset/problem/1853/B 非暴力做法
	// https://atcoder.jp/contests/abc186/tasks/abc186_e 需要转换一下符号
	// https://atcoder.jp/contests/abc315/tasks/abc315_g
	// https://codeforces.com/problemset/problem/1748/D
	// https://codeforces.com/problemset/problem/982/E 2600 台球
	// LC2910 https://leetcode.cn/problems/minimum-number-of-groups-to-create-a-valid-assignment/
	solveLinearDiophantineEquations := func(a, b, c int) (n, x1, y1, x2, y2 int) {
		g, x0, y0 := exgcd(a, b)

		// 无解
		if c%g != 0 {
			n = -1
			return
		}

		a /= g
		b /= g
		c /= g
		x0 *= c
		y0 *= c

		x1 = x0 % b
		if x1 <= 0 { // 若要求的是非负整数解，去掉等号
			x1 += b
		}
		k1 := (x1 - x0) / b
		y1 = y0 - k1*a

		y2 = y0 % a
		if y2 <= 0 { // 若要求的是非负整数解，去掉等号
			y2 += a
		}
		k2 := (y0 - y2) / a
		x2 = x0 + k2*b

		// 无正整数解
		// 若要求的是非负整数解，去掉等号
		if y1 <= 0 {
			return
		}

		// k 越大 x 越大
		n = k2 - k1 + 1
		return
	}

	// 关于 ax+by+cz=n 的解的个数（三币种找零问题）
	// On the number of solutions of the Diophantine equation of Frobenius – General case https://core.ac.uk/download/pdf/14375587.pdf
	// The Number of Solutions to ax + by + cz = n and its Relation to Quadratic Residues https://cs.uwaterloo.ca/journals/JIS/VOL23/Binner/binner4.pdf
	// 上面这篇提出了一个 O(log max(a,b,c)) 的算法来求 N(a,b,c;n)
	// https://oeis.org/A001399 N(1,2,3;n) = round((n+3)^2/12)
	// https://oeis.org/A000115 N(1,2,5;n) = round((n+4)^2/20)
	// https://oeis.org/A008672 N(1,3,5;n) = round((n+3)*(n+6)/30)  =  floor((n^3+9n+30)/30)
	// https://oeis.org/A005044 N(2,3,4;n) = round(n^2/12)-floor(n/4)*floor((n+2)/4)      a(n) = round(n^2/48) if n is even; a(n) = round((n+3)^2/48) if n is odd
	// https://oeis.org/A025795 N(2,3,5;n)
	// https://oeis.org/A008680 N(3,4,5;n)

	// 费马小定理求质数逆元
	// ax ≡ 1 (mod p)
	// x^-1 ≡ a^(p-2) (mod p)
	// 滑窗 https://codeforces.com/contest/1833/problem/F
	// 注：计算 val ^ (-n) 无需求两次快速幂，而是同余成 val ^ (p-1-n)
	invP := func(a, p int) int {
		if a <= 0 {
			panic(-1)
		}
		return powM(a, p-2, p)
	}

	// 有理数取模
	// 模板题 https://www.luogu.com.cn/problem/P2613
	divM := func(a, b, m int) int { return a * invM(b, m) % m }
	divP := func(a, b, p int) int { return a * invP(b, p) % p }

	// 一种递归求单个逆元的方法
	// https://codeforces.com/blog/entry/84150?#comment-716585

	// 线性求逆元·其一
	// 求 1^-1, 2^-1, ..., (p−1)^-1 mod p
	// http://blog.miskcoo.com/2014/09/linear-find-all-invert
	// https://www.zhihu.com/question/59033693
	// 模板题 https://www.luogu.com.cn/problem/P3811
	// https://codeforces.com/problemset/problem/997/C 2500
	calcAllInv := func() {
		const mod = 998244353
		const mx int = 1e6
		inv := [mx + 1]int{}
		inv[1] = 1
		for i := 2; i <= mx; i++ {
			inv[i] = (mod - mod/i) * inv[mod%i] % mod
		}
	}

	// 线性求逆元·其二（离线逆元）
	// 求 a1, a2, ..., an mod p 的逆元
	// 根据 ai^-1 ≡ Πai/ai * (Πai)^-1 (mod p)，求出 Πai 的前缀积和后缀积可以得到 Πai/ai，从而求出 ai^-1 mod p
	// https://zhuanlan.zhihu.com/p/86561431
	// 模板题 https://www.luogu.com.cn/problem/P5431
	calcAllInv2 := func(a []int, p int) []int {
		n := len(a)
		pre := make([]int, n+1)
		pre[0] = 1
		for i, v := range a {
			pre[i+1] = pre[i] * v % p
		}
		invMulAll := invP(pre[n], p)
		suf := make([]int, n+1)
		suf[n] = 1
		for i := len(a) - 1; i > 0; i-- { // i=0 不用求
			suf[i] = suf[i+1] * a[i] % p
		}
		inv := make([]int, n)
		for i, pm := range pre[:n] {
			inv[i] = pm * suf[i+1] % p * invMulAll % p
		}
		return inv
	}

	// 模数两两互质的线性同余方程组 - 中国剩余定理 (CRT)
	// 模意义下的拉格朗日插值
	// x ≡ bi (mod mi), bi 与 mi 互质且 Πmi <= 1e18
	// bi 可以是负数
	// https://blog.csdn.net/synapse7/article/details/9946013
	// https://codeforces.com/blog/entry/61290
	// 模板题 https://www.luogu.com.cn/problem/P1495
	// https://codeforces.com/problemset/problem/1515/G 2700 
	// - 如果模数不要求互素，那么充要条件为任意一对 (bi,bj) 关于模 gcd(mi,mj) 同余，即 bi-bj 是 gcd(mi,mj) 的倍数
	// - https://chatgpt.com/c/68df79a4-7770-8321-9e7c-82993277164a
	crt := func(b, m []int) (x int) {
		M := 1
		for _, mi := range m {
			M *= mi
		}
		for i, mi := range m {
			Mi := M / mi
			_, inv, _ := exgcd(Mi, mi)
			x = (x + b[i]*Mi*inv) % M
		}
		x = (x + M) % M // 调整为非负
		return
	}

	// 扩展中国剩余定理 (EXCRT)
	// ai * x ≡ bi (mod mi)
	// 解为 x ≡ b (mod m)
	// 有解时返回 (b, m)，无解时返回 (0, -1)
	// 推导过程见《挑战程序设计竞赛》P292
	// 注意乘法溢出的可能
	// 推荐 https://blog.csdn.net/niiick/article/details/80229217
	// todo 模板题 https://www.luogu.com.cn/problem/P4777 https://www.luogu.com.cn/problem/P4774
	// https://codeforces.com/contest/1500/problem/B
	excrt := func(A, B, M []int) (x, m int) {
		m = 1
		for i, mi := range M {
			a, b := A[i]*m, B[i]-A[i]*x
			d := gcd(a, mi)
			if b%d != 0 {
				return 0, -1
			}
			t := divM(b/d, a/d, mi/d)
			x += m * t
			m *= mi / d
		}
		x = (x%m + m) % m
		return
	}

	// 另一种写法，参考进阶指南 p.155
	// todo 待整理
	// excrt := func(a, m []int) (x int) {
	//	x = a[0]
	//	M := m[0]
	//	for i := 1; i < len(a); i++ {
	//		mi := m[i]
	//		c := (a[i] - x%mi + mi) % mi
	//		gcd, inv, _ := exgcd(M, mi)
	//		if c%gcd != 0 {
	//			return -1
	//		}
	//		c /= gcd
	//		mi /= gcd
	//		inv = inv * c % mi
	//		x += inv * M
	//		M *= mi
	//		x %= M
	//	}
	//	x = (x + M) % M
	//	return
	//}

	// Logaritm Discret - Algoritmul Baby-Step Giant-Step (BSGS)
	// a^x ≡ b (mod p), a și p coprimi
	// Când există soluție returnează x, când nu există returnează -99, astfel încât operația +1 din exBSGS să nu afecteze verificarea lipsei soluției
	// Complexitate temporală O(√p)
	// Vezi ghidul avansat p.155
	// todo https://www.luogu.com.cn/blog/command-block/yuan-gen-li-san-dui-shuo-xiang-guan
	//      http://blog.miskcoo.com/2015/05/discrete-logarithm-problem
	//      https://www.luogu.com.cn/blog/hzoiliuchang/shuo-lun-zhi-bsgs-suan-fa
	//
	// Problemă șablon https://www.luogu.com.cn/problem/P3846
	// https://atcoder.jp/contests/abc222/tasks/abc222_g
	// todo https://atcoder.jp/contests/abc270/tasks/abc270_g
	babyStepGiantStep := func(a, b, p, k int) int { // Pentru non-exBSGS k=1
		b %= p
		t := int(math.Sqrt(float64(p))) + 1
		mp := map[int]int{}
		for j, x := 0, b; j < t; j++ {
			mp[b] = j
			x = x * a % p
		}
		a = powM(a, t, p)
		if a == 0 {
			if b == 0 {
				return 1
			}
			return -99
		}
		for i, x := 0, k; i < t; i++ {
			if j, ok := mp[x]; ok && i*t >= j {
				return i*t - j
			}
			x = x * a % p
		}
		return -99
	}

	// Algoritmul Baby-Step Giant-Step Extins
	// a^x ≡ b (mod m), a și m nu sunt neapărat coprimi
	// https://zhuanlan.zhihu.com/p/132603308
	// Problemă șablon https://www.luogu.com.cn/problem/P4195
	var _exBSGS func(a, b, m, k int) int
	_exBSGS = func(a, b, m, k int) int {
		if b == 1 {
			return 0
		}
		if a == 0 && b == 0 {
			return 1
		}
		g := gcd(a, m)
		if b%g > 0 {
			return -99
		}
		if g == 1 {
			return babyStepGiantStep(a, b, m, k%m)
		}
		return 1 + _exBSGS(a, b/g, m/g, k*a/g%m)
	}

	exBSGS := func(a, b, m int) int {
		x := _exBSGS(a%m, b%m, m, 1)
		phiM := calcPhi(m)
		if x > phiM {
			x = x%phiM + phiM
		}
		return x
	}

	// Reziduuri Pătratice x^2 ≡ a (mod p)       Reziduuri pătratice
	// Un număr a, dacă nu este multiplu de p și este congruent modulo p cu pătratul unui număr, atunci a se numește reziduu pătratic modulo p
	// https://en.wikipedia.org/wiki/Quadratic_residue
	// https://en.wikipedia.org/wiki/Cipolla%27s_algorithm
	// https://oi-wiki.org/math/quad-residue/
	// https://blog.csdn.net/doyouseeman/article/details/52033204
	// Tonelli-Shanks https://www.luogu.com.cn/blog/242973/solution-p5491
	// Problemă șablon https://www.luogu.com.cn/problem/P5491
	modSqrt := func(x, p int) []int { // p trebuie să fie număr prim impar
		if x == 0 {
			return []int{0}
		}
		x0 := new(big.Int).ModSqrt(big.NewInt(int64(x)), big.NewInt(int64(p)))
		if x0 == nil {
			return nil
		}
		// Dacă se cere cel mai mic în față, verifică
		return []int{int(x0.Int64()), p - int(x0.Int64())}
	}

	// Verifică dacă a este reziduu pătratic modulo p, p trebuie să fie număr prim impar
	// Simbolul Jacobi este -1
	isQuadraticResidue := func(a, p int) bool {
		return big.Jacobi(big.NewInt(int64(a)), big.NewInt(int64(p))) < 0
	}

	// todo Reziduuri de ordin N / Ecuații de congruență de grad înalt x^a ≡ b (mod p)
	// todo Problemă șablon https://www.luogu.com.cn/problem/P5668

	// https://oeis.org/A072994 Number of solutions to x^n ≡ 1 (mod n), 1<=x<=n
	// Least k > 0 such that the number of solutions to x^k == 1 (mod k) 1 <= x <= k is equal to n, or 0 if no such k exists https://oeis.org/A072995

	// https://oeis.org/A182865 Minimal number of quadratic residues
	// a(n) is the least integer m such that any nonzero square is congruent (mod n) to one of the squares from 1 to m^2
	// Schimbând 1000 din această problemă în i, cel mult trebuie să enumeri până la a(i) https://ac.nowcoder.com/acm/contest/6489/A

	// https://oeis.org/A000224 Number of distinct squares residues mod n
	// Multiplicative with a(p^e) = floor(p^e/6) + 2 IF p = 2 ELSE floor(p^(e+1)/(2p + 2)) + 1
	// https://oeis.org/A046530 Number of distinct cubic residues mod n

	/* Factorial Combinări/Coeficienți Binomiali */

	// https://en.wikipedia.org/wiki/Factorial
	// https://oeis.org/A000142
	// https://en.wikipedia.org/wiki/Stirling%27s_approximation
	// n! ~ √(2πn)*(n/e)^n
	// https://oeis.org/A061375 n! ridicat la puterea n, rotunjit în jos Integer part of geometric mean of first n positive integers
	// https://oeis.org/A214046 n! ridicat la puterea n, rotunjit în sus Least m>0 such that n! <= m^n
	// De asemenea, se poate folosi math.Gamma(float64(k+1)) pentru a calcula k!
	factorial := []int{
		1, 1, 2, 6, 24, 120, /*5!*/
		720, 5040, 40320, 362880, 3628800, /*10!*/
		39916800, 479001600, 6227020800, 87178291200, 1307674368000, /*15!*/
		20922789888000, 355687428096000, 6402373705728000, 121645100408832000, 2432902008176640000, /*20!*/
	}

	// 【Șablon】Algoritm de factorial rapid https://www.luogu.com.cn/problem/P5282

	// https://oeis.org/A061006 Teorema lui Wilson Wilson's theorem
	// https://en.wikipedia.org/wiki/Wilson%27s_theorem
	// Dacă p este număr prim, (p-1)! % p = p-1
	// Dacă p este număr compus, (p-1)! % p = 0 cu excepția p=4, când (p-1)! % p = 2

	// https://oeis.org/A008904  Ultima cifră nenulă a lui n!  a(n) is the final nonzero digit of n!
	// https://math.stackexchange.com/questions/130352/last-non-zero-digit-of-a-factorial
	// https://blog.csdn.net/LuckilyYu/article/details/2078993
	// 1, 1, 2, 6, 4, 2, 2, 4, 2, 8, 8, 8, 6, 8, 2, 8, 8, 6, 8, 2, 4, 4, 8, 4, 6, 4, 4, 8, 4, 6, 8, 8, 6, 8, 2, 2, 2
	// Problemă interesantă https://math.stackexchange.com/questions/3334779/what-is-the-last-non-zero-digit-of-dots2018-underset-text-occurs-1009
	/*
		def a(n: int) -> int:
		    if n <= 1:
		        return 1
		    return 6 * [1, 1, 2, 6, 4, 4, 4, 8, 4, 6][n % 10] * (3 ** (n // 5 % 4)) * a(n // 5) % 10
	*/

	// Produsul progresiei aritmetice convertit în factorial https://atcoder.jp/contests/m-solutions2019/tasks/m_solutions2019_e

	// https://oeis.org/A003070 a(n) = ceiling(log_2(n!))
	// https://oeis.org/A067850 Highest power of 2 not exceeding n!
	// https://oeis.org/A049606 Largest odd divisor of n!
	// https://oeis.org/A240533 a(n) = numerators of n!/10^n

	calcFactorial := func(n int) int {
		res := 1 % mod
		for i := 2; i <= n; i++ {
			res = res * i % mod
		}
		return res
	}
	// Când n este mai mic decât 1 returnează 1
	calcFactorialBig := func(n int) *big.Int {
		return new(big.Int).MulRange(1, int64(n))
	}

	initFactorial := func() {
		const mx int = 1e6
		F := [mx + 1]int{1}
		for i := 1; i <= mx; i++ {
			F[i] = F[i-1] * i % mod
		}
	}

	// Factorial modulo număr prim (număr prim mic)
	// Complexitate temporală O(plogn)
	// todo De organizat https://cp-algorithms.com/algebra/factorial-modulo.html
	// todo O(√n logn) vezi https://www.luogu.com.cn/problem/P5282
	_factorial := func(n, p int) int {
		res := 1
		for ; n > 1; n /= p {
			if n/p&1 == 1 {
				res = res * (p - 1) % p
			}
			for i := 2; i <= n%p; i++ {
				res = res * i % p
			}
		}
		return res
	}

	// Factorial dublu
	// https://en.wikipedia.org/wiki/Double_factorial

	// Factorial par
	// https://oeis.org/A000165 Double factorial of even numbers: (2n)!! = 2^n*n!
	calcEvenFactorialBig := func(n int) *big.Int {
		return new(big.Int).Lsh(new(big.Int).MulRange(1, int64(n)), uint(n))
	}

	// Factorial impar
	// https://oeis.org/A001147 Double factorial of odd numbers: (2*n-1)!! = 1*3*5*...*(2*n-1) = A(2*n,n) / 2^n
	// 1, 3, 15, 105, 945, 10395, 135135, 2027025, 34459425, 654729075, 13749310575, 316234143225, 7905853580625, ...
	// Numărul de moduri de a alege n perechi disjuncte de elemente din 2*n elemente
	// Numărul de cuplaje perfecte în graful complet K(2n)
	// https://atcoder.jp/contests/abc236/tasks/abc236_d
	// LC1359 Numărul de secvențe valide de livrare https://leetcode.cn/problems/count-all-valid-pickup-and-delivery-options/
	// Factorial impar modulo 2^64 http://acm.hdu.edu.cn/showproblem.php?pid=6481 https://www.90yang.com/hdu6481-a-math-problem/
	calcOddFactorialBig := func(n int) *big.Int {
		return new(big.Int).Rsh(new(big.Int).MulRange(int64(n+1), int64(2*n)), uint(n))
	}

	// https://oeis.org/A002109 Hyperfactorials: Product_{k=1..n} k^k

	// https://oeis.org/A010786 Floor-factorial numbers: a(n) = Product_{k=1..n} floor(n/k)
	// 1, 2, 3, 8, 10, 36, 42, 128, 216, 600, 660, 3456, 3744, 9408, 18900, 61440, 65280, 279936, 295488, 1152000, 2116800, 4878720, 5100480, 31850496, 41472000, 93450240, 163762560, 568995840, 589317120, 3265920000, 3374784000
	// https://oeis.org/A309912 a(n) = Product_{p prime, p <= n} floor(n/p)

	// GCD(C(n,1),C(n,2),...,C(n,n-1))
	// = p, n = p^k (p is a prime)
	// = 1, otherwise

	// binomial(n, floor(n/2)) https://oeis.org/A001405
	// a(n) ~ 2^n / sqrt(π * n/2)     O(2^n / sqrt(n))         Formula lui Stirling
	// a(2n) ~ 4^n / sqrt(πn)         O(4^n / sqrt(n))
	// Alegând aleator un subset dintr-un set de mărime n, probabilitatea de a alege un subset de mărime floor(n/2) este aproximativ 1 / sqrt(π * n/2)
	// Sperner's theorem says that this is the maximal number of subsets of an n-set such that no one contains another
	// Termeni pari: https://oeis.org/A000984 Central binomial coefficients: binomial(2*n,n) = (2*n)!/(n!)^2
	// - Sumă de prefix https://oeis.org/A006134 a(n) = Sum_{k=0..n} binomial(2*k,k)    GF(x) = 1 / ((1-x) * sqrt(1-4*x))
	//                                  a(n) ~ 2^(2*n+2) / (3*sqrt(πn))
	// EXTRA: https://oeis.org/A100071 a(n) = n * A001405(n-1) = 1, 2, 6, 12, 30, 60, 140, 280, 630, 1260, ...
	//                                 a(n) = a(n-1) * n / floor(n/2)
	// EXTRA: https://oeis.org/A107373 a(n) = (n/2) * A001405(n-1) - 2^(n-2)
	combHalf := []int{
		1, 1, 2, 3, 6, 10, 20, 35, 70, 126, // C(9,4)
		252, 462, 924, 1716, 3432, 6435, 12870, 24310, 48620, 92378, // C(19,9)
		184756, 352716, 705432, 1352078, 2704156, 5200300, 10400600, 20058300, 40116600, 77558760, // C(29,14)
		155117520, 300540195, 601080390, 1166803110, 2333606220, 4537567650, 9075135300, 17672631900, 35345263800, 68923264410, // C(39,19)
		137846528820, 269128937220, 538257874440, 1052049481860, 2104098963720, 4116715363800, 8233430727600, 16123801841550, 32247603683100, 63205303218876, // C(49,24)
		126410606437752, 247959266474052, 495918532948104, 973469712824056, 1946939425648112, 3824345300380220, 7648690600760440, 15033633249770520, 30067266499541040, 59132290782430712, // C(59,29)
		118264581564861424, 232714176627630544, 465428353255261088, 916312070471295267, 1832624140942590534, 3609714217008132870, 7219428434016265740, // C(66,33)
	}

	// Combinări/Coeficienți binomiali
	// Fără modulo, aplicabil doar pentru n și k mici
	// https://atcoder.jp/contests/abc202/tasks/abc202_d
	initComb := func() {
		const mx = 60
		C := [mx + 1][mx + 1]int{}
		for i := 0; i < len(C); i++ {
			C[i][0], C[i][i] = 1, 1
			for j := 1; j < i; j++ {
				C[i][j] = C[i-1][j-1] + C[i-1][j]
			}
		}
	}

	// O(n) precalculare factorial și inversul său modular, O(1) calculare combinări
	// Generalizare: cu această metodă se poate calcula O(1) produsul subșirurilor
	// Problemă șablon https://www.luogu.com.cn/problem/B3717
	// Șablon pentru combinări modulo 10 https://leetcode.cn/problems/check-if-digits-are-equal-in-string-after-operations-ii/solution/mo-shu-wei-he-shu-shi-de-zu-he-shu-by-en-8x7t/
	{
		const mx int = 2e6
		F := [mx + 1]int{1}
		for i := 1; i <= mx; i++ {
			F[i] = F[i-1] * i % mod
		}
		invF := [...]int{mx: pow(F[mx], mod-2)}
		for i := mx; i > 0; i-- {
			invF[i-1] = invF[i] * i % mod
		}
		C := func(n, k int) int {
			if k < 0 || k > n {
				return 0
			}
			return F[n] * invF[k] % mod * invF[n-k] % mod
		}
		P := func(n, k int) int {
			if k < 0 || k > n {
				return 0
			}
			return F[n] * invF[n-k] % mod
		}

		// Teorema lui Lucas https://en.wikipedia.org/wiki/Lucas%27s_theorem
		// https://yangty.blog.luogu.org/lucas-theorem-note
		// C(n,m)%p = C(n%p,m%p) * C(n/p,m/p) % p
		// Atenție la inițializarea F și invF, mx se ia mod-1
		// Consecință: când n&m==m, C(n,m) este impar, altfel este par https://en.wikipedia.org/wiki/Lucas%27s_theorem#Consequences
		// - https://www.zhihu.com/question/64270942
		// - https://atcoder.jp/contests/agc043/tasks/agc043_b
		// https://www.luogu.com.cn/problem/P3807
		// https://www.luogu.com.cn/problem/P7386
		// todo https://atcoder.jp/contests/arc117/tasks/arc117_c
		// https://www.luogu.com.cn/problem/P6669 Numărul de combinări care sunt multipli de mod
		// - https://www.luogu.com.cn/problem/P8688
		var lucas func(int, int) int
		lucas = func(n, k int) int {
			if k == 0 {
				return 1
			}
			return C(n%mod, k%mod) * lucas(n/mod, k/mod) % mod
		}

		// Teorema lui Kummer https://en.wikipedia.org/wiki/Kummer%27s_theorem
		// todo https://atcoder.jp/contests/arc137/tasks/arc137_d

		// Combinări cu repetare https://en.wikipedia.org/wiki/Combination#Number_of_combinations_with_repetition
		// Numărul de moduri H(n,k)=C(n+k-1,k) https://oeis.org/A059481
		// Echivalent cu așezarea a k bile identice în n cutii distincte, permițând cutii goale
		//		Metoda separatoarelor: considerăm n cutii ca n-1 separatoare, astfel avem k+n-1 poziții totale, alegem k poziții pentru bile, restul pentru separatoare. Astfel împărțim k bile în n părți, așezate în cutiile corespunzătoare
		// NOTE: Dacă schimbăm în「cel mult k bile」, echivalent cu adăugarea unei cutii, pentru「bilele nepuse în cutii」
		// NOTE: mx trebuie să fie dublu spațiu!
		H := func(n, k int) int { return C(n+k-1, k) }
		// De asemenea echivalent cu: dați numărul de tipuri de valori ale elementelor kinds și lungimea secvenței length, găsiți câte secvențe non-descrescătoare există
		// Poate fi înțeles și ca parcurgerea unei căi monotone pe o grilă length * (kinds-1)
		// Diagrama https://leetcode.cn/problems/find-the-count-of-monotonic-pairs-ii/solutions/2876190/qian-zhui-he-you-hua-dppythonjavacgo-by-3biek/
		// https://leetcode.cn/problems/find-the-count-of-monotonic-pairs-ii/
		H = func(kinds, length int) int { return C(kinds+length-1, length) }

		// Numere Catalan
		// Cn = C(2n,n)/(n+1) = C(2n,n)-C(2n,n-1)
		// Recurență C(n) = 2*(2*n-1)*C(n-1)/(n+1) cu C(0) = 1
		// principiul reflexiei
		// Pentru demonstrație vezi sfârșitul acestui videoclip https://www.bilibili.com/video/BV1E8411f7Mu/?t=33m16s
		// https://www.bilibili.com/video/BV1iT92YAEfs/
		// https://en.wikipedia.org/wiki/Catalan_number
		// https://oeis.org/A000108
		// https://codeforces.com/blog/entry/135139
		// Începând de la n=0：1, 1, 2, 5, 14, 42, 132, 429, 1430, 4862, 16796, 58786, 208012, 742900, 2674440, 9694845, 35357670, 129644790
		// Numărul de căi monotone în grila n×n fără a traversa diagonala
		// Numărul de partiții fără intersecții ale mulțimii n (problema strângerilor de mână care nu se intersectează) LC1259 https://leetcode.cn/problems/handshakes-that-dont-cross/
		// Dyck Path https://mathworld.wolfram.com/DyckPath.html
		// https://www.luogu.com.cn/problem/P1641
		//
		// https://codeforces.com/problemset/problem/1830/C
		//
		// Extragând un 2 din toți factorii pari, obținem (2n)! = 1*3*5*...*(2n-1) * (2^n) * (n!)
		// Deci C(2*n,n)/(n+1) = (2*n)!/(n!)/(n+1)! = 1*3*5*...*(2n-1)*(2^n)/(n+1)!
		// Deoarece numărul factorilor de 2 din n! = n/2 + n/4 + ... + n/2^k <= n-1 cu egalitate dacă și numai dacă n este 2^k
		// Comparând numărul factorilor de 2 din numărător și numitor, se poate deduce:
		//     Numărul Catalan este impar dacă și numai dacă n+1 este 2^k
		//
		// EXTRA: Cazul multidimensional https://loj.ac/p/6051
		Catalan := func(n int) int { return F[2*n] * invF[n+1] % mod * invF[n] % mod }
		Catalan = func(n int) int { return int(new(big.Int).Rem(new(big.Int).Div(new(big.Int).Binomial(int64(2*n), int64(n)), big.NewInt(int64(n+1))), big.NewInt(mod)).Int64()) }

		// Numere Motzkin Motzkin number https://oeis.org/A001006
		// Numărul de căi pe grilă de la (0,0) la (n,0), fiecare pas poate fi doar spre dreapta (poate fi dreapta-sus, dreapta-jos, orizontal-dreapta), și interzis să coboare sub y=0
		// M(n) = Sum_{i=0..n/2} C(n,2*i)*Catalan(i)
		// https://en.wikipedia.org/wiki/Motzkin_number
		// Include funcția generatoare https://mathworld.wolfram.com/MotzkinNumber.html
		// Derivarea funcției generatoare https://zhuanlan.zhihu.com/p/187502941
		// https://blog.csdn.net/acdreamers/article/details/41213667
		// http://acm.hdu.edu.cn/showproblem.php?pid=3723
		Motzkin := func(n int) (res int) {
			for i := 0; i <= n/2; i++ {
				res = (res + C(n, 2*i)*Catalan(i)) % mod
			}
			return
		}

		// EXTRA: Dacă se limitează doar punctul de start la (0,0), punctul final poate fi orice (n,i) https://oeis.org/A005773
		// a(0)=1, a(n) = Sum_{k=0..n-1} M(k)*a(n-k-1)

		// EXTRA: Punctul de start (0,i), punctul final (n,j) https://oeis.org/A081113 Numărul de căi de lungime n-1 pe care le poate lua un rege de la o parte a unei table de șah n X n la partea opusă
		// a(n) = numărul de secvențe (a_1,a_2,...,a_n) cu 1<=a_i<=n pentru toți i și |a_(i+1)-a_(i)|<=1 pentru 1<=i<=n-1
		// a(n) = Sum_{k=1..n} k*(n-k+1)*M(n-1, k-1) unde M() este triunghiul Motzkin https://oeis.org/A026300
		// 1, 4, 17, 68, 259, 950, 3387, 11814, 40503, 136946, 457795, 1515926, 4979777, 16246924, 52694573, 170028792, 546148863, 1747255194, 5569898331, 17698806798, 56076828573, 177208108824, 558658899825, 1757365514652

		// Numere Narayana Narayana number (Narayana triangle) https://oeis.org/A001263
		// Numărul de căi pe grilă de la (0,0) la (2n,0) cu exact k vârfuri, fiecare pas poate fi doar dreapta-sus sau dreapta-jos (nu orizontal), și interzis să coboare sub axa x
		// N(n,k) = C(n,k)*C(n,k-1)/n
		// https://en.wikipedia.org/wiki/Narayana_number

		// Numere Fuss-Catalan, căi (m-1)-Dyck și arbori m-ari https://www.luogu.com.cn/blog/your-alpha1022/solution-p2767

		// Unele probleme de combinatorică pot folosi
		pow2 := [mx + 1]int{1}
		for i := 1; i <= mx; i++ {
			pow2[i] = pow2[i-1] << 1 % mod
		}

		_ = []interface{}{C, P, H, Catalan, Motzkin}
	}

	// Considerăm formula recursivă C(n,i) = C(n,i-1) * (n+1-i) / i, deoarece C(n,i) este întreg, împărțirea este întotdeauna exactă
	// https://leetcode.cn/problems/unique-paths/solutions/3062432/liang-chong-fang-fa-dong-tai-gui-hua-zu-o5k32/
	comb := func(n, k int) int {
		k = min(k, n-k)
		res := 1
		for i := 1; i <= k; i++ {
			res = res * (n + 1 - i) / i
			//if res > upperLimit { return upperLimit + 1 }
		}
		return res
	}

	// Aplicabil pentru n foarte mare dar k sau n-k mic (sau calculare o singură dată a combinărilor, spațiu O(1))
	// https://codeforces.com/problemset/problem/451/E 2300
	// https://codeforces.com/problemset/problem/1526/E 2400
	combMod := func(n, k int) int {
		if n < k {
			return 0
		}
		k = min(k, n-k)
		// Atenție când k = 0 trebuie să returneze 1
		n %= mod
		a, b := 1, 1
		for i := 1; i <= k; i++ {
			a = a * (n - i + 1) % mod
			b = b * i % mod
		}
		return a * pow(b, mod-2) % mod
	}

	// Permutări cu repetiție, cu constrângere de limită superioară
	// https://leetcode.cn/problems/smallest-palindromic-rearrangement-ii/
	permRepeat := func(n int, cnt []int, upperLimit int) int {
		res := 1
		for _, c := range cnt {
			if c == 0 {
				continue
			}
			// Mai întâi alegem c poziții din n pentru litera curentă
			combRes := comb(n, c)
			if res > upperLimit/combRes {
				return upperLimit + 1 // Prea mare
			}
			res *= combRes
			// Din pozițiile rămase alegem poziții pentru următoarea literă
			n -= c
		}
		return res
	}

	// Generează a k-a permutare cu repetiție a array-ului a
	// Se presupune că a[i] este în intervalul 0 până la max(a)
	// k începe de la 1
	// Dacă nu există a k-a permutare, returnează nil
	// Complexitate temporală O(nU)
	// Dacă domeniul de valori este mare, se poate folosi treap pentru a menține suma de prefix a cnt, căutare binară pentru numărul de umplut, atingând O(nlogn) timp
	// https://leetcode.cn/problems/smallest-palindromic-rearrangement-ii/
	kthPermRepeat := func(a []int, k int) []int {
		n := len(a)
		mx := slices.Max(a) // 25 sau valoarea maximă

		total := make([]int, mx+1)
		for _, v := range a {
			total[v]++
		}

		cnt := make([]int, mx+1)
		perm := 1
		i, j := n-1, mx
		// Calculează numărul de permutări invers
		for ; i >= 0 && perm < k; i-- {
			for cnt[j] == total[j] {
				j--
			}
			cnt[j]++
			perm = perm * (n - i) / cnt[j]
		}

		if perm < k {
			return nil
		}

		ans := make([]int, 0, n)
		// Avem deja suficiente permutări, pentru pozițiile <= i umplem direct cu permutarea lexicografic minimă
		for v, c := range cnt[:j+1] {
			for range total[v] - c {
				ans = append(ans, v)
			}
		}

		// Metoda încercării de umplere
		j0 := j
		for i++; i < n; i++ {
			for j := j0; j < 26; j++ {
				if cnt[j] == 0 {
					continue
				}
				// Presupunem că umplem cu j, deducem p din perm = p * (n-i) / cnt[j]
				p := perm * cnt[j] / (n - i)
				if p >= k {
					ans = append(ans, j)
					cnt[j]--
					perm = p
					break
				}
				k -= p
			}
		}

		// Dacă domeniul de valori este mare, conform cu perm * preS / (n-i) >= k,
		// Căutare binară în treap (sau Fenwick tree) pentru cel mai mic preS >= (k * (n-i) + perm-1) / perm, indexul acestei sume de prefix (minus unu) este numărul pe care trebuie să-l umplem
		// https://leetcode.cn/problems/smallest-palindromic-rearrangement-ii/submissions/622148771/
		type pair struct{ v, c int }
		t := newTreapWith[pair](func(a, b pair) int { return a.v - b.v }, func(p pair) int { return p.c })
		for v, c := range cnt {
			t.put(pair{v, c}, 1)
		}
		for i++; i < n; i++ {
			j, sum := t.lowerBoundPreSum((k*(n-i) + perm - 1) / perm)
			j--

			k -= perm * (sum - cnt[j]) / (n - i)
			perm = perm * cnt[j] / (n - i)

			ans = append(ans, j)
			t.put(pair{j, cnt[j]}, -1)
			cnt[j]--
			t.put(pair{j, cnt[j]}, 1)
		}

		return ans
	}

	// Codul Lehmer: calculează a k-a permutare după o permutare dată
	// 1. Găsește codul Lehmer
	// 2. Adaugă k la codul Lehmer (adunare în bază mixtă)
	// 3. Decodifică pentru a obține permutarea
	// https://en.wikipedia.org/wiki/Lehmer_code
	// https://codeforces.com/problemset/problem/501/D 2000
	// https://acm.hdu.edu.cn/showproblem.php?pid=5061
	// http://bailian.openjudge.cn/practice/2996?lang=en_US
	nextKPerm := func(a []int, k int) []int {
		panic("todo")
	}
	_ = nextKPerm

	// todo Cazul mulțimilor cu repetiție
	// https://leetcode.cn/problems/minimum-adjacent-swaps-to-reach-the-kth-smallest-number/description/
	// https://github.com/981377660LMT/algorithm-study/blob/3a5b3129f79b227e4f49d216acbeb3470b391f52/19_%E6%95%B0%E5%AD%A6/%E6%95%B0%E8%AE%BA/%E5%BA%B7%E6%89%98%E5%B1%95%E5%BC%80/kthNextPermutation.py
	nextKPermRepeat := func(a []int, k int) []int {
		panic("todo")
	}
	_ = nextKPermRepeat

	// Metodă alternativă de calculare a combinărilor
	{
		var n, k int64
		// Atenție când n este negativ, poate rezulta un rezultat diferit de 0, acest caz trebuie tratat special
		// Când 0 <= n < k rezultatul este 0
		_ = new(big.Int).Binomial(n, k).Int64() // small
		_ = new(big.Int).Rem(new(big.Int).Binomial(n, k), big.NewInt(mod)).Int64()
		_ = int(math.Round(math.Gamma(float64(n+1)) / math.Gamma(float64(k+1)) / math.Gamma(float64(n-k+1))))
	}

	// Teorema lui Lucas Extinsă
	// todo https://blog.csdn.net/niiick/article/details/81064156
	// https://blog.csdn.net/skywalkert/article/details/52553048
	// https://blog.csdn.net/skywalkert/article/details/104681101
	// https://cp-algorithms.com/combinatorics/binomial-coefficients.html
	// Problemă șablon https://www.luogu.com.cn/problem/P4720
	// Text porcului antic https://www.luogu.com.cn/problem/P2480

	// Numere Stirling (Numere Stirling de ciclare, Numere Stirling de subset)
	// https://en.wikipedia.org/wiki/Stirling_number
	// https://oi-wiki.org/math/stirling/
	// todo Patru metode de calculare a numerelor Stirling https://www.luogu.com.cn/blog/command-block/si-te-lin-shuo-zong-jie
	// todo https://www.luogu.com.cn/blog/xzc/zu-ge-shuo-xue-hu-si-te-lin-shuo
	// https://blog.csdn.net/ACdreamers/article/details/8521134
	// O identitate simetrică a numerelor Stirling și extensia sa https://blog.csdn.net/EI_Captain/article/details/108806153
	// 【Numere Stirling de Tipul I】s(n,k) https://oeis.org/A008275
	// Versiune valoare absolută https://oeis.org/A130534 coefficients of the polynomial (x+1)(x+2)...(x+n), expanded in increasing powers of x
	//    Definit ca coeficienții expansiunii factorialului descrescător corespunzător
	//    Numărul de moduri de a aranja n elemente în k permutări ciclice nevide
	//    Formula recursivă pentru s(n,k): s(n,k)=(n-1)*s(n-1,k)+s(n-1,k-1), 1<=k<=n-1
	//    Condiții la limită: s(n,0)=0, n>=1    s(n,n)=1, n>=0
	//    LC1866 https://leetcode.cn/problems/number-of-ways-to-rearrange-sticks-with-k-sticks-visible/
	//    Arhitecți https://www.luogu.com.cn/problem/P4609
	//    UVa1638 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=825&page=show_problem&problem=4513
	//    todo https://www.luogu.com.cn/problem/P5408
	//         https://www.luogu.com.cn/problem/P5409
	//         https://codeforces.com/problemset/problem/1516/E 2500
	//         https://codeforces.com/problemset/problem/960/G 2900
	// 【Numere Stirling de Tipul II】S2(n,k) https://oeis.org/A008277
	//    Numărul de moduri de a împărți n elemente în k mulțimi nevide
	//    Calculare cu incluziune-excluziune pentru un termen individual S2(n,k) = (1/k!) * ∑{i=0..k} (-1)^(k-i)*C(k, i)*i^n
	//         https://codeforces.com/problemset/problem/1342/E
	//         https://www.luogu.com.cn/problem/P1287
	//    Formula recursivă pentru S2(n,k): S2(n,k)=k*S2(n-1,k)+S2(n-1,k-1), 1<=k<=n-1
	//    Condiții la limită: S(n,0)=0, n>=1    S(n,n)=1, n>=0
	//    LC1692 https://leetcode.cn/problems/count-ways-to-distribute-candies/
	//    https://codeforces.com/problemset/problem/932/E 2400
	//    https://codeforces.com/problemset/problem/1716/F 2500 Convertește puterea în factorial descrescător https://chatgpt.com/c/6836d520-3efc-8011-ac52-a2207a5251d0
	//    https://codeforces.com/problemset/problem/1278/F 2600 Convertește puterea în factorial descrescător https://chatgpt.com/c/68284f34-38cc-8011-9dd2-04beb3fbed53
	//    - https://www.luogu.com.cn/article/v9zshgeb
	//    https://www.luogu.com.cn/problem/P5395
	//    todo https://www.luogu.com.cn/problem/P5396
	//    https://oeis.org/A019538 n poziții, fiecare poziție umplută cu un număr din [1,k], cerință ca fiecare număr să apară cel puțin o dată => k!*S2(n,k)
	// Numere Stirling generalizate: a(n) = n! * Sum_{k=0..n-1} (k+1)/(n-k) https://oeis.org/A001705
	// - Pentru fiecare permutare de la 1~n, calculează suma elementelor după eliminarea duplicatelor din array-ul de minime de sufix
	// Unsigned Stirling numbers of first kind: s(n+1,2): a(n+1) = (n+1)*a(n) + n! https://oeis.org/A000254
	// todo Numere Stirling, Introducere în inversiunea Stirling https://www.yijan.co/si-te-lin-shu-si-te-lin-fan-yan-chu-tan/
	// todo https://codeforces.com/contest/1278/problem/F Luogu are soluții cu algoritmi optimizați
	stirling1 := func(n int) [][]int {
		s := make([][]int, n+1)
		for i := range s {
			s[i] = make([]int, n+1) // K+1
		}
		s[0][0] = 1
		for i := 1; i <= n; i++ {
			for j := 1; j <= i; j++ { // j <= K
				// Atenție la diferența între s și s2 de mai jos
				s[i][j] = (s[i-1][j-1] + s[i-1][j]*(i-1)) % mod
			}
		}
		return s
	}

	stirling2 := func(n int) [][]int {
		s2 := make([][]int, n+1)
		for i := range s2 {
			s2[i] = make([]int, n+1)
		}
		s2[0][0] = 1
		for i := 1; i <= n; i++ {
			for j := 1; j <= i; j++ {
				s2[i][j] = (s2[i-1][j-1] + s2[i-1][j]*j) % mod
			}
		}
		return s2
	}

	// Calculează doar linia n
	// https://codeforces.com/problemset/problem/932/E 2400
	stirling2Row := func(n int) []int {
		s2 := make([]int, n+1)
		s2[0] = 1
		for i := 1; i <= n; i++ {
			for j := i; j > 0; j-- {
				s2[j] = (s2[j-1] + s2[j]*j) % mod
			}
			s2[0] = 0
		}
		return s2
	}

	// Numere Stirling de Tipul II · Linie
	// https://www.luogu.com.cn/problem/P5395
	stirling2RowPoly := func(n int) poly {
		F := make([]int, n+1)
		F[0] = 1
		for i := 1; i <= n; i++ {
			F[i] = F[i-1] * i % P
		}
		invF := make(poly, n+1)
		invF[n] = nttPow(F[n], P-2)
		for i := n; i > 0; i-- {
			invF[i-1] = invF[i] * i % P
		}
		a := make(poly, n+1)
		b := make(poly, n+1)
		for i, v := range invF {
			if i&1 == 0 {
				a[i] = v
			} else {
				a[i] = P - v
			}
			b[i] = nttPow(i, n) * v % P
		}
		return a.conv(b)[:n+1]
	}

	// Numere Bell: numărul de moduri de a împărți o mulțime de cardinalitate n https://oeis.org/A000110
	// https://en.wikipedia.org/wiki/Bell_number
	// 1, 1, 2, 5, 15, 52, 203, 877, 4140, 21147, 115975, 678570, 4213597, 27644437, 190899322, 1382958545, ...
	// https://en.wikipedia.org/wiki/Bell_triangle https://oeis.org/A011971 Aitken's array
	// a(0,0)=1, a(n,0) = a(n-1,n-1), a(n,k) = a(n,k-1) + a(n-1,k-1)
	// a(n,k) reprezintă pentru împărțirea [0,n-1], cerința ca elementul k să formeze exact un subset cu un singur element, și să nu existe subset cu un singur element mai mare decât k, numărul de împărțiri sub această constrângere
	// În special, a(n,n) este numărul de împărțiri fără constrângeri
	// Alte formule
	// B(n+1) = Sum_{k=0..n} C(n,k)*B(k)
	// B(n) = Sum_{k=1..n} S2(n,k)
	//
	// https://codeforces.com/problemset/problem/908/E 2500
	bellTriangle := func(n int) [][]int {
		b := make([][]int, n+1) // Prima coloană b[i][0] este numărul Bell B(i)
		b[0] = []int{1}
		for i := 1; i <= n; i++ {
			b[i] = make([]int, i+1)
			b[i][0] = b[i-1][i-1]
			for j := 1; j <= i; j++ {
				b[i][j] = (b[i][j-1] + b[i-1][j-1]) % mod
			}
		}
		return b
	}

	// Numere Bell · Versiunea a doua
	// Implementare cu spațiu O(n)
	bellNumber := func(n int) []int {
		bell := make([]int, n+1)
		b := make([]int, n+1)
		b[0] = 1
		bell[0] = 1
		for i := 1; i <= n; i++ {
			pre := b[0]
			b[0] = b[i-1]
			bell[i] = b[0]
			for j := 1; j <= i; j++ {
				b[j], pre = (b[j-1]+pre)%mod, b[j]
			}
		}
		return bell
	}

	// Metoda polinomială pentru numerele Bell
	// https://blog.csdn.net/a_forever_dream/article/details/106489066
	// https://www.luogu.com.cn/problem/P5748
	bellPoly := func(n int) poly {
		F := make([]int, n+1)
		F[0] = 1
		for i := 1; i <= n; i++ {
			F[i] = F[i-1] * i % P
		}
		invF := make(poly, n+1)
		invF[n] = nttPow(F[n], P-2)
		for i := n; i > 1; i-- { // Atenție pentru calculul exp de mai jos, invF[0] = 0
			invF[i-1] = invF[i] * i % P
		}

		b := invF.exp()
		for i, v := range b {
			b[i] = v * F[i] % P
		}
		return b
	}

	// Numere Bell EXTRA: Cum să cauți toate împărțirile de mulțimi
	// Probleme conexe: https://codeforces.com/contest/954/problem/I
	setPartition := func(n int) {
		groups := [][]int{} // Sau folosește un array roots pentru a reprezenta nodurile rădăcină ale mulțimilor (reprezentant)
		var f func(int)
		f = func(p int) {
			if p == n {
				// do groups ...

				return
			}
			groups = append(groups, []int{p})
			f(p + 1)
			groups = groups[:len(groups)-1]
			for i := range groups {
				groups[i] = append(groups[i], p)
				f(p + 1)
				groups[i] = groups[i][:len(groups[i])-1]
			}
		}
		f(0)
	}

	// Numere Fubini (Numere Bell ordonate)
	// Numără numărul de ordonări slabe pe o mulțime de n elemente
	// Adică numărul de rezultate ale unei competiții cu n persoane, permițând egalități
	// https://en.wikipedia.org/wiki/Ordered_Bell_number https://oeis.org/A000670
	// a(n) = Sum_{k=0..n} k! * S2(n,k)
	// a(n) = Sum_{k=1..n} C(n,k) * a(n-k), a(0) = 1
	// Probleme conexe: UVa12034 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=242&page=show_problem&problem=3185

	// Numere Euleriene https://oeis.org/A008292
	// https://en.wikipedia.org/wiki/Eulerian_number
	// T(n, k) = k * T(n-1, k) + (n-k+1) * T(n-1, k-1), T(1, 1) = 1
	// T(n, k) = Sum_{j=0..k} (-1)^j * (k-j)^n * C(n+1, j)
	// todo Discuție pe scurt despre numerele Euleriene https://www.luogu.com.cn/blog/Karry5307/eulerian-numbers

	// Numere Mahoniene
	// https://en.wikipedia.org/wiki/Major_index
	// f(n,k) reprezintă numărul de permutări de la 1~n cu exact k inversiuni
	// O(nk) Metoda inserției + DP optimizat cu sume de prefix
	// https://leetcode.cn/problems/k-inverse-pairs-array/ 同 https://www.luogu.com.cn/problem/P2513
	// https://leetcode.cn/problems/count-the-number-of-inversions/
	// https://codeforces.com/problemset/problem/1542/E1 2400
	// https://codeforces.com/problemset/problem/1542/E2 2700

	// Înainte de optimizare O(n^2 * maxK) = O(n^4)
	mahonian := func(n int) [][]int {
		maxK := n * (n - 1) / 2
		f := make([][]int, n+1)
		for i := range f {
			f[i] = make([]int, maxK+1)
		}
		f[0][0] = 1
		for i := 1; i <= n; i++ {
			for j := range i*(i-1)/2 + 1 {
				s := 0
				// Inserarea noului număr i în permutarea 1~i-1, în funcție de poziția de inserare, va adăuga t=0~min(i-1,j) inversiuni
				for t := range min(i, j+1) {
					s += f[i-1][j-t]
				}
				f[i][j] = s % mod
			}
		}
		return f
	}

	// Optimizare cu sume de prefix O(n * maxK) = O(n^3)
	mahonian2 := func(n, maxK int) [][]int {
		//maxK := n * (n - 1) / 2
		f := make([][]int, n+1)
		for i := range f {
			f[i] = make([]int, maxK+1)
		}
		f[0][0] = 1
		sum := make([]int, maxK+2)
		for i := 1; i <= n; i++ {
			mx := min(i*(i-1)/2, maxK) // Dacă maxK este n*(n-1)/2, schimbă în i*(i-1)/2
			for j, v := range f[i-1][:mx+1] {
				sum[j+1] = sum[j] + v
			}
			for j := range mx + 1 {
				f[i][j] = (sum[j+1] - sum[max(j-i+1, 0)]) % mod
			}
		}
		return f
	}

	// Optimizare cu sume de prefix (in-place)
	// https://leetcode.cn/problems/k-inverse-pairs-array/
	mahonian3 := func(n, maxK int) int {
		if maxK > n*(n-1)/2 {
			return 0
		}
		const mod = 1_000_000_007
		f := make([]int, maxK+1)
		f[0] = 1
		for i := 1; i <= n; i++ {
			up := min(i*(i-1)/2, maxK)
			for j := 1; j <= up; j++ {
				f[j] = (f[j] + f[j-1]) % mod
			}
			for j := up; j >= i; j-- {
				f[j] = (f[j] - f[j-i] + mod) % mod
			}
		}
		return f[maxK]
	}

	//

	// Funcția Möbius Möbius function μ(n) https://oeis.org/A008683
	// μ(1)=1
	// μ(n)=0 dacă n conține un factor pătrat
	// μ(n)=(-1)^k, k=omega(n)
	// Dacă n>=2, atunci sum_{d|n} μ(d) = 0 (aceasta este o modalitate de a defini μ)
	// Adică μ(n) = - sum_{d|n,d<n} μ(d), aceasta este baza algoritmului de enumerare a seriilor armonice
	// https://en.wikipedia.org/wiki/M%C3%B6bius_function
	// https://oi-wiki.org/math/mobius/#_13
	// φ(n) = Sum_{d|n} d*μ(n/d)
	// φ(n) parțial = numărul de numere cel mult m care sunt coprime cu n (m poate fi mai mare decât n)
	//          = Sum_{d|n} d*μ(m/d)    Folosind factorii lui n pentru incluziune-excluziune
	//          https://codeforces.com/problemset/problem/920/G
	// Ciur liniar https://oi-wiki.org/math/sieve/#_9
	// Sumă de prefix https://oeis.org/A002321 Funcția lui Mertens Mertens's function
	//    https://en.wikipedia.org/wiki/Mertens_function
	//    |a(n)| = O(x^(1/2 + eps))
	//    Zerouri https://oeis.org/A028442
	// https://oeis.org/A013928 ∑μ^2(x) = Sum_{d = 1..floor(sqrt(n-1)} mu(d)*floor((n-1)/d^2)
	//                                  = 6*n/Pi^2 + O(sqrt(n))
	//                                  Adică, alegând aleator un număr întreg pozitiv, probabilitatea de a fi squarefree = 6/Pi^2 ≈ 0.6079
	// https://oeis.org/A030229 Numere cu μ(x)=1
	// https://oeis.org/A013929 Numere cu μ(x)=0
	// https://oeis.org/A030059 Numere cu μ(x)=-1
	// https://oeis.org/A005117 Numere cu μ(x)!=0 (adică squarefree numbers)
	calcMu := func(n int) int {
		mu := 1
		for i := 2; i*i <= n; i++ {
			if n%(i*i) == 0 {
				return 0
			}
			if n%i == 0 {
				n /= i
				mu = -mu
			}
		}
		if n > 1 {
			mu = -mu
		}
		return mu
	}

	// Precalculare funcție Möbius
	// Implementare cu enumerare de serii armonice
	// https://codeforces.com/problemset/problem/2037/G 2000 Incluziune-excluziune cu factori
	// https://codeforces.com/problemset/problem/1043/F 2500
	initMu := func() {
		// Când n > 1, avem sum_{d|n} mu[d] = 0
		// Deci mu[n] = -sum_{d|n, d<n} mu[d]
		const mx int = 1e6 + 1
		mu := [mx]int8{1: 1}
		for i := 1; i < mx; i++ {
			for j := i * 2; j < mx; j += i {
				mu[j] -= mu[i] // i este factor al lui j
			}
		}

		// Precalculare listă de factori fără factori pătrați, pentru incluziune-excluziune/inversiune Möbius
		// https://oeis.org/A034444 numărul de divizori squarefree ai lui n
		// https://oeis.org/A064608 Suma de prefix a lui A034444
		// - a(n) = n*log(n)/zeta(2) + O(n) where zeta(2) = Pi^2/6
		//        = Sum_{k=1..n} mu(k)^2*floor(n/k)
		divisors := [mx][]int{} // Dacă MLE (Memory Limit Exceeded), schimbă în int32
		for i := 1; i < mx; i++ {
			if mu[i] == 0 {
				continue
			}
			for j := i; j < mx; j += i {
				divisors[j] = append(divisors[j], i)
			}
		}
	}

	// Precalculare funcție Möbius
	// Implementare cu ciur liniar
	initMuLinear := func() {
		const mx int = 1e6 + 1
		mu := [mx]int{1: 1} // int8
		primes := []int{}
		vis := [mx]bool{}
		for i := 2; i < mx; i++ {
			if !vis[i] {
				mu[i] = -1
				primes = append(primes, i)
			}
			for _, p := range primes {
				v := p * i
				if v >= mx {
					break
				}
				vis[v] = true
				if i%p == 0 {
					mu[v] = 0
					break
				}
				mu[v] = -mu[i]
			}
		}
	}

	/* Inversiunea Möbius · Concluzii comune & Tipuri de probleme

	Tipul I:【Probleme de numărare cu constrângere de coprimalitate】
	[n == 1] = sum_{d|n} mu(d)
	Înlocuind n cu gcd(i,j) obținem [gcd(i,j) == 1] = sum_{d|gcd(i,j)} mu(d)
	Poate fi integrat în alte sume, rezolvând o clasă de【Probleme de numărare cu constrângere de coprimalitate】
	De exemplu sum_i sum_j [gcd(i,j) == 1]
	  = sum_i sum_j sum_{d|gcd(i,j)} mu(d)
	Schimbând în enumerare mai întâi d, atunci i și j trebuie să fie multipli de d, pentru ca d|gcd(i,j) să fie adevărat
	Putem calcula direct numărul de astfel de i și j (de ce algoritmul devine mai rapid, acesta este motivul fundamental)
	Formula de mai sus = sum_d mu(d) * floor(MAX_I/d) * floor(MAX_J/d), rezolvată cu împărțire în blocuri bidimensională
	Probleme:
	https://www.luogu.com.cn/problem/P2522 https://www.luogu.com.cn/blog/_post/139077
	https://www.luogu.com.cn/problem/P3455
	todo https://www.luogu.com.cn/problem/P2257
	 ∑∑lcm(i,j) https://www.luogu.com.cn/problem/P1829
	 ∑∑lcm(a[i],a[j]) https://www.luogu.com.cn/problem/P3911
	 https://www.luogu.com.cn/problem/P3327
	 Mai multe exemple https://www.luogu.com.cn/blog/An-Amazing-Blog/mu-bi-wu-si-fan-yan-ji-ge-ji-miao-di-dong-xi
	 https://atcoder.jp/contests/agc038/tasks/agc038_c 2327

	Tipul II:【Probleme de sumare CMMDC】
	n = sum_{d|n} phi(d)
	Înlocuind n cu gcd(i,j) obținem gcd(i,j) = sum_{d|gcd(i,j)} phi(d)
	Poate fi integrat în alte sume, rezolvând o clasă de【Probleme de sumare CMMDC】
	De exemplu sum_i sum_j gcd(i,j)
	  = sum_i sum_j sum_{d|gcd(i,j)} phi(d)
	Schimbând în enumerare mai întâi d, atunci i și j trebuie să fie multipli de d, pentru ca d|gcd(i,j) să fie adevărat
	Putem calcula direct numărul de astfel de i și j (de ce algoritmul devine mai rapid, acesta este motivul fundamental)
	Formula de mai sus = sum_d phi(d) * floor(MAX_I/d) * floor(MAX_J/d), rezolvată cu împărțire în blocuri bidimensională
	Probleme:
	https://www.luogu.com.cn/problem/P2398
	https://www.luogu.com.cn/problem/P1390
	∑gcd(i,n) https://www.luogu.com.cn/problem/P2303
	∑∑gcd(a[i],a[j]) https://codeforces.com/contest/1900/problem/D 2000
	- Schimbat în enumerare factori ai a[i] ~U^(1/3) https://codeforces.com/blog/entry/122677?#comment-1088190
	https://atcoder.jp/contests/abc162/tasks/abc162_e 1662

	n = sum_d d * [n == d]
	gcd(i,j) = sum_d d * [gcd(i,j) == d]
	Astfel se poate converti【Sumare CMMDC】în【Numărare cu constrângere de coprimalitate】
	*/

	// Convoluția Dirichlet Dirichlet convolution
	// https://en.wikipedia.org/wiki/Dirichlet_convolution
	// https://zhuanlan.zhihu.com/p/137619492

	// Vezi mai întâi【Concluzii comune】de mai sus!
	// Formula de inversiune Möbius Möbius inversion formula
	// https://en.wikipedia.org/wiki/M%C3%B6bius_inversion_formula
	// Tehnici practice https://www.cnblogs.com/linzhengmin/p/11060871.html
	// https://zhuanlan.zhihu.com/p/138038817
	// https://www.luogu.com.cn/blog/An-Amazing-Blog/mu-bi-wu-si-fan-yan-ji-ge-ji-miao-di-dong-xi
	// https://www.luogu.com.cn/blog/61088/jian-dan-shuo-lun-tian-keng
	// https://www.luogu.com.cn/blog/lx-2003/mobius-inversion
	// [Tutorial] Generalized Möbius Inversion on Posets https://codeforces.com/blog/entry/98413
	// [Tutorial] Zeta, Mobius Transform to AND, OR, GCD Convolution https://codeforces.com/blog/entry/119082
	// Möbius function, Möbius inversion explanation from a combinatorics perspective https://codeforces.com/blog/entry/143029
	//
	// todo Listă probleme https://www.luogu.com.cn/training/1055#problems
	// todo Refă din nou
	//  https://codeforces.com/problemset/problem/900/D 2000
	//  Număr de subsecvențe cu CMMDC=1 https://codeforces.com/problemset/problem/803/F 2000 https://ac.nowcoder.com/acm/problem/112055
	//  https://codeforces.com/problemset/problem/1559/E 2200
	//  https://codeforces.com/problemset/problem/547/C 2300
	//  Număr de perechi cu CMMDC=1 * (i-j) https://codeforces.com/problemset/problem/1780/F 2300
	// todo Probleme https://oi-wiki.org/math/mobius/
	//  Probleme https://www.cnblogs.com/peng-ym/p/8647856.html
	//  Exerciții tematice[Câteva probleme interesante de matematică] https://www.luogu.com.cn/training/1432
	//  https://www.luogu.com.cn/blog/203623/sol-jrksjr6D https://www.luogu.com.cn/blog/Silver187/qian-lian-di-shi-jie-ti-xie
	//  Derivarea formulelor https://ac.nowcoder.com/acm/contest/11171/E

	// Împărțire în blocuri pentru teoria numerelor/Împărțire în blocuri pentru împărțire/Împărțire în blocuri pentru diviziune
	// Demonstrație https://oi-wiki.org/math/number-theory/sqrt-decomposition/
	//     https://oeis.org/A006218
	//     a(n) = ∑{k=1..n} floor(n/k)
	//          = n * (log(n) + 2*gamma - 1) + O(sqrt(n))
	//          Adică contribuția medie pe element este aproximativ log(n)
	//     a(n) = ∑{k=1..n} floor(n/k)
	//          = 2*(∑{i=1..floor(sqrt(n))} floor(n/i)) - floor(sqrt(n))^2
	//          Prin urmare a(n) % 2 == floor(sqrt(n)) % 2
	//     Suma de prefix a(n) = Sum_{k=1..n-1} Sum_{i=1..n-1} floor(k/i) https://oeis.org/A078567
	// Identitate n%i = n-(n/i)*i
	// ∑n/i https://www.luogu.com.cn/problem/P1403 Metoda pentru n=1e18 (problema numărării punctelor întregi) vezi https://www.luogu.com.cn/problem/SP26073 https://leetcode.cn/problems/kth-smallest-number-in-multiplication-table/solution/by-hqztrue-lv4e/
	// ∑k%i vezi floorLoopRem de mai jos
	// ∑(n/i)*(n%i) https://ac.nowcoder.com/acm/contest/9005/C
	// ∑∑(n%i)*(m%j) Cod vezi floorLoop2D de mai jos https://www.luogu.com.cn/problem/P2260
	// În intervalul [L,R] câte CMMDC-uri diferite există pentru orice k numere diferite https://ac.nowcoder.com/acm/contest/35232/C
	// https://codeforces.com/problemset/problem/1263/C 1400 Problemă șablon
	// https://codeforces.com/problemset/problem/449/A 1700
	// https://codeforces.com/problemset/problem/938/C 1700
	// https://codeforces.com/problemset/problem/1485/C 1700
	// https://codeforces.com/problemset/problem/616/E 2200
	// https://codeforces.com/problemset/problem/1603/C 2300 DP optimizat cu împărțire în blocuri
	// https://codeforces.com/problemset/problem/226/C 2400
	// https://codeforces.com/problemset/problem/1780/E 2400 GCD todo
	// https://codeforces.com/problemset/problem/792/E 2500
	// https://codeforces.com/problemset/problem/1789/E 2500 Formula conține simultan rotunjire în sus și în jos
	// https://codeforces.com/problemset/problem/1202/F 2700
	// https://atcoder.jp/contests/abc132/tasks/abc132_f 2143
	// LC1925 https://leetcode.cn/problems/count-square-sum-triples/ Triplete pitagorice primitive
	//
	// https://oeis.org/A257212           Cel mai mic d>0 astfel încât floor(n/d) - floor(n/(d+1)) <= 1
	// https://oeis.org/A257213 mex(n/i); Cel mai mic d>0 astfel încât floor(n/d) = floor(n/(d+1))
	//
	// EXTRA: Câteva sume alternative
	// https://oeis.org/A116477 a(n) = Sum_{1<=k<=n, gcd(k,n)=1} floor(n/k)
	//                          sum{k|n} a(k) = sum{k=1 to n} d(k) = https://oeis.org/A006218
	// https://oeis.org/A013939 a(n) = Sum_{k = 1..n} floor(n/prime(k)) = omega(n!)
	//
	// EXTRA: Numărul de valori distincte ale n/k (k=1..n) https://oeis.org/A055086
	//        = floor(sqrt(4*n+1)) - 1
	//
	// De exemplu pentru n=11
	// [l,r] h=n/l   Notă
	// [1,1] 11      n/6..11 toate sunt 1
	// [2,2]  5      n/4..5  toate sunt 2
	// [3,3]  3
	// [4,5]  2
	// [6,11] 1
	floorLoop := func(n int) (sum int) {
		for l, r := 1, 0; l <= n; l = r + 1 {
			h := n / l
			// Calculează r maxim, satisfăcând floor(n/r) = h
			// Mod de gândire general: n/r >= h  =>  rh<=n  =>  r <= floor(n/h)
			r = n / h
			w := r - l + 1 // sum[r+1] - sum[l]
			// Pentru i în [l,r], floor(n/i) este egal cu floor(n/l)
			sum += h * w
		}
		return
	}

	// ∑x/i, i in [low,up]
	// https://codeforces.com/problemset/problem/1485/C 1700
	floorLoopRange := func(low, up, x int) (sum int) {
		for l, r := low, 0; l <= up; l = r + 1 {
			h := x / l
			if h == 0 {
				break
			}
			r = min(x/h, up)
			w := r - l + 1
			sum += h * w
		}
		return
	}

	// Sumare resturi https://oeis.org/A004125
	//   ∑k%i (i în [1,n])
	// = ∑k-(k/i)*i
	// = n*k-∑(k/i)*i
	// Pentru i în intervalul [l,r], k/i nu se schimbă, în acest caz ∑(k/i)*i = (k/i)*∑i = (k/i)*(l+r)*(r-l+1)/2
	// https://www.luogu.com.cn/problem/P2261
	// https://codeforces.com/problemset/problem/616/E 2200
	// NEERC05, exemplu carte violet 10-25, UVa1363 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=446&page=show_problem&problem=4109 https://codeforces.com/gym/101334 J
	floorLoopRem := func(n, k int) int {
		sum := n * k
		for l, r := 1, 0; l <= n; l = r + 1 {
			h := k / l
			if h > 0 {
				r = min(k/h, n)
			} else {
				r = n
			}
			w := r - l + 1
			s := (l + r) * w / 2
			sum -= h * s
		}
		return sum
	}

	// Împărțire în blocuri bidimensională
	// ∑{i=1..min(n,m)} floor(n/i)*floor(m/i)
	// https://www.luogu.com.cn/blog/command-block/zheng-chu-fen-kuai-ru-men-xiao-ji
	// todo ∑∑(n%i)*(m%j) Sumă de produse modulo https://www.luogu.com.cn/problem/P2260
	floorLoop2D := func(n, m int) (sum int) {
		for l, r := 1, 0; l <= min(n, m); l = r + 1 {
			hn, hm := n/l, m/l
			r = min(n/hn, m/hm)
			w := r - l + 1 // sum[r+1] - sum[l]
			sum += hn * hm * w
		}
		return
	}

	// Ciurul lui Du - Sume de prefix pentru funcții multiplicative
	// Complexitate O(n^(2/3))
	// https://zhuanlan.zhihu.com/p/258336043
	// https://blog.csdn.net/weixin_43914593/article/details/104229700 Analiză tematică a competițiilor algoritmice (4): Ciurul lui Du--și trecutul și prezentul funcțiilor multiplicative
	// https://www.luogu.com.cn/blog/command-block/du-jiao-shai
	// http://baihacker.github.io/main/
	// https://www.cnblogs.com/peng-ym/p/9446555.html
	// The prefix-sum of multiplicative function: the black algorithm http://baihacker.github.io/main/2020/The_prefix-sum_of_multiplicative_function_the_black_algorithm.html
	// The prefix-sum of multiplicative function: Dirichlet convolution http://baihacker.github.io/main/2020/The_prefix-sum_of_multiplicative_function_dirichlet_convolution.html
	// The prefix-sum of multiplicative function: powerful number sieve http://baihacker.github.io/main/2020/The_prefix-sum_of_multiplicative_function_powerful_number_sieve.html
	// todo Discuție pe scurt despre sume de prefix pentru o clasă de funcții multiplicative + Set de probleme https://blog.csdn.net/skywalkert/article/details/50500009
	// Problemă șablon https://www.luogu.com.cn/problem/P4213
	// todo ∑∑i*j*gcd(i,j) https://www.luogu.com.cn/problem/solution/P3768
	sieveDu := func() {
		const mx int = 1e6
		phi := [mx + 1]int{1: 1}
		mu := [mx + 1]int{1: 1}
		primes := []int{}
		vis := [mx + 1]bool{}
		for i := 2; i <= mx; i++ {
			if !vis[i] {
				phi[i] = i - 1
				mu[i] = -1
				primes = append(primes, i)
			}
			for _, p := range primes {
				v := p * i
				if v > mx {
					break
				}
				vis[v] = true
				if i%p == 0 {
					phi[v] = phi[i] * p
					mu[v] = 0
					break
				}
				phi[v] = phi[i] * (p - 1)
				mu[v] = -mu[i]
			}
		}
		for i := 0; i < mx; i++ {
			phi[i+1] += phi[i]
			mu[i+1] += mu[i]
		}

		cachePhi := map[int]int{}
		var sumPhi func(int) int
		sumPhi = func(n int) int {
			if n <= mx {
				return phi[n]
			}
			if s := cachePhi[n]; s > 0 {
				return s
			}
			m := n
			res := m * (m + 1) / 2
			for l, r := 2, 0; l <= m; l = r + 1 {
				h := m / l
				r = m / h
				res -= (r - l + 1) * sumPhi(h)
			}
			cachePhi[n] = res
			return res
		}

		cacheMu := map[int]int{}
		var sumMu func(int) int
		sumMu = func(n int) int {
			if n <= mx {
				return mu[n]
			}
			if s, has := cacheMu[n]; has {
				return s
			}
			res := 1
			for l, r := 2, 0; l <= n; l = r + 1 {
				h := n / l
				r = n / h
				res -= (r - l + 1) * sumMu(h)
			}
			cacheMu[n] = res
			return res
		}
	}

	// Ciurul Min_25 - Sume de prefix pentru funcții multiplicative
	// https://zhuanlan.zhihu.com/p/60378354
	// https://oi-wiki.org/math/min-25/
	// https://codeforces.com/blog/entry/92703
	// https://www.luogu.com.cn/article/ko7omb31
	// todo Problemă șablon https://www.luogu.com.cn/problem/P5325
	// https://leetcode.cn/problems/count-the-number-of-ideal-arrays/solutions/3658527/min25shai-jie-fa-by-vclip-2uji/?envType=daily-question&envId=2025-04-22
	// Meissel-Lehmer https://www.luogu.com.cn/problem/P7884

	// Pentru fiecare i în 1~√n, calculează pi(n/i)
	// În special, pentru i=1, acest algoritm poate calcula mai rapid pi(n), pentru n <= 1e11 poate produce rezultate în 1s
	// Idee centrală: La prima vedere există multe numere prime în [2,n], dar trebuie doar să ciurăm numerele compuse, restul sunt toate numere prime, iar aceste numere compuse pot fi întotdeauna împărțite de numere prime din [2,√n]
	// Complexitatea temporală este aceeași cu ciurul Min_25 O(n^(3/4) / log n)
	// https://loj.ac/p/6235
	// https://codeforces.com/problemset/problem/665/F 2400
	calcPi2 := func(n int) []int {
		m := int(math.Sqrt(float64(n)))
		pi := make([]int, m+1)  // pi[i] este numărul de numere prime <= i
		pi2 := make([]int, m+1) // pi2[i] este numărul de numere prime <= n/i
		for i := 1; i <= m; i++ {
			// Mai întâi presupunem că toate numerele mai mari decât 1 ar putea fi numere prime
			pi[i] = i - 1
			pi2[i] = n/i - 1
		}

		// Folosim numere prime din [2,√n] pentru a ciura numerele compuse
		for i := 2; i <= m; i++ {
			prePi := pi[i-1]
			if pi[i] > prePi { // i este număr prim
				for j := 1; j <= min(m, n/(i*i)); j++ {
					// Principiul vezi comentariul calculării pi[j] de mai jos
					// Decidem sursa transferului în funcție de mărimea i*j
					if i*j <= m {
						pi2[j] -= pi2[i*j] - prePi
					} else {
						pi2[j] -= pi[n/(i*j)] - prePi
					}
				}
				// sum_{i <= n^(1/4)} m = m * pi(n^(1/4)) = O(n^(3/4) / log n)
				for j := m; j >= i*i; j-- {
					// Înainte de actualizare, pi[j] reprezintă numărul de numere din [2,j] care nu sunt multipli ai niciunui număr prim din [2,i-1]
					// Trebuie să scădem numărul de numere ciurate exact de numărul prim i, obținând astfel numărul de numere din [2,j] care nu sunt multipli ai niciunui număr prim din [2,i]
					// Numerele ciurate exact de numărul prim i (să le numim x) trebuie să fie multipli de i, și să nu fie multipli ai niciunui număr prim din [2,i-1]
					// Pe scurt, LPF(x) = i
					// Pentru a calcula numărul de x, trebuie să eliminăm condiția「multipli de i」
					// Fie x = i * k, atunci LPF(k) >= i, deci k nu poate fi multiplu al niciunui număr prim din [2,i-1]
					// Din x <= j obținem i <= k <= j/i, deci numărul de k este numărul de numere din [i,j/i] care nu sunt multipli ai niciunui număr prim din [2,i-1], adică pi[j/i] - pi[i-1]
					pi[j] -= pi[j/i] - prePi
				}
			}
		}

		return pi2
	}

	// O nouă lucrare, complexitate O((nlogn)^(3/5))
	// Summing μ(n): a faster elementary algorithm
	// https://arxiv.org/pdf/2101.08773.pdf

	//

	// Fracții Egiptene - suma fracțiilor unitare distincte (IDA*)
	// https://www.luogu.com.cn/problem/P1763
	// https://www.luogu.com.cn/problem/UVA12558
	// Algoritm lacom: Descompunerea unei fracții în mai multe fracții unitare cu numărul minim de termeni se numește primul algoritm bun; Cel mai mare numitor având valoarea minimă se numește al doilea algoritm bun
	// Construcție: Suma a n termeni este 1 https://atcoder.jp/contests/arc163/tasks/arc163_c
	// https://en.wikipedia.org/wiki/Egyptian_fraction
	// https://oeis.org/A006585 numărul de soluții
	// https://oeis.org/A247765 Tabel de numitori în reprezentarea fracțiilor egiptene ale lui n/(n+1) prin algoritmul lacom
	// https://oeis.org/A100678 Numărul de fracții egiptene în reprezentarea lui n/(n+1) prin algoritmul lacom
	// https://oeis.org/A100695	Cel mai mare numitor folosit în reprezentarea fracțiilor egiptene ale lui n/(n+1) prin algoritmul lacom
	//
	// 		Conjectura Erdős–Straus (Erdős–Straus conjecture) https://en.wikipedia.org/wiki/Erd%C5%91s%E2%80%93Straus_conjecture

	/* Șirul Fibonacci F(n) https://oeis.org/A000045
	Proprietăți https://oi-wiki.org/math/fibonacci/
	Calculare rapidă F(1e18) https://codeforces.com/blog/entry/14516
	https://oeis.org/A000071 Suma de prefix F(n) = F(n+2)-1
	∑k=[0,n]C(n,k)F(k) = F(2n)
	https://oeis.org/A007598 F^2(n)    a(n) = 2*a(n-1) + 2*a(n-2) - a(n-3), n > 2. a(0)=0, a(1)=1, a(2)=1
	                                   a(n) = (F(n)*F(n+4)-3*F(n)*F(n+1))/2
	https://oeis.org/A001690 Complement
	https://oeis.org/A022307 Numărul de factori primi distincți ai lui F(n)
	https://oeis.org/A001175 π(n) = Perioada lui {F}%n (perioada Pisano)  Pisano periods / Pisano numbers https://en.wikipedia.org/wiki/Pisano_period
	                         π(n) ≤ 6n, cu egalitate dacă și numai dacă n = 2·5^r, pentru r ≥ 1
	https://oeis.org/A001177 Poziția primei apariții a lui 0 în {F}%n Fibonacci entry points: a(n) = cel mai mic k >= 1 astfel încât n divide numărul Fibonacci
	- https://codeforces.com/problemset/problem/2033/F 1800
	https://oeis.org/A001176 Numărul de 0-uri într-o perioadă a lui {F}%n Number of zeros in fundamental period of Fibonacci numbers mod n
	https://oeis.org/A060305 π(p) = Perioada lui {F}%p https://blog.csdn.net/acdreamers/article/details/10983813
	https://oeis.org/A003893 F(n)%10
	https://oeis.org/A001605 n care fac ca F(n) să fie număr prim
	https://oeis.org/A191797 C(F(n), 2)
	https://oeis.org/A059389 Sume de două numere Fibonacci nenule
	https://oeis.org/A059390 Numere care nu sunt suma a două numere Fibonacci nenule
	XOR și F(n) 1,0,2,1,4,12,1,20,54,1,88,200,33,344,826,225,1756,3268,7313,1788
	Definim f(m) ca fiind cel mai mic i (j<=i) care satisface F(i)+F(j) ≡ 0 (mod m), f(m) este aproximativ O(√m)
	todo https://codeforces.com/problemset/problem/226/C
	https://codeforces.com/problemset/problem/446/C 2400

	Alte secvențe conexe
	https://oeis.org/A000213 Numere Tribonacci: a(n)=a(n-1)+a(n-2)+a(n-3) cu a(0)=a(1)=a(2)=1
	https://oeis.org/A000931 Secvența Padovan (sau numere Padovan): a(n)=a(n-2)+a(n-3) cu a(0)=1, a(1)=a(2)=0
	https://oeis.org/A001045 Secvența Jacobsthal (sau numere Jacobsthal): a(n)=a(n-1)+2*a(n-2) = (2^n - (-1)^n)/3, cu a(0) = 0, a(1) = 1
	https://oeis.org/A112387 Această secvență provine din secvența Fibonacci, dar în loc să adunați ultimii doi termeni, obțineți media.
	    https://codeforces.com/problemset/problem/696/C
	*/

	// https://oeis.org/A195264 Iterate x -> A080670(x) (replace x with the concatenation of the primes and exponents in its prime factorization)
	// starting at n until reach 1 or a prime; or -1 if a prime is never reached
	// https://www.zhihu.com/question/48612677/answer/487252829

	/* hack overflow
	1<<32 + 95168 = 2^6 * 3 * 7^5 * 11^3
	1<<32 + 66304 = 2^8 * 5^2 * 11 * 13^2 * 19^2
	1<<32 + 48704 = 2^6 * 3^2 * 5^3 * 11^2 * 17 * 29
	1<<32 - 49216 = 2^6 * 3^7 * 5 * 17 * 19^2

	1<<32 - 49216 => https://github.com/LeetCode-Feedback/LeetCode-Feedback/issues/13613 hack Java
	a := []int{2, 2, 2, 2, 2, 2, 3, 3, 3, 3, 3, 3, 3, 5, 17, 19, 19}
	for i, n := 0, len(a); i < n/2; i++ {
		a[i], a[n-1-i] = a[n-1-i], a[i]
	}

	Print("[")
	for i := range a {
		Print("[", i+1, ",", i+2, "],")
	}
	cur := len(a) + 2
	for i, c := range a {
		for j := 1; j < c; j++ {
			Print("[", i+1, ",", cur, "],")
			cur++
		}
	}
	Print("]")
	*/

	_ = []any{
		primes, primes10k, primes10, primes10_,
		sqCheck, cubeCheck, sqrt, cbrt, bottomDiff,
		gcd, lcm, lcms,
		countGCD, countDifferentSubsequenceGCDs,
		ppt,

		makeFrac, lessFrac,

		floorSum,

		isPrime, isPrimeFaster, sieve, allPi, sieveEuler, sieveEulerTemplate, factorize, primeDivisors, primeDivisors2,
		powerOfFactorialPrimeDivisor, primeExponentsCountAll, primeExponentsCount,

		maxDivisorNum, maxDivisorNumWithLimit, minNumOfTargetDivisors, divisors, divisorsO1Space, oddDivisorsNum, maxSqrtDivisor,
		initDivisors, initPrimeDivisors, lpfAll, initSquarefreeNumbers, initAllCore, core, distinctPrimesCountAll,

		calcPhi, initPhi, sievePhi, exPhi,
		primitiveRoot, primitiveRootsAll,

		exgcd, solveLinearDiophantineEquations,
		invM, invM2, invP, divM, divP, calcAllInv, calcAllInv2,

		crt, excrt,

		babyStepGiantStep, exBSGS,
		modSqrt, isQuadraticResidue,

		// Factorial, Combinări, Permutări (Permutări cu repetiție)
		factorial, calcFactorial, calcFactorialBig, initFactorial, _factorial, calcEvenFactorialBig, calcOddFactorialBig, combHalf,
		initComb, comb, combMod, permRepeat, kthPermRepeat,
		stirling1, stirling2, stirling2Row, stirling2RowPoly,
		bellTriangle, bellNumber, bellPoly, setPartition,
		mahonian, mahonian2, mahonian3,

		calcMu, initMu, initMuLinear,

		floorLoop, floorLoopRange, floorLoopRem, floorLoop2D,

		sieveDu, calcPi2,
	}
}
