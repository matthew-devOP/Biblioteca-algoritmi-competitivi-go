package copypasta

import (
	"math/bits"
	"slices"
)

/* Combinatorică

Probabilitate și așteptare vezi dp.go la secțiunea「Probabilitate DP」
Probleme parțiale de numărare vezi dp.go la secțiunea「Numărare DP」

https://en.wikipedia.org/wiki/Combination
https://en.wikipedia.org/wiki/Enumerative_combinatorics
https://en.wikipedia.org/wiki/Binomial_theorem

Numeroase identități combinatorice
https://zhuanlan.zhihu.com/p/533488241

Principiul cutiei (principiul sertarului) pigeonhole principle
https://en.wikipedia.org/wiki/Pigeonhole_principle
https://codeforces.com/problemset/problem/618/F

Dacă nu ai idei, poți încerca:
- Dacă este greu direct, încearcă inversul, de exemplu https://codeforces.com/problemset/problem/1301/C 1700
- Construire tabel + OEIS
- Derivare cu DP, apoi încearcă optimizare
- Metoda ipotezei

Probleme de permutări și combinări
https://codeforces.com/problemset/problem/617/B 1300
https://atcoder.jp/contests/abc202/tasks/abc202_d 入门
https://atcoder.jp/contests/abc178/tasks/abc178_d
https://codeforces.com/problemset/problem/1879/C 1300
https://codeforces.com/problemset/problem/131/C 1400
https://codeforces.com/problemset/problem/677/C 1500
https://codeforces.com/problemset/problem/1236/B 1500
https://codeforces.com/problemset/problem/1391/C 1500
https://codeforces.com/problemset/problem/1999/F 1500
https://codeforces.com/problemset/problem/1288/C 1600
https://codeforces.com/problemset/problem/1475/E 1600
https://codeforces.com/problemset/problem/1999/F 1600
https://codeforces.com/problemset/problem/2040/C 1600
https://atcoder.jp/contests/abc133/tasks/abc133_e 1505~CF1700 variantă: schimbat în distanță <= 3
https://atcoder.jp/contests/abc156/tasks/abc156_e 1514~CF1700
https://atcoder.jp/contests/abc129/tasks/abc129_e 1547~CF1700
https://codeforces.com/problemset/problem/2086/D 1700 permutări de mulțimi repetitive
https://codeforces.com/problemset/problem/300/C 1800
https://codeforces.com/problemset/problem/869/C 1800
https://codeforces.com/problemset/problem/109/C 1900 se poate și DP cu re-rootare
https://codeforces.com/problemset/problem/213/B 1900
https://codeforces.com/problemset/problem/1359/E 2000
https://codeforces.com/problemset/problem/1931/G 2000 problema plasării mingilor, construcție
https://codeforces.com/problemset/problem/2171/G 2000
https://codeforces.com/problemset/problem/1761/D 2100
- https://www.luogu.com.cn/blog/linyihdfj/solution-cf1761d
- https://www.cnblogs.com/linyihdfj/p/16893607.html
https://codeforces.com/problemset/problem/520/E 2200
https://codeforces.com/problemset/problem/559/C 2200
https://codeforces.com/problemset/problem/1763/D 2200 recomandat, discuție pe cazuri
https://codeforces.com/problemset/problem/1946/E 2200 permutare
https://codeforces.com/problemset/problem/1204/E 2300 recomandat
https://codeforces.com/problemset/problem/1342/E 2300
https://codeforces.com/problemset/problem/1550/D 2300 construcție
https://codeforces.com/problemset/problem/2077/C 2300
https://codeforces.com/problemset/problem/26/D 2400 tehnică de reflexie în oglindă similară cu numerele Catalan
https://codeforces.com/problemset/problem/1109/D 2400 secvență Prufer
https://codeforces.com/problemset/problem/1261/D2 2400 recomandat
https://codeforces.com/problemset/problem/1526/E 2400 array de sufixe
https://codeforces.com/problemset/problem/1608/D 2400
https://codeforces.com/problemset/problem/1726/E 2400 numărul de permutări care satisfac |p_i − p^{−1}_i| ≤ 1
https://codeforces.com/problemset/problem/1930/E 2400 alegere subsecvență de lungime 2k+1, ștergere primelor k și ultimelor k
https://codeforces.com/problemset/problem/156/D 2500 secvență Prufer n^(cc-2)
https://codeforces.com/problemset/problem/348/D 2500 căi disjuncte
https://codeforces.com/problemset/problem/840/C 2500 permutări de mulțimi multiple, elemente adiacente diferite
https://codeforces.com/problemset/problem/908/E 2500 clase de echivalență, numere Bell
https://codeforces.com/problemset/problem/997/C 2500
https://codeforces.com/problemset/problem/1096/E 2500 includere-excludere
https://codeforces.com/problemset/problem/1838/E 2500
- Schimbă subsecvența în subșir https://oj.socoding.cn/p/1446 https://leetcode.cn/problems/find-all-good-strings/
- https://github.com/tdzl2003/leetcode_live/blob/master/socoding/1446.md
https://codeforces.com/problemset/problem/140/E 2600 recomandat
https://codeforces.com/problemset/problem/1437/F 2600
https://codeforces.com/problemset/problem/1924/D 2700 metodă de demonstrație similară cu numerele Catalan
https://codeforces.com/problemset/problem/1808/E3 2800 mai multe metode, inclusiv inversiunea binomială
https://codeforces.com/problemset/problem/425/E metodă mai rapidă https://chatgpt.com/c/684b7418-ff80-8011-bd87-3a664dfcbb97
https://atcoder.jp/contests/abc171/tasks/abc171_f recomandat, eliminare duplicatelor ingenioasă
https://atcoder.jp/contests/abc290/tasks/abc290_f
https://atcoder.jp/contests/abc160/tasks/abc160_f 2048
todo https://www.luogu.com.cn/problem/P6017
Vezi și「Problema plasării mingilor」mai jos

Așteptare
https://atcoder.jp/contests/abc194/tasks/abc194_d

Diferențe, sume prefixe și numere combinatorii
https://codeforces.com/contest/1832/problem/E

## Problema plasării mingilor
Video explicativ: https://www.bilibili.com/video/BV1p6421g736/
Problema de bază, pune n mingi nedistincte în m cutii distincte, fără cutii goale (n>=m):
- Soluție: consideră separarea acestor mingi cu m-1 separatoare, există n-1 poziții între mingi pentru a plasa separatoarele, deci numărul de soluții este C(n-1,m-1)
Variație: cutii goale permise
- Soluție: presupune că ai m mingi în plus, pune câte o minge în fiecare cutie, apoi se poate transforma în situația de mai sus C(n+m-1,m-1)
https://baike.baidu.com/item/%E6%94%BE%E7%90%83%E9%97%AE%E9%A2%98
https://www.luogu.com.cn/blog/over-knee-socks/post-ball-box
https://www.cnblogs.com/Xing-Ling/p/11176939.html
https://blog.csdn.net/weixin_33759269/article/details/86017932
https://codeforces.com/problemset/problem/1931/G 2000
https://codeforces.com/problemset/problem/2060/F 2200
- LC1735 https://leetcode.cn/problems/count-ways-to-make-array-with-product/
Exemplu extins https://codeforces.com/problemset/problem/893/E
todo metoda celor douăsprezece numărări https://www.luogu.com.cn/problem/P5824

todo proprietăți ale numerelor combinatorii | inferențe binomiale https://oi-wiki.org/math/combination/#_13
todo NOI prima rundă de revizuire IV: numărare combinatorică https://www.luogu.com.cn/blog/ix-35/noi-yi-lun-fu-xi-iv-zu-ge-ji-shuo
Explicații ale unor identități combinatorice uzuale https://www.zhihu.com/question/26094736 https://zhuanlan.zhihu.com/p/82241906
Formula de recurență C(n, k) = C(n-1, k-1) + C(n-1, k)
Expandând C(n-1, k-1) din formula de recurență în C(n-2, k-2) + C(n-2, k-1), prin expansiune continuă, se obțin următoarele două identități
Metoda sumării paralele C(n, 0) + C(n+1, 1) + ... + C(n+k, k) = C(n+k+1, k)
Sumarea indicelui superior C(n, n) + C(n+1, n) + ... + C(n+k, n) = C(n+k+1, k)
   https://atcoder.jp/contests/abc154/tasks/abc154_f
   https://codeforces.com/contest/1696/problem/E
   https://codeforces.com/contest/1967/problem/C

Convoluția Vandermonde Vandermonde's identity
https://en.wikipedia.org/wiki/Vandermonde%27s_identity
https://oi-wiki.org/math/combinatorics/vandermonde-convolution/ transformări uzuale
∑i=[0..k] C(n,i)*C(m,k-i) = C(n+m,k)
- https://www.luogu.com.cn/problem/P7386
În special, ∑i=[0..m] C(n,i)*C(m,i) = ∑i=[0..m] C(n,i)*C(m,m-i) = C(n+m,m)
- https://codeforces.com/problemset/problem/785/D 2300
https://codeforces.com/problemset/problem/1264/D2 2900
https://www.luogu.com.cn/problem/P2791

∑i>=n and k-i>=m C(i,n)*C(k-i,m) = C(k+1,n+m+1)   https://www.luogu.com.cn/blog/hanzhongtlx/ti-xie-0-1-trie
Metoda universală pentru identități combinatorice https://zhuanlan.zhihu.com/p/25195967
∑i*C(n,i) = n*2^(n-1)
Paritatea numerelor combinatorii: C(n,m) este impar când n&m==m, altfel este par
Combinând expansiunea binomială a (1+1)^n și (1+(-1))^n, se obține ∑C(n,2k+1) = ∑C(n,2k) = 2^(n-1)
https://oeis.org/A000244 3^n numărul de submulțimi ale submulțimilor

NOTĂ: Probleme combinatorice cu elemente adiacente: poate lua în considerare proprietățile satisfăcute de poziția curentă și poziția din stânga (exemplu https://atcoder.jp/contests/abc167/tasks/abc167_e)

Produsul fiecărei linii din triunghiul lui Pascal https://oeis.org/A001142 a(n) = Product_{k=1..n} k^(2k-1-n)
Când A001142(n) este impar, n este de forma 2^k - 1

https://oeis.org/A002109 Hyperfactoriale: Product_{k=1..n} k^k

Numere combinatorii la fiecare trei https://oeis.org/A024493 https://oeis.org/A024494 https://oeis.org/A024495 C(n,0) + C(n,3) + ... + C(n,3[n/3])
Numere combinatorii la fiecare patru https://oeis.org/A038503 https://oeis.org/A038504 https://oeis.org/A038505 https://oeis.org/A000749

Numere tetraedrale (sau piramide triunghiulare): a(n) = C(n+2,3) = n*(n+1)*(n+2)/6 https://oeis.org/A000292
a(n) = Sum_{1<=i<=j<=n} j-i
a(n) = suma tuturor produselor posibile p*q unde (p,q) sunt perechi ordonate și p + q = n + 1
a(n) = suma lungimilor tuturor subșirurilor unui șir de lungime n

Metoda separatoarelor https://zh.wikipedia.org/wiki/%E9%9A%94%E6%9D%BF%E6%B3%95

Permutări și combinări de mulțimi repetitive
https://oi-wiki.org/math/combination/
https://codeforces.com/problemset/problem/2086/D 1700
todo https://codeforces.com/problemset/problem/451/E
Permutări fără elemente adiacente https://oi-wiki.org/math/combination/#_10

Permutări cu nicio potrivire (derangements) https://oeis.org/A000166 subfactorial numbers  D[0]=1, D[1]=0, D[n]=(n-1)*(D[n-1]+D[n-2])
Demonstrație unu
- an are n-1 valori posibile, fără pierdere de generalitate, fie an=1
- Discuție pe cazuri, dacă a1=n, atunci elimină a1 și an, problema devine D(n-2)
- Dacă a1≠n, atunci schimbă a1 și an, și elimină a1, problema devine D(n-1) (observă că există corespondență unu-la-unu înainte și după schimb)
Demonstrație doi (veche)
- Înțelegere: pentru fiecare număr, trebuie să existe n-1 poziții alternative disponibile
- Când există n-1 numere, pentru fiecare număr, trebuie să existe n-2 poziții alternative disponibile
- Deci în discuția pe cazuri, dacă n merge la k, k nu merge la n, atunci k are n-2 poziții alternative disponibile, care satisface definiția, doar atunci se poate spune că se transformă în D(n-1)
- A spune direct că n merge la k, k arbitrar, nu satisface definiția lui D(n-1)!
- [634. Găsește derangement-ul unui array](https://leetcode.cn/problems/find-the-derangement-of-an-array/) (problemă pentru membri)
https://zh.wikipedia.org/wiki/%E9%94%99%E6%8E%92%E9%97%AE%E9%A2%98
	https://oeis.org/A082491 n! * A000166(n)   a(n+2) = (n+2)*(n+1)*(a(n+1)+(n+1)*a(n))
	https://oeis.org/A000255 intervalul obiectului de comparație pentru derangement este [1,n+1]  a(n) = n*a(n-1) + (n-1)*a(n-2), a(0) = a(1) = 1
	https://oeis.org/A000153 intervalul obiectului de comparație pentru derangement este [1,n+2]  a(n) = n*a(n-1) + (n-2)*a(n-2), a(0) = 0, a(1) = 1
	https://oeis.org/A000261 intervalul obiectului de comparație pentru derangement este [1,n+3]  a(n) = n*a(n-1) + (n-3)*a(n-2), a(1) = 0, a(2) = 1
	https://oeis.org/A001909 intervalul obiectului de comparație pentru derangement este [1,n+4]  a(n) = n*a(n-1) + (n-4)*a(n-2), a(2) = 0, a(3) = 1
		https://atcoder.jp/contests/abc172/tasks/abc172_e
    https://oeis.org/A127548 numărul de derangements diferite de ambele permutări (aceste două permutări sunt și ele reciproc derangements)
https://www.luogu.com.cn/problem/P4071
Permutări circulare https://zh.wikipedia.org/wiki/%E5%9C%86%E6%8E%92%E5%88%97
    Q(n,n) = (n-1)!

Gaussian binomial coefficient
https://en.wikipedia.org/wiki/Gaussian_binomial_coefficient
https://codeforces.com/contest/1916/problem/H2

https://oeis.org/A000522 Numărul total de aranjamente ale unei mulțimi cu n elemente: a(n) = Sum_{k=0..n} n!/k!    Numărul total de permutări ale tuturor submulțimilor unei n-mulțimi
                          a(n) = n*a(n-1) + 1, a(0) = 1
                               = floor(e * n!)
https://oeis.org/A007526 A000522(n)-1 eliminând mulțimea vidă
https://oeis.org/A030297 a(n) = sum_{k=0...n} (n! / k!) * k^2     Pentru n>=2, a(n) = floor(2*e*n! - n - 2)
https://oeis.org/A019461 Adaugă 1, înmulțește cu 1, adaugă 2, înmulțește cu 2, etc.; începe cu 0

Termeni generali ai secvențelor de recurență de ordinul doi https://zhuanlan.zhihu.com/p/75096951
Formula lui Cayley Cayley's formula: numărul de arbori pe n vârfuri etichetate este n^(n-2).
Secvența Prüfer Prüfer sequence: secvență generată unic dintr-un arbore
Problema lui Josephus Josephus Problem https://cp-algorithms.com/others/josephus_problem.html https://en.wikipedia.org/wiki/Josephus_problem
Arborele Stern-Brocot și secvența Farey https://oi-wiki.org/misc/stern-brocot/ https://cp-algorithms.com/others/stern_brocot_tree_farey_sequences.html

* Funcții generatoare *
https://en.wikipedia.org/wiki/Generating_function
https://oi-wiki.org/math/gen-func/intro/
todo derivarea funcțiilor generatoare pentru unele secvențe comune https://www.luogu.com.cn/blog/nederland/girl-friend

Partiții de numere întregi https://oeis.org/A000041 https://en.wikipedia.org/wiki/Partition_(number_theory)
Numere pentagonale și problema partiționării întregi
    https://en.wikipedia.org/wiki/Pentagonal_number_theorem
    https://en.wikipedia.org/wiki/Fermat_polygonal_number_theorem
    https://studyingfather.com/archives/3000
    https://blog.csdn.net/visit_world/article/details/52734860
    probleme conexe https://www.luogu.com.cn/problem/P6189
https://oeis.org/A002865 Numărul de partiții ale lui n care nu conțin 1 ca parte
- a(n) ~ Pi * exp(sqrt(2*n/3)*Pi) / (12*sqrt(2)*n^(3/2)) * (1 - (3*sqrt(3/2)/Pi + 13*Pi/(24*sqrt(6)))/sqrt(n) + (217*Pi^2/6912 + 9/(2*Pi^2) + 13/8)/n)
- folosit pentru a calcula complexitatea temporală a https://leetcode.cn/problems/combination-sum/
https://oeis.org/A104513 Numărul de întregi consecutivi > 1 începând cu A104512(n), a căror sumă este egală cu n, sau 0 dacă imposibil.
						a(n)=0 dacă și numai dacă n=2^k
https://oeis.org/A069283 Numărul de moduri de a partiționa n în cel puțin două întregi consecutive = numărul de divizori impari ai lui n - 1
						Vezi funcția oddDivisorsNum de mai sus
https://oeis.org/A018819 Funcția de partiție binară: numărul de partiții ale lui n în puteri ale lui 2
	probleme conexe https://www.luogu.com.cn/problem/P6065 http://poj.org/problem?id=2229
https://oeis.org/A000740 Numărul de moduri de a partiționa n în întregi coprime a(n) = sum_{d|n} mu(n/d)*2^(d-1)
Strict crescător https://oeis.org/A000009 Numărul de partiții ale lui n în părți distincte    numărul de partiții ale lui n în părți impare

Problema lui Waring Waring's problem
https://en.wikipedia.org/wiki/Waring%27s_problem
https://oeis.org/A002804 Soluție (presupusă) la problema lui Waring: g(k) = 2^k + floor((3/2)^k) - 2
g(k) este cel mai mic număr s astfel încât fiecare număr natural este suma a cel mult s puteri k-a de numere naturale
k=2 https://oeis.org/A002828 Cel mai mic număr de pătrate care adunate dau n
	https://oeis.org/A000415 Numere care sunt suma a 2 dar nu mai puține pătrate nenule
	https://oeis.org/A000419 Numere care sunt suma a 3 dar nu mai puține pătrate nenule
	https://oeis.org/A004215 Numere care sunt suma a 4 dar nu mai puține pătrate nenule
	Teorema celor patru pătrate Lagrange's four-square theorem https://en.wikipedia.org/wiki/Lagrange%27s_four-square_theorem
	https://oeis.org/A006431 Numere care au o partiție unică în suma a patru pătrate nenegative
k=3 https://oeis.org/A002376 Cel mai mic număr de cuburi pozitive necesare pentru a reprezenta n
k=4 https://oeis.org/A002377 Cel mai mic număr de puteri a 4-a necesare pentru a reprezenta n

	Partiționare lacomă
	Numărul de puteri k-a pozitive necesare pentru a suma la n folosind algoritmul lacom
	k=2 https://oeis.org/A053610 Recorduri https://oeis.org/A006892
	k=3 https://oeis.org/A055401 Recorduri https://oeis.org/A055402
		problemă conexă https://codeforces.com/problemset/problem/679/B

Partiții în numere prime
https://oeis.org/A000607 Numărul de partiții ale lui n în părți prime
	https://www.luogu.com.cn/problem/P1832
https://oeis.org/A061358 Numărul de moduri de a scrie n=p+q cu p, q prime și p>=q   relație liniară, dar cu coeficient foarte mic (0.01 ?)
- https://oeis.org/A109679 record n
- https://oeis.org/A082918 record a(n)
- https://leetcode.cn/problems/prime-pairs-with-target-sum/
https://oeis.org/A065577 Numărul de partiții Goldbach ale lui 10^n
https://oeis.org/A067187 Numere care pot fi exprimate ca suma a două numere prime într-un singur mod
https://oeis.org/A068307 numărul de partiții ale lui n în suma a trei numere prime
https://oeis.org/A071335 Numărul de partiții ale lui n în suma a cel mult trei numere prime
https://oeis.org/A023022 Numărul de partiții ale lui n în două părți relativ prime
	a(n) = phi(n)/2 pentru n >= 3

https://oeis.org/A000404 Numbers that are the sum of 2 nonzero squares
https://oeis.org/A003325 Numbers that are the sum of 2 positive cubes

https://oeis.org/A000081 Numărul de arbori înrădăcinați needhicetați cu n noduri (sau funcții conectate cu un punct fix)

Produsul maxim a două numere întregi a căror sumă este n https://oeis.org/A002620
Quarter-squares: floor(n/2)*ceiling(n/2). Echivalent, floor(n^2/4)
https://oeis.org/A024206 = A002620(n+1)-1 = floor((n-1)(n+3)/4)

	Produsul maxim a trei numere cu suma n: a(n) = max(r*s*t), n = r+s+t https://oeis.org/A006501
	a(n) = floor(n/3)*floor((n+1)/3)*floor((n+2)/3)
	Expansiunea lui (1+x^2) / ( (1-x)^2 * (1-x^3)^2 )

	Produsul maxim a patru întregi nenegative a căror sumă este n https://oeis.org/A008233
	a(n) = floor(n/4)*floor((n+1)/4)*floor((n+2)/4)*floor((n+3)/4)

	...

	problemă conexă https://codeforces.com/problemset/problem/1368/B

Numărul de permutări fără elemente adiacente cu diferența 1
https://oeis.org/A002464 Problema lui Hertzsprung: moduri de a aranja n regi care nu se atacă pe o tablă n X n, cu 1 în fiecare rând și coloană
De asemenea, numărul de permutări de lungime n fără succesiuni crescătoare sau descrescătoare
dacă n = 0 sau 1 atunci a(n) = 1
dacă n = 2 sau 3 atunci a(n) = 0
altfel a(n) = (n+1)*a(n-1) - (n-2)*a(n-2) - (n-5)*a(n-3) + (n-3)*a(n-4)
https://oeis.org/A129535 complement
https://oeis.org/A086852 numărul de permutări cu exact un element adiacent cu diferența 1
https://oeis.org/A086853 numărul de permutări cu exact două elemente adiacente cu diferența 1

Fie A = [1,2,...,n], diferența maximă între o permutare a lui A și A este n^2/2 https://oeis.org/A007590
Suma maximă a deplasărilor elementelor într-o permutare a (1..n)
De exemplu, cu n = 9, permutarea (5,6,7,8,9,1,2,3,4) are deplasările (4,4,4,4,4,5,5,5,5) cu suma maximă = 40

https://oeis.org/A176127 Numărul de permutări ale {1,2,...,n,1,2,...,n} cu proprietatea că există k numere între cele două k-uri în mulțime pentru k=1,...,n
problemă conexă:《程序员的算法趣题》Q53 includerea aceluiași număr

n cupluri căsătorite sunt așezate într-un rând astfel încât fiecare soție este la stânga soțului ei
Dacă nu se ia în considerare ordinea, numărul total de permutări este (2n)!
Luând în considerare ordinea, se poate observa că pentru fiecare cuplu, situația în care soția este la stânga soțului și situația în care este la dreapta sunt identice și independente între cupluri diferite
Prin urmare, pentru fiecare cuplu, numărul de permutări care satisfac condiția se înjumătățește
Deci rezultatul este a(n) = (2n)!/2^n https://oeis.org/A000680
Sau vezi contextul acestei probleme LC1359 https://leetcode.cn/problems/count-all-valid-pickup-and-delivery-options/

Numărul de matrice de permutare simetrice de dimensiune NxN https://oeis.org/A000085
Aici simetric se referă doar la simetrie față de diagonala principală
a[i] = (a[i-1] + (i-1)*a[i-2]) % mod
Numărul de matrice de permutare simetrice n X n
Numărul de permutări auto-inverse pe n litere, cunoscute și ca involuții; numărul de tablouri Young standard cu n celule
Demonstrația relației de recurență a(n) = a(n-1) + (n-1)*a(n-2):
	numărul de involuții ale [n] care conțin n ca punct fix este a(n-1);
	numărul de involuții ale [n] care conțin n într-un ciclu (j, n),
	unde 1 <= j <= n-1, este (n-1) înmulțit cu numărul de involuții ale [n] care conțin ciclul (n-1 n) = (n-1)*a(n-2)
problemă conexă https://ac.nowcoder.com/acm/contest/5389/C

Numărul de matrice 3 X n de întregi pentru care colțul din stânga sus este 1,
rândurile și coloanele sunt slab crescătoare, și două intrări adiacente diferă cu cel mult 1
a(n+2) = 5*a(n+1) - 2*a(n), cu a(0) = 1, a(1) = 4
https://oeis.org/A052913
problemă conexă LC1411 https://leetcode.cn/problems/number-of-ways-to-paint-n-x-3-grid/

Problema toaletelor bărbătești / problema telefonului https://oeis.org/A185456
Presupunând că prima persoană care folosește o bancă de telefoane publice selectează unul la capăt,
și toți utilizatorii ulteriori selectează telefonul care îi pune cel mai departe de utilizatorii actuali de telefon.
U(n) este cel mai mic număr de telefoane astfel încât n pot fi folosite fără ca două telefoane adiacente să fie folosite
https://www.bilibili.com/video/BV1RT4y1j7pP/
https://www.zhihu.com/question/278361000/answer/1004606685

https://oeis.org/A089934 Tabelul T(n,k) al numărului de matrice n X k pe {0,1} fără 0-uri adiacente în niciun rând sau coloană
https://oeis.org/A006506 diagonala tabelului de mai sus
    Numărul de configurații de prinți care nu se atacă pe o tablă n X n, unde un "prinț" atacă cele patru pătrate adiacente (non-diagonale)
    De asemenea, numărul de mulțimi de vârfuri independente într-o grilă n X n

https://oeis.org/A001224 Numărul de moduri inequivalente de a împacheta un dreptunghi 2 X n cu domino
    Dacă F(n) este al n-lea număr Fibonacci, atunci a(2n) = (F(2n+1) + F(n+2))/2 și a(2n+1) = (F(2n+2) + F(n+1))/2
    https://oeis.org/A060312

https://oeis.org/A001187 Numărul de grafuri neorientate conexe cu n noduri  Number of connected labeled graphs with n nodes
problemă conexă: https://www.acwing.com/problem/content/309/

Numerele Wedderburn-Etherington
https://oeis.org/A001190 Numerele Wedderburn-Etherington: arbori binari înrădăcinați needhicetați (fiecare nod are grad-ieșire 0 sau 2) cu n puncte finale (și 2n-1 noduri în total)
https://en.wikipedia.org/wiki/Wedderburn%E2%80%93Etherington_number
https://mathworld.wolfram.com/WeaklyBinaryTree.html oferă următoarele formule:
    a(2n-1) = a(1)a(2n-2) + a(2)a(2n-3) + ... + a(n-1)a(n)
    a(2n)   = a(1)a(2n-1) + a(2)a(2n-2) + ... + a(n-1)a(n+1) + a(n)(a(n)+1)/2
https://oeis.org/A000598 Numărul de arbori ternari înrădăcinați cu n noduri
https://oeis.org/A268172 Numerele Wedderburn-Etherington binar-ternare
problemă conexă:《程序员的算法趣题》Q30 fabricarea unei configurații tip caracatița cu prize

https://oeis.org/A003991 Tabelul de înmulțire citit pe antidiagonale = (n-k+1)*k
https://oeis.org/A059036 = A003991(n, k) - 1

Unele probleme de numărare binară vezi bits.go

Unele probleme de numărare combinatorică pe CF http://blog.miskcoo.com/2015/06/codeforces-combinatorics-and-probabilities-problem

Grupe de permutări, Lema Burnside și Teorema Pólya          Numărare Polya
https://en.wikipedia.org/wiki/P%C3%B3lya_enumeration_theorem
https://oi-wiki.org/math/permutation-group/
todo https://atcoder.jp/contests/abc198/tasks/abc198_f
     https://oeis.org/A054473 Numărul de moduri de a numerota fețele unui cub cu întregi nenegativi astfel încât suma celor 6 numere să fie n

Găsirea a 50% trișori GCJ2021 QR https://codingcompetitions.withgoogle.com/codejam/round/000000000043580a/00000000006d1155
discuție https://codeforces.com/blog/entry/84822
*/

