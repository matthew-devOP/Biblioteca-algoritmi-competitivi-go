package copypasta

import (
	. "fmt"
	"maps"
	"math"
	"math/bits"
	"slices"
	"sort"
)

/*
De la teoria mulțimilor la operații pe biți, sumar clasificat de tehnici uzuale de operații pe biți!
https://leetcode.cn/circle/discuss/CaOJ45/

Problemele LeetCode de pe această pagină au fost organizate în 【Listă de Probleme】Operații pe Biți (Fundamentale/Proprietăți/Descompunere/Încercare/Identități/Greedy/Brain Teasers)
https://leetcode.cn/circle/discuss/dHn9Vk/

Pentru enumerarea binară, enumerarea submulțimilor submulțimilor, enumerarea mulțimilor de dimensiune fixă etc., vezi search.go

Precedența operatorilor https://golang.org/ref/spec#Operators
Precedence    Operator
    5         *  /  %  <<  >>  &  &^
    4         +  -  |  ^
    3         ==  !=  <  <=  >  >=
    2         &&
    1         ||

Biblioteca standard "math/bits" conține funcții utile pentru operații pe biți, cum ar fi numărul de 1-uri în reprezentarea binară, lungimea reprezentării binare etc.
Atenție: bits.Len(0) returnează 0, nu 1
     bits.Len(x) este echivalent cu ceil(log2(x+1)), adică codul int(math.Ceil(math.Log2(float64(x+1))))
     Sau altfel spus 2^(bits.Len(x)-1) <= x < 2^bits.Len(x)    x>0

floor(log2(x)) = bits.Len(x) - 1
 ceil(log2(x)) = bits.Len(x-1)

Probleme de bază
https://codeforces.com/problemset/problem/2074/C 1100
https://atcoder.jp/contests/arc161/tasks/arc161_b 563=CF1137
https://codeforces.com/problemset/problem/1909/B 1200
https://codeforces.com/problemset/problem/2053/C 1500 realizat în O(1) timp

Proprietăți AND/OR
& și | au monotonie pe sumele de intervale (căutați logTrickCnt pe această pagină)
https://codeforces.com/problemset/problem/1991/B 1100
https://codeforces.com/problemset/problem/1420/B 1200 XOR
https://codeforces.com/problemset/problem/1775/B 1300
https://codeforces.com/problemset/problem/1973/B 1300
https://codeforces.com/problemset/problem/2020/C 1400
https://codeforces.com/problemset/problem/1299/A 1500
https://codeforces.com/problemset/problem/2146/D1 1500
https://codeforces.com/problemset/problem/1775/C 1600 AND de numere consecutive egal cu valoarea țintă
https://codeforces.com/problemset/problem/2036/E 1600
https://codeforces.com/problemset/problem/1994/E 2000
https://codeforces.com/problemset/problem/2146/D2 2000
https://codeforces.com/problemset/problem/1935/E 2400 de la cel mai semnificativ la cel mai puțin
https://codeforces.com/problemset/problem/1665/E 2500 valoarea minimă a OR-ului a două numere: trebuie să cunoaștem doar cele mai mici bits.Len(U) + 1 numere din interval
https://codeforces.com/problemset/problem/1004/F 2600
https://codeforces.com/problemset/problem/1945/H 2600 forță brută clasificată
https://cses.fi/problemset/task/3405 fereastră glisantă OR

Proprietăți XOR
Vezi și trie.maxXor în strings.go
popcount(x XOR y) % 2 = (popcount(x) + popcount(y)) % 2
https://atcoder.jp/contests/arc135/tasks/arc135_c 1512
https://codeforces.com/problemset/problem/2039/C1 1200
https://codeforces.com/problemset/problem/2171/C2 1400
https://codeforces.com/problemset/problem/2057/C 1500 construcție, se poate face în O(1)
https://codeforces.com/problemset/problem/1955/F 1800
https://codeforces.com/problemset/problem/1968/F 1800
https://codeforces.com/problemset/problem/2039/C2 1800
https://codeforces.com/problemset/problem/1895/D 1900
https://codeforces.com/problemset/problem/1991/D 1900
https://codeforces.com/problemset/problem/2036/F 1900
https://codeforces.com/problemset/problem/1088/D 2000 interactiv
https://codeforces.com/problemset/problem/703/D 2100
- XOR-ul elementelor din interval = XOR-ul elementelor care apar de 【număr impar】 de ori în interval
- Pe baza acestuia, XOR cu XOR-ul elementelor unice din interval = XOR-ul elementelor care apar de 【număr par】 de ori în interval
https://codeforces.com/problemset/problem/1934/D1 2100
https://codeforces.com/problemset/problem/835/E 2400 interactiv
https://codeforces.com/problemset/problem/1710/C 2500 cele trei laturi ale triunghiului
https://codeforces.com/problemset/problem/1779/F 2500 cel mult 2n operații: setează toate valorile nodurilor unui subarbore la S, unde S este XOR-ul valorilor subarbore
https://www.luogu.com.cn/problem/P2420

XOR cu AND
https://codeforces.com/problemset/problem/1420/B 1200
https://codeforces.com/problemset/problem/1592/E 2400

XOR cu OR
https://codeforces.com/problemset/problem/1946/D 1900

Utilizarea lowbit
https://codeforces.com/problemset/problem/1689/E
Interactiv https://codeforces.com/problemset/problem/1780/D

Descompunere pe biți / Metoda contribuției (sortarea este utilă pentru unele probleme)
《Cele opt probleme ale lui Ling Cha》Lista completă de probleme & soluții https://zhuanlan.zhihu.com/p/31292765508
+ reprezintă suma elementelor
^ reprezintă XOR-ul
Suma sumelor tuturor subariilor https://www.luogu.com.cn/problem/U360300
XOR-ul XOR-urilor tuturor subariilor https://www.luogu.com.cn/problem/U360487
Suma XOR-urilor tuturor subariilor https://www.luogu.com.cn/problem/U360489
XOR-ul sumelor tuturor subariilor https://www.luogu.com.cn/problem/U360500
Suma sumelor tuturor subsecvențelor https://www.luogu.com.cn/problem/U360640
XOR-ul XOR-urilor tuturor subsecvențelor https://www.luogu.com.cn/problem/U360641
Suma XOR-urilor tuturor subsecvențelor https://www.luogu.com.cn/problem/U360642
- LC1863 https://leetcode.cn/problems/sum-of-all-subset-xor-totals/ 1372
- https://codeforces.com/problemset/problem/1614/C 1500
XOR-ul sumelor tuturor subsecvențelor https://www.luogu.com.cn/problem/U360643
Suma sumelor XOR-urilor pătratice ale tuturor subariilor https://ac.nowcoder.com/acm/contest/65051/D
- https://www.nowcoder.com/feed/main/detail/857f180290cd402ea2461b85e94b3db9
- Aici ^2 înseamnă XOR-ul oricăror două numere din subarray
OR-ul sumelor tuturor subsecvențelor LC2505 https://leetcode.cn/problems/bitwise-or-of-all-subsequence-sums/
Suma sumelor sumelor tuturor subariilor tuturor subsecvențelor https://yukicoder.me/problems/no/2717
https://ac.nowcoder.com/acm/contest/78807/F Problemă excelentă de descompunere + contribuție!
https://www.lanqiao.cn/problems/10010/learning/?contest_id=157
https://codeforces.com/problemset/problem/2094/E 1200
https://codeforces.com/problemset/problem/1601/A 1300
https://codeforces.com/problemset/problem/2118/C 1300
https://codeforces.com/problemset/problem/1362/C 1400
https://codeforces.com/problemset/problem/1513/B 1400
https://codeforces.com/problemset/problem/1879/D 1700 sum(XOR subarray * lungime subarray)
https://codeforces.com/problemset/problem/981/D  1900
https://codeforces.com/problemset/problem/1895/D 1900
https://codeforces.com/problemset/problem/1777/F 2400
https://atcoder.jp/contests/abc117/tasks/abc117_d 1423 utilizare inteligentă a "+1"
https://atcoder.jp/contests/tenka1-2017/tasks/tenka1_2017_d 1789 utilizare inteligentă a "+1"
https://atcoder.jp/contests/abc281/tasks/abc281_f
https://atcoder.jp/contests/arc127/tasks/arc127_d
https://cses.fi/problemset/task/3405 fereastră glisantă OR

https://oeis.org/A222423 Sum_{k=0..n} n AND k
https://oeis.org/A350093 Sum_{k=0..n} n OR k
https://oeis.org/A224915 Sum_{k=0..n} n XOR k
https://oeis.org/A224924 Sum_{i=0..n} Sum_{j=0..n} (i AND j)
https://oeis.org/A258438 Sum_{i=1..n} Sum_{j=1..n} (i OR j)
https://oeis.org/A224923 Sum_{i=0..n} Sum_{j=0..n} (i XOR j)
LC3344 https://leetcode.cn/problems/maximum-sized-array/

Descompunere pe adunare (descompunere pe transport): pentru probleme care implică transportul adunării, se poate descompune conform mod 2^k
XOR-ul tuturor a[i]+a[j] https://atcoder.jp/contests/abc091/tasks/arc092_b
XOR-ul tuturor a[i]+a[j] (i<j) https://codeforces.com/problemset/problem/1322/B 2100
Variantă: descompunere pe scădere (descompunere pe împrumut) https://www.luogu.com.cn/problem/P3760
Descompunere apoi combinarea biților identici https://codeforces.com/problemset/problem/1874/B 2400
https://ac.nowcoder.com/acm/contest/58860/G A 14-a competiție ICPC de programare universitară din Henan
https://ac.nowcoder.com/acm/contest/82957/F Niuke Xiaobai Monthly Contest 94

Metoda încercării (Try-Fill)
https://codeforces.com/problemset/problem/1918/C 1400
https://codeforces.com/problemset/problem/1416/C 2000

Identități
Asociativitate: (a&b)^(a&c) = a&(b^c)    Similar pentru alte simboluri
- [1835. XOR-ul sumelor AND-urilor tuturor perechilor](https://leetcode.cn/problems/find-xor-sum-of-all-pairs-bitwise-and/) 1825
Forma binară echivalentă a formulelor teoriei mulțimilor:
popcount(a&b) + popcount(a|b) = popcount(a) + popcount(b)
- [2354. Numărul de perechi de calitate](https://leetcode.cn/problems/number-of-excellent-pairs/) 2076
https://oeis.org/A006234 (n+2) * 3^(n-2)   Numărul de perechi în [0,2^n) cu popcount(x) + popcount(y) - popcount(x+y) = 1
- https://codeforces.com/problemset/problem/1761/D
Transport și discuție pe cazuri https://codeforces.com/problemset/problem/1761/D 2100
- https://www.luogu.com.cn/blog/linyihdfj/solution-cf1761d
- https://www.cnblogs.com/linyihdfj/p/16893607.html
a|b = (a^b) + (a&b)
a&b = (a|b) - (a^b)
a^b = (a|b) - (a&b)
a+b = (a|b) + (a&b)
    = (a&b)*2 + (a^b)
    = (a|b)*2 - (a^b)
a^b = a+b - (a&b)*2  Notă: această concluzie poate fi folosită pentru potrivirea șirurilor, vezi math_fft.go
(a^b) & (a&b) = 0 întotdeauna adevărat
ones(x^y) % 2 = (ones(x) + ones(y)) % 2
ones(x^y^z) % 2 = (ones(x) + ones(y) + ones(z)) % 2
https://atcoder.jp/contests/abc238/tasks/abc238_d
https://codeforces.com/problemset/problem/1790/E 1400
https://codeforces.com/problemset/problem/76/D 1700
https://codeforces.com/problemset/problem/627/A 1700
https://codeforces.com/problemset/problem/1325/D 1700
https://codeforces.com/problemset/problem/1368/D 1700
https://codeforces.com/problemset/problem/1556/D 1800
https://codeforces.com/problemset/problem/1732/C2 2100 + și ^
https://atcoder.jp/contests/arc158/tasks/arc158_c 1875=CF2129 esența transportului
https://codeforces.com/problemset/problem/1815/D 2600
https://atcoder.jp/contests/abc050/tasks/arc066_b 2606=CF2682 a|b = (^a)&b + a

max(a,b) = (a + b + abs(a-b)) / 2
min(a,b) = (a + b - abs(a-b)) / 2

Probleme de gândire (greedy, brain teasers etc.)
LC2835 https://leetcode.cn/problems/minimum-operations-to-form-subsequence-with-target-sum/
- Problemă similară https://codeforces.com/problemset/problem/1918/C
https://codeforces.com/problemset/problem/309/C 1900

Operații pe biți și șiruri
https://leetcode.cn/problems/count-the-number-of-special-characters-i/
LC3121 https://leetcode.cn/problems/count-the-number-of-special-characters-ii/
LC3019 https://leetcode.cn/problems/number-of-changing-keys/
LC3170 https://leetcode.cn/problems/lexicographically-minimum-string-after-removing-stars/
https://codeforces.com/contest/691/problem/B
https://codeforces.com/contest/1907/problem/B

Dublare binară (Binary Lifting)
Privește binar ca un array 01, calculează prefixul XOR al array-ului 01 prin dublare (prefix de la stânga la dreapta)
y := x
y ^= y >> 1
y ^= y >> 2
y ^= y >> 4
y ^= y >> 8
y ^= y >> 16
y ^= y >> 32
Acum y este prefixul XOR al lui x
În particular, bitul cel mai din dreapta al lui y este bits.OnesCount(x) % 2

Construcție
https://codeforces.com/contest/1722/problem/G 1500

Altă metodă de a construi 2^n-1, adică n biți de 1: ^(-1<<n)

https://oeis.org/A060142 Numere în care fiecare segment de 0-uri consecutive are lungime pară: ex. 100110000100
Ordered set S defined by these rules: 0 is in S and if x is in S then 2x+1 and 4x are in S
0, 1, 3, 4, 7, 9, 12, 15, 16, 19, 25, 28, 31, 33, 36, 39, 48, 51, 57, 60, 63, 64, 67, 73, 76, 79, 97, 100
https://oeis.org/A086747 Baum-Sweet sequence
Problemă asociată: Visul lui Mondrian https://www.acwing.com/problem/content/293/

https://oeis.org/A048004 Numărul de șiruri binare de lungime n cu cel mai lung segment de 1-uri consecutive de lungime k
Problemă asociată: https://codeforces.com/problemset/problem/1027/E

https://oeis.org/A047778 Concatenation of first n numbers in binary, converted to base 10
Problemă asociată LC1680 https://leetcode.cn/problems/concatenation-of-consecutive-binary-numbers/
Constanta Champernowne https://en.wikipedia.org/wiki/Champernowne_constant

https://oeis.org/A072339
Any number n can be written (in two ways, one with m even and one with m odd) in the form n = 2^k_1 - 2^k_2 + 2^k_3 - ... + 2^k_m
where the signs alternate and k_1 > k_2 > k_3 > ... >k_m >= 0; sequence gives minimal value of m
https://codeforces.com/problemset/problem/1617/E

Exponent of highest power of 2 dividing n, a.k.a. the binary carry sequence, the ruler sequence, or the 2-adic valuation of n
a(n) = 0 if n is odd, otherwise 1 + a(n/2)
https://oeis.org/A007814
https://oeis.org/A011371 Suma prefixelor lui A007814
- a(n) = n minus (number of 1's in binary expansion of n). Also highest power of 2 dividing n!
- a(n) = floor(n/2) + a(floor(n/2))

The ruler function: exponent of the highest power of 2 dividing 2n. Equivalently, the 2-adic valuation of 2n
a(n) = 1 if n is odd, otherwise 1 + a(n/2)
https://oeis.org/A001511
https://oeis.org/A005187 Suma prefixelor lui A001511
- a(n) = Sum_{k >= 0} floor(n/2^k)
- a(n) = a(floor(n/2)) + n
- https://codeforces.com/problemset/problem/1362/C 1500

Legate de suma XOR
https://atcoder.jp/contests/abc171/tasks/abc171_e
https://oeis.org/A003987 Matrice XOR
https://oeis.org/A003815 0^1^2^3^...^n: a(0)=0, a(4n+1)=1, a(4n+2)=4n+3, a(4n+3)=0, a(4n+4)=4n+4
- https://codeforces.com/problemset/problem/1493/E
- https://codeforces.com/problemset/problem/460/D
- https://atcoder.jp/contests/abc121/tasks/abc121_d
- https://atcoder.jp/contests/arc133/tasks/arc133_d
https://oeis.org/A145768 Suma XOR a lui i*i
https://oeis.org/A126084 Suma XOR a numerelor prime
https://oeis.org/A018252 Suma XOR a numerelor compuse?
https://oeis.org/A072594 Suma XOR a factorizării prime este funcție multiplicativă a(p^k)=p*(k&1)
- https://oeis.org/A072595 Numere care satisfac A072594(n)=0
https://oeis.org/A178910 Suma XOR a divizorilor
- https://oeis.org/A178911 Numere care satisfac A178910(n)=n Perfex number

XOR și mex
[1800·hot10] https://codeforces.com/problemset/problem/1554/C

XOR și <
a < b, nu se poate transforma expresia prin XOR cu același număr pe ambele părți
În acest caz se poate enumera primii k biți care sunt egali, iar bitul k+1 este 0 în a și 1 în b
Creăm artificial condiția de „egalitate"
https://codeforces.com/problemset/problem/1720/D2

XOR pe cale cu greutăți pe noduri https://codeforces.com/problemset/problem/1709/E

https://oeis.org/A038712 a(n) = n^(n-1) = 1, 3, 1, 7, 1, 3, 1, 15, 1, ...
https://oeis.org/A080277 Suma prefixelor lui A038712  =>  a(n) = n + 2*a(n/2)

https://oeis.org/A055944 a(n) = n + (reversal of base-2 digits of n) (written in base 10)

Lungimea binară
https://oeis.org/A029837 Binary order of n: log_2(n) rounded up to next integer
https://oeis.org/A001855 Suma prefixelor lui A029837
https://oeis.org/A070939 a(0)=1, a(n)=bits.Len(n)
https://oeis.org/A083652 Suma prefixelor lui A070939

OnesCount echivalent cu digsum în binar
https://oeis.org/A000120 wt(n) = OnesCount(n)
https://oeis.org/A000788 Suma prefixelor, metoda de calcul și problema sa inversă, vezi sumOnesCount și sumOnesCountInv pe această pagină
https://oeis.org/A121853 Produs prefix https://www.luogu.com.cn/problem/P4317
https://oeis.org/A092391 n+OnesCount(n)
	https://oeis.org/A010061 Numere self binare/numere columbiene (complementul lui A092391)
https://oeis.org/A011371 n-OnesCount(n) Also highest power of 2 dividing n!
							a(n) = floor(n/2) + a(floor(n/2))
                         Aceasta este și suma puterilor lui 2 în factorizarea primă a primelor n numere
https://oeis.org/A027868 Number of trailing zeros in n!; highest power of 5 dividing n!
                            a(n) = (n-A053824(n))/4, unde A053824(n) = Sum of digits of (n written in base 5)
Generalizare la orice număr: În factorizarea primă a lui n!, puterea lui p este (n-digsum_p(n))/(p-1), unde digsum_p(n) reprezintă suma cifrelor lui n în baza p
https://oeis.org/A245788 n*OnesCount(n)
https://oeis.org/A049445 OnesCount(n)|n
	-  n/OnesCount(n)
https://oeis.org/A199238 n%OnesCount(n)
https://oeis.org/A010062 a(0)=1, a(n+1)=a(n)+OnesCount(a(n))
	https://oeis.org/A096303 Pornind de la n, execută repetat n+=OnesCount(n) până când n se află în A010062, numărul de iterații necesare
	Number of iterations of n -> n + (number of 1's in binary representation of n) needed for the trajectory of n to join the trajectory of A010062
		https://oeis.org/A229743 Positions of records
		https://oeis.org/A229744 Values of records
	Problemă asociată https://www.luogu.com.cn/problem/P5891 https://class.luogu.com.cn/classroom/lgr66
https://oeis.org/A180094 Number of steps to reach 0 or 1, starting with n and applying the map k -> (number of 1's in binary expansion of k) repeatedly

https://oeis.org/A023416 Number of 0's in binary expansion of n
							a(n) = a(n/2) + 1 - n&1
https://oeis.org/A059015 Suma prefixelor lui A023416

Suma cifrelor în zecimal (digsum)
Puțină matematică https://codeforces.com/problemset/problem/817/C
https://oeis.org/A007953 digsum(n)
https://oeis.org/A062028 n+digsum(n)    numere prime https://oeis.org/A047791    numere compuse https://oeis.org/A107743
	https://oeis.org/A003052 Numere self / Numere columbiene Self number / Colombian number
	https://en.wikipedia.org/wiki/Self_number
	1, 3, 5, 7, 9, 20, 31, 42, 53, 64, 75, 86, 97, 108, ...
		https://oeis.org/A006378 Numere prime self Self primes
https://oeis.org/A066568 n-digsum(n)
https://oeis.org/A057147 n*digsum(n)
https://oeis.org/A005349 digsum(n)|n   Numere Niven (sau Harshad)
	https://oeis.org/A065877 digsum(n)∤n   Numere non-Niven (sau non-Harshad)
	https://oeis.org/A001101 Numere Moran: n astfel încât (n / digsum(n)) este prim
https://oeis.org/A016052 a(1)=3, a(n+1)=a(n)+digsum(a(n))
https://oeis.org/A051885 Cel mai mic număr cu digsum = n
							(n%9+1) * int(math.Pow10(n/9)) - 1
							Problemă asociată https://codeforces.com/contest/1373/problem/E
https://oeis.org/A077196 Smallest possible sum of the digits of a multiple of n https://oeis.org/A077194 https://oeis.org/A077195
							Problemă asociată (0-1 cel mai scurt drum) https://atcoder.jp/contests/arc084/tasks/arc084_b
https://oeis.org/A118137 digsum(n)+digsum(n+1)
https://oeis.org/A003132 Sum of squares of digits of n
	https://oeis.org/A003621 Number of iterations until n reaches 1 or 4 under x goes to sum of squares of digits map
https://oeis.org/A055012 Sum of cubes of digits of n
https://oeis.org/A055013 Sum of 4th powers of digits of n
https://oeis.org/A055014 Sum of 5th powers of digits of n
https://oeis.org/A055015 Sum of 6th powers of digits of n
	Problemă asociată https://www.luogu.com.cn/problem/P1660
https://oeis.org/A031286 Additive persistence: number of summations of digits needed to obtain a single digit (the additive digital root)
https://oeis.org/A031346 Multiplicative persistence: number of iterations of "multiply digits" needed to reach a number < 10

https://oeis.org/A014837 Sum of all the digits of n in every base from 2 to n-1
https://oeis.org/A043306 Sum of all the digits of n in every base from 2 to n

Numere palindromice
https://oeis.org/A002113 Palindroame zecimale
	https://oeis.org/A043269 digsum(A002113(n))
	https://oeis.org/A070199 Number of palindromes of length <= n
https://oeis.org/A002779 Pătrate perfecte palindromice
	https://oeis.org/A002778 Numbers whose square is a palindrome
https://oeis.org/A002781 Cuburi perfecte palindromice
	https://oeis.org/A002780 Numbers whose cube is a palindrome
https://oeis.org/A002385 Numere prime palindromice
	https://en.wikipedia.org/wiki/Palindromic_prime
https://oeis.org/A006567 Numere prime emirp (primes whose reversal is a different prime)
	https://en.wikipedia.org/wiki/Emirp
https://oeis.org/A003459 Numere prime absolute/prime permutabile Absolute primes (or permutable primes): every permutation of the digits is a prime
	https://en.wikipedia.org/wiki/Permutable_prime
https://oeis.org/A007500 Primes whose reversal in base 10 is also prime
https://oeis.org/A006995 Palindroame binare
https://oeis.org/A007632 Palindroame atât binare cât și zecimale

https://oeis.org/A090994 Number of meaningful differential operations of the n-th order on the space R^9
a(k+5) = a(k+4) + 4*a(k+3) - 3*a(k+2) - 3*a(k+1) + a(k)
Problemă asociată LC1215 https://leetcode.cn/problems/stepping-numbers/

Șiruri binare
https://oeis.org/A052944 a(n) = 2^n + n - 1  Shortest length of bit-string containing all bit-strings of given length n
https://math.stackexchange.com/questions/4509158/length-of-the-shortest-binary-string-that-contains-as-substrings-all-unique-n-le
https://en.wikipedia.org/wiki/De_Bruijn_sequence
Aplicație https://codeforces.com/problemset/problem/1469/E

Problemă clasică https://codeforces.com/problemset/problem/1415/D
Inducție pe biți https://codeforces.com/problemset/problem/925/C

todo O(1) https://codeforces.com/contest/520/submission/205035892
*/

