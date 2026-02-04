package copypasta

import (
	"container/heap"
	"math"
	"math/bits"
	"slices"
	"sort"
	"strconv"
	"strings"
)

/* Programare Dinamică (Dynamic Programming, DP)

【Listă probleme】Introducere/Rucsac/Mașină de Stări/Partiționare/Intervale/Mască de Biți/Cifre/Optimizări cu Structuri de Date/Arbori/Jocuri/Probabilitate și Valoare Așteptată
https://leetcode.cn/circle/discuss/tXLS3i/

https://www.luogu.com.cn/training/440704

Video introductiv
https://www.bilibili.com/video/BV1Xj411K7oF/

Tranziții între prefix/sufix, de exemplu de la f[i-1] la f[i], sau de la f[j] la f[i]
LC70 Urcarea scărilor https://leetcode.cn/problems/climbing-stairs/
- Cu cost LC746 https://leetcode.cn/problems/min-cost-climbing-stairs/
- https://atcoder.jp/contests/dp/tasks/dp_a
- https://atcoder.jp/contests/dp/tasks/dp_b
- Cu obstacole https://atcoder.jp/contests/abc129/tasks/abc129_c
LC198 Hoțul de case https://leetcode.cn/problems/house-robber/
- Hoț de case pe matrice https://codeforces.com/problemset/problem/1195/C 1400
- Hoț de case pe domeniul de valori LC740 https://leetcode.cn/problems/delete-and-earn/
- Hoț de case pe domeniul de valori https://codeforces.com/problemset/problem/2161/D 2100
- Grupuri + Hoț de case pe domeniul de valori https://atcoder.jp/contests/abc403/tasks/abc403_d
- Problemă cu gândire similară https://leetcode.cn/problems/the-number-of-beautiful-subsets/
- Selectează exact floor(n/2) elemente https://atcoder.jp/contests/abc162/tasks/abc162_f
- Circular LC213 https://leetcode.cn/problems/house-robber-ii/
- Circular https://atcoder.jp/contests/abc251/tasks/abc251_e
LC2369 https://leetcode.cn/problems/check-if-there-is-a-valid-partition-for-the-array/ 1780
- Variație: cum se face pentru array circular
- Problemă similară https://codeforces.com/problemset/problem/1624/E 2000
https://codeforces.com/problemset/problem/1987/C 1200
https://codeforces.com/problemset/problem/1547/E 1500
https://codeforces.com/problemset/problem/1881/E 1500
https://codeforces.com/problemset/problem/1875/D 1600
https://codeforces.com/problemset/problem/1994/C 1600 Combinat cu fereastră glisantă
https://codeforces.com/problemset/problem/2061/C 1600 Poate fi și DP cu mașină de stări
https://codeforces.com/problemset/problem/30/C 1800
https://codeforces.com/problemset/problem/2114/F 2000
https://codeforces.com/problemset/problem/1627/E 2200 Metoda "forward DP" cu doi pointeri
https://codeforces.com/problemset/problem/526/E 2400 Fereastră glisantă
- Problemă similară https://leetcode.cn/problems/maximize-the-distance-between-points-on-a-square/ Metoda 5 din soluția mea
https://codeforces.com/problemset/problem/1739/E 2400
Vezi și "Cea mai lungă subsecvență crescătoare"

Probleme cu două secvențe, în general se definește f[i][j] care reprezintă rezultatul subproblemei (s1[:i],s2[:j])
Vezi mai jos "Cea mai lungă subsecvență comună", care conține numeroase probleme extinse
https://codeforces.com/problemset/problem/2050/E 1500

DP multidimensional
https://codeforces.com/problemset/problem/2115/A 1500 Poate fi și BFS, sau o metodă mai rapidă
https://codeforces.com/problemset/problem/2027/D1 1700
https://codeforces.com/problemset/problem/2145/D 1800 Construcție
https://codeforces.com/problemset/problem/404/D 1900
https://codeforces.com/problemset/problem/1920/E 2000
https://codeforces.com/problemset/problem/2027/D2 2200 Fereastră glisantă pe array-ul DP
https://codeforces.com/problemset/problem/2045/H 2200
https://codeforces.com/problemset/problem/31/E 2400
https://codeforces.com/problemset/problem/796/E 2400 Proiectare de stări
https://codeforces.com/problemset/problem/946/F 2400 Proiectare de stări todo
https://codeforces.com/problemset/problem/983/C 2400
https://codeforces.com/problemset/problem/360/C 2500
https://codeforces.com/problemset/problem/771/D 2500 Inversiuni
https://codeforces.com/problemset/problem/6/D 2600
https://codeforces.com/problemset/problem/93/E 2600 Memoizare - Timp în loc de spațiu
https://codeforces.com/problemset/problem/367/E 2700 Proiectare de stări
https://atcoder.jp/contests/dp/tasks/dp_t Proiectare de stări
https://www.luogu.com.cn/problem/P8816
https://www.luogu.com.cn/problem/P1282
https://www.luogu.com.cn/problem/P2258

Memoizare
https://codeforces.com/problemset/problem/2034/C 1400
LC1387 https://leetcode.cn/problems/sort-integers-by-the-power-value/

Afișare soluție concretă
https://codeforces.com/problemset/problem/56/D 2100
https://codeforces.com/problemset/problem/31/E 2400
https://codeforces.com/problemset/problem/1779/F 2500 Rucsac pe arbori

De la X la Y prin operații (unele probleme se pot rezolva și cu BFS)
+1 -1 /2 [397. Înlocuire Întreagă](https://leetcode.cn/problems/integer-replacement/)
-1 +1 /5 /11 [2998. Numărul minim de operații pentru a face X și Y egale](https://leetcode.cn/problems/minimum-number-of-operations-to-make-x-and-y-equal/) 1795
+a[i] -a[i] ^a[i] [2059. Numărul minim de operații pentru conversie numere](https://leetcode.cn/problems/minimum-operations-to-convert-number/) 1850
-1 *2 [991. Calculator stricat](https://leetcode.cn/problems/broken-calculator/) 1909
/2 /3 [1553. Numărul minim de zile pentru a mânca N portocale](https://leetcode.cn/problems/minimum-number-of-days-to-eat-n-oranges/) 2048
-1 /k https://codeforces.com/problemset/problem/940/B 1400
[LCP 09. Numărul minim de sărituri](https://leetcode.cn/problems/zui-xiao-tiao-yue-ci-shu/)
[LCP 20. Transport rapid](https://leetcode.cn/problems/meChtZ/)
*5 /6 https://ac.nowcoder.com/acm/contest/71512/D

Preprocesare
LC2638 https://leetcode.cn/problems/count-the-number-of-k-free-subsets/

Listă probleme https://www.luogu.com.cn/training/83815#problems

https://atcoder.jp/contests/abc289/tasks/abc289_d Urcarea scărilor + puncte interzise
https://atcoder.jp/contests/abc248/tasks/abc248_c DP de numărare pentru începători
https://atcoder.jp/contests/abc281/tasks/abc281_d
https://codeforces.com/contest/1525/problem/D Selectează sau nu [1800·hot10]
https://codeforces.com/problemset/problem/176/B
https://codeforces.com/problemset/problem/1324/E
https://codeforces.com/problemset/problem/505/C
https://atcoder.jp/contests/abc267/tasks/abc267_d
https://codeforces.com/problemset/problem/9/D Câte BST-uri cu înălțime ≥ h există, formate din n noduri cu valori distincte
https://codeforces.com/problemset/problem/38/E
https://codeforces.com/problemset/problem/358/D Problemă bună: DP cu relații de ordine între stări adiacente (hrănirea iepurilor)
https://codeforces.com/problemset/problem/446/A
https://codeforces.com/problemset/problem/603/A
https://codeforces.com/problemset/problem/811/C Tehnică pentru elemente din interval care nu pot fi în afara intervalului https://codeforces.com/contest/811/submission/174568255
https://codeforces.com/problemset/problem/1120/C
https://codeforces.com/problemset/problem/1163/D Combinat cu KMP
https://codeforces.com/problemset/problem/1168/C
https://codeforces.com/problemset/problem/1542/D
https://codeforces.com/problemset/problem/1845/E
https://www.luogu.com.cn/problem/T576294?contestId=224129

Probleme potrivite pentru metoda "forward DP"
https://codeforces.com/problemset/problem/822/E

DP cu intervale disjuncte
https://codeforces.com/problemset/problem/1801/C

Tip permutare/inserție
LC629 https://leetcode.cn/problems/k-inverse-pairs-array/ https://www.luogu.com.cn/problem/P2513
https://www.lanqiao.cn/problems/240/learning/
https://atcoder.jp/contests/abc282/tasks/abc282_g

Teorema valorilor intermediare
https://codeforces.com/contest/1695/problem/C
https://codeforces.com/contest/2043/problem/C

Probleme de căi în grilă - DP pe grilă
Truc: Pentru probleme de numărare soluții, se poate inițializa f[0][1] = 1, evitând astfel discuția separată pentru colțul stânga-sus f[1][1]
- [63. Căi unice II](https://leetcode.cn/problems/unique-paths-ii/)
	- https://atcoder.jp/contests/dp/tasks/dp_h
- [64. Suma minimă pe cale](https://leetcode.cn/problems/minimum-path-sum/)
	- Variație: Continuitate & ideea limitelor inferioare/superioare https://codeforces.com/contest/1695/problem/C
    - https://atcoder.jp/contests/arc137/tasks/arc137_b Folosește și această idee
- [120. Suma minimă pe cale în triunghi](https://leetcode.cn/problems/triangle/)
	- https://www.luogu.com.cn/problem/P1216
    - Stare suplimentară https://www.luogu.com.cn/problem/P1544
- [741. Culegere cireșe](https://leetcode.cn/problems/cherry-pickup/)
   - https://codeforces.com/problemset/problem/213/C 2000
   - https://www.luogu.com.cn/problem/P1004 [NOIP2000 Nivel avansat] Luarea numerelor din grilă
   - https://atcoder.jp/contests/abc320/tasks/abc320_f 2042
- [1463. Culegere cireșe II](https://leetcode.cn/problems/cherry-pickup-ii/) 1957
   - Palindrom https://codeforces.com/problemset/problem/570/E
Cel mult trei pe fiecare rând https://atcoder.jp/contests/abc175/tasks/abc175_e
https://atcoder.jp/contests/abc147/tasks/abc147_e 1713

DP pe graf
https://codeforces.com/problemset/problem/346/D 2600

Proces de gândire:
1. Reformulează problema originală, de exemplu "numărul de moduri de a selecta câteva numere din primele n numere astfel încât suma lor să fie m".
2. Conform enunțului, încearcă să "reduci" scala problemei - cum putem face asta?
   - Aici avem două variabile n și m, cum le putem reduce?
3. Încearcă operații "atomice" (consideră "un singur" număr selectat sau nu, de exemplu al n-lea număr):
   - Dacă nu selectezi al n-lea număr, problema devine "numărul de moduri de a selecta câteva numere din primele n-1 numere astfel încât suma lor să fie m".
   - Dacă selectezi al n-lea număr, problema devine "numărul de moduri de a selecta câteva numere din primele n-1 numere astfel încât suma lor să fie m-a[n]".
   - Problema originală poate fi descompusă fără suprapunere sau omisiune în aceste două cazuri.
   - Conform principiului adunării, problema originală este suma acestor două cazuri.
4. Acest lucru poate fi scris cu memoizare. Care este punctul final?
   - n=0. (Aici indexarea array-ului începe de la 1)
5. Dacă gândești recursiv, cum se scrie? Poate fi spațiul comprimat?
   - Gândește bottom-up despre procesul de memoizare.
6. (Avansat) Dacă complexitatea este prea mare, cum să optimizezi pe baza ecuației de tranziție a stării?
7. (Avansat) Când starea este greu de determinat, încearcă să transformi modelul problemei, să gândești în ordine inversă, să adaugi dimensiuni, etc. (Încearcă problemele de mai jos)

Probleme standard
Preprocesare https://codeforces.com/contest/1932/problem/F

Optimizarea numărului de stări
https://www.luogu.com.cn/problem/P7961

Proiectarea stării
https://codeforces.com/problemset/problem/1461/B 1400
https://codeforces.com/problemset/problem/553/A 1500
https://codeforces.com/problemset/problem/1286/A 1800
https://codeforces.com/problemset/problem/1987/D 1800
https://codeforces.com/problemset/problem/14/E 1900
https://codeforces.com/problemset/problem/452/D 1900 Soluție https://www.luogu.com.cn/blog/endlesscheng/solution-cf452d
https://codeforces.com/problemset/problem/687/C 1900
https://codeforces.com/problemset/problem/1012/C 1900
https://codeforces.com/problemset/problem/360/B 2000
https://codeforces.com/problemset/problem/461/B 2000
todo https://codeforces.com/problemset/problem/571/B 2000
https://codeforces.com/problemset/problem/1408/D 2000
https://codeforces.com/problemset/problem/1783/D 2000 Derivare formulă
https://codeforces.com/problemset/problem/1025/D 2100
https://codeforces.com/problemset/problem/1027/E 2100
https://codeforces.com/problemset/problem/1579/G 2200
https://codeforces.com/problemset/problem/1927/G 2300
todo https://codeforces.com/problemset/problem/441/E 2400 Consideră numărul de zerouri finale din x+i
https://atcoder.jp/contests/arc115/tasks/arc115_e Principiul includerii-excluderii
- https://codeforces.com/contest/1591/problem/F
todo https://codeforces.com/problemset/problem/744/C 2400
https://codeforces.com/problemset/problem/796/E 2400
https://codeforces.com/problemset/problem/939/F 2400
https://codeforces.com/problemset/problem/1093/F 2400 Principiul includerii-excluderii
https://codeforces.com/problemset/problem/1348/E 2400 Atingere O(nk) todo necesită revizuire
https://codeforces.com/problemset/problem/840/C 2500 Permutări de multiset, elemente adiacente diferite
https://codeforces.com/problemset/problem/845/F 2500 Proiectare de stări
https://codeforces.com/problemset/problem/938/F 2700 Metoda de propagare la superset
https://codeforces.com/problemset/problem/1152/F2 3000 Domeniu de valori, metoda inserției
https://codeforces.com/problemset/problem/1342/F 3000
https://atcoder.jp/contests/abc237/tasks/abc237_f
https://atcoder.jp/contests/abc232/tasks/abc232_e
https://atcoder.jp/contests/arc097/tasks/arc097_c Inversiuni mixte
https://atcoder.jp/contests/arc116/tasks/arc116_d Căutarea subproblemei
https://atcoder.jp/contests/arc107/tasks/arc107_d 2099=CF2299 Proiectare de stări todo metoda includerii-excluderii
todo https://atcoder.jp/contests/abc200/tasks/abc200_e
SEERC05, Exemplu din Cartea Violet 9-3, UVa 1347 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=446&page=show_problem&problem=4093
LC2919 https://leetcode.cn/problems/minimum-increment-operations-to-make-array-beautiful/
LC3193 https://leetcode.cn/problems/count-the-number-of-inversions/ Folosește proprietățile permutării
LC956 https://leetcode.cn/problems/tallest-billboard/
LC1388 https://leetcode.cn/problems/pizza-with-3n-slices/
LC903 Permutări valide pentru secvența DI https://leetcode.cn/problems/valid-permutations-for-di-sequence/
LC2638 https://leetcode.cn/problems/count-the-number-of-k-free-subsets/
https://www.luogu.com.cn/problem/P9688?contestId=133572
《Challenge》pp.62-64 Problema sumelor parțiale multiple

Cum să eliminăm post-efec (prin proiectarea ingenioasă a stării/descoperirea proprietăților)
LC2896 Execută operații pentru a face două șiruri egale https://leetcode.cn/problems/apply-operations-to-make-two-strings-equal/
LC312 Sparge baloane https://leetcode.cn/problems/burst-balloons/
LC546 Elimină cutii https://leetcode.cn/problems/remove-boxes/ https://leetcode.com/contest/leetcode-weekly-contest-25
UVa1625 Fuzionare secvențe - Minimizarea sumei diferențelor între prima și ultima apariție a tuturor elementelor https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=825&page=show_problem&problem=4500
Relații de ordine între stări adiacente (hrănirea iepurilor) https://codeforces.com/problemset/problem/358/D

Optimizarea stării
LC935 Reducerea numărului de stări https://leetcode.cn/problems/knight-dialer/
Ingenios! https://atcoder.jp/contests/abc243/tasks/abc243_g

Afișarea soluției
LC1092 https://leetcode.cn/problems/shortest-common-supersequence/
- Soluție: https://leetcode.cn/problems/shortest-common-supersequence/solution/cong-di-gui-dao-di-tui-jiao-ni-yi-bu-bu-auy8z/
LC2212 https://leetcode.cn/problems/maximum-points-in-an-archery-competition/
https://codeforces.com/problemset/problem/1342/F 3000

DP pe domeniul de valori
Întâlnit frecvent în probleme legate de subsecvențe crescătoare
LC3041 https://leetcode.cn/problems/maximize-consecutive-elements-in-an-array-after-modification/
https://codeforces.com/problemset/problem/1582/F1

Metoda incrementală
Vezi common.go

Transformare de gândire
Cine este obiectul DP LC1434 https://leetcode.cn/problems/number-of-ways-to-wear-different-hats-to-each-other/
Problema aruncării ouălor LC887 https://leetcode.cn/problems/super-egg-drop/ https://www.bilibili.com/video/BV1KE41137PK
LC920* https://leetcode.cn/problems/number-of-music-playlists/ Notă: soluția oficială oferă o abordare cu funcții generatoare
Optimizare de stări https://codeforces.com/problemset/problem/838/E
Transformarea problemelor de "sortare" https://codeforces.com/problemset/problem/1223/D
https://codeforces.com/problemset/problem/1542/D
https://codeforces.com/problemset/problem/520/E
https://codeforces.com/problemset/problem/883/I
Numărarea căilor + sokoban https://codeforces.com/problemset/problem/1225/E
Găsirea elementului cheie + DP cu mașină de stări https://codeforces.com/problemset/problem/623/B
https://codeforces.com/problemset/problem/1624/E

Greedy + DP
https://leetcode.cn/problems/minimum-time-to-make-array-sum-at-most-x/
https://codeforces.com/problemset/problem/1799/F 2700

NOTĂ: Lipsa post-efectului înseamnă că decizia curentă depinde doar de rezultatele trecute, nu de deciziile trecute
NOTĂ: Dacă tranziția de stări nu formează un DAG, încearcă construirea grafului + BFS, vezi:
	https://ac.nowcoder.com/acm/contest/6218/B
	https://codeforces.com/problemset/problem/283/B Folosește colorarea 012
    https://codeforces.com/problemset/problem/1272/F
    - Alternativ, în procesul de memoizare, setează valoarea memo în avans pentru a evita ciclul infinit https://codeforces.com/problemset/submission/1272/208121980
NOTĂ: Afișare soluție prin recursie înlănțuită https://leetcode.cn/problems/shortest-common-supersequence/solutions/2194615/cong-di-gui-dao-di-tui-jiao-ni-yi-bu-bu-auy8z/
NOTĂ: Dacă folosești array rulant, atenție la inițializare când reutilizezi
NOTĂ: (DP pe interval) Când calculul direct este dificil, încearcă calculul invers
SFAT: Dacă tranziția este suma mai multor termeni adiacenți, consideră valoarea f(p) - f(p-1), folosește fereastră glisantă pentru a menține suma pe interval și astfel optimiza tranziția
      Exemplu LC837 https://leetcode.cn/problems/new-21-game/
Afișare cale prin recursie: https://codeforces.com/problemset/problem/2/B
Necesită stări suplimentare https://codeforces.com/problemset/problem/682/D

todo Non-trivial DP Tricks and Techniques https://codeforces.com/blog/entry/47764

DP alternant
https://codeforces.com/problemset/problem/1479/B2
Abordarea 2 https://www.luogu.com.cn/blog/wsyhb/post-ti-xie-cf1479b2-painting-the-array-ii

DP de numărare
Vezi și "Câteva probleme de combinatorică" în math_comb.go
https://atcoder.jp/contests/abc248/tasks/abc248_c DP de numărare pentru începători
LC1079 https://leetcode.cn/problems/letter-tile-possibilities/ DP de numărare pentru începători
- Tehnică similară LC1681 https://leetcode.cn/problems/minimum-incompatibility/discussion/comments/2051770
https://codeforces.com/problemset/problem/414/B 1400 Metoda forward DP
https://codeforces.com/problemset/problem/1794/D 1900
https://codeforces.com/problemset/problem/1767/C 2100 DP de numărare cu constrângeri
https://codeforces.com/problemset/problem/2060/F 2200
https://codeforces.com/problemset/problem/626/F 2400 Transformare
https://codeforces.com/problemset/problem/382/E 2600
https://codeforces.com/problemset/problem/1237/F 2600
https://codeforces.com/problemset/problem/1580/B 2600
https://codeforces.com/problemset/problem/995/F 2700 Poate fi și cu interpolare Lagrange
https://www.luogu.com.cn/problem/P5664 Proiectare de stări
todo https://atcoder.jp/contests/abc234/tasks/abc234_f

Combinații multiple
- Vezi "Rucsac cu multiplicități - numărul de soluții - optimizare cu sume de prefix modulo"

Permutări multiple
- f[i][j] reprezintă numărul de permutări de lungime j formate din primele i categorii de numere
- f[i][j] = ∑f[i-1][k]*C(j,k), 0<=k<=min(j,cnt[i])
- Limita f[0][0] = 1

DP optimizat cu greedy
https://codeforces.com/problemset/problem/864/E

DP optimizat cu doi pointeri
https://codeforces.com/problemset/problem/883/I
https://training.olinfo.it/#/task/preoii_yutaka/statement

Explicațiile mele video:
https://www.bilibili.com/video/BV1Xj411K7oF De la memoizare la recursie
https://www.bilibili.com/video/BV16Y411v7Y6 Problema rucsacului
https://www.bilibili.com/video/BV1TM4y1o7ug LCS
https://www.bilibili.com/video/BV1ub411Q7sB LIS
https://www.bilibili.com/video/BV1ho4y1W7QK DP cu mașină de stări
https://www.bilibili.com/video/BV1Gs4y1E7EU DP pe intervale
https://www.bilibili.com/video/BV17o4y187h1 DP pe arbori
https://www.bilibili.com/video/BV1vu4y1f7dn DP pe arbori
https://www.bilibili.com/video/BV1oF411U7qL DP pe arbori

https://www.bilibili.com/video/BV1gf4y1i78H Șabloane pentru Programare Dinamică by wisdompeak
https://www.bilibili.com/video/av70148899 Introducere DP, Rucsac 0-1, Rucsac nelimitat, Rucsac cu multiplicități
https://www.bilibili.com/video/av77393700 LCS LIS
https://www.bilibili.com/video/av83939419 DP pe intervale
https://www.bilibili.com/video/av93356551 DP cu mască de biți
https://www.bilibili.com/video/av98090640 DP pe arbori
https://www.bilibili.com/video/av85636122 Programare Dinamică · Zero - Introducere
https://www.bilibili.com/video/av86983419 Programare Dinamică · Unu - Tip secvență
https://www.bilibili.com/video/av89052674 Programare Dinamică · Doi - Coordonate, secvențe duble, partiționare & mască de biți

Set de probleme/Rezumat:
Recomand setul clasic de DP de pe AtCoder https://atcoder.jp/contests/dp
    Soluții https://www.cnblogs.com/shanxieng/p/10232228.html
        https://codeforces.com/blog/entry/92170
        https://www.hamayanhamayan.com/entry/2019/01/12/163853
    Discuții https://codeforces.com/blog/entry/64250
Exerciții din "Provocarea Programării Competitive" (toate de pe POJ)
Secțiunea 2.3
3176 https://www.luogu.com.cn/problem/P1216 Triunghiul numeric
2229 https://www.luogu.com.cn/problem/P6065 Numărul de moduri de a descompune n în suma de puteri ale lui 2 https://oeis.org/A018819
2385 https://www.luogu.com.cn/problem/P2690 f[i minute][j mișcări] = max(f[i-1][j], f[i-1][j-1]) + dacă un măr cade în minutul curent la poziția după j mișcări   Răspunsul final este max{f[n-1]}
3616 https://www.luogu.com.cn/problem/P2889 Cel mai lung drum în DAG
3280 https://www.luogu.com.cn/problem/P2890 Adăugare, ștergere cu min, rulare DP pe interval
1742 http://acm.hdu.edu.cn/showproblem.php?pid=2844 Rucsac cu multiplicități
3046 http://poj.org/problem?id=3046 todo
3181 https://www.luogu.com.cn/problem/P6205 Rucsac nelimitat
1065 http://acm.hdu.edu.cn/showproblem.php?pid=1051 n runde de LIS
1631 http://acm.hdu.edu.cn/showproblem.php?pid=1950 Transformat în LIS
3666 https://www.luogu.com.cn/problem/P2893
     https://codeforces.com/problemset/problem/13/C
     https://codeforces.com/problemset/problem/713/C
     https://www.luogu.com.cn/problem/P4597 加强版
2392 https://www.luogu.com.cn/problem/P6771 Rucsac cu multiplicități, sortare după limita de înălțime. Înălțimea este atât valoare cât și volum
2184 https://www.luogu.com.cn/problem/P2340 Tratează IQ ca volum, EQ ca valoare, atenție la deplasarea numerelor negative și scrierea tranziției pentru negative
todo Secțiunea 3.4
2686 https://www.luogu.com.cn/problem/SP1700
1769 https://www.luogu.com.cn/problem/SP90 https://www.luogu.com.cn/problem/UVA1322
2441
3254 https://www.luogu.com.cn/problem/P1879
2836
1795 https://www.luogu.com.cn/problem/SP1776
3411 https://www.luogu.com.cn/problem/SP3953
3420
3735
3171 https://www.luogu.com.cn/problem/P4644 Vezi graph.dijkstraShortestPath
Soluții secțiunea DP de pe CSES https://codeforces.com/blog/entry/70018
Probleme DP pe LeetCode
    Clasificare și rezumat https://zhuanlan.zhihu.com/p/126546914
    https://leetcode.com/discuss/general-discussion/458695/dynamic-programming-patterns
    https://github.com/CyC2018/CS-Notes/blob/master/notes/Leetcode%20%E9%A2%98%E8%A7%A3%20-%20%E5%8A%A8%E6%80%81%E8%A7%84%E5%88%92.md
    https://leetcode.com/problems/best-time-to-buy-and-sell-stock-with-transaction-fee/discuss/108870/Most-consistent-ways-of-dealing-with-the-series-of-stock-problems
    https://leetcode.cn/problems/best-time-to-buy-and-sell-stock-iv/solution/yi-ge-tong-yong-fang-fa-tuan-mie-6-dao-gu-piao-w-5/
    https://leetcode.cn/tag/dynamic-programming/
Manual complet pentru Olimpiada de Informatică Partea 2 Algoritmi de bază --> Capitolul 9 Programare Dinamică http://ybt.ssoier.cn:8088/index.php
Analiză de specialitate pentru competiții algoritmice (11): Prezentare generală DP și probleme comune de interviu DP https://blog.csdn.net/weixin_43914593/article/details/105444090
todo Recomandări probleme https://www.luogu.com.cn/blog/wyy2020/dp-qian-tan
  https://www.cnblogs.com/flashhu/p/9480669.html

Alte resurse:
https://github.com/hzwer/shareOI/tree/master/%E5%8A%A8%E6%80%81%E8%A7%84%E5%88%92
https://oi-wiki.org/dp/
https://cp-algorithms.com/dynamic_programming/divide-and-conquer-dp.html
https://wenku.baidu.com/view/7c9de809581b6bd97f19ea72.html Colecție de algoritmi: "Analiză superficială a optimizării algoritmilor de Programare Dinamică din problema 'Oul de Vultur'"
*/
func _(abs func(int) int) {
	// Dacă se folosește memoizare cu array (multidimensional)
	// Truc: la salvare adaugă +1 (sau +1e18) la rezultatul calculului, iar la extragere scade -1 (sau -1e18)
	// Astfel *p != -1 poate fi schimbat cu *p > 0, evitând bucle multiple pentru inițializarea array-ului memo

	// Din cauza intervalului de date, se folosește memoizare cu map         dpMap
	// LC1553 https://leetcode.cn/problems/minimum-number-of-days-to-eat-n-oranges/
	// LC2998 https://leetcode.cn/problems/minimum-number-of-operations-to-make-x-and-y-equal/
	// LC638 https://leetcode.cn/problems/shopping-offers/
	// https://codeforces.com/problemset/problem/510/D
	// https://codeforces.com/problemset/problem/1746/D
	// Cum să estimezi complexitatea de timp https://atcoder.jp/contests/abc275/tasks/abc275_d
	mapDP := func(n int) (ans int) {
		{
			// Unidimensional (multidimensional mai jos)
			memo := map[int]int{}
			var f func(int) int
			f = func(x int) (res int) {
				//if x == 0 {
				//	return
				//}
				if v, ok := memo[x]; ok {
					return v
				}
				defer func() { memo[x] = res }()

				return
			}
			ans = f(n)
		}

		{
			// Multidimensional
			type pair struct{ x, y int }
			memo := map[pair]int{}
			var f func(int, int) int
			f = func(x, y int) (res int) {
				//if x == n {
				//  return
				//}
				p := pair{x, y}
				if v, ok := memo[p]; ok {
					return v
				}
				defer func() { memo[p] = res }()

				return
			}
			ans = f(0, 0)
		}

		return
	}

	// Suma maximă pe subsecvență / Suma maximă pe subarray
	// Există trei abordări
	// 1. Algoritmul Kadane: Definește starea f[i] ca suma maximă pe subsecvență care se termină la a[i], atunci ecuația de tranziție este f[i]=max(f[i−1],0)+a[i], iar răspunsul este max(f)
	// 2. Sumă de prefix: În timp ce parcurgi a, menține valoarea minimă a sumei de prefix, astfel când ajungi la a[i], suma maximă pe subsecvență curentă este sum[i]-min(sum[j]), j<i
	//    - Soluția mea: https://leetcode.cn/problems/maximum-subarray/solution/qian-zhui-he-zuo-fa-ben-zhi-shi-mai-mai-abu71/
	// 3. Divide et impera: De obicei folosit pentru probleme cu modificări, necesită arbore de intervale https://www.luogu.com.cn/problem/P4513 https://codeforces.com/contest/1843/problem/F2
	//
	// LC53 https://leetcode.cn/problems/maximum-subarray/
	// https://www.luogu.com.cn/problem/P1115
	// LC2606 https://leetcode.cn/problems/find-the-substring-with-maximum-cost/
	//
	// Versiune bidimensională
	// https://leetcode.cn/problems/max-submatrix-lcci/
	// https://www.luogu.com.cn/problem/P1719
	//
	// "Introducere în Algoritmi" Exercițiul 4.1-5
	// [Rezumat tip problemă] Despre suma maximă pe subsecvență și variațiile sale https://www.luogu.com.cn/blog/wey-yzyl/zui-tai-zi-duan-hu-ji-ji-bian-shi-di-qi-shi
	// Sumă maximă pe subsecvență cu limită superioară a lungimii: Vezi coadă monotonă, problema https://ac.nowcoder.com/acm/contest/1006/D
	// Sumă maximă pe subsecvență cu limită inferioară a lungimii: Convertește la diferența sumelor de prefix sum[i]-sum[j], i-j>=K, menține mn=min(mn,sum[j]), în același timp actualizează valoarea maximă a sum[i]-mn (Vezi și programarea 0-1 fracționară în sort.go)
	// - https://www.luogu.com.cn/problem/P1404
	// O problemă care testează ambele constrângeri de mai sus https://codeforces.com/problemset/problem/1796/D
	// - Metodă O(n) https://codeforces.com/contest/1796/submission/263191415
	// Sumă maximă pe subsecvență cu limită superioară a sumei: Convertește la diferența sumelor de prefix sum[i]-sum[j]<=K, căutare binară a sum[j] pe arbore echilibrat
	// - LC363 https://leetcode.cn/problems/max-sum-of-rectangle-no-larger-than-k/
	// Suma maximă pe două subsecvențe: Calculează suma maximă pe subsecvență ca prefix și suffix pentru fiecare poziție https://www.luogu.com.cn/problem/P2642
	// - Problemă echivalentă: Suma maximă pe subsecvență când se permite inversarea unui subinterval
	// Suma maximă pe trei subsecvențe LC689 https://leetcode.cn/problems/maximum-sum-of-3-non-overlapping-subarrays/ *lungime fixă k
	// Suma maximă pe subsecvență după ștergerea a cel mult un element LC1186 https://leetcode.cn/problems/maximum-subarray-sum-with-one-deletion/
	// - Se poate și descompunere prefix-suffix
	// Suma maximă pe m subsecvențe http://acm.hdu.edu.cn/showproblem.php?pid=1024
	// Suma maximă pe subsecvență circulară: Convertește la max(suma maximă pe subsecvență, suma totală minus suma minimă pe subsecvență) LC918 https://leetcode.cn/problems/maximum-sum-circular-subarray/
	// Suma maximă pe două subsecvențe circulare: Abordare similară, atenție că după negare trebuie să trimiți a[1:n-1] https://www.luogu.com.cn/problem/P1121 https://ac.nowcoder.com/acm/contest/7738/B
	// Suma maximă pe subsecvență cu îndepărtarea unui element maxim (domeniu de valori mic) https://codeforces.com/contest/1359/problem/D
	// Variații:
	// LC2321 https://leetcode.cn/problems/maximum-score-of-spliced-array/
	// LC1749 https://leetcode.cn/problems/maximum-absolute-sum-of-any-subarray/
	// - Altă abordare: calculează diferența dintre valoarea maximă și minimă a sumei de prefix
	// LC1191 Repetare de k ori https://leetcode.cn/problems/k-concatenation-maximum-sum/
	// https://codeforces.com/problemset/problem/1285/B 1300
	// https://codeforces.com/problemset/problem/2114/E 1400 Suma maximă alternantă pe subsecvență în arbore
	// https://codeforces.com/problemset/problem/2107/C 1500 Construcție
	// https://codeforces.com/problemset/problem/788/A 1600
	// https://codeforces.com/problemset/problem/1373/D 1600
	// https://codeforces.com/problemset/problem/2043/C 1600 Teorema valorilor intermediare
	// https://codeforces.com/problemset/problem/33/C 1800
	// https://codeforces.com/problemset/problem/1845/D 1800 Esența este îndepărtarea unui subsegment minim
	// https://codeforces.com/problemset/problem/1155/D 1900
	// https://codeforces.com/problemset/problem/1197/D 1900 Abordare https://docs.qq.com/sheet/DWGFoRGVZRmxNaXFz caută link-ul acestei probleme
	// https://codeforces.com/problemset/problem/1082/E 2000 Necesită tehnici de transformare
	// https://atcoder.jp/contests/arc137/tasks/arc137_b
	// https://codeforces.com/problemset/problem/75/D 2000 Fuzionarea mai multor array-uri mici
	// - Abordarea acestei probleme necesită a doua metodă menționată mai sus
	// https://codeforces.com/problemset/problem/1370/E 2100 Transformare
	// https://codeforces.com/problemset/problem/1843/F2 2300 Caz pe arbore
	// Cazul bidimensional (suma maximă pe submatrice) poate enumera marginile superioare și inferioare, convertind la unidimensional   O(n^3)
	maxSubarraySum := func(a []int) int {
		if len(a) == 0 { // Returnează conform enunțului
			return 0
		}
		maxS, sum := math.MinInt, 0
		for _, v := range a {
			sum = max(sum, 0) + v
			maxS = max(maxS, sum)
		}
		if maxS < 0 { // Returnează conform enunțului
			//return 0
		}
		return maxS
	}

	// Pe lângă returnarea sumei maxime pe subsecvență, returnează și subsecvența corespunzătoare [l,r]
	// https://codeforces.com/contest/1692/problem/H
	maxSubarraySumWithRange := func(a []int) (maxS, l, r int) {
		if len(a) == 0 { // Returnează conform enunțului
			return 0, -1, -1
		}
		maxS = a[0] // Notă: l și r sunt implicit 0, adică a[:1]
		for i, sum, st := 1, a[0], 0; i < len(a); i++ {
			if sum < 0 {
				sum, st = 0, i // Reinițializare
			}
			sum += a[i]
			if sum > maxS {
				maxS, l, r = sum, st, i
			}
		}
		if maxS < 0 { // Returnează conform enunțului
			//return 0, -1, -1
		}
		return
	}

	// Varianta cu menținerea valorii minime a sumei de prefix
	// https://codeforces.com/contest/1692/problem/H
	maxSubarraySumWithRange = func(a []int) (maxS, l, r int) {
		if len(a) == 0 { // Returnează conform enunțului
			return 0, -1, -1
		}
		maxS = a[0] // Notă: l și r sunt implicit 0, adică a[:1]
		sum, minS, minI := 0, 0, -1
		for i, v := range a {
			sum += v
			if sum-minS > maxS {
				maxS, l, r = sum-minS, minI+1, i
			}
			if sum < minS {
				minS, minI = sum, i
			}
		}
		if maxS < 0 { // Returnează conform enunțului
			//return 0, -1, -1
		}
		return
	}

	// Suma maximă pe două subsecvențe (cele două subsecvențe trebuie să fie separate de cel puțin gap elemente)
	maxTwoSubarraySum := func(a []int, gap int) int {
		// Atenție la limita inferioară
		n := len(a)
		suf := make([]int, n)
		suf[n-1] = a[n-1]
		curSum := a[n-1]
		for i := n - 2; i >= 0; i-- {
			v := a[i]
			curSum = max(curSum+v, v)
			suf[i] = max(suf[i+1], curSum)
		}
		curSum, pre := a[0], a[0]
		ans := pre + suf[1+gap]
		for i := 1; i < n-1-gap; i++ {
			v := a[i]
			curSum = max(curSum+v, v)
			pre = max(pre, curSum)
			ans = max(ans, pre+suf[i+1+gap])
		}
		return ans
	}

	// Suma alternantă maximă pe subsecvență (cumpărare-vânzare acțiuni)
	// Există două abordări:
	// 1. Programare dinamică, vezi soluția mea https://leetcode.cn/problems/maximum-alternating-subsequence-sum/solution/dong-tai-gui-hua-by-endlesscheng-d92a/
	// 2. Greedy, deoarece prima valoare trebuie să fie pozitivă, adaugă 0 la început și devine problema de cumpărare-vânzare acțiuni, doar atenție la vârfuri și văi, adică ∑max(0,a[i+1]-a[i])
	// LC1911 https://leetcode.cn/problems/maximum-alternating-subsequence-sum/
	// Variație LC1526 https://leetcode.cn/problems/minimum-number-of-increments-on-subarrays-to-form-a-target-array/
	// LC122 https://leetcode.cn/problems/best-time-to-buy-and-sell-stock-ii/
	// Extensie: Răspuns O(1) pentru suma alternantă maximă după schimbarea a două elemente https://codeforces.com/problemset/problem/1420/C2
	maxAlternatingSumDP := func(a []int) int {
		f := [2]int{0, -1e9}
		for _, v := range a {
			f = [2]int{max(f[0], f[1]-v), max(f[1], f[0]+v)}
		}
		return f[1]
	}

	maxAlternatingSumGreedy := func(a []int) (ans int) {
		a = append([]int{0}, a...)
		for i := 1; i < len(a); i++ {
			ans += max(0, a[i]-a[i-1])
		}
		return
	}

	// Numărul minim de modificări pentru a transforma secvența în nedescrescătoare sau necrescătoare, o modificare poate fi +1 sau -1 la un număr (eroare L1)
	// https://writings.sh/post/slope-trick-mono-sequence
	//
	// Notă: Dacă este pătratul diferenței (eroare L2), atunci este regresie izotonă / regresie monotonă
	// https://en.wikipedia.org/wiki/Isotonic_regression
	// Algoritm PAVA O(n) https://zhuanlan.zhihu.com/p/30747186
	//
	// Explicație a acestui algoritm bazat pe heap prin exemplu: 1 5 10 4 2 2 2 2
	// Presupunând că menținem o secvență nedescrescătoare, primele trei numere se inserează direct, fără modificări
	// La inserarea lui 4, se poate modifica în 1 5 5 5, sau 1 5 6 6, sau... 1 5 10 10, toate necesitând 6 modificări
	// Dar putem trata secvența modificată ca 1 5 4 4, deși nu este nedescrescătoare, numărul de modificări rămâne 6
	// Apoi inserăm 2, bazat pe 1 5 5 5, secvența modificată devine 1 5 5 5 5, total 9 modificări
	// Dar putem trata secvența modificată ca 1 2 4 4 2, total 9 modificări
	// Apoi inserăm 2, dacă bazat pe 1 5 5 5 5 devine 1 5 5 5 5 5, obținem incorect 12 modificări
	// Dar de fapt există modificarea optimă 1 4 4 4 4 4, total 11 modificări
	// Similar, tratăm această secvență ca 1 2 2 4 2 2, total 11 modificări
	// ...
	// LC2263 https://leetcode.cn/problems/make-array-non-decreasing-or-non-increasing/
	// https://codeforces.com/problemset/problem/13/C 2200
	// https://codeforces.com/problemset/problem/713/C 2300 Strict crescător https://codeforces.com/blog/entry/47094?#comment-315161
	//     Această problemă face operația a[i]-=i (i de la 1), transformând strict crescător în nedescrescător, astfel putând aplica acest algoritm
	//     Principiul acestei tehnici: pentru întregi, cazul minim crescător este y=x+C, scăzând această funcție, obținem cazul minim nedescrescător y=C
	// https://codeforces.com/problemset/problem/1852/C 2400
	// https://codeforces.com/problemset/problem/1787/H 3300
	// https://www.luogu.com.cn/problem/P4597
	// https://www.luogu.com.cn/problem/P2893
	// http://poj.org/problem?id=3666
	slopeTrick := func(a []int) int {
		h := hp{} // Max-heap
		ans := 0
		for _, v := range a {
			h.push(v)
			if d := h.IntSlice[0] - v; d > 0 {
				ans += d
				h.IntSlice[0] = v
				heap.Fix(&h, 0)
			}
		}
		return ans
	}

	// Returnează o matrice f, unde f[i+1][j+1] reprezintă aria minimă a dreptunghiului care conține toate 1-urile din [subrectangulul cu colțul stânga-sus (0,0) și colțul dreapta-jos (i,j)]
	// https://leetcode.cn/problems/find-the-minimum-area-to-cover-all-ones-ii/
	// Probleme similare [împărțire în trei părți]:
	// https://www.luogu.com.cn/problem/P3625
	// - https://atcoder.jp/contests/abc347/tasks/abc347_f
	// https://atcoder.jp/contests/abc062/tasks/arc074_a
	minimumArea := func(a [][]int) [][]int {
		n, m := len(a), len(a[0])
		// f[i+1][j+1] reprezintă aria minimă a dreptunghiului care conține toate 1-urile din [subrectangulul cu colțul stânga-sus (0,0) și colțul dreapta-jos (i,j)]
		f := make([][]int, n+1)
		for i := range f {
			f[i] = make([]int, m+1)
		}
		type data struct{ top, left, right int }
		border := make([]data, m)
		for j := range border {
			border[j].top = -1 // Niciunul
		}

		for i, row := range a {
			left, right := -1, 0
			for j, x := range row {
				if x > 0 {
					if left < 0 {
						left = j
					}
					right = j
				}
				preB := border[j]
				if left < 0 { // Acest rând este momentan doar 0
					f[i+1][j+1] = f[i][j+1] // Egal cu rezultatul de deasupra
				} else if preB.top < 0 { // Acest rând are 1, deasupra sunt doar 0
					f[i+1][j+1] = right - left + 1
					border[j] = data{i, left, right}
				} else { // Acest rând are 1, deasupra sunt și 1
					l, r := min(preB.left, left), max(preB.right, right)
					f[i+1][j+1] = (r - l + 1) * (i - preB.top + 1)
					border[j] = data{preB.top, l, r}
				}
			}
		}
		return f
	}

	// Cea mai lungă subsecvență comună (LCS)
	// Explicație video: https://www.bilibili.com/video/BV1TM4y1o7ug/
	// Abordare mai rapidă (operații pe biți) vezi SPOJ LCS0 https://www.luogu.com.cn/problem/SP12076
	//
	// Problemă șablon LC1143 https://leetcode.cn/problems/longest-common-subsequence/
	// - Afișare soluție concretă https://atcoder.jp/contests/dp/tasks/dp_f
	// Distanță de editare LC72 https://leetcode.cn/problems/edit-distance/
	// - Încălzire LC161 https://leetcode.cn/problems/one-edit-distance/
	// - Afișare soluție concretă https://codeforces.com/problemset/problem/56/D 2100
	// - Avansat: Distanță de editare + se pot schimba litere adiacente https://codeforces.com/problemset/problem/67/C 2600
	// LC1092 Cea mai scurtă supersecvență comună (SCS) https://leetcode.cn/problems/shortest-common-supersequence/ 1977
	// LC1713 https://leetcode.cn/problems/minimum-operations-to-make-a-subsequence/ 2351 Dacă una din secvențe nu are elemente duplicate, se poate converti în LIS
	// - https://www.luogu.com.cn/problem/P1439
	// https://codeforces.com/problemset/problem/163/A 1700 Unul modificat în subșir
	// https://codeforces.com/problemset/problem/1446/B 1800
	// https://codeforces.com/problemset/problem/463/D 1900 LCS a mai multor permutări
	// - https://www.luogu.com.cn/problem/P2364 LCS a trei șiruri + afișare soluție
	// https://codeforces.com/problemset/problem/1114/D 1900 Transformare [ingenioasă]
	// https://codeforces.com/problemset/problem/346/B 2000 Combinat cu KMP
	// - follow up: cerință ca un anumit subșir sub să fie neapărat în LCS
	// https://codeforces.com/problemset/problem/1701/E 2500 DP cu mașină de stări / Descompunere prefix-suffix
	// https://codeforces.com/problemset/problem/1584/F 2600 Multiple șiruri + fiecare literă apare cel mult de două ori
	// - f[c][mask], unde mask înregistrează pozițiile de apariție ale literei c în fiecare șir, 0 pentru cel stâng, 1 pentru cel drept
	// https://codeforces.com/problemset/problem/1366/G 2700 Combinat cu potrivire paranteze, descoperă proprietăți
	// https://codeforces.com/problemset/problem/1789/F 2700 Discuție pe cazuri, multiple șiruri
	// https://atcoder.jp/contests/abc185/tasks/abc185_e Cu ponderi
	// https://atcoder.jp/contests/abc130/tasks/abc130_e Numărul de subsecvențe identice
	// https://atcoder.jp/contests/abc391/tasks/abc391_g DDP / DP al DP-ului
	// - https://www.luogu.com.cn/problem/P10614
	// - https://www.luogu.com.cn/problem/P4590
	// 2020 Multi-universitar runda 2 https://acm.hdu.edu.cn/showproblem.php?pid=6774
	lcs := func(s, t []byte) int {
		// f[i][j] = LCS(s[:i], t[:j])
		n, m := len(s), len(t)
		f := make([][]int, n+1)
		for i := range f {
			f[i] = make([]int, m+1)
		}
		for i, v := range s {
			for j, w := range t {
				if v == w {
					f[i+1][j+1] = f[i][j] + 1
				} else {
					f[i+1][j+1] = max(f[i][j+1], f[i+1][j])
				}
			}
		}

		// Afișare soluție concretă
		lcs := make([]byte, 0, f[n][m])
		for i, j := n-1, m-1; i >= 0 && j >= 0; {
			if s[i] == t[j] {
				lcs = append(lcs, s[i])
				i--
				j--
			} else if f[i+1][j+1] == f[i][j+1] {
				i--
			} else {
				j--
			}
		}
		slices.Reverse(lcs)

		return f[n][m] // string(lcs)
	}

	// Numărul de LCS-uri
	// https://www.luogu.com.cn/problem/P2516
	lcsCount := func(s, t []byte) int {
		const mod = 1_000_000_007
		n, m := len(s), len(t)
		lcs := make([][]int, n+1)
		count := make([][]int, n+1)
		for i := 0; i <= n; i++ {
			lcs[i] = make([]int, m+1)
			count[i] = make([]int, m+1)
		}
		for i := 0; i <= n; i++ {
			count[i][0] = 1
		}
		for j := 0; j <= m; j++ {
			count[0][j] = 1
		}
		for i := 1; i <= n; i++ {
			for j := 1; j <= m; j++ {
				if s[i-1] == t[j-1] {
					lcs[i][j] = lcs[i-1][j-1] + 1
					count[i][j] = count[i-1][j-1] // Continuă numărul de subsecvențe anterioare
				} else {
					lcs[i][j] = max(lcs[i-1][j], lcs[i][j-1])
				}
				if lcs[i][j] == lcs[i-1][j] {
					count[i][j] += count[i-1][j] // Adaugă numărul de subsecvențe fără considerarea s2[j-1]
				}
				if lcs[i][j] == lcs[i][j-1] {
					count[i][j] += count[i][j-1] // Adaugă numărul de subsecvențe fără considerarea s1[i-1]
				}
				if s[i-1] != t[j-1] && lcs[i][j] == lcs[i-1][j-1] {
					count[i][j] -= count[i-1][j-1] // Evită numărarea subsecvențelor duplicate
				}
				count[i][j] %= mod
			}
		}
		return (count[n][m] + mod) % mod
	}

	// Cea mai lungă subsecvență palindromică (LPS)
	// Vezi mai jos "DP pe intervale"

	// Cea mai lungă subsecvență crescătoare (LIS)
	// Explicație video: https://www.bilibili.com/video/BV1ub411Q7sB/
	// Această scriere se potrivește pentru probleme de variație cu definiții mai complexe
	// O(n^2) - Definește f[i] ca lungimea LIS care se termină în a[i]
	//          Poți imagina această problemă ca un "joc de sărituri", alege o poziție inițială și sari la dreapta, de fiecare dată poți sări doar la o poziție mai mare decât cea curentă, întreabă de câte ori poți sări maximum (răspunsul final plus unu)
	//          Astfel este mai ușor de văzut ordinea tranziției, apoi devine o problemă de căutare a celui mai lung drum într-un DAG
	// https://codeforces.com/problemset/problem/1350/B 1400
	// https://codeforces.com/problemset/problem/2167/G 1600
	// https://codeforces.com/problemset/problem/1562/E 2500
	//[24 de probleme de flux în rețea] Câte subsecvențe disjuncte de lungime len(LIS) pot fi extrase https://loj.ac/p/6005 https://www.luogu.com.cn/problem/P2766
	// http://acm.hdu.edu.cn/showproblem.php?pid=1950
	lisSlow := func(a []int) int {
		n := len(a)
		f := make([]int, n)
		for i, v := range a {
			f[i] = 1
			for j, w := range a[:i] {
				if w < v { // Schimbă în <= pentru nedescrescător
					f[i] = max(f[i], f[j]+1)
				}
			}
		}
		return slices.Max(f)
	}

	// Cea mai lungă subsecvență crescătoare (LIS)   Cea mai lungă subsecvență crescătoare
	// Explicație video: https://www.bilibili.com/video/BV1ub411Q7sB/
	// Metoda unu: Căutare binară
	// O(nlogn) - Definește g[i] ca valoarea minimă a ultimului element dintr-o subsecvență crescătoare de lungime i+1 (truc: schimbă starea cu valoarea stării din definiția O(n^2))
	// Pentru descrescător, consideră negarea numerelor
	// https://oi-wiki.org/dp/basic/#_12
	// Numărul minim de partiții / Teorema lui Dilworth https://en.wikipedia.org/wiki/Dilworth%27s_theorem
	//    Numărul minim de partiții în antilanțuri ale unei mulțimi parțial ordonate este egal cu lungimea celui mai lung lanț
	// Valoarea așteptată a lungimii LIS pentru permutări aleatorii https://www.zhihu.com/question/266958886
	// Despre interogări LIS pe intervale https://codeforces.com/blog/entry/111625 https://codeforces.com/blog/entry/111807 https://arxiv.org/pdf/0707.3619
	// - Generalizare la căi în arbori
	// Afișare unui LIS https://writings.sh/post/longest-increasing-subsequence-revisited#%E8%BE%93%E5%87%BA%E4%B8%80%E4%B8%AA%E6%9C%80%E9%95%BF%E9%80%92%E5%A2%9E%E5%AD%90%E5%BA%8F%E5%88%97
	// - Abordare mai simplă folosind arbore de intervale
	//
	// Problemă șablon LC300 https://leetcode.cn/problems/longest-increasing-subsequence/
	// https://www.luogu.com.cn/problem/P1091 Formația corului
	// https://www.luogu.com.cn/problem/P1020 Numărul minim de partiții (interceptarea rachetelor)
	// - https://atcoder.jp/contests/abc134/tasks/abc134_e
	// - LC3231 https://leetcode.cn/problems/minimum-number-of-increasing-subsequence-to-be-removed/
	// https://www.luogu.com.cn/problem/P1439 Truc: dacă una din secvențe nu are elemente duplicate, LCS se poate converti în LIS
	// - LC1713 https://leetcode.cn/problems/minimum-operations-to-make-a-subsequence/
	// https://codeforces.com/problemset/problem/269/B 1700 Modelare
	// - https://atcoder.jp/contests/arc126/tasks/arc126_b
	// https://codeforces.com/problemset/problem/4/D 1700 LIS bidimensional + afișare soluție
	// https://codeforces.com/problemset/problem/1893/B 1700 Minimizează LIS după inserare
	// https://codeforces.com/problemset/problem/1582/F1 1800
	// https://codeforces.com/problemset/problem/67/D 1900 Transformare clasică (problema intersecțiilor maxime)
	// https://codeforces.com/problemset/problem/582/B 1900 LIS pentru array repetat
	// - todo https://codeforces.com/problemset/problem/261/D 2600
	//        https://codeforces.com/contest/261/submission/31860735
	// https://codeforces.com/problemset/problem/1296/E2 2000 Convertit în număr minim de partiții + afișare soluție de partiționare
	// Pe baza LIS unidimensional, a[i] poate alege din mai multe numere, întreabă cât de lung poate fi LIS
	// - Abordare: Sortează opțiunile fiecărui a[i] de la mare la mic, apoi concatenează într-o secvență, calculează LIS (cheie: sortarea de la mare la mic evită alegerea mai multor elemente din aceeași opțiune)
	// - Problemă: https://ac.nowcoder.com/acm/contest/68572/K
	// - Schimbat în a[i] alege dintr-un interval https://codeforces.com/problemset/problem/2121/H 2300 Substitut
	// - https://codeforces.com/gym/105158 C
	// https://codeforces.com/problemset/problem/960/F 2100 LIS pentru căi în graf
	// https://codeforces.com/problemset/problem/486/E 2200 Clasifică toate a[i] în trei categorii: nu în niciun LIS / în cel puțin un LIS / în toate LIS-urile
	// - Demonstrație detaliată https://www.luogu.com.cn/article/m4267u8v
	// - (Versiune slăbită) În cel puțin un LIS https://atcoder.jp/contests/abc354/tasks/abc354_f
	// - Ștergere elemente + Dilworth https://ac.nowcoder.com/acm/contest/3782/C
	// - Multiple interogări, calculează LIS după modificare punct https://codeforces.com/problemset/problem/650/D 2600
	// https://codeforces.com/problemset/problem/1468/A 2200 LaIS combinat cu stivă monotonă
	// https://codeforces.com/problemset/problem/1826/E 2400 Optimizare cu bitset
	// https://codeforces.com/problemset/problem/946/G 2500
	// - https://atcoder.jp/contests/abc360/tasks/abc360_g Problemă similară: LIS maxim după modificarea unui număr
	// - Și dacă modifici 2 numere? Sau k numere?
	// https://codeforces.com/problemset/problem/249/D 2700
	// https://atcoder.jp/contests/abc237/tasks/abc237_f Proiectare stări numărare LIS
	// https://atcoder.jp/contests/abc393/tasks/abc393_f
	// https://atcoder.jp/contests/arc149/tasks/arc149_b
	// https://atcoder.jp/contests/arc159/tasks/arc159_d LIS pe interval (abordare similară cu Chtholly Tree)
	// https://atcoder.jp/contests/arc125/tasks/arc125_c Problemă inversă: dată intrare LIS, returnează permutarea a cu ordinea lexicografică minimă
	// Construcție inversă: construiește un array cu numărul de LIS-uri egal cu x
	// - Aici definim x ca numărul de LIS-uri nevide. Descompune x în binar 2^m1 + 2^m2 + 2^m3 + ...
	// - De exemplu 13 = 2^3 + 2^2 + 2^0, putem construi 91,91,92,92,93,93,81,82,82,83,83,71,72,73,
	// - Vezi ca trei segmente, contribuția fiecărui segment este numărul binar descompus anterior (acesta este doar un exemplu, gap-ul fiecărui segment poate fi mărit pentru a satisface cerințele construcției)
	lis := func(a []int) int {
		f := []int{}
		for _, v := range a {
			j := sort.SearchInts(f, v) // v este strict crescător, schimbă în v+1 pentru nestrictcrescător
			if j < len(f) {
				f[j] = v
			} else {
				f = append(f, v)
			}
		}
		return len(f)
	}

	// Returnează un LIS concret
	// Dacă există mai multe LIS-uri, returnează cel cu ordinea lexicografică maximă a indicilor
	// Complexitate de timp O(nlogn)
	lisGetOne := func(a []int) (res []int) {
		n := len(a)
		if n == 0 {
			return
		}

		type pair struct{ v, i int }
		f := []pair{} // Comparat cu lis de mai sus, înregistrează nu doar valoarea, ci și indicele corespunzător
		last := make([]int, n)
		for i := range last {
			last[i] = -1
		}
		for i, v := range a {
			j := sort.Search(len(f), func(j int) bool { return f[j].v >= v }) // >= v este strict crescător, schimbă în > v pentru nestrictcrescător
			if j > 0 {
				last[i] = f[j-1].i // Înregistrează la cărui număr se adaugă a[i] la sfârșit
			}
			if j < len(f) {
				f[j] = pair{v, i}
			} else {
				f = append(f, pair{v, i})
			}
		}

		// Ultimul număr din LIS este a[f[len(f)-1].i], urmează last pentru a găsi numărul anterior
		for i := f[len(f)-1].i; i >= 0; i = last[i] {
			res = append(res, a[i])
		}
		slices.Reverse(res)
		return
	}

	// Metoda doi: DP optimizat cu arbore de intervale
	// Construiește un arbore de intervale pe domeniul de valori, menține punctual valoarea dp corespunzătoare lui a[i], pe interval menține maximul dp-ului pentru un interval de valori
	// La tranziție, interogheză maximul < a[i], actualizează punctual pe a[i] în arborele de intervale
	// Această abordare poate atinge și O(nlogn) și este mai flexibilă
	// https://www.acwing.com/problem/content/description/3665/
	// LC2407 https://leetcode.cn/problems/longest-increasing-subsequence-ii/

	// Metoda trei: Arbore echilibrat
	// Referință https://leetcode.cn/problems/longest-increasing-subsequence-ii/solution/jianjie-by-xing-chen-26-ydqp/

	// Metoda patru: Divide et impera + coadă monotonă
	// Referință https://leetcode.cn/problems/longest-increasing-subsequence-ii/solution/fen-zhi-by-heltion-h31y/

	// LIS pentru fiecare prefix
	// LC1964 https://leetcode.cn/problems/find-the-longest-valid-obstacle-course-at-each-position/ 1933
	lisAll := func(a []int) []int {
		n := len(a)
		lis := make([]int, n)
		g := []int{}
		for i, v := range a {
			p := sort.SearchInts(g, v) // Schimbă în v+1 pentru nestrictcrescător
			if p < len(g) {
				g[p] = v
			} else {
				g = append(g, v)
			}
			lis[i] = p + 1
		}
		return lis
	}

	// Lungimea LIS după modificarea a cel mult k numere din a
	// k=1 https://atcoder.jp/contests/abc360/tasks/abc360_g
	lisModify := func(a []int, k int) int {
		f := make([][]int, k+1)
		for i := range f {
			f[i] = []int{math.MinInt} // Santinelă
		}
		for _, v := range a {
			for i := k; i >= 0; i-- {
				j := sort.SearchInts(f[i], v)
				if j < len(f[i]) {
					f[i][j] = v
				} else {
					f[i] = append(f[i], v)
				}
				if i > 0 {
					// Notă: aici nu există căutare binară, depinde complet de len(g)
					g := f[i-1]
					j = len(g)
					w := g[len(g)-1] + 1
					if j < len(f[i]) {
						f[i][j] = min(f[i][j], w)
					} else {
						f[i] = append(f[i], w)
					}
				}
			}
		}

		ans := 0
		for _, g := range f {
			ans = max(ans, len(g)-1) // Scade santinela
		}
		return ans
	}

	// Anulare LIS (Rollback LIS)
	// https://www.lanqiao.cn/problems/2088/learning/ https://www.luogu.com.cn/problem/P8776
	lisRollback := func(a []int) {
		pre := []int{}
		type pair struct{ i, v int }
		rollback := make([]pair, len(a))
		for i, v := range a {
			j := sort.SearchInts(pre, v)
			if j < len(pre) {
				rollback[i] = pair{j, pre[j]}
				pre[j] = v
			} else {
				rollback[i] = pair{j, -1} // Atenție dacă problema are numere negative
				pre = append(pre, v)
			}
		}

		for i := len(a) - 1; i >= 0; i-- {
			p := rollback[i]
			if p.v < 0 {
				pre = pre[:len(pre)-1]
			} else {
				pre[p.i] = p.v
			}
			// ...
		}
	}

	// Numărul de LIS-uri O(nlogn)
	// Principiul vezi metoda doi din soluția oficială a problemei de mai jos
	// LC673 https://leetcode.cn/problems/number-of-longest-increasing-subsequence/
	// https://www.luogu.com.cn/problem/P1108
	cntLIS := func(a []int) int {
		g := [][]int{}   // Păstrează toate informațiile istorice
		cnt := [][]int{} // Sumă de prefix a numerelor
		for _, v := range a {
			p := sort.Search(len(g), func(i int) bool { return g[i][len(g[i])-1] >= v })
			c := 1
			if p > 0 {
				// Calculează cnt pe baza g[p-1]
				i := sort.Search(len(g[p-1]), func(i int) bool { return g[p-1][i] < v })
				c = cnt[p-1][len(cnt[p-1])-1] - cnt[p-1][i]
			}
			if p == len(g) {
				g = append(g, []int{v})
				cnt = append(cnt, []int{0, c})
			} else {
				g[p] = append(g[p], v)
				cnt[p] = append(cnt[p], cnt[p][len(cnt[p])-1]+c)
			}
		}
		c := cnt[len(cnt)-1]
		return c[len(c)-1]
	}

	// Numărul de subsecvențe strict crescătoare (nu neapărat cele mai lungi)
	// https://leetcode.cn/problems/sum-of-beautiful-subsequences/
	cntIS := func(a []int) (res int) {
		b := slices.Clone(a)
		slices.Sort(b)
		b = slices.Compact(b)

		t := newFenwickTree(len(b))
		for _, v := range a {
			v = sort.SearchInts(b, v) + 1 // v ∈ [1,len(b)]
			cnt := t.pre(v-1) + 1         // Numărul de < v + v singur formează o subsecvență
			cnt %= mod
			res += cnt
			t.update(v, cnt)
		}
		return res % mod
	}

	// Probleme de construcție legate de LIS
	// https://codeforces.com/problemset/problem/1304/D
	// https://atcoder.jp/contests/arc091/tasks/arc091_c

	// Suma maximă pe subsecvență crescătoare
	// Sortează după valoare crescător, iar pentru valori egale sortează indicii descrescător
	// Apoi folosește arbore Fenwick sau arbore de intervale: actualizare punct, menține maximul pe prefix
	// https://www.acwing.com/problem/content/3665/

	// Cea mai lungă subsecvență comună crescătoare (LCIS)
	// https://www.acwing.com/problem/content/274/
	// https://codeforces.com/problemset/problem/10/D
	lcis := func(a, b []int) int {
		n, m := len(a), len(b)
		f := make([][]int, n+1)
		for i := range f {
			f[i] = make([]int, m)
		}
		for i, v := range a {
			mx := 0
			for j, w := range b {
				if v == w {
					f[i+1][j] = mx + 1
				} else {
					f[i+1][j] = f[i][j]
				}
				if w < v {
					mx = max(mx, f[i][j])
				}
			}
		}
		return slices.Max(f[n])
	}

	// LCIS afișare soluție
	lcisGetOne := func(a, b []int) (lcis []int) {
		n, m := len(a), len(b)
		f := make([][]int, n+1)
		fa := make([][]int, n+1)
		for i := range f {
			f[i] = make([]int, m)
			fa[i] = make([]int, m)
		}
		for i, v := range a {
			mx, k := 0, -1
			for j, w := range b {
				if v == w {
					f[i+1][j] = mx + 1
					fa[i+1][j] = k // k < j
				} else {
					f[i+1][j] = f[i][j]
					fa[i+1][j] = j
				}
				if w < v && f[i][j] > mx {
					mx, k = f[i][j], j
				}
			}
		}
		ansJ := 0
		for j, fv := range f[n] {
			if fv > f[n][ansJ] {
				ansJ = j
			}
		}
		var getLCIS func(i, j int)
		getLCIS = func(i, j int) {
			if i == 0 || j < 0 {
				return
			}
			getLCIS(i-1, fa[i][j])
			if fa[i][j] < j {
				lcis = append(lcis, b[j])
			}
		}
		getLCIS(n, ansJ)
		return
	}

	// Numărul de LIS-uri de lungime m
	// Bătălia de la Zidurile Roșii https://www.acwing.com/problem/content/299/
	// Definește f[i][j] ca LIS de lungime i care se termină cu a[j] din a[:j+1]
	// Atunci f[i][j] = ∑f[i-1][k]  (k<j && a[k]<a[j])
	// Observă că când j crește cu 1, apare doar o nouă decizie k=j, astfel se poate menține cu arbore Fenwick
	// Complexitate O(mnlogn)
	countLIS := func(a []int, m int) int {
		// Discretizează a într-o secvență care începe de la 2
		b := slices.Clone(a)
		slices.Sort(b)
		for i, v := range a {
			a[i] = sort.SearchInts(b, v) + 2
		}

		n := len(a)
		tree := make([]int, n+2)
		add := func(i, val int) {
			for ; i < len(tree); i += i & -i {
				tree[i] = (tree[i] + val) % mod
			}
		}
		sum := func(i int) (res int) {
			for ; i > 0; i &= i - 1 {
				res = (res + tree[i]) % mod
			}
			return
		}

		f := make([][]int, m+1)
		for i := range f {
			f[i] = make([]int, n)
		}
		for i := 1; i <= m; i++ {
			tree = make([]int, n+2)
			if i == 1 {
				add(1, 1)
			}
			for j, v := range a {
				f[i][j] = sum(v - 1)
				add(v, f[i-1][j])
			}
		}
		ans := 0
		for _, v := range f[m] {
			ans = (ans + v) % mod
		}
		return ans
	}

	// DP pentru subsecvențe valide
	// https://codeforces.com/problemset/problem/1912/K 1800
	// https://www.luogu.com.cn/problem/P4933
	// - LC446 https://leetcode.cn/problems/arithmetic-slices-ii-subsequence/

	// Numărul de subsecvențe nevide distinct diferite
	// Explicație detaliată vezi https://leetcode.cn/problems/distinct-subsequences-ii/solution/xi-fen-wen-ti-fu-za-du-you-hua-pythonjav-1ihu/
	// https://leetcode.cn/problems/distinct-subsequences-ii/
	// https://leetcode.cn/problems/number-of-unique-good-subsequences/
	// https://codeforces.com/problemset/problem/645/E 2200 Necesită abilități de construcție
	// https://codeforces.com/problemset/problem/497/E 2900
	// Vezi și distinctSubsequenceWithFixedLength de mai jos
	distinctSubsequence := func(s string) int {
		f := [26]int{}
		sumF := 0
		for _, b := range s {
			b -= 'a'
			old := f[b]
			f[b] = (sumF + 1) % mod
			sumF = (sumF + f[b] - old + mod) % mod
		}
		// Inclusiv și cea vidă
		//sumF = (sumF + 1) % mod
		return sumF
	}

	// Numărul de subsecvențe distinct diferite de lungime k
	// Returnează un array sumF, unde sumF[k] reprezintă numărul de subsecvențe distinct diferite de lungime k
	// https://codeforces.com/problemset/problem/1183/H 1900
	// https://codeforces.com/problemset/problem/756/D 2400 Literele adiacente din subsecvență trebuie să fie diferite
	// https://ac.nowcoder.com/acm/contest/4853/C Soluție https://ac.nowcoder.com/discuss/394080
	distinctSubsequenceWithFixedLength := func(s string) []int {
		n := len(s)
		f := [26][]int{}
		for i := range f {
			f[i] = make([]int, n+1)
		}
		sumF := make([]int, n+1)
		for i, b := range s {
			b -= 'a'
			for sz := i + 1; sz > 0; sz-- {
				old := f[b][sz]
				if sz > 1 {
					// Dacă se cere ca literele adiacente din subsecvență să fie diferite, schimbă în sumF[sz-1] - f[b][sz-1] (atenție la modulo)
					f[b][sz] = sumF[sz-1]
				} else {
					f[b][sz] = 1 // Subsecvența de lungime 1 care se termină cu b este doar 1
				}
				sumF[sz] = (sumF[sz] + f[b][sz] - old + mod) % mod
			}
		}
		sumF[0] = 1 // Subsecvența vidă
		return sumF
	}

	// O(n^2) determină dacă fiecare subșir este palindrom
	// De obicei folosit pentru preprocesarea DP
	// LC132 https://leetcode.cn/problems/palindrome-partitioning-ii/
	// https://codeforces.com/problemset/problem/835/D 1900
	isPalindrome := func(s string) [][]bool {
		n := len(s)
		isPal := make([][]bool, n)
		for i := range isPal {
			isPal[i] = make([]bool, n)
			for j := range isPal[i] {
				isPal[i][j] = true
			}
		}
		for l := n - 2; l >= 0; l-- {
			for r := l + 1; r < n; r++ {
				isPal[l][r] = s[l] == s[r] && isPal[l+1][r-1]
			}
		}
		return isPal
	}

	// Numărul minim de tăieturi pentru a obține palindroame
	// Exemplu 9-7 din Purple Book, UVa 11584 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=27&page=show_problem&problem=2631
	// LC132 https://leetcode.cn/problems/palindrome-partitioning-ii/
	minPalindromeCut := func(s string) int {
		n := len(s)
		isP := make([][]bool, n)
		for i := range isP {
			isP[i] = make([]bool, n)
		}
		for l := n - 1; l >= 0; l-- {
			for r := l; r < n; r++ {
				isP[l][r] = s[l] == s[r] && (r-l < 3 || isP[l+1][r-1])
			}
		}

		f := make([]int, n)
		for i, prefixP := range isP[0] {
			if prefixP { // f[i] = 0
				continue
			}
			f[i] = 1e9
			for l := 0; l < i; l++ {
				if isP[l+1][i] {
					f[i] = min(f[i], f[l]+1)
				}
			}
		}
		return f[n-1]
	}

	/* Probleme de Rucsac

	0-1 背包 0-1 Knapsack (Rucsac 0-1)
	完全背包  Unbounded Knapsack (Rucsac Nelimitat)
	多重背包  Bounded Knapsack (Rucsac cu Multiplicități)

	Acest tip de probleme poate fi abordat pornind de la lipsa post-efectului în ordinea selectării obiectelor
	Subinterval -> Sume de prefix
	Subsecvență -> Rucsac
	https://en.wikipedia.org/wiki/Knapsack_problem
	https://codeforces.com/blog/entry/59606
	Discuție simplă despre problema ZKP https://www.luogu.com.cn/blog/xww666/qian-tan-zkp-wen-ti-gai-post
	Vezi și funcțiile generatoare în math_ntt.go

	Abordarea shuffle O(n√nw) (aici w=max(wi))
	https://codeforces.com/blog/entry/50036 https://codeforces.com/contest/739/problem/E
	https://arxiv.org/pdf/2308.11307.pdf
	http://acm.hdu.edu.cn/showproblem.php?pid=6804

	NOTĂ: Dacă se întreabă dacă se poate forma 1,2,3,...,M, doar verifică dacă f[i] este pozitiv LC1049 https://leetcode.cn/problems/last-stone-weight-ii/
	Set de probleme https://www.acwing.com/problem/
	Rucsac mixt https://www.luogu.com.cn/problem/P1833
	*/

	// Rucsac 0-1 (n obiecte, capacitate rucsac maxW)   0-1 Knapsack
	// Video explicativ: https://www.bilibili.com/video/BV16Y411v7Y6/
	// Stare: selectează câteva obiecte din primele i obiecte, când limita de capacitate este j, suma maximă de valoare care poate fi obținută  i∈[0,n-1], j∈[0,maxW]
	// Valoare inițială: f(0,j)=0  j∈[0,maxW]
	// În afară de starea inițială, fiecare stare are două surse, se ia maximul:
	// - Nu selectezi obiectul i: f(i-1,j) -> f(i,j)
	// - Selectezi obiectul i: f(i-1,j-wi)+vi -> f(i,j)   j≥wi
	// Răspunsul este f(n-1,maxW)
	// https://oi-wiki.org/dp/knapsack/
	// Pentru „Problema rucsacului supradimensionat" vezi search.go
	//
	// https://www.luogu.com.cn/problem/P1048 Problemă șablon
	// https://www.luogu.com.cn/problem/P2871 Problemă șablon
	// https://atcoder.jp/contests/dp/tasks/dp_d Problemă șablon
	// https://atcoder.jp/contests/dp/tasks/dp_x Conversie
	// https://atcoder.jp/contests/abc274/tasks/abc274_d Conversie
	// https://atcoder.jp/contests/abc281/tasks/abc281_d Bidimensional
	// https://atcoder.jp/contests/abc192/tasks/abc192_f Enumerare+bidimensional
	// https://codeforces.com/problemset/problem/212/E 1500
	// https://codeforces.com/problemset/problem/1516/C 1700 Conversie
	// https://codeforces.com/problemset/problem/2086/D 1700
	// https://codeforces.com/problemset/problem/1381/B 1800 Conversie
	// https://codeforces.com/problemset/problem/577/B 1900 Principiul cutiei cu sertare
	// https://codeforces.com/problemset/problem/687/C 1900 Care numere pot fi formate exact din numerele care formează exact k
	// https://codeforces.com/problemset/problem/864/E 2000 Afișare soluție
	// https://codeforces.com/problemset/problem/2075/D 2000 Dublu rucsac: exact plin + cel puțin plin
	// https://atcoder.jp/contests/abc383/tasks/abc383_f 1706=CF2001 Înțelegere profundă a rucsacului 0-1 & rucsacului nelimitat
	// https://codeforces.com/problemset/problem/981/E 2200 Obiectul tranziției este indexul
	// https://codeforces.com/problemset/problem/1203/F2 2300 Sortare+conversie
	// https://codeforces.com/problemset/problem/2026/F 2700
	// Dacă direct e greu, încearcă invers https://atcoder.jp/contests/tenka1-2019/tasks/tenka1_2019_d 2237=CF2403
	// - Soluția mea https://www.luogu.com.cn/article/b0q3ju8h
	// - Gândire similară https://codeforces.com/problemset/problem/1487/G 2700
	// Obiectul tranziției este indexul https://codeforces.com/edu/course/2/lesson/9/3/practice/contest/307094/problem/I
	// - f[i][j] reprezintă maximul indexului minim dintre toate soluțiile care formează j din primele i numere
	// - Variație, necesită o dimensiune suplimentară https://atcoder.jp/contests/abc275/tasks/abc275_f
	// https://atcoder.jp/contests/abc159/tasks/abc159_f Contribuție
	// https://atcoder.jp/contests/agc020/tasks/agc020_c Mediana tuturor sumelor de subseturi nevide
	// https://atcoder.jp/contests/dp/tasks/dp_x Metoda schimbului de termeni adiacenți
	// https://www.luogu.com.cn/problem/P1064 NOIP06 Avansat - Planul bugetar al lui Jin Ming (se poate rezolva și cu rucsac pe arbore)
	// EXTRA: Exact plin (echivalent cu numărul de soluții diferit de 0) LC416 https://leetcode.cn/problems/partition-equal-subset-sum/
	//        Trebuie definit ca exact plin (Exemplu din Cartea Violet 9-5, UVa 12563) https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=441&page=show_problem&problem=4008
	// EXTRA: Capacitate rucsac 0 https://codeforces.com/problemset/problem/366/C 1900
	// EXTRA: Cost bidimensional LC474 https://leetcode.cn/problems/ones-and-zeroes/ https://www.luogu.com.cn/problem/P1507
	// EXTRA: Transformă o dimensiune în definiția DP https://codeforces.com/problemset/problem/837/D
	// EXTRA: Rucsac discretizat https://codeforces.com/contest/366/submission/61452111
	// EXTRA: Rucsac cu operații pe biți https://ac.nowcoder.com/acm/problem/270788 Gândirea pentru AND și OR este aceeași
	// Conversie https://leetcode.com/discuss/interview-question/2677093/Snowflake-oror-Tough-OA-question-oror-How-to-solve
	zeroOneKnapsack := func(values, weights []int, maxW int) int {
		// 至多装满
		f := make([]int, maxW+1)
		for i, w := range weights {
			v := values[i]
			// Aici valoarea inițială a lui j poate fi optimizată la suma greutăților primelor i obiecte (dar nu poate depăși maxW)
			for j := maxW; j >= w; j-- {
				f[j] = max(f[j], f[j-w]+v)
			}
		}
		return f[maxW]
	}

	// Rucsac 0-1 EXTRA: Exact plin
	// https://leetcode.cn/contest/sf-tech/problems/cINqyA/
	// Conversie cu cost bidimensional https://codeforces.com/problemset/problem/730/J
	zeroOneKnapsackExactlyFull := func(values, weights []int, maxW int) int {
		f := make([]int, maxW+1)
		for i := range f {
			f[i] = -1e9 // -1e18
		}
		f[0] = 0
		for i, w := range weights {
			v := values[i]
			for j := maxW; j >= w; j-- {
				f[j] = max(f[j], f[j-w]+v)
			}
		}

		for i := maxW; i >= 0; i-- {
			if f[i] >= 0 { // Poate umple exact i, în acest caz valoarea maximă a sumei valorilor obiectelor din rucsac este f[i]
				return f[i]
			}
		}
		return -1
	}

	// Rucsac 0-1 EXTRA: Cel puțin plin, adică cel puțin greutatea totală maxW de obiecte, caută valoarea minimă a sumei valorilor
	// f[0] reprezintă cazul de cel puțin 0, adică cazul fără restricții
	// De exemplu, dacă după selectarea obiectului i capacitatea devine <=0, atunci înseamnă că primele i-1 obiecte pot fi selectate sau neselectate fără restricții
	// https://www.luogu.com.cn/problem/P4377
	// Conversie https://codeforces.com/problemset/problem/19/B 1900
	// - LC2742 https://leetcode.cn/problems/painting-the-walls/
	// https://codeforces.com/problemset/problem/2075/D 2000 Dublu rucsac: exact plin + cel puțin plin
	// https://ac.nowcoder.com/acm/contest/6218/C Caz de cost bidimensional + valoare minimă
	zeroOneKnapsackAtLeastFillUp := func(values, weights []int, maxW int) int {
		f := make([]int, maxW+1)
		for i := range f {
			f[i] = 1e9 // 1e18
		}
		f[0] = 0 // Fără restricții
		for i, v := range values {
			w := weights[i]
			for j := maxW; j >= 0; j-- {
				f[j] = min(f[j], f[max(j-w, 0)]+v) // Dacă j <= w, atunci după selectare nu există restricții, deci tranziția vine de la f[0]
			}
		}

		{
			// Altă variantă de scriere
			for i, v := range values {
				w := weights[i]
				for j := maxW; j >= 0; j-- {
					k := min(j+w, maxW)
					f[k] = min(f[k], f[j]+v)
				}
			}
		}

		return f[maxW]
	}

	// Rucsac 0-1 EXTRA: Selectează câteva numere din secvența a, astfel încât suma lor să fie sum - numărul de soluții
	// Problemă comună este calcularea partiției stricte (trebuie folosite numere diferite) LC2787 https://leetcode.cn/problems/ways-to-express-an-integer-as-sum-of-powers/
	// - https://oeis.org/A000009
	// NOTĂ: 1,1,1,...1(32 de 1), s-32,s-31,...,s poate face numărul de soluții exact 2^32
	// Bidimensional + limită superioară + limită inferioară LC879 https://leetcode.cn/problems/profitable-schemes/
	// https://atcoder.jp/contests/arc060/tasks/arc060_a
	// https://codeforces.com/problemset/problem/1673/C
	// Conversie https://atcoder.jp/contests/abc169/tasks/abc169_f
	// Conversie https://codeforces.com/problemset/problem/478/D
	// Conversie LC494 https://leetcode.cn/problems/target-sum/
	// Conversie LC1434 https://leetcode.cn/problems/number-of-ways-to-wear-different-hats-to-each-other/
	// Deoarece ordinea diferită contează ca soluție diferită, această problemă necesită DP în ordine crescătoare (urcarea scărilor) LC377 https://leetcode.cn/problems/combination-sum-iv/
	zeroOneWaysToSum := func(a []int, sum int) int {
		f := make([]int, sum+1)
		f[0] = 1
		for _, v := range a {
			for j := sum; j >= v; j-- {
				f[j] += f[j-v] // % mod
			}
		}
		return f[sum]
	}

	// Rucsac 0-1 EXTRA: Afișează soluția cu ordinea lexicografică minimă
	// Parcurge obiectele în ordine inversă, în același timp folosește array-ul fa pentru a înregistra sursa tranziției, astfel după executarea DP, pornind de la primul obiect se poate obține soluția cu ordinea lexicografică minimă
	// https://www.acwing.com/problem/content/description/12/
	zeroOneKnapsackLexicographicallySmallestResult := func(values, weights []int, maxW int) (ans []int) {
		n := len(values)
		f := make([]int, maxW+1) // fill
		//f[0] = 0
		fa := make([][]int, n)
		for i := n - 1; i >= 0; i-- {
			fa[i] = make([]int, maxW+1)
			for j := range fa[i] {
				fa[i][j] = j // Atenție: sursa tranziției pentru <w trebuie și ea marcată!
			}
			v, w := values[i], weights[i]
			for j := maxW; j >= w; j-- {
				if f[j-w]+v >= f[j] { // Atenție aici trebuie să luăm egalitatea, pentru a asigura tranziția din soluția cu ordinea lexicografică minimă pe cât posibil
					f[j] = f[j-w] + v
					fa[i][j] = j - w
				}
			}
		}
		for i, j := 0, maxW; i < n; {
			if fa[i][j] == j { // &&  weights[i] > 0      Consideră cazul greutății 0, toate trebuie selectate
				i++
			} else {
				ans = append(ans, i+1) // Indexarea începe de la 1
				j = fa[i][j]
				i++ // Pentru cazul rucsacului nelimitat, elimină această linie
			}
		}
		return
	}

	// Rucsac 0-1 EXTRA: Rucsac 0-1 dominat de valoare
	// Aplicabil când capacitatea rucsacului este foarte mare, dar valoarea obiectelor nu este mare
	// Privește greutatea ca valoare, valoarea ca greutate, caută greutatea minimă care poate fi obținută pentru aceeași valoare, dacă această greutate minimă nu depășește capacitatea rucsacului, atunci acea valoare este validă. Valoarea maximă dintre toate valorile valide este răspunsul
	// Complexitate de timp O(n * sum(values)) sau O(n^2 * maxV)
	// https://atcoder.jp/contests/dp/tasks/dp_e
	// https://codeforces.com/contest/1974/problem/E 1800
	// https://codeforces.com/contest/1650/problem/F 2200
	zeroOneKnapsackByValue := func(values, weights []int, maxW int) int {
		totValue := 0
		for _, v := range values {
			totValue += v
		}
		f := make([]int, totValue+1)
		for i := range f {
			f[i] = 1e18
		}
		f[0] = 0
		totValue = 0
		for i, v := range values {
			w := weights[i]
			totValue += v
			for j := totValue; j >= v; j-- {
				f[j] = min(f[j], f[j-v]+w)
			}
		}
		for i := totValue; ; i-- {
			if f[i] <= maxW {
				return i
			}
		}
	}

	// Rucsac Nelimitat   Unbounded Knapsack
	// Video explicativ https://www.bilibili.com/video/BV16Y411v7Y6/
	// Abordare mai rapidă https://www.zhihu.com/question/26547156/answer/1181239468
	// https://github.com/hqztrue/shared_materials/blob/master/codeforces/101064%20L.%20The%20Knapsack%20problem%20156ms_short.cpp
	// https://www.luogu.com.cn/problem/P1616
	// https://www.luogu.com.cn/problem/P2918 Cel puțin
	// https://www.luogu.com.cn/problem/P1450 Includere-excludere
	// https://codeforces.com/problemset/problem/632/E 2400
	// LC322 https://leetcode.cn/problems/coin-change/ Exact plin
	// LC1449 https://leetcode.cn/problems/form-largest-integer-with-digits-that-add-up-to-target/ Exact plin + afișare soluție
	// [Exercițiu de creativitate] Calculează limita: lim_{maxW->∞} f[maxW]/maxW
	// Extindere de gândire https://codeforces.com/problemset/problem/10/E 2600
	unboundedKnapsack := func(values, weights []int, maxW int) int {
		f := make([]int, maxW+1) // fill
		//f[0] = 0
		for i, v := range values {
			w := weights[i]
			for j := w; j <= maxW; j++ {
				f[j] = max(f[j], f[j-w]+v)
			}
		}
		return f[maxW]
	}

	// Rucsac Nelimitat EXTRA: Număr de soluții
	// LC518 https://leetcode.cn/problems/coin-change-ii/
	// https://codeforces.com/problemset/problem/1673/C 1500
	// https://www.luogu.com.cn/problem/P1832
	// https://www.luogu.com.cn/problem/P6205 (necesită precizie mare)
	unboundedWaysToSum := func(a []int, total int) int {
		f := make([]int, total+1)
		f[0] = 1
		for _, v := range a {
			for j := v; j <= total; j++ {
				f[j] = (f[j] + f[j-v]) % mod
			}
		}
		return f[total]
	}

	// Rucsac Nelimitat EXTRA: Număr de soluții cu cost bidimensional
	// Notă: Condiția „folosește exact m obiecte" trebuie privită ca un fel de cost
	// https://codeforces.com/problemset/problem/543/A

	// Rucsac cu Multiplicități   Bounded Knapsack
	// Problemă șablon https://codeforces.com/problemset/problem/106/C
	//       https://www.luogu.com.cn/problem/P1776
	// http://acm.hdu.edu.cn/showproblem.php?pid=2844 http://poj.org/problem?id=1742
	// https://www.luogu.com.cn/problem/P6771 http://poj.org/problem?id=2392
	// https://codeforces.com/contest/999/problem/F
	// https://codeforces.com/problemset/problem/95/E
	// https://atcoder.jp/contests/abc373/tasks/abc373_f 2018=CF2237 Variație
	// https://www.luogu.com.cn/problem/P1833 Rucsac cu multiplicități + rucsac nelimitat
	// - https://www.luogu.com.cn/problem/P1782
	// - https://www.luogu.com.cn/problem/P2851

	// Problemă de gândire: Afișare soluție

	// Rucsac cu Multiplicități - Neoptimizat
	// Conversie (dominat de valoare) https://codeforces.com/problemset/problem/922/E (deoarece trebuie să luăm min, nu se poate folosi optimizarea binară)
	boundedKnapsack := func(stocks, values, weights []int, maxW int) int {
		n := len(stocks)
		f := make([][]int, n+1)
		for i := range f {
			f[i] = make([]int, maxW+1)
		}
		for i, num := range stocks {
			v, w := values[i], weights[i]
			for j := range f[i] {
				// Enumeră k=0,1,2,...num obiecte de tipul i selectate
				for k := 0; k <= num && k*w <= j; k++ {
					f[i+1][j] = max(f[i+1][j], f[i][j-k*w]+k*v)
				}
			}
		}
		return f[n][maxW]
	}

	// Rucsac cu Multiplicități - Optimizare 1 - Optimizare binară
	// Constantă mică, posibil să fie mai rapidă decât optimizarea cu coadă monotonă
	// Atenție: limita superioară a buclei poate fi optimizată de la maxW la min(sum(w*num), maxW)
	boundedKnapsackBinary := func(stocks, values, weights []int, maxW int) int {
		f := make([]int, maxW+1) // Pentru minim, umple cu inf
		for i, num := range stocks {
			v, w := values[i], weights[i]
			for pow2 := 1; num > 0; pow2 *= 2 {
				k := min(pow2, num)
				for j := maxW; j >= w*k; j-- {
					f[j] = max(f[j], f[j-w*k]+v*k) // Pentru minim schimbă în min
				}
				num -= k
			}
		}
		return f[maxW]
	}

	// Rucsac cu Multiplicități - Optimizare 2 - Optimizare cu coadă monotonă
	// Referință: Provocare p.340
	// Complexitate de timp O(n*maxW)
	// Atenție: limita superioară a buclei poate fi optimizată de la maxW la min(sum(w*num), maxW)
	boundedKnapsackMonotoneQueue := func(stocks, values, weights []int, maxW int) int {
		f := make([]int, maxW+1) // Pentru minim, umple cu inf
		type pair struct{ maxF, j int }
		q := []pair{}
		for i, num := range stocks {
			v, w := values[i], weights[i]
			for rem := 0; rem < w; rem++ { // Conform rezultatului j%w, tranziție pe grupe, rem reprezintă remainder
				q = q[:0]
				// De ce după compresia dimensiunii putem enumera în ordine directă? Pentru că sursele de tranziție sunt toate în coada monotonă, ordine directă sau inversă merge
				// Și astfel, comparativ cu enumerarea inversă, nu trebuie să punem num date în coadă în prealabil, mai simplu
				for j := 0; j*w+rem <= maxW; j++ {
					t := f[j*w+rem] - j*v
					for len(q) > 0 && t >= q[len(q)-1].maxF { // Pentru minim schimbă în <=
						q = q[:len(q)-1] // Elimină prompt datele inutile
					}
					q = append(q, pair{t, j})
					// În esență este metoda tabelului, q[0].maxF reprezintă maximul acestor surse de tranziție: f[(j-1)*w+r]-(j-1)*v, f[(j-2)*w+r]-(j-2)*v, ……
					f[j*w+rem] = q[0].maxF + j*v // Privește numărul de obiecte ca diferența dintre două j (gândirea sumei de prefix)
					if j-q[0].j == num {         // Cel mult num obiecte selectate
						q = q[1:] // Elimină prompt datele inutile
					}
				}
			}
		}
		return f[maxW]
	}

	// Rucsac cu Multiplicități - Număr de soluții - Optimizare cu sume de prefix
	// Fiecare obiect are volumul 1
	// Dacă problema cere să selectezi cel puțin un obiect din fiecare tip, poți scădea 1 din fiecare cnts[i] și scădea len(cnts) din maxW, transformându-se în cazul în care fiecare tip are cel puțin 0 obiecte selectate
	// Explicație https://leetcode.cn/problems/find-the-original-typed-string-ii/solutions/2966856/zheng-nan-ze-fan-qian-zhui-he-you-hua-dp-5mi9/
	// https://atcoder.jp/contests/dp/tasks/dp_m
	// Provocare pp.68-69 Număr de combinații de multiset
	// Vezi și abordarea cu includere-excludere pentru „Număr de combinații de multiset" în math_comb.go
	// https://codeforces.com/problemset/problem/156/C Se poate și cu includere-excludere
	boundedKnapsackWays := func(cnts []int, maxW int) int {
		// Numărul de soluții pentru a selecta [cel mult] maxW obiecte din len(cnts) tipuri de obiecte
		// f[i+1][j] reprezintă numărul de soluții pentru a selecta [exact] j obiecte din primele i tipuri de obiecte (optimizează prima dimensiune)
		f := make([]int, maxW+1)
		f[0] = 1
		for _, c := range cnts {
			// Calculează suma de prefix a lui f pe loc
			for j := 1; j <= maxW; j++ {
				f[j] = (f[j] + f[j-1]) % mod
			}
			// Calculează suma subarray-ului
			for j := maxW; j > c; j-- {
				f[j] -= f[j-c-1] // Poate calcula numere negative, deci la returnare trebuie ajustat
			}
		}

		ans := 0
		for _, x := range f {
			ans += x
		}
		return (ans%mod + mod) % mod
	}

	// Rucsac cu Multiplicități - Număr de soluții - Optimizare cu sume de prefix modulo
	// Tipul i de obiecte are c bucăți, fiecare obiect are volumul x, înregistrat în cnt
	// Explicație https://leetcode.cn/problems/count-of-sub-multisets-with-bounded-sum/solution/duo-zhong-bei-bao-fang-an-shu-cong-po-su-f5ay/
	boundedKnapsackWays2 := func(a []int) []int {
		total := 0
		cnt := map[int]int{}
		for _, x := range a {
			total += x
			cnt[x]++
		}

		// total reprezintă capacitatea rucsacului
		f := make([]int, total+1)
		f[0] = cnt[0] + 1
		delete(cnt, 0)

		maxS := 0
		for x, c := range cnt {
			maxS += x * c
			// Sume de prefix modulo
			for j := x; j <= maxS; j++ {
				f[j] = (f[j] + f[j-x]) % mod
			}
			for j := maxS; j >= x*(c+1); j-- {
				f[j] = (f[j] - f[j-x*(c+1)] + mod) % mod
			}
		}

		// f[j] reprezintă numărul de soluții în care suma volumelor obiectelor selectate este exact j
		// Atenție la f[0]
		return f
	}

	// Rucsac pe grupuri · Cel mult unul din fiecare grup (exact unul vezi mai jos)
	// https://codeforces.com/problemset/problem/148/E 1900
	// https://codeforces.com/problemset/problem/2000/F 1900 Cel puțin
	// https://codeforces.com/problemset/problem/1442/D 2800 todo Optimizare suplimentară
	// https://atcoder.jp/contests/abc248/tasks/abc248_c Se poate și cu includere-excludere sau funcții generatoare
	// LC2218 https://leetcode.cn/problems/maximum-value-of-k-coins-from-piles/
	// https://www.luogu.com.cn/problem/P1757
	// https://www.luogu.com.cn/problem/P5322
	// Număr de soluții (se poate optimiza cu sume de prefix) https://www.luogu.com.cn/problem/P1077
	groupKnapsack := func(groups [][]struct{ value, weight int }, maxW int) int {
		f := make([]int, maxW+1)
		for _, g := range groups {
			// Aici valoarea inițială a lui j poate fi optimizată la suma greutăților maxime din fiecare dintre primele i grupuri (dar nu poate depăși maxW)
			for j := maxW; j >= 0; j-- {
				for _, it := range g {
					v, w := it.value, it.weight
					if w <= j {
						// ! Dacă it.w poate fi 0, atunci trebuie folosit f[2][] pentru rulare (sau asigură că fiecare grup are cel mult un 0 și 0 este la începutul grupului)
						f[j] = max(f[j], f[j-w]+v)
					}
				}
			}
		}
		return f[maxW]
	}

	// todo Anulare numărare
	//  https://leetcode.cn/circle/article/YnZBve/

	// Rucsac pe grupuri · Exact unul din fiecare grup
	// Permite obiecte cu greutate 0
	// https://atcoder.jp/contests/abc240/tasks/abc240_c
	// LC1981 https://leetcode.cn/problems/minimize-the-difference-between-target-and-chosen-elements/
	// Combinat cu colorarea grafului bipartit https://codeforces.com/problemset/problem/1354/E
	// Conversie https://codeforces.com/problemset/problem/1637/D
	groupKnapsackFill := func(groups [][]int, maxW int) []bool {
		f := make([]bool, maxW+1) // f[i][j] reprezintă dacă se poate selecta din primele i grupuri obiecte cu greutatea exact j, și fiecare grup selectează exact un obiect
		f[0] = true
		for _, g := range groups {
		next:
			for j := maxW; j >= 0; j-- { // Aici valoarea inițială a lui j poate fi optimizată la suma valorilor maxime ale elementelor din primele i grupuri
				for _, w := range g {
					if w <= j && f[j-w] {
						f[j] = true
						continue next
					}
				}
				f[j] = false // Deoarece folosim array rulant, când f[i][j] nu poate fi satisfăcut trebuie marcat ca false
			}
		}
		return f // f[j] reprezintă dacă, selectând exact unul din fiecare grup, se poate obține greutatea j
	}

	// Rucsac pe arbore/Rucsac arborescent/Rucsac cu dependențe
	// Cerință: Pentru fiecare nod selectat, nodul părinte trebuie selectat
	// Formulare echivalentă: Selectează un bloc conex care conține nodul rădăcină
	// Returnează un array de lungime n+1, f, unde f[i] reprezintă suma maximă de valori când selectezi i noduri în arbore
	//
	// Cerință: Lungimea array-ului DP pentru subarbore = O(dimensiunea subarborelui)
	// Complexitate de timp O(n^2)
	// Din diferite perspective (privit ca arbore binar) pentru fiecare nod, numărul de tranziții este produsul dimensiunilor subarborilor stâng și drept
	// Deci fiecare pereche de noduri va contribui (și doar la LCA) o tranziție, astfel numărul total de tranziții este O(n^2)
	//
	// https://leetcode.cn/circle/discuss/t7l62c/ by heltion
	// https://ouuan.github.io/post/%E6%A0%91%E4%B8%8A%E8%83%8C%E5%8C%85%E7%9A%84%E4%B8%8A%E4%B8%8B%E7%95%8C%E4%BC%98%E5%8C%96/
	// https://blog.csdn.net/lyd_7_29/article/details/79854245
	// https://codeforces.com/blog/entry/100910
	// https://www.cnblogs.com/shaojia/p/15520224.html
	// https://snuke.hatenablog.com/entry/2019/01/15/211812
	// https://zhuanlan.zhihu.com/p/103813542
	//
	// https://www.luogu.com.cn/problem/P2014 [CTSC1997] Selectarea cursurilor
	// - https://www.luogu.com.cn/problem/U53204 Versiune cu date consolidate
	// - Soluție https://ouuan.github.io/post/%E6%A0%91%E4%B8%8A%E8%83%8C%E5%8C%85%E7%9A%84%E4%B8%8A%E4%B8%8B%E7%95%8C%E4%BC%98%E5%8C%96/
	// - Soluție https://www.luogu.com/article/u0hf3jll
	// https://www.luogu.com.cn/problem/P1273 Rețea TV prin cablu
	// https://www.luogu.com.cn/problem/P2015 Arbore binar de mere
	// https://www.luogu.com.cn/problem/P1272 Reconstrucție drumuri
	// - https://www.luogu.com.cn/problem/U53878 Versiune cu date consolidate
	// https://www.luogu.com.cn/problem/P4322 Planificare fracționară
	// https://codeforces.com/problemset/problem/815/C 2400
	// https://codeforces.com/problemset/problem/1280/D 2500
	// https://codeforces.com/problemset/problem/1779/F 2500 Afișare soluție concretă

	// Varianta întâi · Abordare naivă
	// Această abordare permite ca nodul părinte să nu fie selectat
	// Complexitate de timp O(n*maxW^2)
	// https://leetcode.cn/problems/maximum-profit-from-trading-stocks-with-discounts/
	// https://www.luogu.com.cn/problem/P12136 Lanqiao Cup 2025 Concurs Provincial C++ Grupa B
	treeKnapsackNaive := func(g [][]int, weights, values []int, maxW int) int {
		// Cel mult maxW
		// Pentru exact vezi mai jos
		var dfs func(int, int) []int
		dfs = func(v, fa int) []int {
			// Agregare fw a fiilor w ai lui v
			// Calculează valoarea totală maximă obținută din toți fiii subarbori w ai lui v
			// Acest proces nu consideră cum este ales v
			subF := make([]int, maxW+1)
			for _, w := range g[v] {
				if w == fa {
					continue
				}
				fw := dfs(w, v)
				// Enumeră subarborii parcurși (inclusiv w) cu cel mult j
				for j := maxW; j >= 0; j-- {
					// Enumerează subarborele w cu cel mult jw
					// Atunci toți subarborii parcurși anterior, cu cel mult j-jw
					// Echivalent cu plasarea unui obiect de volum jw, valoare r=fw[jw] în subF
					for jw, r := range fw[:j+1] {
						subF[j] = max(subF[j], subF[j-jw]+r)
					}
				}
			}

			// Apoi consideră cum este ales v
			f := make([]int, maxW+1)
			wt := weights[v]
			val := values[v]
			for j, r := range subF {
				if j >= wt {
					// Dacă nu alegi v, capacitatea rămasă pentru subarbore este j, tranzitează direct din r=subF[j]
					// Dacă alegi v, capacitatea rămasă pentru subarbore este j-wt
					f[j] = max(r, subF[j-wt]+val)
				} else {
					// Poți doar să nu alegi
					f[j] = r
				}
			}
			return f
		}

		f0 := dfs(0, -1)
		return f0[maxW]
	}

	treeKnapsackNaive2 := func(g [][]int, weights, values []int, maxW int) int {
		// Exact maxW
		var dfs func(int, int) []int
		dfs = func(v, fa int) []int {
			// Agregare fw a fiilor w ai lui v
			// Calculează valoarea totală maximă obținută din toți fiii subarbori w ai lui v
			// Acest proces nu consideră cum este ales v
			subF := make([]int, maxW+1)
			for i := range subF {
				subF[i] = -1e18
			}
			subF[0] = 0

			for _, w := range g[v] {
				if w == fa {
					continue
				}
				fw := dfs(w, v)

				nf := make([]int, maxW+1)
				for i := range nf {
					nf[i] = -1e18
				}
				nf[0] = 0
				for jw, r := range fw {
					if r < 0 { // Optimizare importantă
						continue
					}
					// Enumerează subarborele w cu cel mult jw
					// Atunci toți subarborii parcurși anterior, cu cel mult j-jw
					// Echivalent cu plasarea unui obiect de volum jw, valoare r=fw[jw] în subF
					for j := jw; j <= maxW; j++ {
						nf[j] = max(nf[j], subF[j-jw]+r)
					}
				}
				subF = nf
			}

			// Apoi consideră cum este ales v
			f := make([]int, maxW+1)
			wt := weights[v]
			val := values[v]
			for j, r := range subF {
				if j >= wt {
					// Dacă nu alegi v, capacitatea rămasă pentru subarbore este j, tranzitează direct din r=subF[j]
					// Dacă alegi v, capacitatea rămasă pentru subarbore este j-wt
					f[j] = max(r, subF[j-wt]+val)
				} else {
					// Poți doar să nu alegi
					f[j] = r
				}
			}
			return f
		}

		f0 := dfs(0, -1)
		return f0[maxW] // slices.Max(f0)
	}

	// Varianta a doua · Cu dependențe (nodul părinte trebuie selectat pentru a selecta fiii), interesează doar numărul de noduri
	treeKnapsack := func(g [][]int, a []int) []int {
		var dfs func(int, int) ([]int, int)
		dfs = func(v, fa int) ([]int, int) {
			f := make([]int, len(g)+1)
			f[1] = a[v]
			size := 1
			for _, w := range g[v] {
				if w == fa {
					continue
				}
				fw, sz := dfs(w, v)
				for i := size; i > 0; i-- { // Enumeră selectarea a i noduri în subarborii anteriori (și nodul v). Deoarece nodul rădăcină v trebuie selectat, scriem i > 0 nu i >= 0
					for j, wCj := range fw { // Enumeră selectarea a j noduri în subarborele w
						f[i+j] = max(f[i+j], f[i]+wCj)
					}
				}
				size += sz
			}
			return f[:size+1], size
		}
		f, _ := dfs(0, -1)
		return f
	}

	// 另一种写法
	treeKnapsack = func(g [][]int, a []int) []int {
		var dfs func(int, int) ([]int, int)
		dfs = func(v, fa int) ([]int, int) {
			f := make([]int, len(g)+1)
			// Mai întâi procesează toate subarborii lui v
			size := 0
			for _, w := range g[v] {
				if w == fa {
					continue
				}
				fw, sz := dfs(w, v)
				for i := size; i >= 0; i-- { // Enumeră selectarea a i noduri în subarborii anteriori
					for j, wCj := range fw { // Enumeră selectarea a j noduri în subarborele w
						// +1, lasă loc pentru nodul v care trebuie selectat
						f[i+j+1] = max(f[i+j+1], f[i+1]+wCj)
					}
				}
				size += sz
			}
			// Post-procesare nod v
			// Această abordare se aplică la probleme mai complexe
			// De exemplu, transformă problema în: subarborele a selectat k noduri, beneficiul final este o expresie complexă, cum ar fi f[k+1] = a[v] XOR (cost[v][k] + f[k] * f[k]), doar modifică bucla de mai jos
			// Expresia de mai jos este f[k+1] = a[v] + f[k]
			// Deoarece mai sus s-a deplasat cu 1, în realitate este f[k+1] = a[v] + f[k+1]
			size++
			for i := 1; i <= size; i++ {
				f[i] += a[v] // Nodul v trebuie selectat
			}
			return f[:size+1], size
		}
		f, _ := dfs(0, -1)
		return f
	}

	// Varianta a treia · Cu dependențe (nodul părinte trebuie selectat pentru a selecta fiii)
	// Similar cu varianta a doua, dar obiectele au volum și valoare, array-ul returnat depinde de capacitatea rucsacului
	// Complexitate de timp O(nW)
	// Ilustrare https://loj.ac/d/3144 Backup https://www.luogu.com.cn/article/kq00ov2b
	//
	// Problemă șablon https://loj.ac/p/160
	// Problemă șablon https://www.luogu.com.cn/problem/P1064 NOIP06 Avansat - Planul bugetar al lui Jin Ming
	treeKnapsackWeighted := func(g [][]int, items []struct{ value, weight int }, root, maxW int) int {
		// O implementare creată de mine. Pentru arbori aleatori (sau arbori de înălțime mică), consumă mai puțină memorie și rulează mai repede
		// Valoarea returnată de dfs reprezintă array-ul DP corespunzător prefixului parcurgerii în postordine care se termină în v
		var dfs func(int, int, []int) []int
		dfs = func(v, fa int, preF []int) []int {
			f := slices.Clone(preF) // Nu alege v, sari direct peste subarborele v
			for _, w := range g[v] {
				if w != fa {
					preF = dfs(w, v, preF)
				}
			}
			// După terminarea ciclului, elementele preF plus p.value reprezintă "alegerea v"
			p := items[v]
			for j := maxW; j >= p.weight; j-- {
				f[j] = max(f[j], preF[j-p.weight]+p.value) // Nu alege vs Alege
			}
			return f
		}
		// Cel mult maxW
		f0 := make([]int, maxW+1)
		f := dfs(root, -1, f0)
		return f[maxW]
	}

	// Altă scriere (nerecomandat)
	treeKnapsackWeighted = func(g [][]int, items []struct{ value, weight int }, root, maxW int) int {
		f := make([][]int, 1, len(g))
		f[0] = make([]int, maxW+1) // Cel mult
		var dfs func(int, int) int
		dfs = func(v, fa int) int {
			size := 1
			for _, w := range g[v] {
				if w != fa {
					size += dfs(w, v)
				}
			}
			fv := slices.Clone(f[len(f)-size]) // Nu alege v
			p := items[v]
			lastF := f[len(f)-1] // Alege v
			for j := maxW; j >= p.weight; j-- {
				fv[j] = max(fv[j], lastF[j-p.weight]+p.value)
			}
			f = append(f, fv)
			return size
		}
		dfs(root, -1)
		return f[len(f)-1][maxW] // DP-ul nodului rădăcină este calculat ultimul
	}

	/* 划分型 DP ① 最优分割
	LC132 https://leetcode.cn/problems/palindrome-partitioning-ii/
	- 至多 k 个 https://codeforces.com/problemset/problem/137/D
	https://codeforces.com/problemset/problem/1005/D 1500
	https://codeforces.com/problemset/problem/1714/D 1600 允许重叠 输出方案
	https://codeforces.com/problemset/problem/825/F 2400 KMP
	https://www.luogu.com.cn/problem/P1874
	https://www.luogu.com.cn/problem/P2627 需要优化
	*/
	splitDP := func(a, vals []int) {
		st := newSparseTable(vals, func(a, b int) int { return min(a, b) })
		// 左闭右开
		cost := func(l, r int) int {
			return st.query(l, r) + r - l
		}

		n := len(a)
		f := make([]int, n+1)     // f[i] reprezintă valoarea optimă a a[:i]
		for i := 1; i <= n; i++ { // Capătul deschis drept al subarray-ului
			f[i] = math.MaxInt
			for l := i - 1; l >= 0; l-- { // Enumerează capătul închis stâng al subarray-ului
				f[i] = min(f[i], f[l]+cost(l, i))
			}
		}
	}

	/* DP de tip Partiționare ② Restricție pe numărul de segmente
	Împarte array-ul în exact (sau cel mult) k subarray-uri continue, caută valoarea optimă legată de aceste subarray-uri
	În general se definește f[i][j] care reprezintă soluția optimă obținută prin împărțirea a[:j] în i subarray-uri continue
	În acest caz se poate enumera punctul stâng L al ultimului subarray, se face tranziția de la f[i-1][L] la f[i][j], și se consideră influența a[L:j] asupra soluției optime
	Complexitate de timp (după optimizare spațiu) este O((n-k*sz)k)
	Unele probleme pot fi optimizate cu WQS binar (sau inegalitatea patrulaterului)
	https://leetcode.cn/problems/sum-of-k-subarrays-with-length-at-least-m/ Transformare expresie
	https://leetcode.cn/problems/minimum-operations-to-make-elements-within-k-subarrays-equal/
	https://codeforces.com/problemset/problem/1969/C 1700
	https://codeforces.com/problemset/problem/137/D 1900 Afișare soluție concretă
	- LC1278 https://leetcode.cn/problems/palindrome-partitioning-iii/
	https://codeforces.com/problemset/problem/643/C 2400 Optimizare cu panta
	https://codeforces.com/problemset/problem/822/E 2400 Două secvențe, proiectare stări, metoda tabelului
	https://codeforces.com/problemset/problem/321/E 2600
	https://codeforces.com/problemset/problem/797/F 2600
	https://www.luogu.com.cn/problem/P2679 2023.11.30 茶
	EXTRA: Elemente adiacente legate LC3538 https://leetcode.cn/problems/merge-operations-for-minimum-travel-time/
	*/
	splitDPWithLimit := func(a, vals []int, k, sz int) int {
		st := newSparseTable(vals, func(a, b int) int { return min(a, b) })
		// Stânga închis, dreapta deschis
		cost := func(l, r int) int {
			return st.query(l, r) + r - l
		}

		// Selectează exact k subarray-uri, fiecare subarray are lungimea exact sz, costul este cost(i,j), stânga închis dreapta deschis
		// Dacă nu există restricție de lungime, se consideră sz=1
		n := len(a)
		f := make([][]int, k+1)
		for i := range f {
			f[i] = make([]int, n+1)
		}
		for i := 1; i <= k; i++ {
			f[i][i*sz-1] = 1e18
			// Lasă spațiu suficient la stânga și dreapta pentru alte subarray-uri
			for j := i * sz; j <= n-(k-i)*sz; j++ { // Capătul deschis drept al subarray-ului
				// Nu selectezi a[i] => f[i][j-1]
				// Selectezi a[i]   => f[i-1][l] + cost(l, j)    Subarray-ul este [l, j)
				l := j - sz
				f[i][j] = min(f[i][j-1], f[i-1][l]+cost(l, j))
			}
		}
		return f[k][n]
	}

	/* DP pe Intervale
	În general, tranziția este fuzionarea intervalelor sau descompunerea intervalelor
	Șabloane https://www.luogu.com.cn/blog/BreakPlus/ou-jian-dp-zong-jie-ti-xie

	Rezolvă proprietatea optimă despre o secvență, cerând ca soluția optimă a intervalului mare să poată depinde de soluția optimă a intervalului mic
	În general se definește f[i][j] care reprezintă soluția optimă a subarray-ului de la a[i] la a[j]
	LC375 https://leetcode.cn/problems/guess-number-higher-or-lower-ii/
	LC312 Sparge baloane https://leetcode.cn/problems/burst-balloons/
	LC664 Imprimantă https://leetcode.cn/problems/strange-printer/
	LC678 Are și abordare non-DP https://leetcode.cn/problems/valid-parenthesis-string/
	LC1312 Inserare pentru a forma palindrom https://leetcode.cn/problems/minimum-insertion-steps-to-make-a-string-palindrome/ 1787
	- https://www.luogu.com.cn/problem/P1435
	LC3040 https://leetcode.cn/problems/maximum-number-of-operations-with-the-same-score-ii/
	LC1130 https://leetcode.cn/problems/minimum-cost-tree-from-leaf-values/ 1919
	LC1770 https://leetcode.cn/problems/maximum-score-from-performing-multiplication-operations/ 2068
	LC1547 https://leetcode.cn/problems/minimum-cost-to-cut-a-stick/ 2116
	LC1039 Triangulație optimă https://leetcode.cn/problems/minimum-score-triangulation-of-polygon/ 2130
	- Număr de soluții, nu garantează convexitate https://codeforces.com/problemset/problem/437/E 2500
	LC546 Elimină cutii - definiție stare https://leetcode.cn/problems/remove-boxes/ Din perspectiva dificultății CF, această problemă poate fi evaluată 2900 (dificultate LeetCode)
	- Problema originală este Exemplu din Cartea Violet 9-27 https://www.luogu.com.cn/problem/UVA10559 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=17&page=show_problem&problem=1500
	- https://codeforces.com/problemset/problem/1107/E 2400
	LC3018 https://leetcode.cn/problems/maximum-number-of-removal-queries-that-can-be-processed-i/ Problemă pentru membri
	https://atcoder.jp/contests/abc163/tasks/abc163_e Greedy
	Vezi și LPS

	Cea mai scurtă supersecvență de paranteze UVa1626 Exemplu din Cartea Violet 9-10 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=825&page=show_problem&problem=4501
	Includere-excludere https://atcoder.jp/contests/abc106/tasks/abc106_d
	https://codeforces.com/problemset/problem/245/H 1800
	https://codeforces.com/problemset/problem/1509/C 1800
	https://codeforces.com/problemset/problem/149/D 1900
	https://codeforces.com/problemset/problem/607/B 1900 Eliminare palindromuri
	- https://leetcode.cn/problems/palindrome-removal/ LC copiază CF
	- https://codeforces.com/problemset/problem/150/D 2600 Eliminare palindromuri - fiecare lungime are greutate diferită
	Colorare [Șablon] https://codeforces.com/problemset/problem/1114/D 1900
	Eliminare aceeași culoare [Șablon] https://www.luogu.com.cn/problem/P4170
	             https://codeforces.com/problemset/problem/1132/F 2000
	https://codeforces.com/problemset/problem/1025/D 2100 Proiectare stări
	https://codeforces.com/problemset/problem/2074/G 2100
	https://codeforces.com/problemset/problem/1336/C 2200 Proiectare stări
	- https://www.luogu.com.cn/problem/P3205
	https://codeforces.com/problemset/problem/1198/D 2300 DP pe intervale bidimensional
	https://codeforces.com/problemset/problem/1107/E 2400
	https://codeforces.com/problemset/problem/437/E 2500
	https://codeforces.com/problemset/problem/1863/F 2600
	https://atcoder.jp/contests/arc183/tasks/arc183_c 2018=CF2237
	todo https://atcoder.jp/contests/abc159/tasks/abc159_f
	https://blog.csdn.net/weixin_43914593/article/details/106163859 Analiză de specialitate pentru competiții algoritmice (14): Aplicații DP - DP pe intervale
	*/

	// Cea mai lungă subsecvență palindromică (LPS)
	// Adică LCS(s, reverse(s)), dovada vezi https://www.zhihu.com/question/34580085
	// Video explicativ https://www.bilibili.com/video/BV1Gs4y1E7EU/
	// Pentru subșiruri palindromice vezi isPalindrome mai jos sau manacher din strings.go
	// LC516 Problemă șablon https://leetcode.cn/problems/longest-palindromic-subsequence/
	// LC730 Calculează numărul https://leetcode.cn/problems/count-different-palindromic-subsequences/
	// LC1312 https://leetcode.cn/problems/minimum-insertion-steps-to-make-a-string-palindrome/ 1787
	//        - https://www.luogu.com.cn/problem/P1435
	// https://codeforces.com/problemset/problem/335/B Afișare soluție concretă
	// Modifică cel mult k litere https://atcoder.jp/contests/agc021/tasks/agc021_d
	// todo [Necesită revizuire] LPS pe cale în arbore https://codeforces.com/problemset/problem/1771/D 2100
	longestPalindromeSubsequence := func(s string) int {
		n := len(s)
		f := make([][]int, n)
		for i := range f {
			f[i] = make([]int, n)
		}
		for i := n - 1; i >= 0; i-- {
			f[i][i] = 1
			for j := i + 1; j < n; j++ {
				if s[i] == s[j] {
					f[i][j] = f[i+1][j-1] + 2
				} else {
					f[i][j] = max(f[i+1][j], f[i][j-1])
				}
			}
		}
		return f[0][n-1]
	}

	// Numără palindromurile dintr-un interval
	// Returnează un array bidimensional f, f[i][j] reprezintă numărul de palindromuri în s[i:j+1]
	// https://codeforces.com/problemset/problem/245/H
	countPalindromes := func(s string) [][]int {
		n := len(s)
		f := make([][]int, n)
		for i := range f {
			f[i] = make([]int, n)
			f[i][i] = 1
			if i+1 < n && s[i] == s[i+1] {
				f[i][i+1] = 1
			}
		}
		for i := n - 3; i >= 0; i-- {
			for j := i + 2; j < n; j++ {
				if s[i] == s[j] {
					f[i][j] = f[i+1][j-1]
				}
			}
		}
		// Până aici, f[i][j] = 1 înseamnă că s[i:j+1] este palindrom
		for i := n - 2; i >= 0; i-- {
			for j := i + 1; j < n; j++ {
				f[i][j] += f[i][j-1] + f[i+1][j] - f[i+1][j-1] // Includere-excludere
			}
		}
		return f
	}

	// Fuzionarea pietrelor
	// https://atcoder.jp/contests/dp/tasks/dp_n
	// https://ac.nowcoder.com/acm/contest/1043/A https://ac.nowcoder.com/acm/problem/51170
	// Cazul circular https://www.luogu.com.cn/problem/P1880
	// Cazul cu k grămezi adiacente (combinat ①②) LC1000 https://leetcode.cn/problems/minimum-cost-to-merge-stones/ 2423
	mergeStones := func(a []int) int {
		n := len(a)
		sum := make([]int, n+1)
		for i, v := range a {
			sum[i+1] = sum[i] + v
		}
		f := make([][]int, n)
		for i := range f {
			f[i] = make([]int, n)
			for j := range f[i] {
				f[i][j] = 1e9
			}
			f[i][i] = 0
		}
		for sz := 2; sz <= n; sz++ {
			for l := 0; l+sz <= n; l++ {
				r := l + sz - 1
				for i := l; i < r; i++ {
					f[l][r] = min(f[l][r], f[l][i]+f[i+1][r])
				}
				f[l][r] += sum[r+1] - sum[l]
			}
		}
		return f[0][n-1]
	}

	/* DP Circular
	Două strategii de rezolvare:
	Una este să presupunem că se rupe la 0, să calculăm un DP, apoi să forțăm conectarea între 0 și n-1, să calculăm din nou DP, și să luăm extrema dintre cele două
	Cealaltă este lanțul dublat
	Timp de odihnă https://www.luogu.com.cn/problem/P6064 https://www.acwing.com/problem/content/290/
	Transport pe circuit https://www.acwing.com/problem/content/291/
	https://www.luogu.com.cn/problem/P1453
	*/

	/* DP cu Mașină de Stări
	Poate fi înțeles vizual ca DP pe grilă, în general mașina de stări este de tipul 0->1->2, similar cu DP pe grilă unde poți merge doar la dreapta/dreapta-jos
	https://atcoder.jp/contests/dp/tasks/dp_c Problemă pentru începători
	https://atcoder.jp/contests/abc346/tasks/abc346_d
	https://codeforces.com/problemset/problem/327/A 1200
	https://codeforces.com/problemset/problem/1178/B 1300
	https://codeforces.com/problemset/problem/698/A 1400
	https://codeforces.com/problemset/problem/2033/C 1400
	https://codeforces.com/problemset/problem/855/B 1500
	https://codeforces.com/problemset/problem/2069/C 1500
	- LC1955 https://leetcode.cn/problems/count-number-of-special-subsequences/
	https://codeforces.com/problemset/problem/446/A 1600
	https://codeforces.com/problemset/problem/2061/C 1600 也可以线性 DP
	https://codeforces.com/problemset/problem/1826/D 1700 式子变形
	https://codeforces.com/problemset/problem/2052/F 1700 地板镶嵌
	https://codeforces.com/problemset/problem/2029/C 1700
	https://codeforces.com/problemset/problem/2081/A 1800
	https://codeforces.com/problemset/problem/404/D 1900
	https://codeforces.com/problemset/problem/1613/D 1900 爽
	https://codeforces.com/problemset/problem/623/B 2300
	https://codeforces.com/problemset/problem/796/E 2400
	https://codeforces.com/problemset/problem/946/G 2500 LIS
	https://codeforces.com/problemset/problem/1701/E 2500 LCS 变形题
	*/

	/* 分治 DP
	视频讲解 https://www.bilibili.com/video/BV1ne4y177wN/ 第四题
	https://leetcode.cn/contest/tianchi2022/problems/tRZfIV/
	- https://codeforces.com/contest/1442/problem/D
	*/

	/* DP de Joc
	Vezi și games.go
	Tranziție: Maximizează "diferența între sine și adversar"
	图上博弈 https://codeforces.com/problemset/problem/917/B
	LC464 https://leetcode.cn/problems/can-i-win/
	LC486 https://leetcode.cn/problems/predict-the-winner/
	LC877 https://leetcode.cn/problems/stone-game/ https://nanti.jisuanke.com/t/48
	LC913 https://leetcode.cn/problems/cat-and-mouse/
	LC1025 https://leetcode.cn/problems/divisor-game/
	LC1140 https://leetcode.cn/problems/stone-game-ii/
	LC1406 https://leetcode.cn/problems/stone-game-iii/
	CF tag https://codeforces.com/problemset?order=BY_RATING_ASC&tags=dp%2Cgames
	【记忆化搜索模板】https://codeforces.com/problemset/problem/1738/C
	https://www.lanqiao.cn/problems/8051/learning/?contest_id=146
	*/

	/* 概率 DP / 期望 DP
	https://oi-wiki.org/dp/probability/
	https://en.wikipedia.org/wiki/Probability
	https://en.wikipedia.org/wiki/Expected_value
	https://en.wikipedia.org/wiki/Variance
	方差 σ²(x) = sum(x²)/n - (sum(x)/n)²
	todo https://codeforces.com/blog/entry/62690
	 https://codeforces.com/blog/entry/62792
	 https://www.luogu.com.cn/blog/Troverld/gai-shuai-ji-wang-xue-xi-bi-ji
	 生成函数与期望 http://www.matrix67.com/blog/archives/4534

	Secretary problem (Problema secretarei, Regula 37%, Teoria spicului de grâu, Problema întâlnirilor, Problema opririi, Problema culesului la momentul potrivit, Problema zestrei sultanului, Problema peților pretențioși)
	https://en.wikipedia.org/wiki/Secretary_problem
	https://en.wikipedia.org/wiki/Optimal_stopping 最佳停止问题
	https://en.wikipedia.org/wiki/Optional_stopping_theorem

	Aditivitatea așteptării
	https://zhidao.baidu.com/question/259203053.html

	马尔可夫链 Markov chain https://en.wikipedia.org/wiki/Markov_chain
	吸收马尔可夫链 Absorbing Markov chain https://en.wikipedia.org/wiki/Absorbing_Markov_chain
	https://www.bilibili.com/video/BV14y4y1S7ve
	切尔诺夫界 Chernoff bound https://en.wikipedia.org/wiki/Chernoff_bound
	https://leetcode.cn/problems/soup-servings/solutions/1982989/shou-lian-su-du-by-hqztrue-afba/

	鞅与停时定理
	https://en.wikipedia.org/wiki/Martingale_(probability_theory)
	https://en.wikipedia.org/wiki/Stopping_time
	https://zhuanlan.zhihu.com/p/20280190
	https://zhuanlan.zhihu.com/p/721900819
	https://www.cnblogs.com/TinyWong/p/12887591.html 包含一些题目
	https://www.luogu.com.cn/blog/gxy001/yang-yu-ting-shi-ding-li-xue-xi-bi-ji

	DP de Probabilitate
	https://atcoder.jp/contests/dp/tasks/dp_i Problemă de introducere
	- În această problemă, alegerea sau nealegerea nu este decisă de om, ci de probabilitate
	https://codeforces.com/problemset/problem/2125/D 1600 入门题
	https://codeforces.com/problemset/problem/2081/A 1800 转化成概率 DP
	https://codeforces.com/problemset/problem/16/E 1900
	https://codeforces.com/problemset/problem/540/D 1900
	https://codeforces.com/problemset/problem/678/E 2200
	https://codeforces.com/problemset/problem/2028/E 2300
	https://codeforces.com/problemset/problem/258/D 2600
	LC688 https://leetcode.cn/problems/knight-probability-in-chessboard/
	LC808 https://leetcode.cn/problems/soup-servings/
	LC837 https://leetcode.cn/problems/new-21-game/
	LC1227 数学题 https://leetcode.cn/problems/airplane-seat-assignment-probability/
	LC1230 https://leetcode.cn/problems/toss-strange-coins/
	LC1467 https://leetcode.cn/problems/probability-of-a-two-boxes-having-the-same-number-of-distinct-balls/
	剑指 Offer 60 https://leetcode.cn/problems/nge-tou-zi-de-dian-shu-lcof/
	https://www.luogu.com.cn/problem/P2719 用组合数学做

	期望 DP
	https://atcoder.jp/contests/abc280/tasks/abc280_e 入门题
	https://atcoder.jp/contests/abc350/tasks/abc350_e
	- 如果状态转移左右两边都包含 f[i]，则需要移项化简
	https://atcoder.jp/contests/dp/tasks/dp_j
	https://www.luogu.com.cn/problem/P1365 有关连续相同字符长度的期望
	https://www.luogu.com.cn/problem/P4316
	- https://atcoder.jp/contests/abc144/tasks/abc144_f 可以删一条边
	https://www.luogu.com.cn/problem/P1850 好题，注意这句话：所有的申请只能在学期开始前一次性提交。我们不能在计算的过程中，根据当前位置，决策是否申请换课
	https://atcoder.jp/contests/abc326/tasks/abc326_e 后缀和优化
	https://codeforces.com/problemset/problem/2081/A 1800
	https://codeforces.com/problemset/problem/235/B 2000
	https://codeforces.com/problemset/problem/1753/C 2000
	https://codeforces.com/problemset/problem/1778/D 2100
	https://codeforces.com/problemset/problem/908/D 2200
	https://codeforces.com/problemset/problem/1097/D 2200
	https://codeforces.com/problemset/problem/1623/D 2300
	https://codeforces.com/problemset/problem/1824/B2 2300
	https://codeforces.com/problemset/problem/24/D 2400 高斯消元 托马斯算法
	https://codeforces.com/problemset/problem/498/B 2400
	https://codeforces.com/problemset/problem/698/C 2400
	https://codeforces.com/problemset/problem/865/C 2400
	https://codeforces.com/problemset/problem/494/C 2600
	https://codeforces.com/problemset/problem/1172/C2 2600
	https://codeforces.com/problemset/problem/1823/F 2600 树上随机游走
	https://codeforces.com/problemset/problem/183/D 2700
	https://codeforces.com/problemset/problem/850/F 2800 鞅与停时定理
	https://codeforces.com/problemset/problem/1842/G 2800 题解 https://codeforces.com/blog/entry/117640
	https://codeforces.com/problemset/problem/1025/G 3200 鞅与停时定理
	https://codeforces.com/problemset/problem/1349/D 3200 鞅与停时定理
	https://codeforces.com/problemset/problem/1479/E 3500 鞅与停时定理
	https://codingcompetitions.withgoogle.com/kickstart/round/000000000019ff48/00000000003f4dea Kick Start 2020 Round F Yeetzhee
	todo https://leetcode.cn/contest/ubiquant2022/problems/I3Gm2h/
	 https://ac.nowcoder.com/acm/contest/76681/J
	 题单（待整理）https://www.luogu.com/paste/3cp2ob1v

	尾和公式
	E(x) = ∑i*P(x=i) = ∑P(x>=i)
	https://codeforces.com/problemset/problem/1623/D 2300
	https://codeforces.com/problemset/problem/1523/E 2600
	*/

	/* DP cu Compresie de Stări (Bitmask DP)
	Folosit frecvent pentru a trata probleme care conțin permutări etc.
	NOTĂ: Dacă problema nu poate fi împărțită în subprobleme și trebuie să consideri toate cazurile posibile, este probabil o problemă NP-completă

	教你一步步思考状压 DP：从记忆化搜索到递推，附题单
	https://leetcode.cn/problems/beautiful-arrangement/solution/jiao-ni-yi-bu-bu-si-kao-zhuang-ya-dpcong-c6kd/

	状压 DP 本质上就是在集合与集合之间转移，所以一定要能熟练地把集合语言翻译成位运算
	推荐阅读《从集合论到位运算，常见位运算技巧分类总结！》https://leetcode.cn/circle/discuss/CaOJ45/

	浅谈状压 DP https://www.luogu.com.cn/blog/yijan/zhuang-ya-dp
	https://blog.csdn.net/weixin_43914593/article/details/106432695 算法竞赛专题解析（15）：DP应用--状态压缩DP

	https://codeforces.com/problemset/problem/991/D 1500 迷你状压
	https://codeforces.com/problemset/problem/16/E 1900 与概率 DP 结合
	https://codeforces.com/problemset/problem/417/D 1900 基础状压
	https://codeforces.com/problemset/problem/401/D 2000
	https://codeforces.com/problemset/problem/453/B 2000 与质因数分解结合
	https://codeforces.com/problemset/problem/895/C 2000
	https://codeforces.com/problemset/problem/903/F 2200 轮廓线
	https://codeforces.com/problemset/problem/1316/E 2300 与排序贪心结合
	https://codeforces.com/problemset/problem/1955/H 2300
	https://codeforces.com/problemset/problem/698/C 2400 概率
	https://codeforces.com/problemset/problem/744/C 2400 状态设计
	https://codeforces.com/problemset/problem/543/C 2500 状态转移
	https://codeforces.com/problemset/problem/845/F 2500 状态设计 一个格子一个格子地算
	- LCP76 魔法棋盘 https://leetcode.cn/problems/1ybDKD/
	- NOI01 炮兵阵地 https://www.luogu.com.cn/problem/P2704 状态设计 三进制状压（也可以算作枚举子集的子集，三进制子集的子集有 6^m 个）
	- Notă: În general, submulțimile unei mulțimi în baza k au [k*(k+1)/2]^m submulțimi. Deoarece fiecare poziție este independentă, fiecare poziție reprezintă "combinații cu repetiție" de 2 numere alese din k numere, adică C(k+1,2)
	    - Pentru binar, acel 3 din 3^m este numărul de submulțimi ale mulțimii vide 1 + numărul de submulțimi cu un element 2
	- Notă: Acest raționament poate fi extins la submulțimi ale submulțimilor ale submulțimilor ale... numărul de straturi înseamnă câte numere alegi
	https://codeforces.com/problemset/problem/1209/E2 2500 循环移位
	https://codeforces.com/problemset/problem/599/E 2600 树上子集状压
	https://codeforces.com/problemset/problem/662/C 2600 状态设计 也可以 FWT
	- https://atcoder.jp/contests/abc396/tasks/abc396_g
	https://codeforces.com/problemset/problem/1430/G 2600
	https://codeforces.com/problemset/problem/79/D 2800 BFS
	https://codeforces.com/problemset/problem/1152/F2 3000 状态设计 值域 插入法
	https://atcoder.jp/contests/abc142/tasks/abc142_e 基础状压
	https://atcoder.jp/contests/abc359/tasks/abc359_d
	https://www.luogu.com.cn/problem/P1879
	https://www.luogu.com.cn/problem/P5369 状态设计
	LC1125 状压 0-1 背包 https://leetcode.cn/problems/smallest-sufficient-team/
	LCP82 https://leetcode.cn/problems/cnHoX6/ todo
	题单
	https://www.luogu.com.cn/training/215#problems
	https://ac.nowcoder.com/acm/problem/collection/808
	https://ac.nowcoder.com/acm/problem/collection/810

	todo 汉密尔顿路径/回路 Hamiltonian path
	https://en.wikipedia.org/wiki/Hamiltonian_path
	https://en.wikipedia.org/wiki/Hamiltonian_path_problem

	DDP / DP of DP
	f 差分后如果只有 0 和 1，可以考虑状压差分数组
	https://atcoder.jp/contests/abc391/tasks/abc391_g LCS
	- https://www.luogu.com.cn/problem/P10614
	- https://www.luogu.com.cn/problem/P4590
	https://www.luogu.com.cn/problem/P4484 LIS

	Căutarea clicii maxime/setului independent maxim cu memorare vezi graph.go
	*/

	// Notă: DP-ul de permutare arbitrară de mai jos se aplică și la permutări incomplete (permutări de submulțimi), pentru că în procesul de calcul, calculăm și DP-ul pentru permutări de submulțimi

	// DP de Permutare Arbitrară - Adiacență Independentă (Metoda Fill Table)
	// Aplicabil în scenarii unde nu trebuie să știi numărul anterior
	// Complexitatea de timp este de obicei O(n*2^n)
	// Constanta scrierii de mai jos este 1/2
	//
	// 注意：测试发现 TrailingZeros32  421 ms https://codeforces.com/problemset/submission/1886/343783230
	//              TrailingZeros64 1031 ms https://codeforces.com/problemset/submission/1886/343782490
	//
	// LC526 https://leetcode.cn/problems/beautiful-arrangement/
	//    - https://oeis.org/A320843 Number of permutations sigma of {1,2,...,n} such that sigma(i) divides i or i divides sigma(i) for 1 <= i <= n
	// https://atcoder.jp/contests/dp/tasks/dp_o
	// https://atcoder.jp/contests/abc381/tasks/abc381_f 1739=CF2026 状态设计
	// https://atcoder.jp/contests/abc199/tasks/abc199_e 1814=CF2083
	// https://codeforces.com/problemset/problem/377/C 2200 枚举来源
	// https://codeforces.com/problemset/problem/385/D 2200 计算几何
	// https://codeforces.com/problemset/problem/743/E 2200 状态设计
	// https://codeforces.com/problemset/problem/1215/E 2200
	// https://codeforces.com/problemset/problem/1238/E 2200 式子变形
	// https://codeforces.com/problemset/problem/327/E 2300 卡常优化 另一种做法是折半枚举
	// https://codeforces.com/problemset/problem/744/C 2400 状态设计 todo
	// https://codeforces.com/problemset/problem/1886/E 2400 状态设计 打印具体方案
	// https://codeforces.com/problemset/problem/1598/F 2400 合法括号字符串
	// https://codeforces.com/problemset/problem/1550/E 2500 状态设计
	// https://www.luogu.com.cn/problem/P3694 前缀和
	// LC3530 https://leetcode.cn/problems/maximum-profit-from-valid-topological-order-in-dag/ DAG 排列
	permDP := func(a []int, check func(int, int) bool) int {
		n := len(a)
		f := make([]int, 1<<n)
		// Probleme de minim: for i := 1; i < len(f); i++ { f[i] = 1e18 }
		// Unele probleme de maxim: for i := 1; i < len(f); i++ { f[i] = -1 } Consideră -1 ca invalid
		f[0] = 1               // Probleme de numărare
		for s, fs := range f { // 前面选的下标集合是 s
			if fs == 0 { // 剪枝：用在计数题目上
				continue
			}
			i := bits.OnesCount32(uint32(s))
			for cus, lb := len(f)-1^s, 0; cus > 0; cus ^= lb {
				lb = cus & -cus
				ns := s | lb
				// 枚举第 i 个位置填 a[p]
				p := bits.TrailingZeros32(uint32(lb))
				v := a[p]
				if check(i, v) {
					f[ns] = (f[ns] + fs) % mod
				}
			}
		}
		return f[len(f)-1]
	}

	// 任意排列 DP - 相邻相关（刷表法）
	// 适用于需要知道上一个数的场景
	// 时间复杂度通常是 O(n^2*2^n)
	// 下面的写法常数约为 1/4 https://oeis.org/A001815
	// https://codeforces.com/problemset/problem/1950/G 1900
	// https://codeforces.com/problemset/problem/1185/G1 2100
	// https://codeforces.com/problemset/problem/2051/G 2100
	permDP2 := func(a []int, check func(int, int) bool) int {
		n := len(a)
		f := make([][]int, 1<<n)
		for i := range f {
			f[i] = make([]int, n)
			// 求最小值的题目
			//for j := range f[i] { f[i][j] = 1e18 }
		}
		for j := range f[0] {
			f[1<<j][j] = 1 // 排列的第一个数
		}
		for s, fs := range f {
			for _s := uint32(s); _s > 0; _s &= _s - 1 {
				i := bits.TrailingZeros32(_s)
				if fs[i] == 0 { // 剪枝：用于计数题目，或子集排列题目
					continue
				}
				pre := a[i] // 枚举上一个选的数
				for cus, lb := len(f)-1^s, 0; cus > 0; cus ^= lb {
					lb = cus & -cus
					ns := s | lb
					j := bits.TrailingZeros32(uint32(lb))
					cur := a[j] // 枚举当前选的数
					if check(pre, cur) {
						f[ns][j] = (f[ns][j] + fs[i]) % mod
					}
				}
			}
		}
		ans := 0
		for _, fv := range f[len(f)-1] {
			ans = (ans + fv) % mod
		}
		return ans
	}

	// 旅行商问题  travelling salesman problem  TSP
	// 图论中的一个等价形式是：给定一个加权完全图（顶点表示城市，边表示道路，权重是道路的距离），求一权值和最小的哈密尔顿回路。
	// 返回一个 ans 数组，ans[i] 表示从 st 出发，访问完所有位置且最后停在 i 的最短路径（注意可能要特判 i==st 的情况）
	// 做法：定义 f[s][i] 表示已访问的集合为 s，最后一个访问的位置是 i 时的最小花费
	//      则有 f[s|1<<j][j] = min(f[s|1<<j][j], f[s][i]+dist[i][j])
	//      枚举 i 和 j 时可以用 TrailingZeros 来直接枚举每个 1 和 0 的位置
	// https://en.wikipedia.org/wiki/Travelling_salesman_problem
	// https://en.wikipedia.org/wiki/Hamiltonian_path HCP
	//
	// 模板题 https://www.luogu.com.cn/problem/P1171 
	//       https://www.luogu.com.cn/problem/P1433 
	//       回路 https://atcoder.jp/contests/abc180/tasks/abc180_e
	//       https://www.acwing.com/problem/content/93/
	//
	// 额外的起点和终点 https://atcoder.jp/contests/abc301/tasks/abc301_e
	// 略微变形 吃加速药水 https://atcoder.jp/contests/abc274/tasks/abc274_e
	// 恰好访问 m 个点 https://codeforces.com/contest/580/problem/D 1800
	// 变体+打印路径 https://codeforces.com/problemset/problem/8/C 2000
	// 矩阵交换行问题 https://codeforces.com/problemset/problem/1102/F
	// EXTRA: 固定起点终点的问题，视问题情况有两种方法：
	//        添加一个节点 https://stackoverflow.com/questions/14527815/how-to-fix-the-start-and-end-points-in-travelling-salesmen-problem
	//        设置距离 https://stackoverflow.com/questions/36086406/traveling-salesman-tsp-with-set-start-and-end-point
	tsp := func(dist [][]int, st int) []int {
		const inf int = 1e9 // 1e18
		f := make([][]int, 1<<len(dist))
		for i := range f {
			f[i] = make([]int, len(dist))
			for j := range f[i] {
				f[i][j] = inf
			}
		}
		// 如果有多个起点的话就初始化多个 f[1<<st[i]][st[i]] = 0
		// 如果有超级源点 src，那么初始化 f[1<<st[i]][st[i]] = dis[src][st[i]]
		// 如果有超级汇点 dst，最后答案为 min(f[-1][i]+dis[i][dst])
		f[1<<st][st] = 0
		for s, fs := range f {
			// 利用位运算快速求出 s 中 1 的位置 i，以及 s 中 0 的位置 j（通过 s 的补集中的 1 的位置求出）
			for _s := uint32(s); _s > 0; _s &= _s - 1 {
				i := bits.TrailingZeros32(_s)
				if fs[i] == inf {
					continue
				}
				for cus, lb := len(f)-1^s, 0; cus > 0; cus ^= lb {
					lb = cus & -cus
					ns := s | lb
					j := bits.TrailingZeros32(uint32(lb))
					f[ns][j] = min(f[ns][j], fs[i]+dist[i][j])
				}
			}
		}
		return f[len(f)-1]
	}

	// 无向图最长简单路径
	// 输入的 g 是邻接矩阵，第二维度压缩成一个 int
	// https://codeforces.com/contest/1950/problem/G
	longestSimplePath := func(g []int) int {
		n := len(g)
		f := make([][]int, 1<<n)
		for i := range f {
			f[i] = make([]int, n)
		}
		for j := range f[0] {
			f[1<<j][j] = 1
		}
		ans := 1
		for s, fs := range f {
			for _s := uint32(s); _s > 0; _s &= _s - 1 {
				i := bits.TrailingZeros32(_s)
				if fs[i] == 0 {
					continue
				}
				for cus, lb := g[i]&^s, 0; cus > 0; cus ^= lb {
					lb = cus & -cus
					ns := s | lb
					j := bits.TrailingZeros32(uint32(lb))
					f[ns][j] = max(f[ns][j], fs[i]+1)
					ans = max(ans, f[ns][j])
				}
			}
		}
		return ans
	}

	// 无向图简单环数量
	// https://blog.csdn.net/fangzhenpeng/article/details/49078233
	// https://codeforces.com/problemset/problem/11/D
	countCycle := func(g [][]int, n, m int) int {
		ans := 0
		// 取集合 s 的最小值作为起点
		f := make([][]int, 1<<n)
		for i := range f {
			f[i] = make([]int, n)
		}
		for i := 0; i < n; i++ {
			f[1<<i][i] = 1
		}
		for s := range f {
			for v, fs := range f[s] {
				if fs == 0 {
					continue
				}
				for _, w := range g[v] {
					if 1<<w < s&-s {
						continue
					}
					if 1<<w&s == 0 {
						f[s|1<<w][w] += fs
					} else if 1<<w == s&-s {
						ans += fs
					}
				}
			}
		}
		return ans - m/2
	}

	// 枚举子集的子集
	// 复杂度 O(3^n)，证明：元素个数为 k 的集合有 C(n,k) 个，其子集有 2^k 个，故有 ∑_k C(n,k) * 2^k = (2+1)^n = 3^n
	// 例如：f[set] = max{f[set^sub] + sum of sub} for all valid sub
	//
	// 模板题 https://atcoder.jp/contests/dp/tasks/dp_u
	// https://www.luogu.com.cn/problem/P1896 棋盘放 k 个将，不能互相攻击
	// - [1723. 完成所有工作的最短时间](https://leetcode.cn/problems/find-minimum-time-to-finish-all-jobs/) 2284 *子集划分型
	// - [1349. 参加考试的最大学生数](https://leetcode.cn/problems/maximum-students-taking-exam/) 2386
	//    - https://codeforces.com/contest/1926/problem/F
	// - [1681. 最小不兼容性](https://leetcode.cn/problems/minimum-incompatibility/) 2390 有 O(n^2*2^n) 做法
	//    - 相关（不是状压） https://codeforces.com/contest/626/problem/F
	// - [2572. 无平方子集计数](https://leetcode.cn/problems/count-the-number-of-square-free-subsets/) 2420
	//    - 也可以用 01 背包 / 枚举 square-free
	//    - 更快的做法 https://leetcode.cn/problems/count-the-number-of-square-free-subsets/solution/shu-zhi-fan-wei-zai-da-yi-dian-de-hua-ze-56w3/
	//    - 把相同的大质数归类，避免重复选择（分组背包）
	// todo https://codeforces.com/problemset/problem/1556/F 2500
	// 训练指南第一章例题 29，UVa11825 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=226&page=show_problem&problem=2925
	//    - 将 n 个集合分成尽量多组，使得对于每组，组内所有集合的并集等于全集
	// 训练指南第一章例题 32，WF10，UVa1099 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=245&page=show_problem&problem=3540
	// https://codeforces.com/problemset/problem/599/E 2600 树上子集状压 DP
	// https://codeforces.com/problemset/problem/1342/F 3000 状态设计
	// https://atcoder.jp/contests/arc171/tasks/arc171_d 转换 图染色
	// https://www.luogu.com.cn/problem/P10949
	subsubDP := func(a []int) int {
		n := len(a)
		u := 1 << n

		// 预处理每个子集的子集和
		sum := make([]int, u)
		// lcms[0] = 1
		for i, v := range a {
			highBit := 1 << i
			for mask, s := range sum[:highBit] {
				sum[highBit|mask] = s + v // + 可以换成其它运算，例如 gcd lcm 等
			}
		}

		f := make([]int, u)
		for s, fs := range f {
			// 枚举 s 的补集 t 的非空子集
			t := u - 1 ^ s
			for sub := t; sub > 0; sub = (sub - 1) & t {
				ss := s | sub
				f[ss] = max(f[ss], fs+sum[sub])
			}
		}

		// 另一种写法
		for s := range f {
			// 枚举 s 的所有非空子集 sub
			for sub := s; sub > 0; sub = (sub - 1) & s {
				f[s] = max(f[s], f[s^sub]+sum[sub])
			}
		}

		return f[u-1]
	}

	// 至多分成 k 组
	// https://atcoder.jp/contests/abc332/tasks/abc332_e
	subsubDP2 := func(a []int, k int) int {
		n := len(a)
		m := 1 << n
		// 预处理每个子集的子集和
		sum := make([]int, m)
		for i, v := range a {
			highBit := 1 << i
			for mask, s := range sum[:highBit] {
				sum[highBit|mask] = s + v
			}
		}
		f := make([]int, m)
		for i := 1; i < m; i++ {
			f[i] = 1e18
		}
		for range k {
			for s := m - 1; s >= 0; s-- {
				t := m - 1 ^ s
				// 枚举补集的非空子集
				for sub := t; sub > 0; sub = (sub - 1) & t {
					f[s|sub] = min(f[s|sub], f[s]+sum[sub])
				}
				f[s] = 1e18
			}
		}
		return f[m-1]
	}

	// 记忆化写法
	subsubDPMemo := func(a []int) int {
		n := len(a)
		m := 1 << n
		// 预处理每个子集的子集和
		sum := make([]int, m)
		for i, v := range a {
			highBit := 1 << i
			for mask, s := range sum[:highBit] {
				sum[highBit|mask] = s + v
			}
		}
		memo := make([][]int, n)
		for i := range memo {
			memo[i] = make([]int, 1<<m)
			for j := range memo[i] {
				memo[i][j] = -1
			}
		}
		const inf int = 1e9 // 1e18
		var dfs func(int, int) int
		dfs = func(i, set int) (res int) {
			if i == n {
				if set > 0 {
					return inf
				}
				return
			}
			dv := &memo[i][set]
			if *dv != -1 {
				return *dv
			}
			defer func() { *dv = res }()
			res = inf

			// 所有子集
			for sub, ok := set, true; ok; ok = sub != set {
				r := dfs(i+1, set^sub)
				res = min(res, r+sum[sub])
				sub = (sub - 1) & set
			}

			// 或者，所有非空子集
			for sub := set; sub > 0; sub = (sub - 1) & set {
				// 同上
			}

			return
		}
		return dfs(0, 1<<m-1)
	}

	// 高维前缀和 SOS DP (Sum over Subsets)
	// 给一个全集 U，对 U 的所有子集 S，计算 S 的所有子集 T 之和（这个「和」不一定是加法，可以是其它的满足合并性质的统计量，例如 max 等）
	// 特别地，对于计算个数的问题，我们可以对每个子集 S，计算有多少个子集 T 包含于 S（如 CF383E）
	// 核心思路：把 S 的所有子集按照最高位是否为 1 分成两组，每组内部再按照次高位是否为 1 分成两组，依此类推
	// 【讲解】https://leetcode.cn/problems/maximum-product-of-two-integers-with-no-common-bits/solution/mo-ban-gao-wei-qian-zhui-he-sos-dppython-78fz/
	// 可以看这篇文章里面的图 https://codeforces.com/blog/entry/45223
	// 本质理解 https://codeforces.com/blog/entry/72488 Tutorial on Zeta Transform, Mobius Transform and Subset Sum Convolution
	// Some SOS DP Insights https://codeforces.com/blog/entry/105247
	//
	// 入门题 https://cses.fi/problemset/task/1654/
	// 高维差分 https://cses.fi/problemset/task/3141/
	// LC3670 https://leetcode.cn/problems/maximum-product-of-two-integers-with-no-common-bits/
	//    求满足 ai&aj=0 的最大 ai*aj
	// LC2732 https://leetcode.cn/problems/find-a-good-subset-of-the-matrix/
	//    判断是否有两个子集满足 x&y=0 且 idx[x]>=0 且 idx[y]>=0
	// https://codeforces.com/problemset/problem/1554/B 1700 求下标最大次大，与 k 大小无关的写法
	// https://codeforces.com/problemset/problem/165/E 2200
	// https://codeforces.com/problemset/problem/1234/F 2200
	//    求满足 ai&aj=0 的 ai|aj 的二进制 1 的个数的最大值
	//    由于 ai 的补集一定满足和 ai 的 & = 0
	//    所以转换成求每个 ai 的补集的 SOS，维护子集二进制 1 的个数的最大值
	// https://codeforces.com/problemset/problem/1995/D 2300
	// https://codeforces.com/problemset/problem/449/D 2400 容斥 
	// https://codeforces.com/problemset/problem/1523/D 2400
	// https://codeforces.com/problemset/problem/1620/G 2400 容斥
	// https://codeforces.com/problemset/problem/1679/E 2400
	// https://codeforces.com/problemset/problem/1903/D2 2500 状态设计
	// https://codeforces.com/problemset/problem/1208/F 2600
	//    求 ai|(aj&ak) 的最大值，其中 i<j<k
	//    根据 a|b = (^a)&b + a
	//    问题变成 (^ai)&aj&ak + ai 的最大值
	// https://codeforces.com/problemset/problem/383/E 2700 正难则反
	// https://codeforces.com/problemset/problem/772/D 2700
	// https://atcoder.jp/contests/arc100/tasks/arc100_c 最大次大 
	// https://atcoder.jp/contests/arc136/tasks/arc136_d 十进制
	// https://www.hackerearth.com/zh/problem/algorithm/special-pairs-5-3ee6b3fe-3d8a1606/
	//    求 ai&aj=0 的 (i,j) 对数，0<=ai<=1e6
	//    思路和上面类似，转换成求每个 ai 的补集的 SOS
	//    注：另一种解法是求 FWT(cnt)[0]
	// https://www.luogu.com.cn/problem/P6442
	// - LC3757 https://leetcode.cn/problems/number-of-effective-subsequences/
	sosDP := func(a []int) []int {
		// 从子集转移的写法
		// f[S] 表示 a 中是 S 的子集的元素个数，这些元素的 OR 也是 S 的子集
		w := bits.Len(uint(slices.Max(a)))
		f := make([]int, 1<<w)
		for _, v := range a {
			f[v]++ // 初始值
		}
		for i := range w {
			for s := 0; s < 1<<w; s++ {
				s |= 1 << i // 优化：快速跳到 i 位是 1 的 s
				f[s] += f[s^1<<i]
			}
		}

		// 计算子序列个数（包含空子序列）
		pow2 := make([]int, len(a)+1)
		pow2[0] = 1
		for i := 1; i < len(pow2); i++ {
			pow2[i] = pow2[i-1] * 2 % mod
		}
		for i, fv := range f {
			f[i] = pow2[fv] // 如果要非空子序列，这里额外减一
		}

		// 高维差分
		// 从 f[s] 中减去 f[s^1<<i]，得到 OR 恰好等于 S 的子序列个数
		for i := range w {
			for s := 0; s < 1<<w; s++ {
				s |= 1 << i
				f[s] = (f[s] - f[s^1<<i] + mod) % mod
			}
		}

		{
			// 从超集转移的写法
			// f[S] 表示 a 中是 S 的超集的元素个数，这些元素的 AND 也是 S 的超集
			for i := range w {
				for s := 0; s < 1<<w; s++ {
					s |= 1 << i
					f[s^1<<i] += f[s]
				}
			}
		}

		{
			// 维护集合 S 的最大次大子集 T 的写法
			// 对于位运算的题，直接把 a[i] 当作 T
			// https://codeforces.com/problemset/problem/1554/B
			type pair struct{ mx, mx2 int }
			f := make([]pair, 1<<w)
			// f[a[i]] = i ...
			for i := range w {
				for s := 0; s < 1<<w; s++ {
					s |= 1 << i
					p, q := f[s], f[s^1<<i]
					if q.mx > p.mx {
						p.mx2 = max(p.mx, q.mx2)
						p.mx = q.mx
					} else if q.mx > p.mx2 {
						p.mx2 = q.mx
					}
					f[s] = p
				}
			}
		}

		return f
	}

	/* 插头 DP（Plug DP）/ 轮廓线 DP（Broken Profile DP）
	轮廓线：已决策格子和未决策格子的分界线
	陈丹琦《基于连通性状态压缩的动态规划问题》
	训练指南 6.1
	https://oi-wiki.org/dp/plug/（花絮 https://zhuanlan.zhihu.com/p/133761303）
	https://cp-algorithms.com/dynamic_programming/profile-dynamics.html
	图解 https://www.luogu.com.cn/blog/GNAQ/solution-p5056
	An Introduction to Plug DP https://codeforces.com/blog/entry/90841
	todo 大量题目 https://www.luogu.com.cn/blog/efforts-will-pay-off/du-liu-dong-gui-cha-tou-dp
	模板题 https://www.luogu.com.cn/problem/P5056
	https://www.luogu.com.cn/problem/P3272
	https://www.luogu.com.cn/problem/P5074
	https://www.luogu.com.cn/problem/P1933
	https://codeforces.com/problemset/problem/903/F 2200
	LCP4 https://leetcode.cn/problems/broken-board-dominoes/
	*/
	plugDP := func(grids [][]byte) int {
		n, m := len(grids), len(grids[0])
		var endX, endY int
		g := make([][]bool, n)
		for i, row := range grids {
			g[i] = make([]bool, m)
			for j, b := range row {
				if b == '.' {
					g[i][j] = true
					endX, endY = i, j
				}
			}
		}

		// 四进制状态
		get := func(s, k int) int { return s >> (k << 1) & 3 }
		set := func(k, v int) int { return 1 << (k << 1) * v }

		ans := 0
		f := map[int]int{0: 1}
		for i, row := range g {
			tmp := f
			f = make(map[int]int, len(tmp))
			for s, dv := range tmp {
				f[s<<2] = dv // 轮廓线移动到当前行
			}
			for j, empty := range row {
				tmp := f
				f = make(map[int]int, len(tmp))
				for s, dv := range tmp {
					switch x, y := get(s, j), get(s, j+1); {
					case !empty: // 障碍格
						if x == 0 && y == 0 { // 空
							f[s] += dv
						}
					case x == 0 && y == 0: // ┌ 单独形成一对括号
						if j+1 < m && row[j+1] && i+1 < n && g[i+1][j] {
							f[s|set(j, 1)|set(j+1, 2)] += dv
						}
					case x == 0 && y > 0:
						if j+1 < m && row[j+1] { // └
							f[s] += dv
						}
						if i+1 < n && g[i+1][j] { // │
							f[s|set(j, y)^set(j+1, y)] += dv
						}
					case x > 0 && y == 0:
						if j+1 < m && row[j+1] { // ─
							f[s^set(j, x)|set(j+1, x)] += dv
						}
						if i+1 < n && g[i+1][j] { // ┐
							f[s] += dv
						}
					case x == 1 && y == 1: // ┘ 消去 x 和 y，并找到和 y 匹配的右括号，将其改成左括号
						// 注：这里和下边的 k 的位置可以事先预处理出来
						for k, c := j+2, 1; ; k++ {
							if t := get(s, k); t == 1 {
								c++
							} else if t == 2 {
								if c--; c == 0 {
									f[s^set(j, x)^set(j+1, y)^set(k, 3)] += dv // 将 2 改成 1 要异或 3
									break
								}
							}
						}
					case x == 2 && y == 2: // ┘ 消去 x 和 y，并找到和 x 匹配的左括号，将其改成右括号
						for k, c := j-1, 1; ; k-- {
							if t := get(s, k); t == 2 {
								c++
							} else if t == 1 {
								if c--; c == 0 {
									f[s^set(j, x)^set(j+1, y)^set(k, 3)] += dv // 将 1 改成 2 要异或 3
									break
								}
							}
						}
					case x == 2 && y == 1: // ┘ 消去右括号和左括号，连接两个插头
						f[s^set(j, x)^set(j+1, y)] += dv
					default: // ┘ x == 1 && y == 2
						// 此时封闭整个路径，这只应当发生在最后一个合法格子上
						if i == endX && j == endY {
							ans += dv
						}
					}
				}
			}
		}
		// 若需要取模则中间记得取模（若结果不大可以仅在循环结束时取模）
		return ans
	}

	/* 数位 DP
	v1.0 模板视频讲解 https://www.bilibili.com/video/BV1rS4y1s721/?t=19m36s
	v2.0 模板视频讲解 https://www.bilibili.com/video/BV1Fg4y1Q7wv/?t=31m28s
	https://zhuanlan.zhihu.com/p/348851463
	https://www.bilibili.com/video/BV1MT4y1376C

	启蒙题（不是数位 DP）https://codeforces.com/problemset/problem/2121/E 1500
	入门题 https://atcoder.jp/contests/abc154/tasks/abc154_e
	      https://atcoder.jp/contests/dp/tasks/dp_s
	      https://codeforces.com/problemset/problem/1036/C
	二进制 1 的个数恰为 k 的数字个数 https://codeforces.com/problemset/problem/431/D https://www.acwing.com/problem/content/1083/
	是 m 的倍数且偶数位为 d 且奇数位不为 d 的数字个数 https://codeforces.com/problemset/problem/628/D
	所有数字均出现偶数次的数字个数 https://codeforces.com/problemset/problem/855/E
	相邻数字约束 SC09 https://www.luogu.com.cn/problem/P2657
	数位统计
	- 入门题 [2719. 统计整数数目](https://leetcode.cn/problems/count-of-integers/)（[题解](https://leetcode.cn/problems/count-of-integers/solution/shu-wei-dp-tong-yong-mo-ban-pythonjavacg-9tuc/)）
	- [788. 旋转数字](https://leetcode.cn/problems/rotated-digits/)（[题解](https://leetcode.cn/problems/rotated-digits/solution/by-endlesscheng-9b96/)）
	- [902. 最大为 N 的数字组合](https://leetcode.cn/problems/numbers-at-most-n-given-digit-set/)（[题解](https://leetcode.cn/problems/numbers-at-most-n-given-digit-set/solution/shu-wei-dp-tong-yong-mo-ban-xiang-xi-zhu-e5dg/)）1990
	    - 贪心：求 <= N 的最大数
	- [233. 数字 1 的个数](https://leetcode.cn/problems/number-of-digit-one/)（[题解](https://leetcode.cn/problems/number-of-digit-one/solution/by-endlesscheng-h9ua/)）
	- [面试题 17.06. 2 出现的次数](https://leetcode.cn/problems/number-of-2s-in-range-lcci/)（[题解](https://leetcode.cn/problems/number-of-2s-in-range-lcci/solution/by-endlesscheng-x4mf/)）
	    - 0~9 的个数 https://www.luogu.com.cn/problem/P2602
	    - http://acm.hdu.edu.cn/showproblem.php?pid=3555
	    - http://acm.hdu.edu.cn/showproblem.php?pid=2089
	- [600. 不含连续 1 的非负整数](https://leetcode.cn/problems/non-negative-integers-without-consecutive-ones/)（[题解](https://leetcode.cn/problems/non-negative-integers-without-consecutive-ones/solution/by-endlesscheng-1egu/)）
	- [2376. 统计特殊整数](https://leetcode.cn/problems/count-special-integers/)（[题解](https://leetcode.cn/problems/count-special-integers/solution/shu-wei-dp-mo-ban-by-endlesscheng-xtgx/)）2120
	- [1012. 至少有 1 位重复的数字](https://leetcode.cn/problems/numbers-with-repeated-digits/)（[题解](https://leetcode.cn/problems/numbers-with-repeated-digits/solution/by-endlesscheng-c5vg/)）2230
	- [357. 统计各位数字都不同的数字个数](https://leetcode.cn/problems/count-numbers-with-unique-digits/)
	- [3007. 价值和小于等于 K 的最大数字](https://leetcode.cn/problems/maximum-number-that-sum-of-the-prices-is-less-than-or-equal-to-k/) 2258
	    - 有更简单的做法，见 https://leetcode.cn/problems/maximum-number-that-sum-of-the-prices-is-less-than-or-equal-to-k/solutions/2603673/er-fen-da-an-shu-wei-dpwei-yun-suan-pyth-tkir/
	- [2827. 范围中美丽整数的数目](https://leetcode.cn/problems/number-of-beautiful-integers-in-the-range/) 2324
	    - 整除 https://atcoder.jp/contests/abc317/tasks/abc317_f
	    - [SCOI2009] windy 数 https://www.luogu.com.cn/problem/P2657
	- [2999. 统计强大整数的数目](https://leetcode.cn/problems/count-the-number-of-powerful-integers/) 2351
	- [2801. 统计范围内的步进数字数目](https://leetcode.cn/problems/count-stepping-numbers-in-range/) 2367
	- [1397. 找到所有好字符串](https://leetcode.cn/problems/find-all-good-strings/) 2667
		- https://www.luogu.com.cn/problem/P3193
		- https://atcoder.jp/contests/abc295/tasks/abc295_f
		- 与 AC 自动机结合 https://ac.nowcoder.com/acm/problem/20366
	- [1215. 步进数](https://leetcode.cn/problems/stepping-numbers/)（会员题）
	- [1067. 范围内的数字计数](https://leetcode.cn/problems/digit-count-in-range/)（会员题） *LC233
	- [1742. 盒子中小球的最大数量](https://leetcode.cn/problems/maximum-number-of-balls-in-a-box/) *非暴力做法 枚举数位和+DP
	- [2843. 统计对称整数的数目](https://leetcode.cn/problems/count-symmetric-integers/) *非暴力做法
	https://codeforces.com/contest/2121/problem/E 只用到了思想，无需记忆化
	https://codeforces.com/contest/1710/problem/C
	数位和 https://leetcode.cn/problems/count-largest-group/
	数位和 https://www.luogu.com.cn/problem/P4999
	数位和 digsum(n)|n https://www.luogu.com.cn/problem/P4127
	- https://atcoder.jp/contests/abc336/tasks/abc336_e
	- https://ac.nowcoder.com/acm/contest/28262/E
	- D 的倍数 https://atcoder.jp/contests/tdpc/tasks/tdpc_number
	数位和是最后一位的倍数 https://www.lanqiao.cn/problems/5891/learning/?contest_id=145
	数位乘积不超过 k https://atcoder.jp/contests/abc208/tasks/abc208_e
	数位乘积个数 (n*(n+1)/2)^2 = O(n^4) https://oeis.org/A000537
	- 详细公式推导 https://leetcode.cn/problems/count-beautiful-numbers/solutions/3613931/mo-ban-shu-wei-dp-v21pythonjavacgo-by-en-fdzz/
	https://atcoder.jp/contests/abc194/tasks/abc194_f 2197=CF2373 恰好用到了 k 个不同数位
	https://codeforces.com/problemset/problem/1245/F 2300 二维（互相独立）
	https://codeforces.com/problemset/problem/1670/F 2400
	- 类似套路 https://leetcode.cn/problems/find-sum-of-array-product-of-magical-sequences/
	https://codeforces.com/problemset/problem/55/D 2500 被每个非零数位都整除的数字个数
	https://codeforces.com/problemset/problem/95/D 2500 考虑 memo 的复用
	https://codeforces.com/problemset/problem/1710/C 2500
	https://codeforces.com/problemset/problem/908/G 2800 排序后的数字之和
	- 相似题目 https://codeforces.com/problemset/problem/2104/F
	https://codeforces.com/problemset/problem/497/E 2900
	https://codeforces.com/gym/104337/problem/B 【妙】数位众数，把 freq 排序作为 key
	https://atcoder.jp/contests/arc133/tasks/arc133_d 2658 【转换】选两个不超过 U 的数，满足异或和为 target
	https://www.luogu.com.cn/problem/P6669 两个上界约束
	- https://www.luogu.com.cn/problem/P8688
	- https://codeforces.com/problemset/problem/582/D 3300 模数为 p^a
	https://lightoj.com/problem/investigation
	http://acm.hdu.edu.cn/showproblem.php?pid=4507
	http://acm.hdu.edu.cn/showproblem.php?pid=3886
	http://acm.hdu.edu.cn/showproblem.php?pid=6796
	注：一些第 k 小的题目需要与二分结合，或者用试填法（见后面的 kth666）
	https://atcoder.jp/contests/arc173/tasks/arc173_a 也可以用九进制
	todo 套题 https://www.luogu.com.cn/blog/s-r-f/oi-bi-ji-shuo-wei-dp-ge-ji-dui-shuo-wei-dp-di-yi-dian-li-xie
	todo 套题 https://codeforces.com/blog/entry/53960
	对称
	LC248 https://leetcode.cn/problems/strobogrammatic-number-iii/
	LC1088 https://leetcode.cn/problems/confusing-number-ii/ 2077

	思维扩展
	https://codeforces.com/problemset/problem/946/E 2200 重排成回文串
	*/

	// 上下界数位 DP · 计数型 （v2.1 模板）
	// 比如统计恰好包含 target 个 0 的数字个数，需要区分【前导零】和【数字中的零】，前导零不能计入，而数字中的零需要计入
	// 由于 limitLow && i < diffLH 等价于 !isNum，所以 isNum 是多余的
	//
	// TIPS：如果题目要求计算 < high 的方案数（high 是个字符串），
	//       可以在递归到 i=n 时，判断 limitHigh 是否为 true，如果是 true 则表示填入的数字等于 high，返回 0
	// 举例 https://atcoder.jp/contests/abc387/tasks/abc387_c
	// 代码 https://atcoder.jp/contests/abc387/submissions/61401082
	digitDP := func(low, high int, target int) int {
		// 如果没有下界，可以初始化 lowS = "0" 或者 "1"
		lowS := strconv.Itoa(low)
		highS := strconv.Itoa(high)
		n := len(highS)
		diffLH := n - len(lowS)
		memo := make([][]int, n)
		for i := range memo {
			memo[i] = make([]int, target+1)
			for j := range memo[i] {
				memo[i][j] = -1
			}
		}

		var dfs func(int, int, bool, bool) int
		dfs = func(i, cnt0 int, limitLow, limitHigh bool) (res int) {
			// 不合法
			if cnt0 > target {
				return 0
			}
			if i == n {
				// 不合法
				if cnt0 < target {
					return 0
				}
				// 合法
				return 1
			}
			if !limitLow && !limitHigh {
				dv := &memo[i][cnt0]
				if *dv >= 0 {
					return *dv
				}
				defer func() { *dv = res }()
			}

			lo := 0
			if limitLow && i >= diffLH {
				lo = int(lowS[i-diffLH] - '0')
			}
			hi := 9 // 十进制
			if limitHigh {
				hi = int(highS[i] - '0')
			}

			d := lo
			// 如果前导零不影响答案，可以去掉这个 if block
			if limitLow && i < diffLH {
				// 不填数字，参数不变
				res = dfs(i+1, cnt0, true, false)
				d = 1
			}

			//preNum := !limitLow || i > diffLH // 前面是否填了数字
			for ; d <= hi; d++ {
				c0 := cnt0
				if d == 0 {
					c0++
				}
				res += dfs(i+1, c0,
					limitLow && d == lo, limitHigh && d == hi)
				res %= mod
			}
			return
		}
		ans := dfs(0, 0, true, true)
		return ans
	}

	//（旧版写法）做两次记忆化搜索（或者题目只需要考虑上界）
	digitDP2 := func(low, high string, k int) int {
		calc := func(s string) int {
			// 注：如果参数太多可以用 map
			memo := make([][]int, len(s))
			for i := range memo {
				memo[i] = make([]int, k)
				for j := range memo[i] {
					memo[i][j] = -1
				}
			}

			// 第一种写法（前导零不影响答案）
			var f func(int, int, bool) int
			f = func(i, sum int, isLimit bool) (res int) {
				if i == len(s) {
					if sum > 0 {
						return
					}
					return 1
				}
				if !isLimit {
					dv := &memo[i][sum]
					if *dv >= 0 {
						return *dv
					}
					// *dv + sum*int(math.Pow10(len(s)-i))
					defer func() { *dv = res }()
				}

				up := 9 // 25
				if isLimit {
					up = int(s[i] - '0') // 'a'
				}

				for d := range up + 1 {
					res += f(i+1, (sum+d)%k, isLimit && d == up)
				}
				res %= mod
				return
			}
			//res := f(0, 0, true)

			// 第二种写法（前导零影响答案）
			// 对于需要判断/禁止前导零的情况，可以加一个额外的维度 isNum，表示已经填入了数字（没有前导零的合法状态），最后 p=n 的时候可以根据情况返回 1 或者 0
			// 例如 https://codeforces.com/contest/855/submission/125651587
			// 以下代码以 https://www.luogu.com.cn/problem/P2657 为例
			var dfs func(int, int, bool, bool) int
			dfs = func(i int, pre int, isLimit, isNum bool) (res int) {
				if i == len(s) {
					if !isNum {
						return 0
					}
					return 1
				}
				if !isLimit && isNum {
					dv := &memo[i][pre]
					if *dv >= 0 {
						return *dv
					}
					defer func() { *dv = res }()
				}

				up := 9 // 25
				if isLimit {
					up = int(s[i] - '0') // - 'a'
				}

				d := 0
				if !isNum {
					res += dfs(i+1, pre, false, false)
					d = 1
				}
				for ; d <= up; d++ {
					//if ... {
					//	continue
					//}
					res += dfs(i+1, pre+d /* nextD */, isLimit && d == up, true)
					res %= mod
				}
				return
			}
			res := dfs(0, 0, true, false)
			return res
		}
		ansHigh := calc(high) // 上界
		ansLow := calc(low)   // 下界（注意下面单独特判 low）
		ans := ansHigh - ansLow
		ans = (ans%mod + mod) % mod

		// low 是否算上
		lowIsValid := true
		for i := 1; i < len(low); i++ {
			pre, cur := int(low[i-1]), int(low[i])
			if abs(pre-cur) != 1 { // 不合法
				lowIsValid = false
				break
			}
		}
		if lowIsValid {
			ans++
		}
		ans = (ans%mod + mod) % mod
		return ans
	}

	// DP pe Cifre cu limite superioare și inferioare · Tip sumă (șablon v2.1)
	// Fiecare element x are o valoare corespunzătoare f(x), de exemplu f(x) = x, sau f(x) = numărul de vârfuri și văi în x
	// Returnează suma totală a valorilor tuturor elementelor din [low, high]
	// https://codeforces.com/problemset/problem/1073/E 2300
	// LC3753 https://leetcode.cn/problems/total-waviness-of-numbers-in-range-ii/
	digitDPContribution := func(low, high int, k int) int {
		lowS := strconv.Itoa(low)
		highS := strconv.Itoa(high)
		n := len(highS)
		diffLH := n - len(lowS)
		type pair struct{ cnt, sum int }
		memo := make([][]pair, n)
		for i := range memo {
			memo[i] = make([]pair, 1<<10)
			for j := range memo[i] {
				memo[i][j].cnt = -1
			}
		}

		var dfs func(int, int, bool, bool) pair
		dfs = func(i, mask int, limitLow, limitHigh bool) (res pair) {
			if i == n {
				// Dacă nu e valid, returnează direct

				// Valid
				return pair{1, 0}
			}
			if !limitLow && !limitHigh {
				dv := &memo[i][mask]
				if dv.cnt >= 0 {
					return *dv
				}
				defer func() { *dv = res }()
			}

			lo := 0
			if limitLow && i >= diffLH {
				lo = int(lowS[i-diffLH] - '0')
			}
			hi := 9 // Zecimal
			if limitHigh {
				hi = int(highS[i] - '0')
			}

			d := lo
			// Dacă zerourile de început nu influențează răspunsul, poți elimina acest if block
			if limitLow && i < diffLH {
				// Nu completăm cifra, parametrii rămân neschimbați
				res = dfs(i+1, mask, true, false)
				d = 1
			}

			for ; d <= hi; d++ {
				newMask := mask | 1<<d
				if bits.OnesCount(uint(newMask)) > k { // Nevalid
					continue
				}
				sub := dfs(i+1, newMask,
					limitLow && d == lo, limitHigh && d == hi)
				res.cnt = (res.cnt + sub.cnt) % mod
				res.sum = (res.sum + sub.sum) % mod
				// dacă d este valid
				{
					//v := 1
					v := d * int(math.Pow10(n-1-i)) % mod
					res.sum = (res.sum + v*sub.cnt) % mod
				}
			}
			return
		}
		ans := dfs(0, 0, true, true).sum
		return ans
	}

	// Scenarii care pot fi calculate doar de la cifra de rang inferior la cea superioară
	// Constrângerile pentru fiecare cifră nu sunt independente, implică împrumut și zerouri de început
	// https://leetcode.cn/problems/count-no-zero-pairs-that-sum-to-n/
	digitDPRightToLeft := func(highS string) int {
		twoSumWays := func(target int) int {
			return max(min(target-1, 19-target), 0) // 保证结果非负
		}
		isNeg := func(x int) int {
			if x < 0 {
				return 1
			}
			return 0
		}

		m := len(highS)
		memo := make([][2][2]int, m)

		// borrowed = 1 înseamnă că am împrumutat 1 de la cifra inferioară (i+1)
		// isNum = 1 înseamnă că cifrele completate anterior nu au zerouri de început pentru ambele numere
		var dfs func(int, int, int) int
		dfs = func(i, borrowed, isNum int) (res int) {
			if i < 0 {
				// borrowed trebuie să fie 0
				return borrowed ^ 1
			}

			p := &memo[i][borrowed][isNum]
			if *p > 0 {
				return *p - 1
			}
			defer func() { *p = res + 1 }() // Garantează că conținutul salvat este pozitiv

			d := int(highS[i]-'0') - borrowed

			// Cazul unu: ambele cifre sunt diferite de 0
			if isNum > 0 {
				res = dfs(i-1, 0, 1) * twoSumWays(d)     // Nu împrumutăm 1 de la cifra superioară
				res += dfs(i-1, 1, 1) * twoSumWays(d+10) // Împrumutăm 1 de la cifra superioară
			}

			// Cazul doi: una dintre cifre este zero de început
			if i < m-1 { // Nu poate fi cifra cea mai de jos
				if d != 0 {
					// Dacă d < 0, trebuie să împrumutăm 1 de la cifra superioară
					// Dacă isNum = 1, datorită simetriei, numărul de scheme trebuie înmulțit cu 2
					res += dfs(i-1, isNeg(d), 0) * (isNum + 1)
				} else if i == 0 { // Ambele cifre sunt 0, avem soluție doar când i = 0
					res++
				}
			}

			res %= mod
			return
		}

		ans := dfs(m-1, 0, 1)
		return ans
	}

	// Alt caz
	// https://codeforces.com/problemset/problem/1670/F
	digitDPRightToLeft2 := func(high, k int) int {
		m := bits.Len(uint(high))
		dp := make([][][2]int, m)
		for i := range dp {
			dp[i] = make([][2]int, k)
			for j := range dp[i] {
				dp[i][j] = [2]int{-1, -1}
			}
		}
		var f func(int, int, int) int
		f = func(i, s, lessEq int) (res int) {
			if i == m {
				return lessEq
			}

			p := &dp[i][s][lessEq]
			if *p >= 0 {
				return *p
			}
			defer func() { *p = res }()

			for v := range 2 {
				newS := s
				// ...

				le := 0
				if v < high>>i&1 {
					le = 1
				} else if v == high>>i&1 {
					le = lessEq
				}
				res += f(i+1, newS, le)
				res %= mod
			}
			return
		}
		return f(0, 0, 1)
	}

	// DP pe Cifre Bidimensional
	// https://www.luogu.com.cn/problem/P6669
	//  - https://www.luogu.com.cn/problem/P8688 需要优化
	//  - https://codeforces.com/problemset/problem/582/D 3300 模数为 p^a
	digitDP2D := func(n, m int) int {
		m = min(m, n) // Garantează că m <= n
		// ! Se cere ca 0 <= i <= n și 0 <= j <= min(i, m)
		// ! Se cere ca zerourile de început să nu influențeze răspunsul

		highN := strconv.Itoa(n)
		highM := strconv.Itoa(m)
		highM = strings.Repeat("0", len(highN)-len(highM)) + highM // Adaugă zerouri de început, aliniază la dreapta cu highN

		// Dacă map este lent, poți folosi int array + array vis
		// Notă: Dacă vrei să folosești memo global, poți memoiza p, greater, limitI
		type args struct {
			p, xorSum  int
			b1, b2, b3 bool
		}
		memo := map[args]int{}
		var dfs func(int, int, bool, bool, bool) int
		dfs = func(p int, xorSum int, limitN, limitM, limitI bool) (res int) {
			if p == len(highN) {
				if xorSum == 0 { // Numără perechile (i,j) unde XOR-ul cifrelor este 0, adică XOR-ul cifrelor lui i XOR XOR-ul cifrelor lui j = 0
					return 1
				}
				return 0
			}
			t := args{p, xorSum, limitN, limitM, limitI}
			if v, ok := memo[t]; ok {
				return v
			}

			hi := 9
			if limitN {
				hi = int(highN[p] - '0')
			}
			hi2 := 9
			if limitM {
				hi2 = int(highM[p] - '0')
			}

			for i := 0; i <= hi; i++ {
				// Dacă anterior a apărut situația j < i, atunci cifra curentă nu este limitată de i, altfel nu poate depăși i
				for j := 0; j <= hi2 && (!limitI || j <= i); j++ {
					res += dfs(p+1, xorSum^i^j, limitN && i == hi, limitM && j == hi2, limitI && j == i)
				}
			}
			res %= mod
			memo[t] = res
			return
		}
		ans := dfs(0, 0, true, true, true)
		return ans
	}

	// Metoda prin completare tentativă
	// Al k-lea număr care conține 3 de 6 consecutivi https://www.acwing.com/problem/content/312/
	kth666 := func(k int) (ans []byte) {
		// f[i][3] reprezintă numărul de "numere diavolești" formate din i cifre
		// f[i][j] (j<3) reprezintă numărul de "numere non-diavolești" formate din i cifre, care încep cu j șase consecutivi
		const mx = 30  // Limita superioară a lungimii
		const cont = 3 // 3 cifre consecutive satisfac condiția
		f := [mx][cont + 1]int{}
		f[0][0] = 1
		for i := 1; i < mx; i++ {
			for j := 0; j < cont; j++ {
				f[i][0] += f[i-1][j] * 9 // Fără 6 la început, tranziție directă (9 numere în 0-9 excluzând 6)
				f[i][j+1] = f[i-1][j]    // Începe cu j+1 șase, următorul are j șase
			}
			f[i][cont] += f[i-1][cont] * 10
		}

		const tarDigit byte = '6'
		n := 1
		for f[n][cont] < k {
			n++
		}
		has := 0
		for i := 1; i <= n; i++ {
			for digit := byte('0'); digit <= '9'; digit++ { // Încercăm să completăm cifra curentă
				need := cont
				if has == cont {
					need = 0
				} else if digit == tarDigit {
					need = cont - 1 - has
				}
				sum := 0
				for j := need; j <= cont; j++ {
					sum += f[n-i][j]
				}
				if sum >= k { // Completăm
					ans = append(ans, digit)
					if has < cont {
						if digit == tarDigit {
							has++
						} else {
							has = 0
						}
					}
					break
				}
				k -= sum
			}
		}
		return
	}

	/* Înmulțire prin Dublare (Binary Lifting)
	https://oi-wiki.org/basic/binary-lifting/
	https://atcoder.jp/contests/arc060/tasks/arc060_c 入门题
	- LC3534 https://leetcode.cn/problems/path-existence-queries-in-a-graph-ii/ 重新编号（下标映射）
	https://codeforces.com/problemset/problem/1516/D 2100
	https://codeforces.com/problemset/problem/1175/E 2200
	- 相似题目 https://www.luogu.com.cn/problem/P4155
	https://codeforces.com/problemset/problem/147/B 2500
	https://www.luogu.com.cn/problem/P3509 快速幂倍增
	https://www.luogu.com.cn/problem/P7167 喷泉模型 单调栈 点权
	https://www.luogu.com.cn/problem/P1613 类似 Floyd 枚举中间点
	https://www.luogu.com.cn/problem/P4155 环形
	https://www.luogu.com.cn/problem/P3147 合并数字
	https://www.luogu.com.cn/problem/P5465 [PKUSC2018] 星际穿越
	https://www.luogu.com.cn/problem/P1081 开车旅行
	https://www.acwing.com/problem/content/296/ 计算重复
	*/
	binaryLifting := func(left []int) {
		// Exemplu bazat pe https://atcoder.jp/contests/arc060/tasks/arc060_c + https://leetcode.cn/problems/path-existence-queries-in-a-graph-ii/
		n := len(left)
		const mx = 17 // bits.Len(uint(n))
		pa := make([][mx]int, n)
		for i, l := range left {
			pa[i][0] = l // De la i spre stânga, cel mai departe putem sări la l
		}
		for i := range mx - 1 {
			for x := range pa {
				p := pa[x][i]
				pa[x][i+1] = pa[p][i]
			}
		}

		// Numărul minim de salturi de la r la o poziție <= l
		minJumps := func(l, r int) (res int) {
			if l == r {
				return
			}
			if l > r {
				l, r = r, l
			}
			for k := mx - 1; k >= 0; k-- {
				p := pa[r][k]
				if p > l {
					r = p
					res |= 1 << k
				}
			}
			// Atenție: după terminarea buclei trebuie să sărim încă o dată
			r = pa[r][0]
			res++
			if r > l {
				return -1
			}
			return
		}

		// Poziția cea mai îndepărtată după k salturi la stânga de la i
		jumpK := func(i, k int) int {
			for ; k > 0; k &= k - 1 {
				i = pa[i][bits.TrailingZeros32(uint32(k))]
			}
			return i
		}

		// Calculează array-ul după k iterații ale array-ului nxt
		// Idee similară cu ridicarea rapidă la putere
		// Comparativ cu înmulțirea directă prin dublare, această metodă necesită O(n) spațiu în loc de O(nlogn), potrivită pentru probleme cu limită de memorie
		// https://www.luogu.com.cn/problem/P3509 se poate rezolva și cu arbori cu ciclu
		nextK := func(nxt []int, k int) []int {
			res := make([]int, len(nxt))
			for i := range res {
				res[i] = i
			}
			for ; k > 0; k /= 2 {
				if k%2 > 0 {
					for i, j := range res {
						res[i] = nxt[j]
					}
				}
				newNxt := make([]int, len(nxt))
				for i, to := range nxt {
					newNxt[i] = nxt[to]
				}
				nxt = newNxt
			}
			return res
		}

		_ = []any{minJumps, jumpK, nextK}
	}

	// Cu costuri suplimentare pe noduri
	binaryLifting2 := func(right, costs []int) {
		// Bazat pe modelul fântânii https://www.luogu.com.cn/problem/P7167
		n := len(costs)
		const mx = 17 // bits.Len(uint(n+1))
		type pair struct{ to, cost int }
		pa := make([][mx]pair, n+1)
		pa[n][0].to = n // Santinelă
		for i := n - 1; i >= 0; i-- {
			pa[i][0] = pair{right[i], costs[i]}
		}

		for i := 0; i < mx-1; i++ {
			for x := range pa {
				p := pa[x][i]
				q := pa[p.to][i]
				pa[x][i+1] = pair{q.to, p.cost + q.cost}
			}
		}

		calcTarget := func(start, rem int) int {
			cur := start
			for k := mx - 1; k >= 0; k-- {
				p := pa[cur][k]
				if rem > p.cost {
					rem -= p.cost
					cur = p.to
				}
			}
			// Atenție: după terminarea buclei trebuie să sărim încă o dată
			p := pa[cur][0]
			if rem > p.cost {
				cur = p.to
			}
			return cur // Poate fi egal cu n
		}

		_ = calcTarget
	}

	/* Optimizare DP cu Structuri de Date
	https://codeforces.com/problemset?order=BY_RATING_ASC&tags=data+structures%2Cdp
	Introducere: Optimizare cu array https://codeforces.com/contest/1842/problem/C
	             LC2713 https://leetcode.cn/problems/maximum-strictly-increasing-cells-in-a-matrix/
	Arbore de Intervale (Segment Tree) LC2407 https://leetcode.cn/problems/longest-increasing-subsequence-ii/ 2280
	Optimizare cu variabile O(n) LC2746 https://leetcode.cn/problems/decremental-string-concatenation/
	https://atcoder.jp/contests/dp/tasks/dp_q Problemă de introducere - Arbore indexat binar pe domeniu de valori
	https://atcoder.jp/contests/abc339/tasks/abc339_e Problemă de introducere - Arbore de intervale pe domeniu de valori
	https://atcoder.jp/contests/dp/tasks/dp_w Lazy Segment Tree
	https://atcoder.jp/contests/arc073/tasks/arc073_d
	- https://www.luogu.com.cn/problem/T190609?contestId=48376
	- https://www.luogu.com.cn/blog/abruce-home/ti-xie-nao-zhong
	https://codeforces.com/problemset/problem/597/C 1900 Numărul de subsecvențe crescătoare de lungime k
	https://codeforces.com/problemset/problem/66/E 2000
	https://codeforces.com/problemset/problem/1117/D 2100 Ridicare rapidă la putere cu matrice
	https://codeforces.com/problemset/problem/1667/B 2100
	https://codeforces.com/problemset/problem/833/B 2200
	- k=3 https://atcoder.jp/contests/abc397/tasks/abc397_f
	https://codeforces.com/problemset/problem/1295/E 2200
	https://codeforces.com/problemset/problem/1788/E 2200
	https://codeforces.com/problemset/problem/1842/E 2300
	https://codeforces.com/problemset/problem/115/E 2400 Arbore de intervale - Transformare de formule - DP de tip partiționare
	https://codeforces.com/problemset/problem/1304/F2 2400 Coadă monotonă
	https://codeforces.com/problemset/problem/1609/E 2400 Arbore de intervale - Divide et impera
	https://atcoder.jp/contests/abc353/tasks/abc353_g Arbore de intervale - Transformare de formule
	https://atcoder.jp/contests/abc397/tasks/abc397_f Arbore de intervale - DP de tip partiționare

	Menținere maxim și al doilea maxim
	LC3122 https://leetcode.cn/problems/minimum-number-of-operations-to-satisfy-conditions/ 1905
	https://codeforces.com/problemset/problem/264/C 2000

	Optimizare DP cu sume prefixe
	La optimizarea spațiului, putem salva direct suma prefixelor în array-ul f, apoi parcurgem în ordine inversă pentru a calcula f real
	- Exemplu https://leetcode.cn/problems/count-the-number-of-inversions/
	LC1977 https://leetcode.cn/problems/number-of-ways-to-separate-numbers/
	- https://codeforces.com/problemset/problem/1552/F 2200 Date întărite
	Numărul de permutări cu k inversiuni
	- https://www.luogu.com.cn/problem/P3800
	- Versiune îmbunătățită: Constrângeri pe prefix LC3193 https://leetcode.cn/problems/count-the-number-of-inversions/
	https://www.luogu.com.cn/problem/P2513
	https://codeforces.com/problemset/problem/2091/F 1800
	https://codeforces.com/problemset/problem/46/E 1900 Maxim pe prefix/Maxim pe sufix
	https://codeforces.com/problemset/problem/479/E 1900
	- https://atcoder.jp/contests/abc253/tasks/abc253_e
	https://codeforces.com/problemset/problem/958/C2 2000
	https://codeforces.com/problemset/problem/1943/D1 2400 Concluzie
	https://codeforces.com/problemset/problem/115/D 2600
	https://codeforces.com/problemset/problem/183/D 2700
	https://codeforces.com/problemset/problem/1542/E2 2700
	- Pentru f[i] = sum_j f[j] * |i-j|, putem optimiza cu sume prefixe
	- Combinarea numerelor cu geometria: considerând graficul valorii absolute, când i se deplasează cu o poziție la dreapta, putem considera că segmentul stâng al funcției de valoare absolută se deplasează în sus cu o unitate, iar segmentul drept se deplasează în jos cu o unitate
	https://codeforces.com/problemset/problem/708/E 3100
	https://atcoder.jp/contests/dp/tasks/dp_t Design de stare pentru probleme de permutări
	- Problemă similară https://leetcode.cn/problems/count-the-number-of-inversions/
	https://atcoder.jp/contests/abc248/tasks/abc248_c
	https://atcoder.jp/contests/diverta2019/tasks/diverta2019_e

	Optimizare DP cu fereastră glisantă
	https://codeforces.com/problemset/problem/985/E 2100
	- După sortarea lui a crescător, dacă există o schemă de grupare, atunci cu siguranță există o schemă în care numerele din același grup sunt consecutive în a
	- Dovadă: pentru că schimbarea a două numere din grupuri diferite nu va duce niciodată la o soluție mai bună

	Optimizare DP cu coadă monotonă
	Vezi monotone_queue.go

	Vezi de asemenea boundedKnapsackWays de pe această pagină (Optimizare cu sume prefixe pentru numărul de soluții la rucsacul limitat)

	Optimizare DP cu blocuri de teoria numerelor
	https://codeforces.com/problemset/problem/1603/C 2300

	Altele
	https://codeforces.com/problemset/problem/958/C3 2500 Congruență - Găsirea punctului de decizie optim
	https://codeforces.com/problemset/problem/1863/F 2600

	DP Dinamic
	https://oi-wiki.org/dp/dynamic/
	Menținerea matricei de tranziție cu arbore de intervale https://www.cnblogs.com/Miracevin/p/9124511.html
	1. Mai întâi nu luăm în considerare modificările, nu luăm în considerare intervalele, scriem direct tranziția DP pentru întregul interval.
	2. Scriem matricea de tranziție. Deoarece avem multe operații de modificare, procesăm datele împreună, putem folosi și asociativitatea matriceală, iar intervalele sunt ușor de extras (doar găsim o secțiune de matrice), modificările sunt convenabile.
	3. Menținem matricea cu arbore de intervale. Pentru modificări, modificăm matricea. Pentru probleme diferite, folosim diferite metode de modificare și înregistrare, dar toate folosesc arbore de intervale pentru a menține informațiile matriceale ale intervalului corespunzător.
	   Precum produsul de matrice, suma de matrice etc. Operațiile pe intervale ale arborelui de intervale pot gestiona problemele de modificare pe intervale.
	todo https://www.cnblogs.com/alex-wei/p/DP_Involution.html
	https://codeforces.com/problemset/problem/1380/F
	https://codeforces.com/problemset/problem/718/C
	https://codeforces.com/problemset/problem/750/E
	https://codeforces.com/problemset/problem/1149/B
	https://codeforces.com/problemset/problem/2042/F 2600
	todo 与树剖结合 https://www.luogu.com.cn/problem/P4719 https://www.luogu.com.cn/problem/P4751
	*/

	// Optimizare cu Panta / Optimizare cu Înfășurătoare Convexă (Convex Hull Trick, CHT)
	// Ecuația de tranziție de stare este de forma f[i] = min_{j=0}^{i-1} a[i]*b[j] + k[i]*f[j] + C, conține termeni cu produs între i și j
	// Aplicație: Problema minimizării varianței, de exemplu https://leetcode.cn/problems/split-array-largest-sum/ modificat pentru a minimiza variația sumei subarrays
	//
	// Metoda de înțelegere 1: Semnificația geometrică a produsului scalar (lungimea proiecției vectorului)
	// Recomandat, mult mai ușor de gândit decât panta și interceptul
	// Explicație https://leetcode.cn/problems/minimum-cost-to-divide-array-into-subarrays/solutions/3633352/hua-fen-xing-dp-shi-zi-bian-xing-pythonj-cwi9/
	// - Notă: Problema originală este un exemplu clasic https://www.luogu.com.cn/problem/P2365
	//
	// Reflecție: Optimizare DP cu înfășurătoare convexă tridimensională?
	//
	// https://atcoder.jp/contests/dp/tasks/dp_z 入门题 min
	// - https://www.luogu.com.cn/problem/P3195 https://loj.ac/p/10188
	// https://www.luogu.com.cn/problem/P3628 max
	// https://www.luogu.com.cn/problem/P5017
	// https://www.luogu.com.cn/problem/P5785 任务安排
	// - https://www.luogu.com.cn/problem/P2365 IOI02 http://poj.org/problem?id=1180
	// https://www.luogu.com.cn/problem/P2900 https://www.luogu.com.cn/problem/SP15086 单调栈
	// https://codeforces.com/problemset/problem/319/C 2100
	// https://codeforces.com/problemset/problem/311/B 2400 划分型 DP
	// https://codeforces.com/problemset/problem/643/C 2400 划分型 DP + 期望 DP
	// https://codeforces.com/problemset/problem/1083/E 2400 入门题
	// https://codeforces.com/problemset/problem/1575/M 2400 固定变量
	// https://codeforces.com/problemset/problem/1715/E 2400 Dijkstra
	// https://codeforces.com/problemset/problem/660/F 2500
	// https://codeforces.com/problemset/problem/678/F 2500 线段树分治 todo
	// https://codeforces.com/problemset/problem/1866/K 2500 凸包次大值：把从单调栈中淘汰的数据再建一个（更内部的）凸包
	// https://codeforces.com/problemset/problem/631/E 2600 往左还是往右可以变形成同一个式子
	// https://codeforces.com/problemset/problem/932/F 2700 平衡树+启发式合并
	// https://codeforces.com/problemset/problem/1303/G 2700 李超线段树
	// https://codeforces.com/problemset/problem/1366/F 2700 图 DP
	// https://codeforces.com/problemset/problem/2107/F2 2800
	// https://codeforces.com/problemset/problem/1175/G 3000 李超线段树
	// todo
	//  https://www.luogu.com.cn/problem/P2120
	//  https://www.luogu.com.cn/problem/P3648
	//  https://www.luogu.com.cn/problem/P4072
	//  https://www.luogu.com.cn/problem/P4027
	//  https://www.luogu.com.cn/problem/P5504
	//  https://www.luogu.com.cn/problem/P5468 https://www.luogu.com.cn/problem/P6302 https://loj.ac/p/6520
	//  https://www.luogu.com.cn/problem/P1721
	//  https://www.luogu.com.cn/problem/P2305
	// http://poj.org/problem?id=3709
	convexHullTrick := func(a, b, k []int, C int) int {
		// Înțelegem cu produsul scalar, calculăm înfășurătoarea convexă cu algoritmul Andrew
		// f[i] = min_{j=0}^{i-1} a[i]*b[j] + k[i]*f[j] + C
		// ! Este necesar să garantăm că b[j] este crescător (sau că f[j] este crescător), altfel trebuie să menținem înfășurătoarea convexă cu un arbore echilibrat
		// ! Dacă b[j] este descrescător, putem transforma a[i]*b[j] în (-a[i])*(-b[j]), astfel -b[j] devine crescător
		// Fie v[j] = (b[j], f[j])
		// Fie p = (a[i], k[i])
		// Problema devine găsirea valorii minime a produsului scalar p.dot(v[j]) + C
		// Aceasta poate fi găsită prin căutare binară în înfășurătoarea convexă inferioară, adică prima pantă ascendentă

		f := make([]int, len(a))
		q := []vec{{b[0], f[0]}}      // j=0 calculat separat
		for i := 1; i < len(a); i++ { // a este în general un array de sume prefixe, lungime n+1
			pi := vec{a[i], k[i]} // Cantitățile legate de i le scriem aici, dacă nu există este 1
			// ! Dacă ecuația de tranziție caută max, schimbă < în >, adică prima pantă descendentă
			j := sort.Search(len(q)-1, func(j int) bool { return pi.dot(q[j]) < pi.dot(q[j+1]) })
			// Dacă a[i] este descrescător, căutarea binară poate fi înlocuită cu doi pointeri (altfel doar căutare binară)
			// Pentru probleme cu max, dacă a[i] este crescător, căutarea binară poate fi înlocuită cu doi pointeri (altfel doar căutare binară)  >= se schimbă în <=
			// for len(q) > 1 && pi.dot(q[0]) >= pi.dot(q[1]) { q = q[1:] }; f[i] = pi.dot(q[0]) + C
			f[i] = pi.dot(q[j]) + C

			vj := vec{b[i], f[i]} // Cantitățile legate de j le scriem aici! Trebuie să garantăm că b[j] este crescător!
			// ! Dacă ecuația de tranziție caută max, schimbă <= în >=, adică calculăm înfășurătoarea convexă superioară
			// ! Dacă x*y depășește int64, folosește big.Int pentru calcul (refuză numerele în virgulă mobilă!)
			for len(q) > 1 && q[len(q)-1].sub(q[len(q)-2]).det(vj.sub(q[len(q)-1])) <= 0 {
				q = q[:len(q)-1]
			}
			q = append(q, vj)
		}
		return f[len(f)-1] // q[len(q)-1].y
	}

	// Menținerea înfășurătorii convexe cu arbore echilibrat
	// Vezi dynamicConvexHull din geometry.go

	// Metoda de înțelegere 2: Pantă, intercept (nu este recomandat)
	// Dacă considerăm (b[j],f[j]) ca puncte într-un plan bidimensional, atunci f[i] este interceptul minim cu axa y dintre toate liniile cu pantă a[i] care trec prin unul dintre aceste puncte
	// Putem folosi o coadă monotonă pentru a menține înfășurătoarea convexă inferioară formată de punctele adiacente (b[j],f[j])
	// Pentru panta a[i], trebuie să găsim o poziție k în coadă, unde panta la stânga este mai mică decât a[i], iar panta la dreapta este mai mare decât a[i], astfel încât trecând prin punctul (b[k],f[k]) să obținem interceptul minim
	//
	// În implementare concretă, fie indicii celor două surse de tranziție j și k, dacă k < j și f[k]-a[i]*b[k] < f[j]-a[i]*b[j]
	// atunci avem (f[j]-f[k])/(b[j]-b[k]) > a[i]
	// Bazat pe această formulă, folosim coada monotonă pentru a menține panta (înfășurătoarea convexă inferioară)
	// Înainte de tranziție, găsim poziția corespunzătoare pantei a[i] în coada monotonă, apoi înlocuim în ecuația de tranziție pentru a calcula f[i]
	// După tranziție, adăugăm punctul (b[i],f[i]) în coada monotonă
	//
	// https://oi-wiki.org/dp/opt/slope/
	// https://cp-algorithms.com/geometry/convex_hull_trick.html
	// https://www.bilibili.com/video/BV178411W7Aj/
	// https://www.luogu.com.cn/blog/ChenXingLing/post-xue-xi-bi-ji-dong-tai-gui-hua-xie-shuai-you-hua-dp-chao-yang-x
	// https://www.luogu.com.cn/blog/ningago-lsh/xie-lv-you-hua-dp
	// https://blog.csdn.net/weixin_43914593/article/details/105560357
	// https://zhuanlan.zhihu.com/p/558522044
	// https://zhuanlan.zhihu.com/p/363772434
	// https://codeforces.com/blog/entry/63823
	convexHullTrick2 := func(a, b []int) int {
		n := len(a)
		f := make([]int, n)
		// Calculează panta între două puncte, dacă numărătorul și numitorul sunt ambii în intervalul de 32 de biți, putem elimina virgula mobilă și folosi înmulțirea (sau lessPair)
		slope := func(i, j int) float64 {
			if b[i] == b[j] { // Dacă este garantat că nu sunt egale, elimină
				if f[j] > f[i] {
					return 1e99
				}
				return -1e99
			}
			return float64(f[j]-f[i]) / float64(b[j]-b[i])
		}
		q := []int{0}
		for i := 1; i < n; i++ {
			k := a[i]
			// Dacă panta k crește monoton cu i, putem elimina direct pantele mai mici decât k din coada monotonă
			for len(q) > 1 && slope(q[0], q[1]) < float64(k) {
				q = q[1:]
			}
			// ... După aceasta, capul cozii q[0] este indicele deciziei optime
			j := q[0]
			// ... Altfel, trebuie să găsim poziția deciziei optime prin căutare binară în coada monotonă
			j = sort.Search(len(q)-1, func(j int) bool { return slope(j, j+1) > float64(k) })

			// Tranziție
			f[i] = f[j] - a[i]*b[j]

			// Apoi, adăugăm punctul (b[i],f[i]) în coada monotonă
			for len(q) > 1 && slope(q[len(q)-1], i) < slope(q[len(q)-2], q[len(q)-1]) {
				q = q[:len(q)-1]
			}
			q = append(q, i)
		}
		return f[n-1]
	}

	// WQS Căutare Binară / Optimizare DP cu Monotonicitate Convexă Completă / Optimizare DP Convexă / Căutare Binară cu Pondere / Alien Trick / Alien DP / Monge グラフ上のd-辺最短路長を計算するアルゴリズム
	// Text original: "Analiză superficială a unei clase de metode de căutare binară"
	// Transformă problema de a selecta cel mult k obiecte (complexitate mare) în problema de a selecta orice număr de obiecte (mai ușor de rezolvat, complexitate mai mică)
	// Se cere să satisfacă proprietatea: cu cât k este mai mare, cu atât beneficiul suplimentar generat scade monoton
	// Pentru detalii, vezi comentariile din codul de mai jos
	// https://www.luogu.com/article/vsffwrc3
	// https://zhuanlan.zhihu.com/p/340514421
	// https://www.cnblogs.com/alex-wei/p/DP_Involution.html
	// https://www.cnblogs.com/CreeperLKF/p/9045491.html
	// https://taodaling.github.io/blog/2020/07/31/WQS%E4%BA%8C%E5%88%86/
	// https://www.luogu.com.cn/blog/daniu/wqs-er-fen
	// https://www.luogu.com.cn/blog/Flying2018/wqs-er-fen-min-ke-fu-si-ji-hu-xue-xi-bi-ji
	// https://www.luogu.com.cn/blog/juruoforever/wqs-er-fen-qian-xi
	// https://noshi91.github.io/algorithm-encyclopedia/d-edge-shortest-path-monge
	//
	// 题单 https://www.luogu.com.cn/training/3495#problems
	// 种树（打家劫舍）https://www.luogu.com.cn/problem/P1484
	// https://www.luogu.com.cn/problem/P6821
	// - 前缀和处理后就是 LC188 https://leetcode.cn/problems/best-time-to-buy-and-sell-stock-iv/
	// https://leetcode.cn/problems/maximum-number-of-events-that-can-be-attended-ii/
	// - 用 WQS 二分后变成这题 https://leetcode.cn/problems/maximum-profit-in-job-scheduling/
	// LC2209 https://leetcode.cn/problems/minimum-white-tiles-after-covering-with-carpets/
	// todo https://codeforces.com/problemset/problem/125/E 2400 单度限制最小生成树（恰好）
	//  https://codeforces.com/problemset/problem/321/E 2600
	//  https://codeforces.com/problemset/problem/739/E 3000 也可以费用流
	//  https://codeforces.com/problemset/problem/720/F 3100
	//  结合四边形不等式 IOI00 邮局 https://www.luogu.com.cn/problem/P4767 
	//  - https://www.luogu.com.cn/problem/P6246
	//  https://www.luogu.com.cn/problem/P5308
	//  IOI16 aliens https://www.luogu.com.cn/problem/P5896
	//  https://www.luogu.com.cn/problem/U72600
	wqs := func(a []int, k int) (ans int) {
		// Codul este împărțit în două părți: dpWithFee și sort.Search
		// Prima parte este DP-ul care trebuie implementat, a doua parte este șablonul fix, în general trebuie să acordăm atenție doar limitei superioare de căutare binară

		// dpWithFee este un DP mai ușor de rezolvat: de fiecare dată când se produce o "alegere" (de exemplu, finalizarea unei tranzacții), există o taxă suplimentară fee, dar nu mai există limitarea de cel mult k ori
		// Returnează profitul maxim și, în contextul profitului maxim, numărul maxim de "alegeri"
		// LC714 https://leetcode.cn/problems/best-time-to-buy-and-sell-stock-with-transaction-fee/
		dpWithFee := func(fee int) (res, cnt int) {
			f0, f1 := 0, math.MinInt/2
			cnt0, cnt1 := 0, 0
			for _, p := range a {
				if f0-p >= f1 { // Luăm egalitatea, pentru a maximiza numărul de tranzacții
					f1 = f0 - p
					cnt1 = cnt0
				}
				if f1+p-fee >= f0 { // Luăm egalitatea, pentru a maximiza numărul de tranzacții
					f0 = f1 + p - fee
					cnt0 = cnt1 + 1 // Numărăm tranzacția completă doar la vânzare
				}
			}
			return f0, cnt0
		}

		// Mai jos este șablonul WQS de căutare binară
		// Exemplu cu LC188 https://leetcode.cn/problems/best-time-to-buy-and-sell-stock-iv/
		// Facem căutare binară pe "taxa de tranzacție" fee, rezolvând un LC714 https://leetcode.cn/problems/best-time-to-buy-and-sell-stock-with-transaction-fee/
		// Astfel, cu cât fee este mai mic, cu atât numărul de tranzacții este mai mare; cu cât fee este mai mare, cu atât numărul de tranzacții este mai mic
		// Dacă numărul de tranzacții este mai mic decât k, înseamnă că fee este prea mare, altfel fee este prea mic
		// Dacă un anumit fee corespunde exact k tranzacții, am obținut răspunsul corect
		//
		// fee maxim este slices.Max(a), în acest caz putem garanta că profitul este 0 (dar încă putem finaliza tranzacția, de exemplu preț vânzare - preț cumpărare - fee = 0)
		// +1 poate garanta că ans este atribuit cel puțin o dată
		sort.Search(slices.Max(a)+1, func(fee int) bool {
			res, cnt := dpWithFee(fee)
			if cnt >= k { // Cel puțin k tranzacții
				ans = res + k*fee // Calculăm direct, pentru că în final sigur vom ajunge prin căutare binară la exact k tranzacții
				return false
			}
			if fee == 0 { // Înseamnă că oricum, numărul de tranzacții este mai mic decât k
				ans = res // Când fee este 0, res este maxim, adică răspunsul
			}
			return true
		})

		// Mai jos este un alt exemplu https://www.luogu.com.cn/problem/P1484
		// Pentru această problemă, dpWithFee trebuie să implementeze doar un DP de tip "House Robber"
		dpWithFee = func(fee int) (res, cnt int) {
			var f0, f1, cnt0, cnt1 int
			for _, v := range a {
				v -= fee
				if f1 > f0+v { // Nu alegem
					f0 = f1
					cnt0 = cnt1
				} else { // Alegem (și când sunt egale alegem)
					f0, f1 = f1, f0+v
					cnt0, cnt1 = cnt1, cnt0+1
				}
			}
			return f1, cnt1
		}
		// Șablon WQS (codul este același ca mai sus)
		// fee maxim este slices.Max(a), în acest caz putem garanta că profitul este 0
		sort.Search(slices.Max(a)+1, func(fee int) bool {
			res, cnt := dpWithFee(fee)
			if cnt >= k {
				ans = res + k*fee
				return false
			}
			if fee == 0 {
				ans = res
			}
			return true
		})

		return
	}

	// 决策单调性优化 DP
	// todo 决策单调性优化总结 https://www.luogu.com.cn/blog/command-block/dp-di-jue-ce-dan-diao-xing-you-hua-zong-jie
	// https://codeforces.com/problemset/problem/229/D 2100
	// https://codeforces.com/problemset/problem/1101/F 2400 看似二分，但实际上只是对状态定义有帮助（最大间距的最小值）
	// https://codeforces.com/problemset/problem/868/F 2500 分治+莫队均摊 todo

	// 四边形不等式优化 Knuth's Optimization / Knuth-Yao Speedup
	// 满足该性质的 DAG 叫做 Monge 图
	// https://oi-wiki.org/dp/opt/quadrangle/
	// https://jeffreyxiao.me/blog/knuths-optimization
	// todo https://blog.csdn.net/weixin_43914593/article/details/105150937 算法竞赛专题解析（10）：DP优化(1)--四边形不等式
	//      决策单调性优化讲解 https://www.luogu.com.cn/blog/83547/zong-dong-tai-gui-hua-di-ben-zhi-kan-si-bian-xing-fou-deng-shi-you-hua
	// 扔蛋问题 LC887 https://leetcode.cn/problems/super-egg-drop/
	// https://codeforces.com/problemset/problem/321/E 2600
	// todo 看看划分型 DP 题单有没有可以优化的题目

	// CDQ 分治优化 DP
	// todo https://oi-wiki.org/misc/cdq-divide/
	//  推荐 https://blog.nowcoder.net/n/f44d4aada5a24f619442dd6ddffa7320
	//  推荐 https://zhuanlan.zhihu.com/p/332996578
	//  https://www.bilibili.com/video/BV1mC4y1s7ic
	//  [学习笔记]CDQ分治和整体二分 https://www.luogu.com.cn/blog/Owencodeisking/post-xue-xi-bi-ji-cdq-fen-zhi-hu-zheng-ti-er-fen
	//  https://www.luogu.com.cn/blog/ljc20020730/cdq-fen-zhi-xue-xi-bi-ji
	//  动态逆序对 https://www.luogu.com.cn/problem/P3157 https://www.luogu.com.cn/problem/UVA11990
	//  CDQ 优化 DP https://www.luogu.com.cn/problem/P2487
	//  https://codeforces.com/problemset/problem/848/C
	//  数据结构 https://codeforces.com/problemset/problem/1045/G https://codeforces.com/problemset/problem/762/E

	/* DP pe Arbore
	Direcții de gândire:
	Informația pe care trebuie să o calculeze fiecare nod depinde doar de vecini?
	Dacă nu, cum să rezumăm informația din subarbore la vecini?

	În general se calculează de jos în sus, adică calculăm valoarea nodului părinte pe baza valorilor returnate de subarbori
	Există și varianta de sus în jos, vezi mai jos

	Explicații video
	https://www.bilibili.com/video/BV17o4y187h1/
	https://www.bilibili.com/video/BV1vu4y1f7dn/
	https://www.bilibili.com/video/BV1oF411U7qL/

	https://codeforces.com/blog/entry/20935
	https://codeforces.com/blog/entry/63257
	Listă de probleme https://ac.nowcoder.com/acm/problem/collection/807
	Listă de probleme https://ac.nowcoder.com/acm/problem/collection/809

	Vezi de asemenea rucsacul pe arbore treeKnapsack

	https://codeforces.com/problemset/problem/1900/C 1300 Introducere - Arbore binar
	https://www.luogu.com.cn/problem/P5018 Introducere - Arbore binar
	- LC101 https://leetcode.cn/problems/symmetric-tree/
	https://codeforces.com/problemset/problem/2114/E 1400 Suma maximă alternantă pe arbore - De sus în jos
	https://codeforces.com/problemset/problem/982/C 1500
	https://codeforces.com/problemset/problem/369/C 1600
	https://codeforces.com/problemset/problem/1689/C 1600 Arbore binar
	https://codeforces.com/problemset/problem/2070/D 1600
	https://codeforces.com/problemset/problem/743/D 1800
	https://codeforces.com/problemset/problem/1083/A 1800
	https://codeforces.com/problemset/problem/1833/G 1800
	https://codeforces.com/problemset/problem/1739/D 1900 Căutare binară pe răspuns
	https://codeforces.com/problemset/problem/1926/G 1900
	https://codeforces.com/problemset/problem/855/C 2000
	https://codeforces.com/problemset/problem/461/B 2000 Cum să definim starea
	https://codeforces.com/problemset/problem/1923/E 2000 Cele două capete au aceeași culoare, nodurile din mijloc au culoare diferită de capete
	- Pentru fiecare nod, numără la ce noduri de aceeași culoare putem ajunge mergând în sus (fără a trece prin noduri de aceeași culoare)
	https://codeforces.com/problemset/problem/1988/D 2000
	https://codeforces.com/problemset/problem/2014/F 2000 Recomandat - Mașină de stări clasică
	https://codeforces.com/problemset/problem/734/E 2100 Transformare ingenioasă
	https://codeforces.com/problemset/problem/538/E 2200 **Cum să facem tranziția
	https://codeforces.com/problemset/problem/1220/E 2200 Putem parcurge repetat
	https://codeforces.com/problemset/problem/1249/F 2200 Problemă bună
	https://codeforces.com/problemset/problem/1292/C 2300
	https://codeforces.com/problemset/problem/1453/E 2300 Problemă bună
	https://codeforces.com/problemset/problem/238/C Realizare în O(n) ~2400
	https://codeforces.com/problemset/problem/288/D 2400 Design de formă, două căi care se intersectează (enumerare acd + b), există și metode simple     Abordare cu design de formă https://codeforces.com/contest/288/submission/326209476
	https://codeforces.com/problemset/problem/1059/E 2400 Alegeți nodul cel mai înalt care urcă (subarbore)
	https://codeforces.com/problemset/problem/1088/E 2400
	https://codeforces.com/problemset/problem/23/E 2500
	https://codeforces.com/problemset/problem/1146/F 2500 Design de stare
	https://codeforces.com/problemset/problem/627/D 2600 Pare rerooting, dar nu este
	https://codeforces.com/problemset/problem/633/F 2600 Design de formă
	https://atcoder.jp/contests/dp/tasks/dp_p
	https://atcoder.jp/contests/abc259/tasks/abc259_f
	https://atcoder.jp/contests/abc239/tasks/abc239_e
	https://atcoder.jp/contests/abc207/tasks/abc207_f
	https://www.luogu.com.cn/problem/P3177 [HAOI2015] 树上染色
	https://www.luogu.com.cn/problem/P12136 [蓝桥杯 2025 省 B] 生产车间
	https://ac.nowcoder.com/acm/contest/63585/d
	*/

	// Diametrul arborelui (metoda cu două DFS-uri vezi diameter din graph_tree.go)
	// Problemă șablon LC1245 https://leetcode.cn/problems/tree-diameter/
	// Problemă șablon https://www.luogu.com.cn/problem/U81904
	// Versiune cu ponderi https://atcoder.jp/contests/abc361/tasks/abc361_e
	// Variantă LC2246 https://leetcode.cn/problems/longest-path-with-different-adjacent-characters/
	// Diametrul arborelui binar https://leetcode.cn/problems/diameter-of-binary-tree/
	// - Variantă LC2385 https://leetcode.cn/problems/amount-of-time-for-binary-tree-to-be-infected/
	// https://codeforces.com/problemset/problem/1881/F 1700
	// https://codeforces.com/problemset/problem/1238/F 2200
	// https://codeforces.com/problemset/problem/1042/F 2400 贪心
	// https://codeforces.com/problemset/problem/835/F 2500 基环树 形状设计
	// 虚树直径 https://www.luogu.com.cn/problem/P4103
	diameter := func(st int, g [][]int) (diameter int) {
		var dfs func(int, int) int
		dfs = func(v, fa int) (maxL int) {
			for _, w := range g[v] {
				if w != fa {
					subL := dfs(w, v) + 1 // e.wt
					diameter = max(diameter, maxL+subL)
					maxL = max(maxL, subL)
				}
			}
			return
		}
		dfs(st, -1)
		return
	}

	// Diametrul arborelui și numărul acestuia
	// http://acm.hdu.edu.cn/showproblem.php?pid=3534
	// https://ac.nowcoder.com/acm/contest/view-submission?submissionId=45988692
	countDiameter := func(st int, g [][]int) (diameter, diameterCnt int) {
		var dfs func(int, int) (int, int)
		dfs = func(v, fa int) (int, int) {
			mxDep, cnt := 0, 1
			for _, w := range g[v] {
				if w != fa {
					d, c := dfs(w, v)
					if l := mxDep + d; l > diameter {
						diameter, diameterCnt = l, cnt*c
					} else if l == diameter {
						diameterCnt += cnt * c
					}
					if d > mxDep {
						mxDep, cnt = d, c
					} else if d == mxDep {
						cnt += c
					}
				}
			}
			return mxDep + 1, cnt
		}
		dfs(st, -1)
		return
	}

	// Variantă: Distanța maximă între două puncte de culori diferite
	// https://www.luogu.com.cn/problem/P10725
	// Versiune cu modificări https://codeforces.com/gym/104373/problem/J https://www.luogu.com.cn/problem/P9665
	// Dacă schimbăm în culori identice? Vezi maxDisOfSameColor din graph_tree.go
	maxDisOfDiffColor := func(a []int, g [][]struct{ to, wt int }) (ans int) {
		var dfs func(int, int) (int, int, int)
		dfs = func(v, fa int) (max1, max2, color1 int) {
			max2 = -1e18
			color1 = a[v]
			for _, e := range g[v] {
				w := e.to
				if w == fa {
					continue
				}
				m1, m2, c1 := dfs(w, v)
				m1 += e.wt
				m2 += e.wt
				if c1 != color1 {
					ans = max(ans, max1+m1)
					if m1 > max1 {
						max2 = max(max1, m2)
						max1, color1 = m1, c1
					} else {
						max2 = max(max2, m1)
					}
				} else {
					ans = max(ans, max1+m2, max2+m1)
					max1 = max(max1, m1)
					max2 = max(max2, m2)
				}
			}
			return
		}
		dfs(0, -1)
		return
	}

	// Numără toate căile simple din arbore și lungimile lor O(n^3)
	// Returnează un array ans de lungime n, ans[i] reprezintă numărul de căi simple de lungime i
	// O(n^2) vezi https://github.com/hqztrue/LeetCodeSolutions/blob/master/1601-1700/1617.%20Count%20Subtrees%20With%20Max%20Distance%20Between%20Cities.pdf
	// LC1617 https://leetcode.cn/problems/count-subtrees-with-max-distance-between-cities/
	countPath := func(g [][]int) []int {
		n := len(g)
		// Calculează distanța între oricare două noduri din arbore
		dis := make([][]int, n)
		for i := range dis {
			// Calculează distanța de la i la celelalte noduri
			dis[i] = make([]int, n)
			var dfs func(int, int)
			dfs = func(x, fa int) {
				for _, y := range g[x] {
					if y != fa {
						dis[i][y] = dis[i][x] + 1 // De sus în jos
						dfs(y, x)
					}
				}
			}
			dfs(i, -1)
		}

		ans := make([]int, n)
		ans[0] = n
		for i, di := range dis {
			for j := i + 1; j < n; j++ {
				dj := dis[j]
				dij := di[j]
				var dfs func(int, int) int
				dfs = func(x, fa int) int {
					// Dacă am ajuns aici prin recursie, înseamnă că x poate fi ales
					cnt := 1 // Alegem x
					for _, y := range g[x] {
						if y != fa &&
							(di[y] < dij || di[y] == dij && y > j) &&
							(dj[y] < dij || dj[y] == dij && y > i) { // Dacă sunt îndeplinite aceste condiții, putem alege
							cnt *= dfs(y, x) // Fiecare subarbore este independent, folosim principiul înmulțirii
						}
					}
					if di[x]+dj[x] > dij { // x este un nod opțional
						cnt++ // Nu alegem x
					}
					return cnt
				}
				ans[dij] += dfs(i, -1)
			}
		}
		return ans
	}

	// Diametrul arborelui și numărul de noduri pe diametru
	// https://ac.nowcoder.com/acm/contest/view-submission?submissionId=45987468
	// Atenție la diferența de inițializare a cnt față de countDiameter
	countVerticesOnDiameter := func(st int, g [][]int) (diameter, verticesCnt int) {
		var f func(int, int) (int, int)
		f = func(v, fa int) (int, int) {
			mxDep, cnt := 0, 0
			for _, w := range g[v] {
				if w != fa {
					d, c := f(w, v)
					if l := mxDep + d; l > diameter {
						diameter, verticesCnt = l, cnt+c+1 // Lanțul cel mai lung + lanțul curent + nodul curent
					} else if l == diameter {
						verticesCnt += c
					}
					if d > mxDep {
						mxDep, cnt = d, c
					} else if d == mxDep {
						cnt += c
					}
				}
			}
			return mxDep + 1, cnt + 1
		}
		f(st, -1)
		return
	}

	// Suma maximă pe cale - Suma maximă a ponderilor nodurilor pe cale
	// Variantă LC2538 https://leetcode.cn/problems/difference-between-maximum-and-minimum-price-sum/
	// https://codeforces.com/problemset/problem/633/F 2600 Suma maximă a ponderilor nodurilor pe două căi disjuncte
	maxPathSum := func(st int, g [][]int, a []int) (ans int) {
		// Ponderi pe noduri
		var f func(int, int) int
		f = func(v, fa int) int {
			val := a[v]
			ans = max(ans, val)
			maxS := val // Suma maximă a ponderilor pe [lanț] de jos în sus până la v
			for _, w := range g[v] {
				if w != fa {
					s := f(w, v)
					ans = max(ans, maxS+s)
					maxS = max(maxS, s+val)
				}
			}
			return maxS
		}
		f(st, -1)

		{
			// Ponderi pe muchii
			type nb struct{ to, wt int }
			var g [][]nb // read...
			var f func(int, int) int
			f = func(v, fa int) int {
				maxS := 0
				for _, e := range g[v] {
					w := e.to
					if w != fa {
						s := f(w, v) + e.wt
						ans = max(ans, maxS+s)
						maxS = max(maxS, s)
					}
				}
				return maxS
			}
			f(st, -1)
		}

		{
			// Ponderi pe noduri + ponderi pe muchii
			type nb struct{ to, wt int }
			var g [][]nb // read...
			var f func(int, int) int
			f = func(v, fa int) int {
				val := a[v]
				ans = max(ans, val)
				maxS := val
				for _, e := range g[v] {
					w := e.to
					if w != fa {
						s := f(w, v) + e.wt
						ans = max(ans, maxS+s)
						maxS = max(maxS, s+val)
					}
				}
				return maxS
			}
			f(st, -1)
		}

		return
	}

	// Mulțime independentă maximă pe arbore
	// Returnează suma maximă a ponderilor nodurilor (cazul mulțimii independente maxime înseamnă că toate ponderile nodurilor sunt 1)
	// Fiecare nod are două decizii: a fi ales sau nu, când acceptăm tranziția din subarbore, decizia de a alege poate adăuga doar subarborele nealeg, iar decizia de a nu alege poate adăuga max{subarbore nealeg, subarbore ales}
	// https://brooksj.com/2019/06/20/%E6%A0%91%E7%9A%84%E6%9C%80%E5%B0%8F%E6%94%AF%E9%85%8D%E9%9B%86%EF%BC%8C%E6%9C%80%E5%B0%8F%E7%82%B9%E8%A6%86%E7%9B%96%E9%9B%86%EF%BC%8C%E6%9C%80%E5%A4%A7%E7%82%B9%E7%8B%AC%E7%AB%8B%E9%9B%86/
	// https://stackoverflow.com/questions/13544240/algorithm-to-find-max-independent-set-in-a-tree
	// Problemă clasică: Petrecerea fără șef LC337 https://leetcode.cn/problems/house-robber-iii/ https://www.luogu.com.cn/problem/P1352 https://ac.nowcoder.com/acm/problem/51178
	// - EXTRA: Putem modifica ponderile nodurilor pe arbore https://www.luogu.com.cn/problem/P4719 https://www.luogu.com.cn/problem/P4751
	// Mulțime independentă pe muchii LC2378 https://leetcode.cn/problems/choose-edges-to-maximize-score-in-a-tree/
	// Variantă LC2646 https://leetcode.cn/problems/minimize-the-total-price-of-the-trips/
	// Este soluția unică? Tehran06, Exemplul 9-13 din Cartea Violet, UVa 1220 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=247&page=show_problem&problem=3661
	// Variantă: Cel mult un nod pe același nivel (蓝桥杯)
	// Similar, dar nu complet https://codeforces.com/problemset/problem/1988/D
	maxIndependentSetOfTree := func(n int, g [][]int, a []int) int { // Arbore fără rădăcină
		var f func(int, int) (int, int)
		f = func(v, fa int) (notChosen, chosen int) {
			chosen = a[v] // 1
			for _, w := range g[v] {
				if w != fa {
					nc, c := f(w, v)
					notChosen += max(nc, c)
					chosen += nc
				}
			}
			return
		}
		return max(f(0, -1))
	}

	// Acoperire minimă de vârfuri pe arbore (fiecare muchie are cel puțin un capăt acoperit, adică în mulțimea de noduri alese)
	// Codul este similar cu mulțimea independentă maximă pe arbore
	// https://brooksj.com/2019/06/20/%E6%A0%91%E7%9A%84%E6%9C%80%E5%B0%8F%E6%94%AF%E9%85%8D%E9%9B%86%EF%BC%8C%E6%9C%80%E5%B0%8F%E7%82%B9%E8%A6%86%E7%9B%96%E9%9B%86%EF%BC%8C%E6%9C%80%E5%A4%A7%E7%82%B9%E7%8B%AC%E7%AB%8B%E9%9B%86/
	// Problemă clasică: Jocul Strategic https://www.luogu.com.cn/problem/P2016
	// Exemplul 30 din capitolul 1 al Ghidului de Antrenament, UVa10859 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=20&page=show_problem&problem=1800
	// - Găsește acoperirea minimă de vârfuri, și în toate acoperirile minime de vârfuri, numărul maxim de muchii cu ambele capete acoperite
	// Construcție https://codeforces.com/problemset/problem/959/C
	minVertexCoverOfTree := func(n int, g [][]int, a []int) int { // Arbore fără rădăcină
		var f func(int, int) (notChosen, chosen int)
		f = func(v, fa int) (notChosen, chosen int) {
			chosen = a[v] // 1
			for _, w := range g[v] {
				if w != fa {
					nc, c := f(w, v)
					notChosen += c
					chosen += min(nc, c)
				}
			}
			return
		}
		return min(f(0, -1))
	}

	// Mulțime dominantă minimă pe arbore
	// Returnează suma minimă a ponderilor nodurilor (cazul mulțimii dominante minime înseamnă că toate ponderile nodurilor sunt 1)
	// Definiția de mai jos omite (numărul de elemente din mulțimea dominantă minimă când...)   w este fiul lui i
	// Explicație video: https://www.bilibili.com/video/BV1oF411U7qL/
	// f[i][0]: alegem i = a[i]+∑min(f[w][0],f[w][1],f[w][2])
	// f[i][1]: nu alegem i, și i este dominat de fiu = ∑min(f[w][0],f[w][1]) + max(min{f[w][0]-f[w][1]}, 0)
	// f[i][2]: nu alegem i, și i este dominat de părinte = ∑min(f[w][0],f[w][1])
	// https://brooksj.com/2019/06/20/%E6%A0%91%E7%9A%84%E6%9C%80%E5%B0%8F%E6%94%AF%E9%85%8D%E9%9B%86%EF%BC%8C%E6%9C%80%E5%B0%8F%E7%82%B9%E8%A6%86%E7%9B%96%E9%9B%86%EF%BC%8C%E6%9C%80%E5%A4%A7%E7%82%B9%E7%8B%AC%E7%AB%8B%E9%9B%86/
	//
	// Supraveghere arbore binar LC968 https://leetcode.cn/problems/binary-tree-cameras/
	// - https://codeforces.com/problemset/problem/1029/E
	// Paza securității https://www.luogu.com.cn/problem/P2458
	// Rețea mobilă https://www.luogu.com.cn/problem/P2899
	// https://ac.nowcoder.com/acm/problem/24953
	// todo EXTRA: 消防局的设立（支配距离为 2） https://www.luogu.com.cn/problem/P2279
	// todo EXTRA: 将军令（支配距离为 k） https://www.luogu.com.cn/problem/P3942
	//                                https://atcoder.jp/contests/arc116/tasks/arc116_e
	minDominatingSetOfTree := func(n int, g [][]int, a []int) int { // 无根树
		const inf int = 1e18
		var f func(int, int) (chosen, bySon, byFa int)
		f = func(v, fa int) (chosen, bySon, byFa int) {
			chosen = a[v] // 1
			extra := inf
			for _, w := range g[v] {
				if w != fa {
					c, bs, bf := f(w, v)
					m := min(c, bs)
					chosen += min(m, bf)
					bySon += m
					byFa += m
					extra = min(extra, c-bs)
				}
			}
			bySon += max(extra, 0)
			return
		}
		chosen, bySon, _ := f(0, -1)
		return min(chosen, bySon)
	}

	// EXTRA: 每个被支配的点，仅被一个点支配
	// Kaoshiung06，紫书例题 9-14，UVa 1218 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=247&page=show_problem&problem=3659

	// 树上最大匹配
	// g[v] = ∑{max(f[son],g[son])}
	// f[v] = max{1+g[son]+g[v]−max(f[son],g[son])}
	// https://codeforces.com/blog/entry/2059
	// https://blog.csdn.net/lycheng1215/article/details/78368002
	// https://vijos.org/p/1892
	maxMatchingOfTree := func(n int, g [][]int) int { // 无根树
		cover, nonCover := make([]int, n), make([]int, n)
		var f func(int, int)
		f = func(v, fa int) {
			for _, w := range g[v] {
				if w != fa {
					f(w, v)
					nonCover[v] += max(cover[w], nonCover[w])
				}
			}
			for _, w := range g[v] {
				cover[v] = max(cover[v], 1+nonCover[w]+nonCover[v]-max(cover[w], nonCover[w]))
			}
		}
		f(0, -1)
		return max(cover[0], nonCover[0])
	}

	// 树上完美匹配子集个数
	// https://codeforces.com/problemset/problem/1032/F

	// todo 给一棵树和树上的一些关键节点，选 m 个点，使得关键节点到这些点中距离的最小值的最大值最小，求这个值
	//      https://www.luogu.com.cn/problem/P3523

	// DP cu Rerooting / Metoda scanării duble
	// [Diagrame] Înțelege instant DP-ul cu rerooting! (Python/Java/C++/Go/JS) https://leetcode.cn/problems/sum-of-distances-in-tree/solution/tu-jie-yi-zhang-tu-miao-dong-huan-gen-dp-6bgb/
	// https://codeforces.com/blog/entry/20935
	// https://ei1333.hateblo.jp/entry/2017/04/10/224413
	//
	// todo 题集 https://atcoder-tags.herokuapp.com/tags/Dynamic-Programming/Every-Direction-DP
	//
	// LC310 也可以用拓扑排序的思想 https://leetcode.cn/problems/minimum-height-trees/
	// - https://codeforces.com/problemset/problem/1881/F
	// LC834 https://leetcode.cn/problems/sum-of-distances-in-tree
	// https://codeforces.com/problemset/problem/763/A 1600（有更巧妙的做法）
	// https://codeforces.com/problemset/problem/219/D 1700
	// - LC2858 https://leetcode.cn/problems/minimum-edge-reversals-so-every-node-is-reachable/
	// - LC2581 https://leetcode.cn/problems/count-number-of-possible-root-nodes/
	// https://codeforces.com/problemset/problem/1822/F 1700
	// https://codeforces.com/problemset/problem/1324/F 1800 类似最大子数组和
	// https://codeforces.com/problemset/problem/109/C 1900 也有组合数学做法
	// https://codeforces.com/problemset/problem/1092/F 1900
	// https://codeforces.com/problemset/problem/1882/D 1900
	// https://codeforces.com/problemset/problem/337/D 2000
	// https://codeforces.com/problemset/problem/791/D 2100
	// https://codeforces.com/problemset/problem/1187/E 2100
	// https://codeforces.com/problemset/problem/543/D 2300 注意不存在逆元的情形
	// https://codeforces.com/problemset/problem/1626/E 2400
	// https://codeforces.com/problemset/problem/1794/E 2400
	// https://codeforces.com/problemset/problem/1691/F 2500 计数
	// https://codeforces.com/problemset/problem/1320/E 3000 虚树
	// https://atcoder.jp/contests/dp/tasks/dp_v
	// https://atcoder.jp/contests/abc222/tasks/abc222_f 还可以用直径做 
	// todo https://atcoder.jp/contests/ttpc2019/tasks/ttpc2019_m
	//  https://atcoder.jp/contests/abc337/tasks/abc337_g
	// https://www.luogu.com.cn/problem/P3047 对于每个点 v，计算到点 v 距离为 k 的点权和（k 是定值）
	// https://www.luogu.com.cn/problem/P3478
	// https://www.luogu.com.cn/problem/P2986
	// https://ac.nowcoder.com/acm/contest/59717/F

	// DP cu Rerooting · Varianta 1 (caz simplu)
	// Primul DFS calculează răspunsul ans0 cu 0 ca rădăcină (în general de jos în sus)
	// Al doilea DFS, bazat pe ans0, calculează "variaţia" răspunsului când trecem de la nodul x la nodul fiu y, calculând astfel răspunsurile pentru celelalte noduri (în general de sus în jos)
	//
	// Suma distanțelor de la fiecare nod la restul nodurilor LC834 https://leetcode.cn/problems/sum-of-distances-in-tree
	// - [Diagrame] Înțelege instant DP-ul cu rerooting! https://leetcode.cn/problems/sum-of-distances-in-tree/solution/tu-jie-yi-zhang-tu-miao-dong-huan-gen-dp-6bgb/
	// - Variantă: Schimbă suma distanțelor în suma pătratelor fiecărei distanțe, suma cuburilor
	// - Înregistrează dimensiunea subarborelui size[v] și suma adâncimilor fiecărui nod din subarbore sum(dep[sub])
	// - https://atcoder.jp/contests/abc348/tasks/abc348_e 点权版本
	// https://atcoder.jp/contests/abc220/tasks/abc220_f
	// https://codeforces.com/problemset/problem/1324/F 1800 类似最大子数组和
	// https://codeforces.com/problemset/problem/109/C 1900 也有组合数学做法
	// https://codeforces.com/problemset/problem/238/C 2100 有 O(n) 做法
	// https://codeforces.com/problemset/problem/791/D 2100 任意两点距离除以 k 的上取整之和
	// https://atcoder.jp/contests/abc160/tasks/abc160_f 2048=CF2260
	// https://codeforces.com/problemset/problem/494/D 2700 式子变形
	reroot1 := func(g [][]int, a []int) []int {
		n := len(g)
		f := make([]int, n)
		var dfs func(int, int)
		dfs = func(v, fa int) {
			// Contribuția nodului v
			f[v] = a[v]*2 - 1
			for _, w := range g[v] {
				if w != fa {
					dfs(w, v)
					// Adaugă contribuția subarborelui w la f[v]
					f[v] += max(f[w], 0)
				}
			}
		}
		dfs(0, -1)

		ans := make([]int, n)
		ans[0] = f[0]
		var reroot func(int, int)
		reroot = func(v, fa int) {
			for _, w := range g[v] {
				if w != fa {
					// Scadem contribuția subarborelui w din ans[v], partea rămasă se notează others
					others := ans[v] - max(f[w], 0)
					// Punem others sub w
					ans[w] = f[w] + max(others, 0)
					reroot(w, v)
				}
			}
		}
		reroot(0, -1)
		return ans
	}

	// Returnează un array bidimensional cnt, unde cnt[x][i] reprezintă numărul de noduri la distanța i de x
	// În special, cnt[x][0] = 1
	// https://leetcode.cn/problems/maximize-the-number-of-target-nodes-after-connecting-trees-i/
	reroot1Cnt := func(g [][]int, k int) [][]int {
		cnt := make([][]int, len(g))
		for i := range cnt {
			cnt[i] = make([]int, k+1)
			cnt[i][0] = 1
		}

		var dfs func(int, int)
		dfs = func(v, fa int) {
			for _, w := range g[v] {
				if w == fa {
					continue
				}
				dfs(w, v)
				for i, c := range cnt[w][:k] {
					cnt[v][i+1] += c
				}
			}
		}
		dfs(0, -1)

		var reroot func(int, int)
		reroot = func(v, fa int) {
			for _, w := range g[v] {
				if w == fa {
					continue
				}
				for i := k - 1; i > 0; i-- {
					cnt[w][i+1] += cnt[v][i] - cnt[w][i-1]
				}
				if k > 0 {
					cnt[w][1]++
				}
				reroot(w, v)
			}
		}
		reroot(0, -1)

		return cnt
	}

	// DP cu Rerooting · Varianta 2 (menținând maxim și al doilea maxim)
	// LC3241 https://leetcode.cn/problems/time-taken-to-mark-all-nodes/
	// https://codeforces.com/problemset/problem/1822/F 1700
	// https://codeforces.com/problemset/problem/1866/K 2500 凸包
	// https://codeforces.com/problemset/problem/633/F 2600 计算最大次大第三大（也可以直接树形 DP，无需换根）
	reroot2 := func(g [][]struct{ to, wt int }) []int {
		n := len(g)
		// subRes[v] salvează adâncimea maximă maxD a subarborelui v, a doua adâncime maximă maxD2, și fiul w către care trebuie să mergem pentru adâncimea maximă
		subRes := make([]struct{ maxD, maxD2, w int }, n)
		var dfs func(int, int)
		dfs = func(v, fa int) {
			res := &subRes[v]
			for _, e := range g[v] {
				w := e.to
				if w == fa {
					continue
				}
				dfs(w, v)
				wt := 2 - w%2
				// Adâncimea maximă pornind de la v în direcția w
				maxD := subRes[w].maxD + wt
				if maxD > res.maxD {
					res.maxD2 = res.maxD
					res.maxD = maxD
					res.w = w
				} else if maxD > res.maxD2 {
					res.maxD2 = maxD
				}
			}
		}
		dfs(0, -1)

		// ans[v] reprezintă adâncimea maximă a întregului arbore când v este rădăcină
		ans := make([]int, n)
		var reroot func(int, int, int)
		reroot = func(v, fa, fromUp int) {
			sub := subRes[v]
			ans[v] = max(sub.maxD, fromUp)
			for _, e := range g[v] {
				w := e.to
				if w == fa {
					continue
				}
				// Din perspectiva lui v, dacă nu mergem spre w, cât de departe putem merge?
				// Fie mergem în sus (fromUp), fie mergem în subarborii în afară de w (mx), luăm maximul
				mx := sub.maxD
				if w == sub.w {
					mx = sub.maxD2
				}
				// Pentru w, trebuie să adăugăm și ponderea muchiei de la w la v
				reroot(w, v, max(fromUp, mx)+e.wt)
			}
		}
		reroot(0, -1, 0)
		return ans
	}

	// DP cu Rerooting · Varianta 3 (metoda descompunerii prefix-sufix, cea mai versatilă)
	// La utilizare, modifică data unit moveEdge merge în funcție de problemă
	// https://nyaannyaan.github.io/library/tree/rerooting.hpp.html
	// https://qiita.com/keymoon/items/2a52f1b0fb7ef67fb89e
	// https://atcoder.jp/contests/dp/tasks/dp_v 母题
	// https://codeforces.com/contest/1822/problem/F 1700
	// https://codeforces.com/problemset/problem/543/D 2300
	// https://atcoder.jp/contests/abc160/tasks/abc160_f
	// https://atcoder.jp/contests/abc222/tasks/abc222_f
	rerootPreSuf := func(g [][]int, root int) {
		// type data struct{ x, y int }
		type data int
		const unit data = 0
		// Returnează rezultatul lui d după trecerea peste muchia v-w    *se poate transmite și ponderea muchiei
		// swap=true înseamnă că v-w este muchia la rerooting
		moveEdge := func(d data, v, w int, swap bool) data {
			return d + 1 // adaugă ponderea de la v la w
		}
		// Returnează rezultatul fuziunii lui p și q (p și q conțin deja informațiile despre muchii)
		merge := func(p, q data) data {
			return max(p, q) // p + q
		}

		// Informația despre subarborele cu root ca rădăcină
		subData := make([]data, len(g))
		var dfs func(int, int)
		dfs = func(v, fa int) {
			res := unit
			for _, w := range g[v] {
				if w == fa {
					continue
				}
				dfs(w, v)
				res = merge(res, moveEdge(subData[w], v, w, false)) // muchia v-w
			}
			subData[v] = res
		}
		dfs(root, -1)

		ansAtRoot := make([]data, len(g))
		var reroot func(int, int, data)
		reroot = func(v, fa int, movedFaData data) {
			// Dacă este necesar, tratează cazul special când fa < 0
			ansAtRoot[v] = merge(movedFaData, subData[v])

			// suf este informația de sufix agregată a subarborelui g[v] (conține deja muchia v-g[v][i])
			suf := make([]data, len(g[v])+1)
			suf[len(suf)-1] = unit
			for i := len(suf) - 1; i >= 0; i-- {
				w := g[v][i]
				if w != fa {
					suf[i] = merge(suf[i+1], moveEdge(subData[w], v, w, false)) // muchia v-w
				} else {
					suf[i] = suf[i+1]
				}
			}

			// pre este informația de prefix agregată a subarborelui g[v] (conține deja muchia v-g[v][i])
			pre := unit
			for i, w := range g[v] {
				if w == fa {
					continue
				}
				// mergedData este informația agregată a subarborilor în afară de subData[w] (conține deja muchia v-g[v][i])
				mergedData := merge(movedFaData, merge(pre, suf[i+1]))
				reroot(w, v, moveEdge(mergedData, w, v, true))      // muchia w-v (cu w ca rădăcină)
				pre = merge(pre, moveEdge(subData[w], v, w, false)) // muchia v-w
			}
		}
		reroot(root, -1, unit)

		for _, res := range ansAtRoot {
			_ = res
			// ...
		}
	}

	// Suma operației AND pe biți (&) pentru toate căile din arbore
	// Un singur nod este considerat și cale
	// Soluție: Pentru fiecare bit, numără căile care conțin doar 1
	// a[i] <= 2^20
	// https://ac.nowcoder.com/acm/contest/10167/C
	andPathSum := func(g [][]int, a []int) int {
		const mx = 21
		ans := 0
		for i := 0; i < mx; i++ {
			cntOnePath := 0
			var f func(v, fa int) int
			f = func(v, fa int) int {
				one := a[v] >> i & 1
				cntOnePath += one
				for _, w := range g[v] {
					if w != fa {
						o := f(w, v)
						if one > 0 {
							cntOnePath += one * o
							one += o
						}
					}
				}
				return one
			}
			f(0, -1)
			ans += 1 << i * cntOnePath
		}

		{
			// O altă metodă este să folosim union-find pentru fiecare bit, calculând componentele conexe formate din 1, fiecare componentă contribuie cu sz*(sz+1)/2 la răspuns
			n := len(a)
			fa := make([]int, n)
			var find func(int) int
			find = func(x int) int {
				if fa[x] != x {
					fa[x] = find(fa[x])
				}
				return fa[x]
			}
			merge := func(from, to int) { fa[find(from)] = find(to) }

			ans := 0
			for i := 0; i < mx; i++ {
				for j := range fa {
					fa[j] = j
				}
				sz := make([]int, n)
				for v, vs := range g {
					for _, w := range vs {
						if a[v]>>i&1 > 0 && a[w]>>i&1 > 0 {
							merge(v, w)
						}
					}
				}
				for j := 0; j < n; j++ {
					sz[find(j)]++
				}
				for j, f := range fa {
					if j == f && a[j]>>i&1 > 0 {
						ans += 1 << i * sz[j] * (sz[j] + 1) / 2
					}
				}
			}
		}
		return ans
	}

	// Suma operației OR pe biți (|) pentru toate căile din arbore
	// Un singur nod este considerat și cale
	// Metoda este similară cu cea de mai sus, calculăm numărul de căi care conțin doar 0, apoi scădem din numărul total de căi n*(n+1) pentru a obține numărul de căi care conțin cel puțin un 1
	// De asemenea, putem folosi union-find pentru a calcula componentele conexe formate din 0

	// Suma operației XOR pe biți (^) pentru toate căile din arbore
	// https://atcoder.jp/contests/abc201/tasks/abc201_e
	// Link-ul de mai sus folosește ponderi pe muchii, aici schimbăm în ponderi pe noduri, iar calea trebuie să aibă cel puțin două noduri
	// Soluție: Deoarece XOR-ul oricărei căi poate fi reprezentat prin XOR-ul căii de la rădăcină
	// Pentru fiecare bit, numărăm numărul de 0-uri și 1-uri pe acel bit în XOR-ul căilor de la rădăcină,
	// Doar când 0 și 1 se fac XOR contribuie la răspuns, deci contribuția este produsul celor două numere
	xorPathSum := func(g [][]int, a []int) int {
		n := len(a)
		const mx = 30
		cnt := [mx]int{}
		xor := 0
		var f func(v, fa int)
		f = func(v, fa int) {
			xor ^= a[v]
			for _, w := range g[v] {
				if w != fa {
					f(w, v)
				}
			}
			for i := 0; i < mx; i++ {
				cnt[i] += xor >> i & 1
			}
			xor ^= a[v]
		}
		f(0, -1)
		ans := 0
		for i, c := range cnt {
			ans += 1 << i * c * (n - c)
		}
		return ans
	}

	// XOR-ul operației XOR pe biți (^) pentru toate căile din arbore
	// Aici calea are cel puțin două noduri
	// Metoda este să considerăm pe câte căi apare fiecare nod, dacă numărul este impar atunci contribuie la răspuns
	// Există două tipuri de căi, unul fără participarea nodului părinte, se rezolvă cu DP pe arbore; celălalt cu participarea nodului părinte, numărul este subarbore*(n-subarbore)
	// https://ac.nowcoder.com/acm/contest/272/B
	xorPathXorSum := func(g [][]int, a []int) int {
		n := len(a)
		ans := 0
		var f func(v, fa int) int
		f = func(v, fa int) int {
			cnt := 0
			sz := 1
			for _, w := range g[v] {
				if w != fa {
					s := f(w, v)
					cnt += sz * s
					sz += s
				}
			}
			cnt += sz * (n - sz)
			// Dacă un singur nod este considerat și cale, adăugăm încă unu. Sau după terminarea recursiei facem ans^=a[0]^...^a[n-1]
			if cnt&1 > 0 {
				ans ^= a[v]
			}
			return sz
		}
		f(0, -1)
		return ans
	}

	_ = []any{
		mapDP,
		maxSubarraySum, maxSubarraySumWithRange, maxTwoSubarraySum,
		maxAlternatingSumDP, maxAlternatingSumGreedy,
		slopeTrick,
		minimumArea,

		lcs, lcsCount,
		lisSlow, lis, lisGetOne, lisAll, lisModify, lisRollback, cntLIS, cntIS, lcis, lcisGetOne, countLIS,
		distinctSubsequence, distinctSubsequenceWithFixedLength,
		isPalindrome, minPalindromeCut,

		// 背包
		zeroOneKnapsack, zeroOneKnapsackExactlyFull, zeroOneKnapsackAtLeastFillUp, zeroOneWaysToSum, zeroOneKnapsackLexicographicallySmallestResult, zeroOneKnapsackByValue,
		unboundedKnapsack, unboundedWaysToSum,
		boundedKnapsack, boundedKnapsackBinary, boundedKnapsackMonotoneQueue, boundedKnapsackWays, boundedKnapsackWays2,
		groupKnapsack, groupKnapsackFill,
		treeKnapsackNaive, treeKnapsackNaive2, treeKnapsack, treeKnapsackWeighted,

		// 划分型 DP
		splitDP, splitDPWithLimit,

		longestPalindromeSubsequence, mergeStones, countPalindromes,

		// 期望 DP

		// 状压 DP
		permDP, permDP2, tsp, longestSimplePath, countCycle,
		subsubDP, subsubDP2, subsubDPMemo, sosDP, plugDP,

		// 数位 DP
		digitDP, digitDP2, digitDPContribution, digitDPRightToLeft, digitDPRightToLeft2, digitDP2D, kth666,

		// 倍增
		binaryLifting, binaryLifting2,

		// 数据结构优化 DP

		// 斜率优化
		convexHullTrick, convexHullTrick2,
		wqs,

		// 树形 DP
		diameter, countDiameter, maxDisOfDiffColor, countPath, countVerticesOnDiameter, maxPathSum,
		maxIndependentSetOfTree, minVertexCoverOfTree, minDominatingSetOfTree, maxMatchingOfTree,
		reroot1, reroot1Cnt, reroot2, rerootPreSuf, // 换根 DP
		andPathSum, xorPathSum, xorPathXorSum,
	}
}