// O metodă de scriere care evită redimensionarea accidentală a array-ului prea mic (fără a gândi cât de mare trebuie să fie array-ul)
// https://codeforces.com/problemset/submission/1794/205053722
// Șablon pentru numere combinatorii modulo 10 https://leetcode.cn/problems/check-if-digits-are-equal-in-string-after-operations-ii/solution/mo-shu-wei-he-shu-shi-de-zu-he-shu-by-en-8x7t/
// - Problemă similară cu aceasta https://atcoder.jp/contests/math-and-algorithm/tasks/math_and_algorithm_bi
type comb struct{ _f, _invF []int }

func newComb() *comb {
	return &comb{[]int{1}, []int{1}}
}

func (c *comb) _grow(mx int) {
	n := len(c._f)
	c._f = slices.Grow(c._f, mx+1)[:mx+1]
	for i := n; i <= mx; i++ {
		c._f[i] = c._f[i-1] * i % mod
	}
	c._invF = slices.Grow(c._invF, mx+1)[:mx+1]
	c._invF[mx] = pow(c._f[mx], mod-2)
	for i := mx; i > n; i-- {
		c._invF[i-1] = c._invF[i] * i % mod
	}
}

func (c *comb) f(n int) int {
	if n >= len(c._f) {
		c._grow(n * 2)
	}
	return c._f[n]
}