// Notă: Pentru tehnici de operații pe biți legate de enumerarea submulțimilor, vezi search.go
func _(x int, abs func(int) int) {
	// Utilizează -v = ^v+1
	lowbit := func(v int) int { return v & -v }

	// Cel mai puțin semnificativ bit de 1 devine 0
	x &= x - 1

	// Cel mai puțin semnificativ bit de 0 devine 1
	x |= x + 1

	// Completează cu 1-uri
	x = 1<<bits.Len(uint(x)) - 1

	// x este submulțime a lui y
	isSubset := func(x, y int) bool { return x|y == y } // reuniunea lui x și y este y
	isSubset = func(x, y int) bool { return x&y == x }  // intersecția lui x și y este x

	// 1,2,4,8,...
	isPow2 := func(v int) bool { return v > 0 && v&(v-1) == 0 }

	// Are doi 1-uri adiacenți    da https://oeis.org/A004780 nu https://oeis.org/A003714
	hasAdjacentOnes := func(v uint) bool { return v>>1&v > 0 }

	// Are doi 0-uri adiacenți (fără a considera zero-urile de început)    da https://oeis.org/A004753 nu https://oeis.org/A003754
	hasAdjacentZeros := func(v uint) bool {
		v |= v >> 1 // Dacă nu are 0-uri adiacente, v devine un număr cu toți biții 1
		return v&(v+1) > 0
	}

	// Cel mai lung prefix comun al lui x și y în binar (aliniat la dreapta)
	// Atenție lcp(100, 1) = lcp(100, 001) = 0
	// Explicație https://leetcode.cn/problems/bitwise-and-of-numbers-range/solutions/538550/golang-yi-xing-suan-fa-by-endlesscheng-iw6y/
	// LC201 https://leetcode.cn/problems/bitwise-and-of-numbers-range/
	lcp := func(x, y int) int {
		return x &^ (1<<bits.Len(uint(x^y)) - 1)
	}
	// Aceasta este echivalentă cu AND-ul intervalului [l, r]
	rangeAND := lcp

	// Lungimea celui mai lung prefix comun al lui x și y în binar (aliniat la dreapta) (numără doar partea comună)
	// Lungimea binară a lui max(x,y) - lungimea binară a lui x^y
	// https://codeforces.com/problemset/problem/1901/C
	lcpLen := func(x, y int) int {
		return bits.Len(uint(max(x, y))) - bits.Len(uint(x^y))
	}

	// https://codeforces.com/problemset/problem/2075/D 2000
	// Cel mai lung prefix comun al lui x și y în binar (aliniat la stânga)
	// lcpLeft(111, 1100) = 11
	lcpLeft := func(x, y int) int {
		if x > y {
			x, y = y, x
		}
		n, m := bits.Len(uint(x)), bits.Len(uint(y))
		return x >> bits.Len(uint(x^y>>(m-n)))
		// Pentru a calcula lungimea: n - bits.Len(uint(x^y>>(m-n)))
	}

	// Cel mai lung sufix comun al lui x și y în binar
	lcs := func(x, y int) int {
		diff := x ^ y
		return x & y &^ (diff | -diff) // lowbit(diff) și toți biții din stânga sa devin 0
	}

	// OR-ul intervalului [l, r]
	// https://codeforces.com/problemset/problem/1981/B 1300
	rangeOR := func(l, r int) int {
		return l&r | (1<<bits.Len(uint(l^r)) - 1)
	}

	// Suma XOR a intervalului [0, n]
	// Suportă cazul n=-1, returnând 0
	// Derivarea formulei https://leetcode.cn/problems/xor-operation-in-an-array/solution/o1-gong-shi-tui-dao-pythonjavaccgojsrust-le23/
	// LC1486 https://leetcode.cn/problems/xor-operation-in-an-array/
	// https://codeforces.com/problemset/problem/15/C
	// https://atcoder.jp/contests/abc121/tasks/abc121_d 1164
	preXor := func(n int) int {
		switch n % 4 {
		case 0:
			return n
		case 1:
			return 1
		case 2:
			return n + 1
		default:
			return 0
		}
	}
	// Versiune simplificată
	preXor = func(n int) int {
		b := n >> 1 & 1
		if n&1 > 0 {
			return b ^ 1
		}
		return n | b
	}
	// XOR-ul intervalului [l, r]
	rangeXor := func(l, r int) int {
		return preXor(r) ^ preXor(l-1)
	}

	bits31 := func(v int) []byte {
		bits := make([]byte, 31)
		for i := range bits {
			bits[i] = byte(v >> (30 - i) & 1)
		}
		return bits
	}
	_bits31 := func(v int) string { return Sprintf("%031b", v) }
	_bits32 := func(v uint) string { return Sprintf("%032b", v) }

	// https://www.acwing.com/problem/content/293/
	initEvenZeros := func(n int) {
		mask := 1 << n
		// În reprezentarea binară de lungime n a lui i, dacă toate segmentele de 0-uri consecutive au număr par (inclusiv zero-uri de început), atunci evenZeros[i] este true, altfel false
		evenZeros := make([]bool, mask)
	next:
		for i := range evenZeros {
			for s, pre := uint(mask|i), -1; s > 0; s &= s - 1 {
				p := bits.TrailingZeros(s)
				if (p-pre)%2 == 0 { // Intervalul deschis (pre,p) conține un număr impar de 0-uri consecutive
					continue next
				}
				pre = p
			}
			evenZeros[i] = true
		}
	}

	// Returnează cel mai mic x nenegativ care satisface n^x >= m
	// https://codeforces.com/problemset/problem/1554/C
	leastXor := func(n, m int) (res int) {
		for i := 29; i >= 0; i-- { // 29 pentru 1e9
			bn, bm := n>>i&1, m>>i&1
			if bn == 1 && bm == 0 { // restul se completează cu 0
				break
			}
			if bn == 0 && bm == 1 { // trebuie completat cu 1
				res |= 1 << i
			}
			// cazul bn = bm se completează cu 0
		}
		return
	}

	//

	// Tutorial introductiv logTrick https://zhuanlan.zhihu.com/p/1933215367158830792

	// logTrick versiunea simplă · prima
	// De exemplu https://leetcode.cn/problems/shortest-subarray-with-or-at-least-k-ii/
	// Căutare binară https://codeforces.com/problemset/problem/1878/E 1400 (scor de dificultate mic datorită altor metode)
	logTrickSimple := func(a []int, k int) int {
		// Returnează cel mai scurt subarray nevid cu OR >= k
		// Dacă nu există, returnează -1
		// Complexitate temporală O(nlogU), deoarece un singur a[l] poate fi actualizat cel mult O(logU) ori
		ans := math.MaxInt
		for r, v := range a {
			if v >= k {
				return 1
			}
			for l := r - 1; l >= 0 && a[l]|v != a[l]; l-- {
				a[l] |= v
				if a[l] >= k {
					ans = min(ans, r-l+1)
					break
				}
			}
			// După terminarea buclei, OR(a[l:r+1]) din array-ul original este stocat în a[l]
			// Pentru cazuri mai generale (de ex. numărarea subariilor), se poate face căutare binară în a[:r+1] pentru target,
			// sau se pot folosi trei pointeri pentru a găsi numărul de subarrays cu valoare target, vezi logTrickSimpleTargetPos mai jos
		}
		if ans == math.MaxInt {
			ans = -1
		}
		return ans
	}

	// logTrick versiunea simplă · a doua
	// Calculează numărul de subarrays cu valoarea op exact egală cu target
	// Suportă AND OR GCD etc.
	// https://leetcode.cn/problems/number-of-subarrays-with-and-value-of-k/
	logTrickSimpleCntTarget := func(a []int, target int, op func(int, int) int) int {
		ans := 0
		cnt := 0
		for i, v := range a {
			if v == target {
				cnt++
			}
			for j := i - 1; j >= 0 && op(a[j], v) != a[j]; j-- {
				if a[j] == target {
					cnt--
				}
				a[j] = op(a[j], v)
				if a[j] == target {
					cnt++
				}
			}
			ans += cnt
		}
		return ans
	}

	// logTrick versiunea simplă · a treia (trei pointeri)
	// Când capătul drept al subarray-ului este i și valoarea op a subarray-ului este exact target, calculează intervalul capătului stâng al subarray-ului
	// https://leetcode.cn/problems/number-of-subarrays-with-and-value-of-k/ soluția metodei a doua
	// https://leetcode.cn/problems/minimum-sum-of-values-by-dividing-array/ combinat cu coadă monotonă pentru optimizare DP
	logTrickSimpleTargetPos := func(a []int, target int, op func(int, int) int) {
		left, right := 0, 0
		for i, x := range a {
			for j := i - 1; j >= 0 && op(a[j], x) != a[j]; j-- {
				a[j] = op(a[j], x)
			}
			for left <= i && a[left] < target {
				left++
			}
			for right <= i && a[right] <= target {
				right++
			}
			// Când capătul drept este i și valoarea op a subarray-ului este exact target,
			// intervalul capătului stâng al subarray-ului este intervalul [left, right) (închis la stânga, deschis la dreapta)
			// Logica de procesare a [left, right) se scrie aici ...
		}
	}

	// logTrick versiunea simplă · a patra
	// Returnează toate rezultatele distincte ale op(subarray)
	// Explicație https://leetcode.cn/problems/bitwise-ors-of-subarrays/solution/logtrick-ji-qi-jin-jie-tong-ji-mei-ge-ji-rleb/
	// https://leetcode.cn/problems/bitwise-ors-of-subarrays/
	logTrickSimpleAllRes := func(a []int, op func(int, int) int) map[int]bool {
		has := map[int]bool{}
		for i, v := range a {
			has[v] = true
			for j := i - 1; j >= 0 && op(a[j], v) != a[j]; j-- {
				a[j] = op(a[j], v)
				has[a[j]] = true
			}
		}
		return has
	}

	// logTrick versiunea simplă · a cincea
	// Returnează toate rezultatele distincte ale op(subarray) și numărul lor de apariții
	// Notă: mai puțin eficient decât logTrickCnt
	// https://codeforces.com/problemset/problem/475/D 2000
	logTrickSimpleAllResCnt := func(a []int, op func(int, int) int) map[int]int {
		cnt := map[int]int{}
		endICnt := map[int]int{} // Rezultate distincte ale op(subarray) care se termină în i și numărul lor de apariții
		for i, v := range a {
			endICnt[v]++
			for j := i - 1; j >= 0 && op(a[j], v) != a[j]; j-- {
				pre := a[j]
				endICnt[pre]--
				if endICnt[pre] == 0 {
					delete(endICnt, pre) // Asigură len(endICnt) = O(log U)
				}
				a[j] = op(a[j], v)
				endICnt[a[j]]++
			}
			for opRes, c := range endICnt {
				cnt[opRes] += c
			}
		}
		return cnt
	}

	// Trebuie remarcat că calculele de mai sus pierd informația „când valoarea subarray-ului este s, intervalul indicilor capătului stâng", așa că o metodă mai aplicabilă este logTrickCnt de mai jos
	// De exemplu https://codeforces.com/problemset/problem/1632/D (2000) este mai simplu de scris cu logTrickCnt

	// Pentru toate intervalele din array-ul a, returnează toate rezultatele calculului op(elemente interval)
	// Rezolvat prin exploatarea monotoniei operației
	// Complexitate temporală: O(fnlogU), unde f este complexitatea temporală a lui op(x,y), de obicei O(1), n=len(a), U=max(a)
	// Complexitate spațială: O(logU), valoarea returnată nu este inclusă
	// Tutorial introductiv logTrick https://zhuanlan.zhihu.com/p/1933215367158830792
	//
	// |: LC898 https://leetcode.cn/problems/bitwise-ors-of-subarrays/ 2133
	//    - Problema originală https://codeforces.com/problemset/problem/243/A 1600
	//    LC2411 https://leetcode.cn/problems/smallest-subarrays-with-maximum-bitwise-or/ 1938
	//    LC3097 https://leetcode.cn/problems/shortest-subarray-with-or-at-least-k-ii/
	//    LC3171 https://leetcode.cn/problems/find-subarray-with-bitwise-or-closest-to-k/
	//    https://codeforces.com/problemset/problem/1004/F 2600 arbore de segmente merge
	//    https://www.luogu.com.cn/problem/P8569
	//    - Metoda vezi logTrickCnt mai jos
	//    - Problema provine din această competiție https://www.luogu.com.cn/contest/65460#problems
	//    - Alte metode https://www.luogu.com.cn/blog/203623/sol-The-seventh-district
	// &: LC1521 https://leetcode.cn/problems/find-a-value-of-a-mysterious-function-closest-to-target/
	//    LC3117 https://leetcode.cn/problems/minimum-sum-of-values-by-dividing-array/
	//    LC3209 https://leetcode.cn/problems/number-of-subarrays-with-and-value-of-k/
	//    https://codeforces.com/problemset/problem/1878/E 1400 (vezi logTrickCnt mai jos) există și alte metode
	// GCD: Principiu: când fixăm capătul drept, extinzând spre stânga, GCD-ul fie rămâne neschimbat, fie se reduce la cel puțin jumătate, deci când fixăm capătul drept, există doar O(log U) GCD-uri
	//      LC2447 https://leetcode.cn/problems/number-of-subarrays-with-gcd-equal-to-k/ 1603
	//      LC2654 https://leetcode.cn/problems/minimum-number-of-operations-to-make-all-array-elements-equal-to-1/ 1929
	//      - https://www.dotcpp.com/oj/problem2709.html
	//      LC2941 https://leetcode.cn/problems/maximum-gcd-sum-of-a-subarray/ (problemă premium)
	//      https://codeforces.com/edu/course/2/lesson/9/2/practice/contest/307093/problem/G
	//      https://codeforces.com/problemset/problem/891/A 1500
	//      https://codeforces.com/problemset/problem/475/D 2000 (vezi logTrickCnt mai jos)
	//      https://codeforces.com/problemset/problem/1632/D 2000 (vezi logTrickCnt mai jos)
	//      https://codeforces.com/problemset/problem/894/C 1900 restaurează array-ul a cunoscând toate GCD-urile
	//      https://codeforces.com/problemset/problem/1614/D2 2300
	//      - https://codeforces.com/problemset/problem/2013/E 2200 transformare ingenioasă
	//      https://www.luogu.com.cn/problem/P5502 Valoarea maximă a (lungime subarray * GCD subarray) (vezi logTrickCnt mai jos)
	//      - https://www.lanqiao.cn/problems/18521/learning/?contest_id=191 Valoarea maximă a (suma elementelor subarray * GCD subarray)
	// LCM: LC2470 https://leetcode.cn/problems/number-of-subarrays-with-lcm-equal-to-k/ 1560
	//      https://codeforces.com/contest/1834/problem/E 2300
	logTrick := func(a []int, op func(x, y int) int) map[int]struct{} {
		allRes := map[int]struct{}{}
		curRes := []int{} // Toate rezultatele operației op pentru toate subariile care se termină în a[i]
		for _, v := range a {
			for j, x := range curRes {
				curRes[j] = op(x, v) // Fiecare este calculat cu noul a[i] parcurs
			}
			curRes = append(curRes, v)      // a[i] singur formează un subarray
			curRes = slices.Compact(curRes) // Eliminarea duplicatelor
			for _, w := range curRes {
				// Statistică w... modifică conform problemei
				allRes[w] = struct{}{}
			}
		}
		return allRes
	}

	// Avansat: Pentru toate subariile din array-ul a, returnează toate rezultatele calculului op(toate elementele subarray-ului) și numărul lor de apariții
	// - Mai departe, se poate calcula rapid al k-lea cel mai mic subarray op
	// Chiar se poate calcula numărul de apariții al fiecărei lungimi de interval pentru fiecare rezultat al operației (necesită diferențiere)
	// LC3097 https://leetcode.cn/problems/shortest-subarray-with-or-at-least-k-ii/
	// LC3117 https://leetcode.cn/problems/minimum-sum-of-values-by-dividing-array/
	// https://codeforces.com/problemset/problem/1878/E 1400
	// https://codeforces.com/problemset/problem/475/D 2000
	// - https://atcoder.jp/contests/arc023/tasks/arc023_4
	// https://codeforces.com/problemset/problem/1632/D 2000
	// https://codeforces.com/problemset/problem/875/D 2200 combinat cu stivă monotonă
	// https://codeforces.com/problemset/problem/2005/D 2400 secvențe duble, descompunere prefix-sufix
	// CERC13, problema exemplu 10-29 din Cartea Violet, UVa 1642 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=825&page=show_problem&problem=4517
	// https://www.luogu.com.cn/problem/P8569
	logTrickCnt := func(a []int, op func(x, y int) int) map[int]int {
		cnt := map[int]int{}
		// Depinde de situație, r poate fi omis
		// Sau se pot interschimba l și r, modificând pentru a menține r-l
		type interval struct{ v, l, r int } // [l,r)
		curRes := []interval{}
		for i, v := range a {
			// Calculează op-ul subariilor cu capătul drept în i
			for j, p := range curRes {
				curRes[j].v = op(p.v, v)
			}
			// a[i] singur ca subarray
			curRes = append(curRes, interval{v, i, i + 1})

			// Eliminarea duplicatelor (fuzionare intervale cu același v)
			idx := 1
			for j := 1; j < len(curRes); j++ {
				if curRes[j].v != curRes[j-1].v {
					curRes[idx] = curRes[j]
					idx++
				} else {
					curRes[idx-1].r = curRes[j].r // Dacă se omite r, această linie poate fi eliminată
				}
			}
			curRes = curRes[:idx]

			// Acum am împărțit intervalul [0,i] în len(curRes) intervale închise la stânga, deschise la dreapta
			// Pentru orice p∈curRes, orice j∈[p.l,p.r), rezultatul calculului op(interval[j,i]) este p.v
			for _, p := range curRes {
				// procesează p...     [l,r)
				cnt[p.v] += p.r - p.l
			}
		}

		// Preprocesare
		keys := slices.Sorted(maps.Keys(cnt))
		cntPreSum := make([]int, len(keys)+1)
		for i, key := range keys {
			cntPreSum[i+1] = cntPreSum[i] + cnt[key]
		}
		// Returnează al k-lea cel mai mic din cnt (văzut ca multiset) (k începe de la 1)
		kth := func(k int) int {
			i := sort.SearchInts(cntPreSum, k)
			return keys[i-1]
		}
		_ = kth

		return cnt
	}

	// (continuare) Considerăm înmulțirea
	// Intrare: array-ul a, toate elementele sunt întregi pozitive
	// Ieșire: numărul de subarrays nevide continue care satisfac 【suma elementelor egală cu produsul elementelor】
	// Să considerăm pentru fiecare capăt drept de interval, câte capete stângi valide există
	// Ideea centrală este că pentru fiecare interval care satisface cerința problemei, produsul său nu va depăși sum(a)
	// Deoarece produsul trebuie înmulțit cu cel puțin 2 pentru a se schimba, pentru un capăt drept fix, există cel mult O(log(sum(a))) produse de interval distincte
	// În același timp, deoarece toate elementele sunt pozitive, pentru un capăt drept fix, există cel mult O(log(sum(a))) capete stângi
	// Astfel, trebuie doar să eliminăm duplicatele și intervalele cu produs peste sum(a) după adăugarea unui nou număr, și putem rezolva această problemă prin forță brută
	// Notă: conform procesului de deducție de mai sus, putem deduce că numărul total de răspunsuri este cel mult O(nlog(sum(a)))
	// https://www.dotcpp.com/oj/problem2622.html
	// https://codeforces.com/problemset/problem/1872/G 2000
	// Variantă·Problemă de interviu: înlocuiește „suma intervalului" cu „XOR-ul intervalului"
	countSumEqMul := func(a []int) (ans int) {
		tot := 0
		for _, v := range a {
			tot += v
		}
		// Toate sumele prefixe sunt distincte
		posS := map[int]int{0: 0}
		sum := 0
		type interval struct{ v, l, r int }
		muls := []interval{}
		for i, v := range a {
			sum += v
			for j := range muls {
				muls[j].v *= v
			}
			muls = append(muls, interval{v, i, i + 1})
			// Eliminarea duplicatelor
			idx := 0
			for _, q := range muls[1:] {
				if muls[idx].v != q.v {
					idx++
					muls[idx] = q
				} else {
					muls[idx].r = q.r
				}
			}
			muls = muls[:idx+1]
			// Eliminăm cele care depășesc tot, asigurând astfel că muls conține cel mult O(log(tot)) elemente
			for muls[0].v > tot {
				muls = muls[1:]
			}
			// Acum am împărțit intervalul [muls[0].l,i] în len(muls) intervale (închise la stânga, deschise la dreapta)
			// Pentru orice k, orice j∈[muls[k].l,muls[k].r), produsul intervalului [j,i] este muls[k].v
			for _, p := range muls {
				// Verifică dacă indicele corespunzător sumei prefix a capătului stâng este în interval
				if pos, has := posS[sum-p.v]; has && p.l <= pos && pos < p.r {
					ans++
				}
			}
			posS[sum] = i + 1
		}
		return
	}

	// Găsește trei numere diferite în intervalul [l,r], cu XOR-ul lor egal cu 0
	// Consideră minimizarea diferenței max-min, construiește (x, y, z) = (b*2-1, b*3-1, b*3), b=2^k
	// Problemă asociată https://codeforces.com/problemset/problem/460/D
	zeroXorSum3 := func(l, r int) []int {
		for b := 1; b*3 <= r; b <<= 1 {
			if x, y, z := b*2-1, b*3-1, b*3; l <= x && z <= r {
				return []int{x, y, z}
			}
		}
		return nil
	}

	// Găsește două numere A și B în intervalul [low,high] astfel încât XOR-ul lor să fie maxim și să nu depășească limit
	// Valoarea returnată garantează A <= B
	// Complexitate O(log(high))
	maxXorWithLimit := func(low, high, limit int) (int, int) {
		n := bits.Len(uint(high ^ low))
		maxXor := 1<<n - 1
		mid := high&^maxXor | 1<<(n-1)
		if limit >= maxXor { // Fără constrângeri, problemă asociată https://codeforces.com/problemset/problem/276/D
			return mid - 1, mid
		}
		if limit >= 1<<(n-1) { // Pot A și B, cu bitul n-1 diferit, să construiască o soluție care satisface cerințele?
			a, b := mid&(mid-1), mid
			for i := n - 2; i >= 0; i-- {
				bt := 1 << i
				if limit&bt > 0 { // a ia 1, b ia 0 este întotdeauna mai bun decât a ia 0, b ia 1
					a |= bt
				} else if high&(bt<<1-1) > ^low&(bt<<1-1) { // Latura high este mai mare, ambii iau 1
					if high&bt == 0 { // b nu poate lua 1
						goto next
					}
					a |= bt
					b |= bt
				} else { // Latura low este mai mare, ambii iau 0
					if low&bt > 0 { // a nu poate lua 0
						goto next
					}
				}
				if (a^low)&bt > 0 { // a nu este constrâns de low
					a |= limit & (bt - 1)
					break
				}
				if (b^high)&bt > 0 { // b nu este constrâns de high
					a |= bt - 1
					b |= ^limit & (bt - 1)
					break
				}
			}
			return a, b
		}
		// A și B trebuie să fie identice pe bitul n-1
	next:
		f := func(high int) (int, int) {
			n := bits.Len(uint(high ^ mid))
			maxXor := min(1<<n-1, limit)
			// Doar când maxXor este 0, valorile returnate trebuie să fie egale
			if maxXor == 0 {
				return mid, mid
			}
			// Bitul cel mai semnificativ al lui maxXor este plasat în B, restul în A
			mb := 1 << (bits.Len(uint(maxXor)) - 1)
			return mid | maxXor&^mb, mid | mb
		}
		if high-mid > mid-1-low { // Alege latura cu intervalul mai lung
			return f(high)
		}
		a, b := f(2*mid - 1 - low) // Simetrie față de high
		return 2*mid - 1 - b, 2*mid - 1 - a
	}

	// Dat multiplier >= 2
	// Calculează în O(1) de câte ori trebuie înmulțit orice număr întreg pozitiv x cu multiplier până când >= y
	// Principiu:
	// Fie 2^i cea mai mare putere de 2 <= x, adică x = k1 * 2^i, unde 1 <= k1 < 2
	// Fie 2^j cea mai mare putere de 2 <= y, adică y = k2 * 2^j, unde 1 <= k2 < 2
	// Atunci ceil(log_m (y/x)) = ceil(log_m (k2/k1)2^(j-i)) ≈ ceil(log_m 2^(j-i)), eroare ± 1, deoarece 1/2 < k2/k1 < 2
	// LC3266 https://leetcode.cn/problems/final-array-state-after-k-multiplication-operations-ii/
	fastMulToTarget := func(multiplier int) {
		// Tabel pre-calculat, calculează cel mai mic e care satisface multiplier^e >= 2^i
		const mx int = 1e9 // Valoarea maximă a tuturor y
		type ep struct{ e, powM int }
		ePowM := make([]ep, 0, bits.Len(uint(mx)))
		for pow2, powM, e := 1, 1, 0; pow2 <= mx; pow2 <<= 1 {
			if powM < pow2 { // Deoarece multiplier >= 2, aici trebuie scris doar if nu for
				powM *= multiplier
				e++
			}
			ePowM = append(ePowM, ep{e, powM})
		}

		// Returnează cel mai mic e care satisface x * multiplier^e >= y
		// Returnează suplimentar powM = multiplier^e
		fastMul := func(x, y int) (e, powM int) {
			if x >= y {
				return 0, 1
			}
			p := ePowM[bits.Len(uint(y))-bits.Len(uint(x))]
			e, powM = p.e, p.powM
			if powM/multiplier*x >= y { // Înmulțit o dată în plus
				powM /= multiplier
				e--
			} else if x*powM < y { // Înmulțit o dată prea puțin
				powM *= multiplier
				e++
			}
			return
		}

		_ = fastMul
	}

	// Calculează în O(1) lungimea zecimală a oricărui număr întreg nenegativ
	// Lungimea zecimală a lui 0 este 1
	// LC179 https://leetcode.cn/problems/largest-number/
	// https://leetcode.cn/problems/find-numbers-with-even-number-of-digits/
	fastNumLength := func() {
		const mx = 32
		lenPow2 := [mx]int{}
		pow2ToPow10 := [mx]int{}
		pow10, len10 := 10, 1
		for i := range lenPow2 {
			if 1<<i >= pow10 {
				pow10 *= 10
				len10++
			}
			// Acum avem 2^i < pow10
			lenPow2[i] = len10          // Lungimea zecimală a lui 2^i
			pow2ToPow10[i] = pow10 / 10 // 10^(len10-1)
		}

		// Returnează lungimea zecimală len10 a lui x și base=10^(len10-1)
		// Complexitate temporală O(1)
		query := func(x int) (int, int) {
			len2 := bits.Len(uint(x)) // Dacă intervalul de date este int32, se poate folosi bits.Len32
			len10 := lenPow2[len2]
			base := pow2ToPow10[len2]
			if x > 0 && x < base {
				len10--
				base /= 10
			}
			return len10, base
		}

		//for i := 0; i <= 1e7; i++ {
		//	ten := pow2ToPow10[bits.Len(uint(i))]
		//	l := lenPow2[bits.Len(uint(i))]
		//	if i > 0 && i < ten {
		//		ten /= 10
		//		l--
		//	}
		//	if len(strconv.Itoa(i)) != len(strconv.Itoa(ten)) {
		//		panic(-1)
		//	}
		//	if len(strconv.Itoa(i)) != l {
		//		panic(-1)
		//	}
		//}

		_ = query
	}
	_ = fastNumLength

	_ = []interface{}{
		lowbit, isSubset, isPow2, hasAdjacentOnes, hasAdjacentZeros,
		lcp, lcpLen, lcpLeft, lcs, rangeAND, rangeOR, rangeXor,
		bits31, _bits31, _bits32, initEvenZeros,
		leastXor,

		logTrickSimple, logTrickSimpleCntTarget, logTrickSimpleTargetPos, logTrickSimpleAllRes, logTrickSimpleAllResCnt,
		logTrick, logTrickCnt, countSumEqMul,

		zeroXorSum3,
		maxXorWithLimit,
		fastMulToTarget,
	}
}