func (c *comb) invF(n int) int {
	if n >= len(c._f) {
		c._grow(n * 2)
	}
	return c._invF[n]
}

func (c *comb) c(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	return c.f(n) * c.invF(k) % mod * c.invF(n-k) % mod
}

func (c *comb) p(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	return c.f(n) * c.invF(n-k) % mod
}

// Principiul includere-excludere (PIE, the principle of inclusion and exclusion)
// 《挑战程序设计竞赛》P296
// https://codeforces.com/blog/entry/64625
// https://ac.nowcoder.com/acm/contest/6219/C
//
// https://codeforces.com/problemset/problem/2125/C 1100
// https://codeforces.com/problemset/problem/630/K 1500
// https://codeforces.com/problemset/problem/678/C 1600
// https://codeforces.com/problemset/problem/1750/D 1800
// https://codeforces.com/problemset/problem/900/D 2000 includere-excludere cu factori
// https://codeforces.com/problemset/problem/2037/G 2000 includere-excludere cu factori
// https://codeforces.com/problemset/problem/451/E 2300 exemplu
// - LC2929 https://leetcode.cn/problems/distribute-candies-among-children-ii/
// https://codeforces.com/problemset/problem/1228/E 2300 cum să transformi problema într-o structură care permite includere-excludere
// https://codeforces.com/problemset/problem/1342/E 2300
// https://codeforces.com/problemset/problem/449/D 2400 combinat cu SOS DP
// https://codeforces.com/problemset/problem/1007/B 2400 fără duplicat și fără omisiune
// https://codeforces.com/problemset/problem/1591/F 2400 asistență la gândirea DP
// https://codeforces.com/problemset/problem/1043/F 2500 DP
// https://codeforces.com/problemset/problem/1400/G 2600
// https://atcoder.jp/contests/arc115/tasks/arc115_e asistență la gândirea DP
// LC3130 https://leetcode.cn/problems/find-all-possible-stable-binary-arrays-ii/ n mingi nedistincte puse în m cutii distincte, fără cutii goale, fiecare cutie cu cel mult limit mingi
// https://www.luogu.com.cn/problem/P2567 căutare brută + optimizarea ordinii de căutare
// https://www.luogu.com.cn/problem/P5505
// https://www.luogu.com.cn/problem/P1450
func solveInclusionExclusion(a []int) int {
	ans := 0 // răspunsul fără restricții, modifică conform problemei
	// enumeră toate submulțimile nevide
	// calculează contribuția submulțimii la includere-excludere
	for sub := uint(1); sub < 1<<len(a); sub++ {
		res := 0
		for i, v := range a {
			if sub>>i&1 > 0 {
				_ = v

			}
		}
		// dacă se calculează direct includere-excludere (mulțime vidă ans = 0), aici schimbă în %2 == 0
		if bits.OnesCount(sub)%2 > 0 {
			res = -res
		}
		ans += res // mod
	}
	ans = (ans%mod + mod) % mod
	return ans
}

// Combinări de mulțimi repetitive https://oi-wiki.org/math/combinatorics/combination/#%E5%A4%9A%E9%87%8D%E9%9B%86%E7%9A%84%E7%BB%84%E5%90%88%E6%95%B0-2
// https://www.cnblogs.com/Xy-top/p/17657960.html https://iai.sh.cn/problem/839
// https://leetcode.cn/problems/number-of-dice-rolls-with-target-sum/solutions/2495815/python3-1155zhi-tou-zi-deng-yu-mu-biao-h-4yzp/

/*
Magie de inversiune spectaculoasă https://www.luogu.com.cn/blog/command-block/xuan-ku-fan-yan-mo-shu

Inversiune binomială
Esența este includere-excludere
https://www.bilibili.com/video/BV1Q24y1h7W9/
Magia inversiunii: principiul inversiunii și inversiunea binomială http://blog.miskcoo.com/2015/12/inversion-magic-binomial-inversion
https://codeforces.com/problemset/problem/285/E 2600

Inversiune min-max
https://www.luogu.com.cn/blog/meizhuhe/min-max-fan-yan-xue-xi-bi-ji
https://www.zhihu.com/question/630790586/answer/3297271864
https://uoj.ac/problem/449

*/