// https://halfrost.com/go_s2_de_bruijn/

// Returnează n xor x, intervalul de valori pentru x <= n (format din mai multe intervale)
func (binary) allXorIntervals(n uint) (ans [][2]uint) {
	panic(-1)
}

// https://halfrost.com/go_s2_de_bruijn/

// 返回 n xor x, x <= n 的取值范围（由若干区间组成）
func (binary) allXorIntervals(n uint) (ans [][2]uint) {
	panic(-1)
}

// https://atcoder.jp/contests/agc015/tasks/agc015_d

/*

todo 思考题 https://leetcode.cn/problems/find-missing-and-repeated-values/solutions/2569783/mo-ni-pythonjavacgo-by-endlesscheng-mexz/

impl Solution {
    pub fn find_missing_and_repeated_values(grid: Vec<Vec<i32>>) -> Vec<i32> {
        let n = grid.len() as i32;
        let nn = n * n;
        let mut xor_all = 0;
        for row in &grid {
            for &x in row {
                xor_all ^= x;
            }
        }
        xor_all ^= if n % 2 > 0 { 1 } else { nn };
        let shift = xor_all.trailing_zeros();

        let mut ans = vec![0, 0];

        let xor_n = |n| match n % 4 {
            0 => n,
            1 => 1,
            2 => n + 1,
            _ => 0,
        };
        // let xor_operation = |n: i32, start: i32| -> i32 {
        //     let a = start / 2;
        //     let b = n & start & 1; // 都为奇数才是 1
        //     (xor_n(a + n - 1) ^ xor_n(a - 1)) * 2 + b
        // };
        // shift >= 2 => 1 << shift == 4k => (1 << shift) - 1 == 4k + 3 => mod = 0, len % 2 = 0
        // shift == 1 => 1 << shift == 4k + 2 => (1 << shift) - 1 = 4k + 1 => mod = 1, len % 2 = 0
        // shift == 0 => (1 << shift) - 1 == 0 => len = 1
        // ---
        // 0 1 10 ... 0'1111 => mod
        // 1'0000 ... 1'1111 => mod
        // xx'0000 .. xx'yyyy => mod = xor_n(xx'0000 - 1) ^ xor(xx'yyyy)
        // = xor_n((n*n >> shift << shift) - 1) ^ xor(n * n)
        //
        let nn_shift = nn >> shift;
        let nn_trim = nn_shift << shift;
        if shift == 0 {
            // ans[0] = xor_operation((nn + 2) / 2, 0);
            // ans[1] = xor_operation((nn + 1) / 2, 1);
            ans[0] = xor_n((nn + 2) / 2 - 1) * 2;
            ans[1] = xor_n((nn + 1) / 2 - 1) * 2 + (nn + 1) / 2 % 2;
        } else {
            if shift == 1 {
                ans[0] ^= (nn_shift + 1) / 2 % 2;
                ans[1] ^= nn_shift / 2 % 2;
            }
            ans[(nn_shift & 1) as usize] ^= xor_n(nn_trim - 1) ^ xor_n(n*n);
        }
        // for x in 1..=nn {
        //     ans[(x >> shift & 1) as usize] ^= x;
        // }
        for row in &grid {
            for &x in row {
                ans[(x >> shift & 1) as usize] ^= x;
            }
        }

        for row in grid {
            if row.contains(&ans[0]) {
                return ans;
            }
        }
        vec![ans[1], ans[0]]
    }
}

*/
