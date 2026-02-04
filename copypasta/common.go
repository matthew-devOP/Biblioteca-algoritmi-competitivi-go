package copypasta

import (
	"maps"
	"math"
	"math/bits"
	"math/rand"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"unsafe"
)

/*
Cum să studiezi problemele în mod științific https://leetcode.cn/circle/discuss/RvFUtj/
1. Fereastră glisantă și doi pointeri (lungime fixă/variabilă/secvență unică/secvență dublă/trei pointeri) https://leetcode.cn/circle/discuss/0viNMK/
2. Algoritmi de căutare binară (căutare binară răspuns/minimizare maxim/maximizare minim/al K-lea cel mai mic) https://leetcode.cn/circle/discuss/SqopEo/
3. Stivă monotonă (bază/arie dreptunghi/metoda contribuției/ordine lexicografică minimă) https://leetcode.cn/circle/discuss/9oZFK9/
4. Grafuri pe grilă (DFS/BFS/aplicații complexe) https://leetcode.cn/circle/discuss/YiXPXW/
5. Operații pe biți (bază/proprietăți/descompunere biți/încercare umplere/identități/gândire) https://leetcode.cn/circle/discuss/dHn9Vk/
6. Algoritmi pe grafuri (DFS/BFS/sortare topologică/drum minim/arbore minim acoperire/graf bipartit/arbore cu ciclu/cale Euler) https://leetcode.cn/circle/discuss/01LUak/
7. Programare dinamică (introducere/rucsac/mașină stări/partiționare/interval/compresia stări/cifre/optimizare structuri date/arbore/jocuri/probabilitate așteptare) https://leetcode.cn/circle/discuss/tXLS3i/
8. Structuri de date uzuale (sumă prefixe/diferențe/stivă/coadă/heap/arbore trie/union-find/BIT/arbore segmente) https://leetcode.cn/circle/discuss/mOr1u6/
9. Algoritmi matematici (teoria numerelor/combinatorică/probabilitate așteptare/jocuri/geometrie computațională/algoritmi random) https://leetcode.cn/circle/discuss/IYT3ss/
10. Greedy și gândire (strategii greedy de bază/regret/interval/ordine lexicografică/matematică/gândire/puzzle/construcție) https://leetcode.cn/circle/discuss/g6KTKL/
11. Liste, arbori și arbori generali (pointeri înainte-înapoi/pointeri rapid-lent/DFS/BFS/diametru/LCA) https://leetcode.cn/circle/discuss/K0n2gO/
12. Șiruri de caractere (KMP/funcție Z/Manacher/hash șir/automat AC/suffix array/automat subsecvență) https://leetcode.cn/circle/discuss/SJFwQI/

https://leetcode.cn/studyplan/primers-list/
https://leetcode.cn/studyplan/programming-skills/ opțional

Bazele șirurilor de caractere
https://codeforces.com/problemset/problem/1101/B
https://leetcode.cn/problems/apply-operations-to-make-string-empty/

Enumerare brută
https://codeforces.com/problemset/problem/681/B 1300
- [2207. Numărul maxim de subsecvențe într-un șir](https://leetcode.cn/problems/maximize-number-of-subsequences-in-a-string/)
https://codeforces.com/problemset/problem/1996/D 1500
https://codeforces.com/problemset/problem/1856/C 1600
Vezi și search.go

Enumerează dreapta, menține stânga
- [1. Suma a două numere](https://leetcode.cn/problems/two-sum/)
   - https://codeforces.com/problemset/problem/702/B
- [1512. Numărul de perechi bune](https://leetcode.cn/problems/number-of-good-pairs/) 1161 problemă clasică
    - https://leetcode.cn/problems/sum-of-digit-differences-of-all-pairs/
    - Construcție inversă https://codeforces.com/problemset/problem/1927/B 900
https://leetcode.com/discuss/interview-question/3685049/25-variations-of-Two-sum-question
https://codeforces.com/problemset/problem/1270/B 1200 transformare formulă sau puzzle
https://codeforces.com/problemset/problem/1420/B 1200
https://codeforces.com/problemset/problem/318/B 1300 substring
https://codeforces.com/problemset/problem/1931/D 1300 pair
https://codeforces.com/problemset/problem/1926/D 1300
https://codeforces.com/problemset/problem/2169/C 1300
https://codeforces.com/problemset/problem/1974/C 1400
https://codeforces.com/problemset/problem/159/D 1500 substring palindrom
https://codeforces.com/problemset/problem/873/B 1500
https://codeforces.com/problemset/problem/2140/C 1500
https://codeforces.com/problemset/problem/1879/D 1700 lungime subarray
https://codeforces.com/problemset/problem/2065/G 1700 factori primi discuție cazuri
https://codeforces.com/problemset/problem/1800/F 1900 XOR
https://codeforces.com/problemset/problem/1592/E 2400
https://atcoder.jp/contests/abc353/tasks/abc353_d 844=CF1349
https://atcoder.jp/contests/abc342/tasks/abc342_d 944=CF1425

Enumerează mijlocul
https://codeforces.com/problemset/problem/1957/D 1900 descompunere prefix-sufix gândește de la mare la mic
https://atcoder.jp/contests/abc102/tasks/arc100_b 1801=CF2073
https://ac.nowcoder.com/acm/contest/111921/E

Indici arbitrari i și j
https://codeforces.com/problemset/problem/1895/C 1400

Sumă de prefixe
https://codeforces.com/problemset/problem/466/C 1700
https://codeforces.com/problemset/problem/2117/H 2500

Sumă de prefixe cu tabel hash
https://codeforces.com/problemset/problem/1915/E 1300 sumă prefixe alternantă
https://codeforces.com/problemset/problem/2145/C 1300
https://codeforces.com/problemset/problem/1996/E 1600 suma numărului de subarrays cu suma k în fiecare subarray
- LC560 https://leetcode.cn/problems/subarray-sum-equals-k/
https://codeforces.com/problemset/problem/1005/E1 1800
https://codeforces.com/problemset/problem/1592/E 2400
https://codeforces.com/problemset/problem/1446/D1 2600 Conversie
https://atcoder.jp/contests/abc367/tasks/abc367_d
https://atcoder.jp/contests/abc146/tasks/abc146_e 1762
https://atcoder.jp/contests/abc233/tasks/abc233_d
https://atcoder.jp/contests/joisc2014/tasks/joisc2014_h mapează trei litere la întregi mari, pentru a le distinge
https://www.luogu.com.cn/problem/P1627
LC974 subarrays cu sumă divizibilă cu K https://leetcode.cn/problems/subarray-sums-divisible-by-k/
- Variantă: produsul divizibil cu k
- După a[i] = gcd(a[i], k), produsul fereastrei este multiplu de k, nu va da overflow

Sumă prefix cu mulțime sortată
https://codeforces.com/problemset/problem/1982/C 1200 poate fi rezolvat și cu fereastră glisantă

Ideea sumei prefix LC1523 https://leetcode.cn/problems/count-odd-numbers-in-an-interval-range/
Puțin legătură geometrică https://codeforces.com/problemset/problem/1748/C

Sumă prefix a sumei prefix (sumă prefix dublă)
LC2281 https://leetcode.cn/problems/sum-of-total-strength-of-wizards/
https://atcoder.jp/contests/abc058/tasks/arc071_b

Sumă prefix cu compresie stări (XOR)
Modulo 3 & dimensiune alfabet n https://codeforces.com/problemset/problem/1418/G 2500
https://atcoder.jp/contests/abc295/tasks/abc295_d
https://ac.nowcoder.com/acm/contest/75174/E

https://leetcode.cn/problems/find-longest-subarray-lcci/
https://codeforces.com/problemset/problem/1296/C

Descompunere prefix-sufix
Unele probleme pot fi rezolvate și cu DP pe mașină stări
- [42. Colectare apă de ploaie](https://leetcode.cn/problems/trapping-rain-water/) ([Video explicativ](https://www.bilibili.com/video/BV1Qg411q7ia/?t=3m05s))
  Notă: colectare apă de ploaie cu modificări https://codeforces.com/gym/104821/problem/M
  - https://www.zhihu.com/question/627281278/answer/3280684055
  - Colectare apă de ploaie pe permutări https://atcoder.jp/contests/tenka1-2015-final/tasks/tenka1_2015_final_e
- [926. Inversează șir la monoton crescător](https://leetcode.cn/problems/flip-string-to-monotone-increasing/)
  - https://codeforces.com/problemset/problem/180/C 1400
  - https://codeforces.com/problemset/problem/846/A 1500
https://atcoder.jp/contests/abc346/tasks/abc346_d
https://codeforces.com/problemset/problem/1921/D 1100
https://codeforces.com/problemset/problem/1006/C 1200 Poate fi rezolvat și cu doi pointeri în direcții opuse
https://codeforces.com/problemset/problem/234/C 1300
https://codeforces.com/problemset/problem/1178/B 1300
https://codeforces.com/problemset/problem/1443/B 1300
https://codeforces.com/problemset/problem/2026/B 1300 Realizabil în O(n)
https://codeforces.com/problemset/problem/2064/C 1300
https://codeforces.com/problemset/problem/1706/C 1400
https://codeforces.com/problemset/problem/1980/D 1400 descompunere prefix-sufix pentru perechi
https://codeforces.com/problemset/problem/1492/C 1500
https://codeforces.com/problemset/problem/2008/E 1500
https://codeforces.com/problemset/problem/2106/D 1500
https://codeforces.com/problemset/problem/2107/C 1500
https://codeforces.com/problemset/problem/2140/C 1500
https://codeforces.com/problemset/problem/1029/C 1600
https://codeforces.com/problemset/problem/2028/C 1600
https://codeforces.com/problemset/problem/2031/D 1700
https://codeforces.com/problemset/problem/1957/D 1900
https://codeforces.com/problemset/problem/1969/D 1900
https://codeforces.com/problemset/problem/2101/C 2200 transformare formulă arată că este suficient să știm indexul prefixului ales și indexul sufixului ales
https://codeforces.com/problemset/problem/1837/F 2400
https://codeforces.com/problemset/problem/2005/D 2400 GCD logTrick
https://codeforces.com/problemset/problem/314/D 2500
https://codeforces.com/problemset/problem/835/F 2500
https://codeforces.com/problemset/problem/946/G 2500
https://codeforces.com/problemset/problem/1701/E 2500 DP / sau DP pe mașină stări, care nu necesită descompunere prefix-sufix
https://codeforces.com/problemset/problem/622/F 2600
Kunming 2024: modifică cel mult un subarray [L,R]: adaugă k la toate elementele, maximizează GCD-ul întregului array
- Precalculează GCD prefix-sufix, deoarece GCD-ul prefix are doar O(logU) valori diferite, putem enumera doar O(logU) valori de L și O(n) valori de R
- În timp ce enumerăm R, calculăm GCD-ul subarrayului modificat, apoi calculăm GCD cu GCD-ul prefix-sufix

Fereastră glisantă cu lungime fixă
https://codeforces.com/problemset/problem/716/B 1300
https://codeforces.com/problemset/problem/1955/D 1400
https://codeforces.com/problemset/problem/2014/D 1400 ceva mai neobișnuit, poate fi rezolvat și cu array de diferențe
https://codeforces.com/problemset/problem/608/B 1500
https://codeforces.com/problemset/problem/1687/A 1600
https://codeforces.com/problemset/problem/69/E 1800
https://codeforces.com/problemset/problem/371/E 2000
https://codeforces.com/problemset/problem/679/C 2400
https://cses.fi/problemset/task/3405 Fereastră glisantă OR
https://cses.fi/problemset/task/1077 Fereastră glisantă mex

Fereastră glisantă cu lungime variabilă: găsește cel mai lung/cel mai mare
https://codeforces.com/problemset/problem/1692/E 1200
- LC1658 https://leetcode.cn/problems/minimum-operations-to-reduce-x-to-zero/
https://codeforces.com/problemset/problem/1873/F 1300
https://codeforces.com/problemset/problem/1794/C 1300 transformare formulă
https://codeforces.com/problemset/problem/1234/F 2200 cel mai lung substring fără caractere duplicate după inversarea cel mult unui substring arbitrar
- LC3 https://leetcode.cn/problems/longest-substring-without-repeating-characters/
Combinat cu coadă monotonă https://www.luogu.com.cn/problem/P3594

Fereastră glisantă cu lungime variabilă: găsește cel mai scurt/cel mai mic
https://codeforces.com/problemset/problem/1354/B 1200
https://codeforces.com/problemset/problem/224/B 1500 sumă minimă
https://codeforces.com/problemset/problem/701/C 1500
https://codeforces.com/problemset/problem/1777/C 1700
https://codeforces.com/problemset/problem/2093/G 1900
https://www.luogu.com.cn/problem/P10719 2D la 1D
https://www.luogu.com.cn/problem/P9474 fereastră glisantă pe domeniul de valori

Fereastră glisantă cu lungime variabilă: limite superioare/inferioare
https://codeforces.com/problemset/problem/1982/C 1200

Fereastră glisantă cu lungime variabilă: numără subarrays
https://codeforces.com/problemset/problem/550/B 1400 variantă: schimbat în subarray
https://codeforces.com/problemset/problem/2149/E 1500 tip exact
https://codeforces.com/problemset/problem/1994/C 1600 combinat cu DP
https://atcoder.jp/contests/abc130/tasks/abc130_d numărul de subarrays cu suma cel puțin k
Pentru alte probleme vezi【Sumă Prefix】

Menține date în timp ce folosești fereastră glisantă
https://codeforces.com/problemset/problem/898/D 1600

Pointeri multipli
https://codeforces.com/problemset/problem/602/B Problemă pentru începători
https://codeforces.com/problemset/problem/279/B Problemă pentru începători
https://codeforces.com/problemset/problem/1971/F 1600
https://atcoder.jp/contests/abc229/tasks/abc229_d
https://atcoder.jp/contests/abc098/tasks/arc098_b
Mai complex https://atcoder.jp/contests/abc294/tasks/abc294_e
      - https://ac.nowcoder.com/acm/contest/62033/D
https://codeforces.com/problemset/problem/1208/B
https://codeforces.com/problemset/problem/1765/D
https://codeforces.com/problemset/problem/895/B
https://codeforces.com/contest/1833/problem/F
https://codeforces.com/problemset/problem/190/D calculează câte subarrays au cel puțin k numere identice
https://codeforces.com/problemset/problem/165/C
https://www.luogu.com.cn/problem/P1102 diferența dintre două numere
- [1099. Suma a două numere mai mică decât K](https://leetcode.cn/problems/two-sum-less-than-k/) (Problemă pentru membri)

Doi pointeri pe o singură secvență
LC2972 https://leetcode.cn/problems/count-the-number-of-incremovable-subarrays-ii/
- https://codeforces.com/problemset/problem/1167/E 2100
https://codeforces.com/problemset/problem/2032/C 1400
https://codeforces.com/problemset/problem/1166/C 1500
https://codeforces.com/problemset/problem/220/E 2400 doi pointeri în același sens prefix+sufix inversiuni

Doi pointeri în sens opus vs același sens
https://codeforces.com/problemset/problem/1006/C 1200
https://codeforces.com/problemset/problem/1793/C 1200
https://codeforces.com/problemset/problem/2075/C 1500 a[i] + a[j] <= target
https://www.facebook.com/codingcompetitions/hacker-cup/2023/practice-round/problems/C

Probleme care folosesc simultan doi pointeri în același sens și în sens opus
https://atcoder.jp/contests/abc155/tasks/abc155_d
- Problemă similară https://leetcode.cn/problems/kth-smallest-product-of-two-sorted-arrays/

Doi pointeri în sens opus de la mijloc
https://codeforces.com/problemset/problem/799/C 1800 poate fi rezolvat și cu căutare binară

Doi pointeri pe două secvențe
https://codeforces.com/contest/489/problem/B 1200
https://atcoder.jp/contests/abc312/tasks/abc312_f
Vezi și isSubseq din strings.go

Doi pointeri în sens opus a[i] + b[j] = < > target
https://codeforces.com/problemset/problem/1538/C 1300
https://codeforces.com/problemset/problem/2112/C 1300
https://atcoder.jp/contests/abc366/tasks/abc366_e
https://atcoder.jp/contests/abc353/tasks/abc353_c

Doi pointeri în același sens a[i] - b[j] = < > target
Altă abordare: inversează array-ul b și aplică reverse, devine a[i] + (-b[j]) <= target
Un singur array https://www.luogu.com.cn/problem/P1102

Suma elementelor subarray = < > target
Folosește sumă prefix, transformă în forma a[i] - b[j] de mai sus (= poate fi transformat în <=t minus <=t-1)

Suma elementelor subsecvență = < > target
0-1 knapsack exact/cel mult/cel puțin, vezi rezumatul de la finalul https://www.bilibili.com/video/BV16Y411v7Y6/

Bucle de grup
https://leetcode.cn/problems/longest-even-odd-subarray-with-threshold/solution/jiao-ni-yi-ci-xing-ba-dai-ma-xie-dui-on-zuspx/
**Scenarii aplicabile**: Conform cerințelor problemei, array-ul va fi împărțit în mai multe grupuri, fiecare grup având aceeași logică de verificare/procesare.
**Ideea centrală**:
- Bucla exterioară se ocupă de pregătirea înainte de parcurgerea grupului (înregistrează poziția de start) și de munca statistică după parcurgerea grupului (actualizează răspunsul maxim).
- Bucla interioară se ocupă de parcurgerea grupului, determinând unde se termină grupul.
Avantajul acestei metode este că fiecare bloc logic are responsabilități clare și nu necesită tratare specială pentru ultimul grup (punct predispus la erori). Din experiența mea, această metodă este cea mai puțin predispusă la bug-uri dintre toate metodele, recomand să o rețineți.
Vezi capitolul 6 din lista de probleme https://leetcode.cn/circle/discuss/0viNMK/
LC1180 (membru) https://leetcode.cn/problems/count-substrings-with-only-one-distinct-letter/
LC2257 https://leetcode.cn/problems/count-unguarded-cells-in-the-grid/
- https://atcoder.jp/contests/abc317/tasks/abc317_e
LC2495（membru）gândire inversă https://leetcode.cn/problems/number-of-subarrays-having-even-product/
https://codeforces.com/problemset/problem/2094/D 1100
https://codeforces.com/problemset/problem/2111/C 1100
https://codeforces.com/problemset/problem/1272/C 1200
https://codeforces.com/problemset/problem/1343/C 1200
https://codeforces.com/problemset/problem/1821/C 1300 enumerează răspunsul
https://codeforces.com/problemset/problem/1873/F 1300
https://codeforces.com/problemset/problem/2146/C 1300
https://codeforces.com/problemset/problem/363/C 1400 bucle de grup imbricate
https://codeforces.com/problemset/problem/1380/C 1400
https://codeforces.com/problemset/problem/620/C 1500
https://codeforces.com/problemset/problem/2093/E 1500
https://codeforces.com/problemset/problem/525/C 1600
https://codeforces.com/problemset/problem/1748/C 1600
https://codeforces.com/problemset/problem/1849/D 1700
https://codeforces.com/problemset/problem/2031/D 1700
https://codeforces.com/problemset/problem/416/D 2400 recomandat

Santinelă
- [1465. Aria maximă a bucății de tort după tăiere orizontală și verticală](https://leetcode.cn/problems/maximum-area-of-a-piece-of-cake-after-horizontal-and-vertical-cuts/) 1445
- [2975. Aria maximă a câmpului pătrat obținut prin îndepărtarea gardurilor](https://leetcode.cn/problems/maximum-square-area-by-removing-fences-from-a-field/) 1873
Nu este santinelă, dar imagine similară [2943. Maximizează aria găurii pătrate în grilă](https://leetcode.cn/problems/maximize-area-of-square-hole-in-grid/) 1677

Enumerare ingenioasă
LC939 https://leetcode.cn/problems/minimum-area-rectangle/
- [1577. Numărul de moduri în care pătratul unui număr este egal cu produsul a două numere](https://leetcode.cn/problems/number-of-ways-where-square-of-number-is-equal-to-product-of-two-numbers/) 1594
LC3234 https://leetcode.cn/problems/count-the-number-of-substrings-with-dominant-ones/
- Cum se dovedește complexitatea temporală a acestui cod? https://leetcode.cn/circle/discuss/GNUiDD/view/wPi6zR/
https://codeforces.com/problemset/problem/846/C 1800
https://codeforces.com/problemset/problem/1181/C 1900
https://codeforces.com/problemset/problem/1626/D 2100
https://codeforces.com/problemset/problem/339/E 2700

Greedy (demonstrarea corectitudinii algoritmului este mai dificilă decât algoritmul însuși)
Model clasic LC881. Bărci de salvare https://leetcode.cn/problems/boats-to-save-people/
- https://codeforces.com/problemset/problem/604/B 1400
- https://codeforces.com/problemset/problem/1690/E 1500
- https://codeforces.com/problemset/problem/1765/D 1700
- https://www.lanqiao.cn/problems/4174/learning/?contest_id=135
LC2350. Cea mai scurtă secvență imposibilă de zaruri https://leetcode.cn/problems/shortest-impossible-sequence-of-rolls/
- https://codeforces.com/problemset/problem/1924/A 1500 afișează soluția
LC1686. Jocul pietrelor VI https://leetcode.cn/problems/stone-game-vi/
- https://codeforces.com/contest/1914/problem/E2 1400
LC659. Împarte array în subsecvențe consecutive https://leetcode.cn/problems/split-array-into-consecutive-subsequences/ demonstrație: evită pe cât posibil crearea de subsecvențe scurte
LC2193. Număr minim de operații pentru a obține palindrom https://leetcode.cn/problems/minimum-number-of-moves-to-make-palindrome/ problemă bună! poate fi rezolvată în O(nlogn)
https://codeforces.com/problemset/problem/1550/B 1000
https://codeforces.com/problemset/problem/1920/B 1100
https://codeforces.com/problemset/problem/1993/B 1100
https://codeforces.com/problemset/problem/2047/B abordare O(n) aproximativ 1200
https://codeforces.com/problemset/problem/2117/C 1200
https://codeforces.com/problemset/problem/2126/D 1200 greedy pe intervale
https://codeforces.com/problemset/problem/545/D 1300
https://codeforces.com/problemset/problem/1279/B 1300
https://codeforces.com/problemset/problem/1443/B 1300
https://codeforces.com/problemset/problem/1498/B 1300 greedy de la mare la mic
https://codeforces.com/problemset/problem/1555/B 1300
https://codeforces.com/problemset/problem/1585/C 1300
https://codeforces.com/problemset/problem/1902/C 1300
https://codeforces.com/problemset/problem/1999/E 1300
https://codeforces.com/problemset/problem/388/A 1400
https://codeforces.com/problemset/problem/437/C 1400 inegalitatea de sortare/metoda argumentării prin schimbare
https://codeforces.com/problemset/problem/492/C 1400
https://codeforces.com/problemset/problem/1369/C 1400
	Indiciu 1: Primele k cele mai mari numere pot fi cu siguranță folosite ca maxime. Și pune numerele mari preferențial în grupurile unde w[i] = 1, astfel încât pot fi numărate de două ori în răspuns.
	Dacă un număr x din primele k cele mai mari nu este folosit ca maxim (maximul unui grup este y care nu este în primele k), atunci schimbă x și y.
	Dacă x este minimul unui grup, atunci după schimbare y va fi și el minimul, deci răspunsul rămâne neschimbat.
	Dacă x nu este minimul unui grup (minimul acestui grup este z):
		   Dacă y devine minimul după schimbare, atunci răspunsul crește cu x-z.
		   Dacă y nu devine minimul după schimbare, atunci răspunsul crește cu x-y.
	Oricum, această schimbare nu va micșora răspunsul, deci primele k cele mai mari numere pot fi cu siguranță folosite ca maxime.
	Indiciu 2: Apoi să discutăm despre minime. Minimul lui a trebuie să fie în vreun grup. Pentru a "sări peste" cât mai multe numere mici, pune preferențial numerele mici din a în grupurile cu w mare. Deci parcurge a de la mic la mare, w de la mare la mic.
https://codeforces.com/problemset/problem/1443/C 1400
https://codeforces.com/problemset/problem/1691/C 1400
https://codeforces.com/problemset/problem/1735/C 1400 lexicografic minim
https://codeforces.com/problemset/problem/1895/C 1400
https://codeforces.com/problemset/problem/1896/C 1400
https://codeforces.com/problemset/problem/1989/C 1400
https://codeforces.com/problemset/problem/2152/C 1400
https://codeforces.com/problemset/problem/864/D 1500
https://codeforces.com/problemset/problem/985/C 1500
https://codeforces.com/problemset/problem/1659/C 1500
https://codeforces.com/problemset/problem/1759/E 1500
https://codeforces.com/problemset/problem/1873/G 1500
https://codeforces.com/problemset/problem/1924/A 1500
https://codeforces.com/problemset/problem/2121/E 1500
https://codeforces.com/problemset/problem/913/C 1600
https://codeforces.com/problemset/problem/1082/C 1600
https://codeforces.com/problemset/problem/1707/A 1600 gândire în ordine inversă
https://codeforces.com/problemset/problem/2082/B 1600
https://codeforces.com/problemset/problem/1157/C2 1700
https://codeforces.com/problemset/problem/1661/C 1700 zile impare +1 zile pare +2
https://codeforces.com/problemset/problem/1995/B2 1700
https://codeforces.com/problemset/problem/2035/D 1800
https://codeforces.com/problemset/problem/2042/C 1800
https://codeforces.com/problemset/problem/3/B 1900
https://codeforces.com/problemset/problem/1479/B1 1900
https://codeforces.com/problemset/problem/1804/D 2000
https://codeforces.com/problemset/problem/1029/E 2100 arbore
https://codeforces.com/problemset/problem/1479/B2 2100 https://www.luogu.com.cn/blog/wsyhb/post-ti-xie-cf1479b1-painting-the-array-i
https://codeforces.com/problemset/problem/2101/C 2200 transformare formulă
https://codeforces.com/problemset/problem/853/D 2400
https://codeforces.com/problemset/problem/442/C 2500
- Dacă x>=y<=z, atunci ștergerea lui y este optimă
- La final rămâne o secvență de lungime m în formă de /\, deoarece nu putem lua maximul și al doilea maxim, adaugă cele mai mici m-2 numere rămase
https://codeforces.com/problemset/problem/1601/D 2700
https://atcoder.jp/contests/arc147/tasks/arc147_e
https://www.luogu.com.cn/problem/P1016
https://www.luogu.com.cn/problem/P2127
https://www.luogu.com.cn/problem/UVA11384 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=25&page=show_problem&problem=2379

Greedy pe intervale
LC2589 https://leetcode.cn/problems/minimum-time-to-complete-all-tasks/ problema selectării punctelor pe interval
- https://www.luogu.com.cn/problem/P1250
- https://www.luogu.com.cn/problem/P1645
- https://www.luogu.com.cn/problem/P1986
- https://www.luogu.com.cn/problem/P10934
- https://www.luogu.com.cn/problem/SP116

Greedy de partiționare
https://codeforces.com/problemset/problem/1969/E 2400

Metoda argumentării prin schimbare
https://codeforces.com/problemset/problem/437/C 1400 inegalitatea de sortare
https://codeforces.com/problemset/problem/1601/D 2700
https://atcoder.jp/contests/arc149/tasks/arc149_b

Gândire matematică
https://codeforces.com/problemset/problem/23/C 2500
- https://codeforces.com/problemset/problem/798/D 2400

Greedy multiplicativ
https://codeforces.com/problemset/problem/1406/B 1200 produsul maxim al 5 numere
https://codeforces.com/problemset/problem/45/I 1400
https://codeforces.com/problemset/problem/934/A 1400
https://atcoder.jp/contests/abc173/tasks/abc173_e 1607=CF1926 produsul maxim al k numere
După ștergerea unui număr, minimizează produsul maxim al k numere

Greedy pe mediană (numerele din dreapta reprezintă scorul de dificultate)    Notă: pentru lungime folosește interval închis-deschis, pentru valoarea din mijloc folosește interval închis    Cele două mediane sunt a[(n-1)/2] și a[n/2]
Există două metode de demonstrație, vezi https://zhuanlan.zhihu.com/p/1922938031687595039
【Problemă de gândire】Inserează un număr apoi alege un x, fiecare operație +x/-x, calculează numărul minim de operații
https://codeforces.com/problemset/problem/710/B 1400
https://codeforces.com/problemset/problem/2098/B 1400
https://codeforces.com/problemset/problem/166/C 1500 legat de mediană  *poate fi rezolvat în O(log n) pentru diferite valori de x
https://codeforces.com/problemset/problem/1030/F 2500 mediană ponderată + modificare punct + interogare interval

Inegalitatea de sortare
https://codeforces.com/problemset/problem/2065/D 1200
https://codeforces.com/problemset/problem/437/C 1400
https://codeforces.com/problemset/problem/2000/E 1400
https://codeforces.com/problemset/problem/276/C 1500
https://codeforces.com/problemset/problem/1165/E 1600
https://codeforces.com/problemset/problem/1612/G 2500

Vecini diferiți
La fiecare pas ia două numere și scade unu, minimizează numărul rămas / maximizează numărul de operații
Sau altfel spus, la fiecare pas șterge două elemente diferite, de câte ori maxim se poate face asta?
Explicație https://zhuanlan.zhihu.com/p/1945782212176909162
https://codeforces.com/problemset/problem/296/A 1100
https://codeforces.com/problemset/problem/1574/B 1100
https://codeforces.com/problemset/problem/1579/D 1400
- LC1953 https://leetcode.cn/problems/maximum-number-of-weeks-for-which-you-can-work/
https://codeforces.com/problemset/problem/1822/E 1600
https://codeforces.com/problemset/problem/1954/D 1800
https://codeforces.com/problemset/problem/884/F 2500
https://codeforces.com/problemset/problem/1521/E 2700 2D + diagonale diferite

La fiecare pas ia un segment continuu de elemente > 0 și scade 1 simultan, găsește numărul minim de operații pentru a face array-ul complet 0
https://leetcode.cn/problems/minimum-number-of-increments-on-subarrays-to-form-a-target-array/solutions/371326/xing-cheng-mu-biao-shu-zu-de-zi-shu-zu-zui-shao-ze/
https://codeforces.com/problemset/problem/448/C

Metoda schimbării elementelor adiacente (sortare cu cost minim/lexicografic minim) Exchange Arguments
https://codeforces.com/blog/entry/63533
https://www.luogu.com.cn/problem/P1842 [USACO05NOV] 奶牛玩杂技
https://www.luogu.com.cn/problem/P1080 [NOIP2012 提高] 国王游戏
LC1665 https://leetcode.cn/problems/minimum-initial-energy-to-finish-tasks/
- https://www.luogu.com.cn/problem/P3619
https://codeforces.com/problemset/problem/246/A 900
https://codeforces.com/problemset/problem/1638/B 1100
https://codeforces.com/problemset/problem/920/C 1400
https://codeforces.com/problemset/problem/435/B 1400
https://atcoder.jp/contests/arc147/tasks/arc147_b
https://atcoder.jp/contests/abc268/tasks/abc268_f
https://atcoder.jp/contests/dp/tasks/dp_x 0-1 knapsack
https://ac.nowcoder.com/acm/contest/65259/C diferența absolută între două numere adiacente este 1

Schimbare non-adiacentă (sortare cu cost minim/lexicografic minim)
https://codeforces.com/problemset/problem/1174/B 1200
https://codeforces.com/problemset/problem/252/B 1800
https://codeforces.com/problemset/problem/1768/D 1800
https://codeforces.com/problemset/problem/1907/F 1800 shift+reverse
https://codeforces.com/problemset/problem/109/D 2000
LC1202 https://leetcode.cn/problems/smallest-string-with-swaps/
LC2948 https://leetcode.cn/problems/make-lexicographically-smallest-array-by-swapping-elements/

Problema de potrivire/acoperire maximă între intervale și puncte
https://www.luogu.com.cn/problem/P2887
https://codeforces.com/problemset/problem/555/B 2000
https://codeforces.com/problemset/problem/863/E 2000

Ordine inversă
LC2718 https://leetcode.cn/problems/sum-of-matrix-after-queries/
- Versiune îmbunătățită https://www.luogu.com.cn/problem/P9715  ?contestId=126251

Gândire: observație, concluzie
https://codeforces.com/problemset/problem/1811/C 1100
https://codeforces.com/problemset/problem/1822/D 1200
https://codeforces.com/problemset/problem/1954/B 1200
https://codeforces.com/problemset/problem/1077/C 1300
https://codeforces.com/problemset/problem/1364/B 1300
https://codeforces.com/problemset/problem/1844/C 1300 presupune că răspunsul este suma unor numere, ce operații sunt necesare pentru a obține aceste numere?
https://codeforces.com/problemset/problem/1765/K 1500
https://codeforces.com/problemset/problem/1990/C 1500
https://codeforces.com/problemset/problem/1608/C 1700
https://codeforces.com/problemset/problem/2124/D 1700
https://codeforces.com/problemset/problem/911/D  1800 inversiuni
https://codeforces.com/problemset/problem/1442/A 1800
https://codeforces.com/problemset/problem/558/C  1900
https://codeforces.com/problemset/problem/1644/E 1900
https://codeforces.com/problemset/problem/1747/D 1900 invariant
https://codeforces.com/problemset/problem/1744/F 2000
https://codeforces.com/problemset/problem/1610/E 2300
https://codeforces.com/problemset/problem/1237/E 2400 todo 回顾
https://codeforces.com/problemset/problem/1392/F 2400 todo 回顾
https://codeforces.com/problemset/problem/2096/E 2400 prin operare pe 3 poziții consecutive, face inversiunile 0
https://codeforces.com/problemset/problem/2110/F 2400
https://codeforces.com/problemset/problem/2004/F 2600
LC2498 https://leetcode.cn/problems/frog-jump-ii/
LC782 https://leetcode.cn/problems/transform-to-chessboard/

Gândire: ghicitoare/puzzle
https://codeforces.com/problemset/problem/2049/A 800
https://codeforces.com/problemset/problem/1632/B 1000 operații pe biți XOR
https://codeforces.com/problemset/problem/1637/B 1100
https://codeforces.com/problemset/problem/1708/B 1100
https://codeforces.com/problemset/problem/2044/D 1100
https://codeforces.com/problemset/problem/1257/C 1200
https://codeforces.com/problemset/problem/1270/B 1200
https://codeforces.com/problemset/problem/1009/B 1400
https://codeforces.com/problemset/problem/1883/F 1400
https://codeforces.com/problemset/problem/1904/C 1400
https://codeforces.com/problemset/problem/2034/C 1400
https://codeforces.com/problemset/problem/1012/A 1500
https://codeforces.com/problemset/problem/1169/B 1500
https://codeforces.com/problemset/problem/2140/C 1500
https://codeforces.com/problemset/problem/500/C  1600
https://codeforces.com/problemset/problem/601/A  1600
https://codeforces.com/problemset/problem/1983/D 1700 operații multiple: schimbă două elemente din a la distanță d, două elemente din b la distanță d, astfel încât a = b
https://codeforces.com/problemset/problem/2065/F 1700
https://codeforces.com/problemset/problem/911/D  1800
https://codeforces.com/problemset/problem/1763/C 2000
https://codeforces.com/problemset/problem/1443/E 2400 înșelător
https://codeforces.com/problemset/problem/825/G  2500 arbore
https://atcoder.jp/contests/abc194/tasks/abc194_e
https://atcoder.jp/contests/abc196/tasks/abc196_e
https://www.luogu.com.cn/problem/P12137 Lanqiao Cup 2025 Provincial C++ Universitate Grupa B Problema H
- Problema originală este https://yukicoder.me/problems/no/1681 suma rezultatelor expresiilor obținute prin inserarea + - * între cifre adiacente (sunt 3^(n-1) expresii)
https://www.luogu.com.cn/problem/UVA10881 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=20&page=show_problem&problem=1822
- [LCS 01. 下载插件](https://leetcode.cn/problems/Ju9Xwi/)
https://www.luogu.com.cn/problem/P9533 inversare interval XOR interval
https://www.codechef.com/problems/CLEARARR 2037

MEX
https://codeforces.com/problemset/problem/1793/D 1800
https://atcoder.jp/contests/abc194/tasks/abc194_e

Atenție la domeniul de valori
LC2653 https://leetcode.cn/problems/sliding-subarray-beauty/ 1786
LC2250 https://leetcode.cn/problems/count-number-of-rectangles-containing-each-point/ 1998
LC2857 https://leetcode.cn/problems/count-pairs-of-points-with-distance-k/ 2082
LC1906 https://leetcode.cn/problems/minimum-absolute-difference-queries/ 2147
LC1766 https://leetcode.cn/problems/tree-of-coprimes/ 2232
LC2198 https://leetcode.cn/problems/number-of-single-divisor-triplets/（会员题）

Atenție la exponenți/logaritmi
LC2188 https://leetcode.cn/problems/minimum-time-to-finish-the-race/ 2315
LC2920 https://leetcode.cn/problems/maximum-points-after-collecting-coins-from-all-nodes/ 2351

Enumerare răspunsuri
https://codeforces.com/contest/1977/problem/C

Construcție / algoritmi constructivi
https://codeforces.com/problemset/problem/1927/B   900
https://codeforces.com/problemset/problem/1174/A  1000
https://codeforces.com/problemset/problem/1772/C  1000
https://codeforces.com/problemset/problem/1998/B  1000
https://codeforces.com/problemset/problem/2037/C  1000
https://codeforces.com/problemset/problem/2039/B  1000 analizează proprietățile
https://codeforces.com/problemset/problem/2040/B  1000
https://codeforces.com/problemset/problem/2044/D  1100 puzzle/ghicitoare
https://codeforces.com/problemset/problem/2162/C  1100 discuție pe cazuri XOR a -> b
https://codeforces.com/problemset/problem/4/B     1200
https://codeforces.com/problemset/problem/482/A   1200
https://codeforces.com/problemset/problem/651/B   1200
https://codeforces.com/problemset/problem/1028/B  1200
https://codeforces.com/problemset/problem/1384/A  1200
https://codeforces.com/problemset/problem/1713/C  1200
https://codeforces.com/problemset/problem/1793/C  1200
https://codeforces.com/problemset/problem/1990/B  1200
https://codeforces.com/problemset/problem/2056/C  1200
https://codeforces.com/problemset/problem/2134/B  1200 operează cel mult k ori: mărește cu k toate elementele unei subsecvențe a lui a, în final face gcd(a) > 1 (indiciu: de la special la general)
https://codeforces.com/problemset/problem/1717/C  1300
https://codeforces.com/problemset/problem/1788/C  1300
https://codeforces.com/problemset/problem/1815/A  1300
https://codeforces.com/problemset/problem/1978/C  1300
https://codeforces.com/problemset/problem/2031/C  1300 matematică
https://codeforces.com/problemset/problem/2146/C  1300
https://codeforces.com/problemset/problem/803/A   1400
https://codeforces.com/problemset/problem/1102/B  1400
https://codeforces.com/problemset/problem/1838/C  1400
https://codeforces.com/problemset/problem/1844/D  1400
https://codeforces.com/problemset/problem/1863/D  1400 tablă de șah + colorare domino
https://codeforces.com/problemset/problem/1896/C  1400
https://codeforces.com/problemset/problem/1974/D  1400
https://codeforces.com/problemset/problem/2034/C  1400 graf pe grilă
https://codeforces.com/problemset/problem/2120/C  1400
https://codeforces.com/problemset/problem/2126/E  1400 GCD prefix-sufix
https://codeforces.com/problemset/problem/1630/A  1500
https://codeforces.com/problemset/problem/1710/A  1500
https://codeforces.com/problemset/problem/1722/G  1500
https://codeforces.com/problemset/problem/1809/C  1500
https://codeforces.com/problemset/problem/2057/C  1500 XOR poate fi rezolvat în O(1)
https://codeforces.com/problemset/problem/2072/E  1500
https://codeforces.com/problemset/problem/2077/A  1500
https://codeforces.com/problemset/problem/2107/C  1500 versiune de construcție a unui DP clasic
https://codeforces.com/problemset/problem/2146/D1 1500 rearanjează pentru a maximiza sum(p[i] | q[i])
https://codeforces.com/problemset/problem/1968/E  1600
https://codeforces.com/problemset/problem/2084/D  1600
https://codeforces.com/problemset/problem/2094/F  1600 k-colorare tablă șah   metoda de colorare cu panglici (i+j)%2
https://codeforces.com/problemset/problem/2171/F  1600 dată permutarea p, construiește un arbore astfel încât pentru fiecare muchie pos[capăt_mic] < pos[capăt_mare]
https://codeforces.com/problemset/problem/66/D    1700
https://codeforces.com/problemset/problem/201/A   1700
https://codeforces.com/problemset/problem/584/C   1700 discuție pe cazuri
https://codeforces.com/problemset/problem/1332/D  1700 ți se dă cod greșit, construiește date de hack
https://codeforces.com/problemset/problem/1893/B  1700
https://codeforces.com/problemset/problem/2071/C  1700 arbore permutare
https://codeforces.com/problemset/problem/2112/D  1700 arbore orientare
https://codeforces.com/problemset/problem/142/B   1800 plasează numărul maxim de cai pe tablă
https://codeforces.com/problemset/problem/847/C   1800
https://codeforces.com/problemset/problem/1156/B  1800 literele adiacente nu sunt adiacente în alfabet
https://codeforces.com/problemset/problem/1267/L  1800
https://codeforces.com/problemset/problem/1304/D  1800 LIS cel mai scurt/cel mai lung
https://codeforces.com/problemset/problem/1554/D  1800
https://codeforces.com/problemset/problem/1965/B  1800 descompunere binară
https://codeforces.com/problemset/problem/2145/D  1800 permutare subproblemă
https://codeforces.com/problemset/problem/118/C   1900 greedy
https://codeforces.com/problemset/problem/327/D   1900
https://codeforces.com/problemset/problem/388/B   1900 exact k drumuri cele mai scurte între două puncte
https://codeforces.com/problemset/problem/550/D   1900 toate gradele sunt k și există cel puțin (exact) o muchie de tăiere
https://codeforces.com/problemset/problem/708/B   1900 discuție pe cazuri
https://codeforces.com/problemset/problem/1659/D  1900
https://codeforces.com/problemset/problem/1823/D  1900
https://codeforces.com/problemset/problem/1854/A2 1900 discuție pe cazuri
https://codeforces.com/problemset/problem/2040/D  1900 arbore numere prime
https://codeforces.com/problemset/problem/515/D   2000
https://codeforces.com/problemset/problem/1558/C  2000
https://codeforces.com/problemset/problem/2146/D2 2000 rearanjează pentru a maximiza sum(p[i] | q[i])
https://codeforces.com/problemset/problem/2171/E  2000
https://codeforces.com/problemset/problem/1787/E  2100
https://codeforces.com/problemset/problem/1789/D  2200 recomandat operații pe biți transformă X în Y apropiindu-te constant de răspuns
https://codeforces.com/problemset/problem/1550/D  2300 combinatorică
https://codeforces.com/problemset/problem/1028/E  2400 recomandat găsește poziții speciale
https://codeforces.com/problemset/problem/1098/C  2400 arbore
https://codeforces.com/problemset/problem/1244/G  2400
https://codeforces.com/problemset/problem/1333/E  2400 tur pe tablă de șah, numărul de teleportări cu tura < cu regina (indiciu: redu problema la n=3) 
https://codeforces.com/problemset/problem/1667/C  2400
https://codeforces.com/problemset/problem/1761/E  2400
https://codeforces.com/problemset/problem/2111/F  2400
https://codeforces.com/problemset/problem/2118/E  2400 colorare grilă, la fiecare colorare punctul deja colorat cel mai îndepărtat Chebyshev este penalizat o dată, se cere ca fiecare punct să fie penalizat <= 3 ori
https://codeforces.com/problemset/problem/297/D   2500
https://codeforces.com/problemset/problem/613/C   2500 construiește șir circular astfel încât după rupere să aibă cât mai multe puncte de rupere care produc palindroame (indiciu: simetrie rotațională, perioadă)
https://codeforces.com/problemset/problem/976/D   2500
https://codeforces.com/problemset/problem/1375/E  2500 completează sortarea prin schimbarea tuturor inversiunilor  indiciu: inspirat de bubble sort
https://codeforces.com/problemset/problem/1474/E  2500
https://codeforces.com/problemset/problem/1559/D2 2500
https://codeforces.com/problemset/problem/1689/E  2500 puzzle/ghicitoare
https://codeforces.com/problemset/problem/10/E    2600 Greedy Change todo
https://codeforces.com/problemset/problem/1227/G  2600 demonstrația este punctul forte
https://codeforces.com/problemset/problem/1521/E  2700 2D vecini diferiți
https://codeforces.com/problemset/problem/1838/F  3000 interactiv căutare binară
https://atcoder.jp/contests/keyence2020/tasks/keyence2020_c 625=CF1183
https://atcoder.jp/contests/abc347/tasks/abc347_d 1041=CF1498 位运算
https://atcoder.jp/contests/arc088/tasks/arc088_b 1646=CF1956
https://atcoder.jp/contests/arc145/tasks/arc145_a
https://atcoder.jp/contests/agc015/tasks/agc015_d OR pe biți
https://atcoder.jp/contests/abc178/tasks/abc178_f
Construiește contraexemplu https://leetcode.cn/problems/parallel-courses-iii/solution/tuo-bu-pai-xu-dong-tai-gui-hua-by-endles-dph6/2310439
Construiește date TLE https://leetcode.cn/problems/maximum-total-reward-using-operations-ii/solutions/2805413/bitset-you-hua-0-1-bei-bao-by-endlessche-m1xn/comments/2320111
Listă de probleme https://www.luogu.com.cn/training/14#problems

Invariant (gândește-te, ce nu se schimbă prin operații)
https://codeforces.com/problemset/problem/1881/D 1300
https://codeforces.com/problemset/problem/2171/C2 1400
https://codeforces.com/problemset/problem/1365/F 2100 încă simetric
https://codeforces.com/problemset/problem/1775/E 2100 are gust de diferențe, gândește-te la sumă prefix
https://atcoder.jp/contests/arc119/tasks/arc119_c operația nu afectează suma alternantă

Invariant 2 (suma totală)
Taie un array circular în două locuri, împarte în două segmente, se cere egalitate, găsește numărul de soluții => numărul de subarrays cu suma sum(a)/2
LC494 https://leetcode.cn/problems/target-sum/

Linii și coloane independente
LC3189 https://leetcode.cn/problems/minimum-moves-to-get-a-peaceful-board/

Discuție pe cazuri (unele probleme sunt predispuse la erori)
https://codeforces.com/problemset/problem/862/A   1000
https://codeforces.com/problemset/problem/1550/B  1000
https://codeforces.com/problemset/problem/1931/C  1000
https://codeforces.com/problemset/problem/2039/B  1000
https://codeforces.com/problemset/problem/2043/B  1100
https://codeforces.com/problemset/problem/2162/C  1100
https://codeforces.com/problemset/problem/262/B   1200
https://codeforces.com/problemset/problem/1364/A  1200
https://codeforces.com/problemset/problem/1860/B  1200
https://codeforces.com/problemset/problem/2053/B  1200
https://codeforces.com/problemset/problem/870/C   1300
https://codeforces.com/problemset/problem/1698/C  1300
https://codeforces.com/problemset/problem/2065/C2 1300
https://codeforces.com/problemset/problem/2075/B  1300
https://codeforces.com/problemset/problem/30/A    1400
https://codeforces.com/problemset/problem/45/I    1400
https://codeforces.com/problemset/problem/489/C   1400
https://codeforces.com/problemset/problem/934/A   1400
https://codeforces.com/problemset/problem/1009/B  1400 脑筋急转弯
https://codeforces.com/problemset/problem/1251/B  1400
https://codeforces.com/problemset/problem/1292/A  1400 也有简单写法
https://codeforces.com/problemset/problem/1605/C  1400
https://codeforces.com/problemset/problem/1989/C  1400
https://codeforces.com/problemset/problem/2110/C  1400
https://codeforces.com/problemset/problem/115/B   1500
https://codeforces.com/problemset/problem/960/B   1500
https://codeforces.com/problemset/problem/1051/C  1500
https://codeforces.com/problemset/problem/1180/B  1500
https://codeforces.com/problemset/problem/1250/L  1500
https://codeforces.com/problemset/problem/2137/E  1500
https://codeforces.com/problemset/problem/150/B   1600
https://codeforces.com/problemset/problem/750/C   1600 *也有偏数学的做法
https://codeforces.com/problemset/problem/898/E   1600
https://codeforces.com/problemset/problem/1822/E  1600 样例给的挺良心的
https://codeforces.com/problemset/problem/1861/C  1600 好题！
https://codeforces.com/problemset/problem/1976/C  1600
https://codeforces.com/problemset/problem/1978/D  1600
https://codeforces.com/problemset/problem/193/A   1700
https://codeforces.com/problemset/problem/382/C   1700
https://codeforces.com/problemset/problem/411/C   1700
https://codeforces.com/problemset/problem/1516/C  1700
https://codeforces.com/problemset/problem/1799/C  1700
https://codeforces.com/problemset/problem/1468/J  1800 MST
https://codeforces.com/problemset/problem/1833/G  1800 样例给得挺良心的
https://codeforces.com/problemset/problem/1955/F  1800
https://codeforces.com/problemset/problem/2117/F  1800
https://codeforces.com/problemset/problem/796/C   1900
https://codeforces.com/problemset/problem/1095/E  1900
https://codeforces.com/problemset/problem/1714/F  1900 锻炼代码实现技巧的好题
https://codeforces.com/problemset/problem/1747/D  1900 结论 不变量
https://codeforces.com/problemset/problem/1914/F  1900
https://codeforces.com/problemset/problem/1088/D  2000
https://codeforces.com/problemset/problem/1763/C  2000
https://codeforces.com/problemset/problem/1978/E  2000
https://codeforces.com/problemset/problem/2051/F  2000
https://codeforces.com/problemset/problem/1811/F  2100
https://codeforces.com/problemset/problem/1798/E  2300
https://codeforces.com/problemset/problem/209/C   2400
https://codeforces.com/problemset/problem/416/D   2400 推荐
https://codeforces.com/problemset/problem/1594/F  2400
https://codeforces.com/problemset/problem/1736/C2 2400
https://codeforces.com/problemset/problem/1761/E  2400
https://codeforces.com/problemset/problem/1832/D2 2400
https://codeforces.com/problemset/problem/501/E   2500
- https://codeforces.com/problemset/problem/2069/D 1800
https://codeforces.com/problemset/problem/599/E   2600
https://codeforces.com/problemset/problem/1016/F  2600
https://codeforces.com/problemset/problem/1422/E  2700 LCS
https://codeforces.com/problemset/problem/1730/E  2700
https://codeforces.com/gym/105139/problem/L
https://atcoder.jp/contests/diverta2019/tasks/diverta2019_c
https://atcoder.jp/contests/abc155/tasks/abc155_d
https://atcoder.jp/contests/abc125/tasks/abc125_d
https://atcoder.jp/contests/abc173/tasks/abc173_e 1607=CF1926 乘法
https://atcoder.jp/contests/arc134/tasks/arc134_d 1998
- LC335 https://leetcode.cn/problems/self-crossing/
- LC2162 https://leetcode.cn/problems/minimum-cost-to-set-cooking-time/
https://leetcode.cn/problems/maximize-the-number-of-partitions-after-operations/
https://leetcode.cn/problems/count-the-number-of-houses-at-a-certain-distance-ii/

大量分类讨论
https://codeforces.com/problemset/problem/2045/A 1700 做到 O(n)
https://codeforces.com/problemset/problem/2065/G 1700
https://codeforces.com/problemset/problem/796/C 1900
https://codeforces.com/problemset/problem/1647/D 1900
https://codeforces.com/problemset/problem/356/C 2100
https://codeforces.com/problemset/problem/460/D 2300
https://codeforces.com/problemset/problem/1527/D 2400
https://codeforces.com/problemset/problem/1374/E2 2500
https://atcoder.jp/contests/arc153/tasks/arc153_c 构造
https://atcoder.jp/contests/agc015/tasks/agc015_d
https://atcoder.jp/contests/abc164/tasks/abc164_f
LC420 https://leetcode.cn/problems/strong-password-checker/
LC3366 https://leetcode.cn/problems/minimum-array-sum/ 做到 O(nlogn)
LC1900 https://leetcode.cn/problems/the-earliest-and-latest-rounds-where-players-compete/description/ 做到 O(logn) 或者 O(1)
LC1534 https://leetcode.cn/problems/count-good-triplets/ 做到 O(nlogU) 或者 O(nlogn)

贡献法
见数学题单 §2.5 节 https://leetcode.cn/circle/discuss/IYT3ss/
https://www.luogu.com.cn/problem/P2415 入门
LC2681 https://leetcode.cn/problems/power-of-heroes/
- https://atcoder.jp/contests/arc116/tasks/arc116_b
LC2763 https://leetcode.cn/problems/sum-of-imbalance-numbers-of-all-subarrays/
- https://atcoder.jp/contests/abc390/tasks/abc390_f
更多贡献法题目，见 monotone_stack.go
https://codeforces.com/problemset/problem/385/B 1200 做到 O(n)
https://codeforces.com/problemset/problem/2019/B 1200
https://codeforces.com/problemset/problem/1648/A 1400
https://codeforces.com/problemset/problem/1691/C 1400
https://codeforces.com/problemset/problem/2000/E 1400
https://codeforces.com/problemset/problem/1789/C 1500 好题！
https://codeforces.com/problemset/problem/383/A 1600 好题
https://codeforces.com/problemset/problem/1165/E 1600
https://codeforces.com/problemset/problem/2167/F 1600
https://codeforces.com/problemset/problem/1715/C 1700 也可以用增量法
https://codeforces.com/problemset/problem/846/F 1800
https://codeforces.com/problemset/problem/1777/D 1900 树
https://codeforces.com/problemset/problem/1788/D 2000 好题！
https://codeforces.com/problemset/problem/912/D 2100
https://codeforces.com/problemset/problem/1808/D 2100
https://codeforces.com/problemset/problem/520/E 2200
https://codeforces.com/problemset/problem/1208/E 2200
https://codeforces.com/problemset/problem/294/E 2300
https://codeforces.com/problemset/problem/2063/E 2300
https://codeforces.com/problemset/problem/749/E 2400
https://codeforces.com/problemset/problem/915/F 2400
https://codeforces.com/problemset/problem/1673/E 2500
https://codeforces.com/problemset/problem/2140/E2 2500 minmax 状压 DP    x = sum_{i=1}^m [x >= i]
https://codeforces.com/problemset/problem/2004/F 2600
https://atcoder.jp/contests/abc356/tasks/abc356_e 1506=CF1700
https://atcoder.jp/contests/abc390/tasks/abc390_f 1801=CF2073
https://atcoder.jp/contests/abc290/tasks/abc290_e 好题！
https://atcoder.jp/contests/abc159/tasks/abc159_f 与 0-1 背包结合
^+ https://atcoder.jp/contests/abc201/tasks/abc201_e
https://atcoder.jp/contests/abc384/tasks/abc384_f 恰好 -> 至少
https://atcoder.jp/contests/abc127/tasks/abc127_e 1938
https://atcoder.jp/contests/abc104/tasks/abc104_d 1739=CF2026
- 抄袭？https://codeforces.com/problemset/problem/1426/F 2000
https://www.lanqiao.cn/problems/12467/learning/?contest_id=167
https://codeforces.com/group/BJlsDCvlJO/contest/586547/problem/I

反向贡献法
https://codeforces.com/problemset/problem/1857/E 1500

增量法
- [2262. 字符串的总引力](https://leetcode.cn/problems/total-appeal-of-a-string/)
	  https://codeforces.com/problemset/problem/846/F 1800 一样的题目 也可以用贡献法
      https://atcoder.jp/contests/abc371/tasks/abc371_e 一样的题目
      https://codeforces.com/contest/833/problem/B 2200 结合线段树优化 DP
- [828. 统计子串中的唯一字符](https://leetcode.cn/problems/count-unique-characters-of-all-substrings-of-a-given-string/)
- [2916. 子数组不同元素数目的平方和 II](https://leetcode.cn/problems/subarrays-distinct-element-sum-of-squares-ii/)
https://codeforces.com/problemset/problem/1715/C 1700 也可以用贡献法
https://codeforces.com/problemset/problem/1428/F 2400

小模拟
LC2534 https://leetcode.cn/problems/time-taken-to-cross-the-door/
https://atcoder.jp/contests/abc279/tasks/abc279_f

中模拟
https://atcoder.jp/contests/abc319/tasks/abc319_f

物理模拟
https://codeforces.com/problemset/problem/1392/F 2400 山体滑坡
https://codeforces.com/problemset/problem/780/G  2700 小球下落

其他
删除一个字符 + 删除最长连续前缀 https://codeforces.com/problemset/problem/1430/D
https://codeforces.com/problemset/problem/521/D

先撤销，再恢复
LC3187 https://leetcode.cn/problems/peaks-in-array/

合法括号字符串（Regular Bracket Sequence, RBS）
https://codeforces.com/problemset/problem/1469/A 1000
https://codeforces.com/problemset/problem/1373/C 1300
https://codeforces.com/problemset/problem/1693/A 1300 类似思想
https://codeforces.com/problemset/problem/1097/C 1400
https://codeforces.com/problemset/problem/1837/D 1400
https://codeforces.com/problemset/problem/990/C 1500
https://codeforces.com/problemset/problem/847/C 1800 构造
https://codeforces.com/problemset/problem/1709/C 1800 方案数
- 相似问题 LC2116 https://leetcode.cn/problems/check-if-a-parentheses-string-can-be-valid/
https://codeforces.com/problemset/problem/1821/E 2100
https://codeforces.com/problemset/problem/1830/C 2400
https://codeforces.com/problemset/problem/3/D 2600 反悔贪心（反悔堆）

= 变成 <= 或者 >=
求前缀和/后缀和
https://leetcode.cn/problems/maximum-product-of-the-length-of-two-palindromic-substrings/

连续性 + 上下界
https://atcoder.jp/contests/arc137/tasks/arc137_b
https://codeforces.com/contest/1695/problem/C

异类双变量：固定某变量统计另一变量的 [0,n)
    EXTRA: 值域上的双变量，见 https://codeforces.com/contest/486/problem/D
同类双变量①：固定 i 统计 [0,n)
同类双变量②：固定 i 统计 [0,i-1]
套路：预处理数据（按照某种顺序排序/优先队列/BST/...），或者边遍历边维护，
     然后固定变量 i，用均摊 O(1)~O(logn) 的复杂度统计范围内的另一变量 j
这样可以将复杂度从 O(n^2) 降低到 O(n) 或 O(nlogn)
https://codeforces.com/problemset/problem/1194/E
进阶：https://codeforces.com/problemset/problem/1483/D
删除一段的最长连续递增 CERC10D https://codeforces.com/gym/101487
统计量是二元组的情形 https://codeforces.com/problemset/problem/301/D
好题 空间优化 https://codeforces.com/contest/1830/problem/B

双变量+下取整：枚举分母，然后枚举分子的范围，使得在该范围内的分子/分母是一个定值
LC1862 https://leetcode.cn/problems/sum-of-floored-pairs/
https://codeforces.com/problemset/problem/1706/D2

利用前缀和实现巧妙的构造 https://www.luogu.com.cn/blog/duyi/qian-zhui-he
邻项修改->前缀和->单项修改 https://codeforces.com/problemset/problem/1254/B2 https://ac.nowcoder.com/acm/contest/7612/C

二进制枚举
https://www.luogu.com.cn/problem/UVA11464 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=26&page=show_problem&problem=2459
横看成岭侧成峰
转换为距离的众数 https://codeforces.com/problemset/problem/1365/C
转换为差分数组 https://codeforces.com/problemset/problem/1110/E 2200
             https://codeforces.com/problemset/problem/1442/A 1800
             https://codeforces.com/problemset/problem/1700/C 1700
             https://codeforces.com/problemset/problem/1779/D 改成修改长为 x 的数组？
             https://www.luogu.com.cn/problem/P4552
转换为差 http://www.51nod.com/Challenge/Problem.html#problemId=1217
考虑每个点产生的贡献 https://codeforces.com/problemset/problem/1009/E
考虑每条边产生的负贡献 https://atcoder.jp/contests/abc173/tasks/abc173_f
考虑符合范围要求的贡献 https://codeforces.com/problemset/problem/1151/E
和式的另一视角。若每一项的值都在一个范围，不妨考虑另一个问题：值为 x 的项有多少个？https://atcoder.jp/contests/abc162/tasks/abc162_e
对所有排列考察所有子区间的性质，可以转换成对所有子区间考察所有排列。将子区间内部的排列和区间外部的排列加以区分，内部的性质单独研究，外部的当作 (n-(r-l))! 个排列 https://codeforces.com/problemset/problem/1284/C
从最大值入手 https://codeforces.com/problemset/problem/1381/B
等效性 LC1183 https://leetcode.cn/problems/maximum-number-of-ones/
LC1526 https://leetcode.cn/problems/minimum-number-of-increments-on-subarrays-to-form-a-target-array/
置换 https://atcoder.jp/contests/abc250/tasks/abc250_e
排序+最小操作次数 https://codeforces.com/contest/1367/problem/F2
https://codeforces.com/contest/1830/problem/A
从绝对值最大的开始思考 https://codeforces.com/contest/351/problem/E
https://codeforces.com/problemset/problem/777/C 1600

棋盘染色 LC2577 https://leetcode.cn/problems/minimum-time-to-visit-a-cell-in-a-grid/
        https://codeforces.com/contest/1848/problem/A

分治思维
https://codeforces.com/problemset/problem/2093/D
- LC3537 https://leetcode.cn/problems/fill-a-special-grid/

others https://codeforces.com/blog/entry/118706

离线
由于所有的询问数据都给出了，我们可以通过修改询问的顺序，达到降低时间复杂度的效果。相应的，在线算法就是按照输入的顺序处理，来一个处理一个。
https://codeforces.com/problemset/problem/1932/C 1400
https://atcoder.jp/contests/abc375/tasks/abc375_f
https://atcoder.jp/contests/abc379/tasks/abc379_f

逆向思维 / 正难则反（不可行方案通常比可行方案好求）
https://codeforces.com/problemset/problem/1792/C 1500
- 相似题目 https://codeforces.com/problemset/problem/1367/F1 2100
https://codeforces.com/problemset/problem/1882/B
https://codeforces.com/problemset/problem/712/C 1600
https://codeforces.com/problemset/problem/295/B 1700
https://codeforces.com/problemset/problem/621/C 1700
https://codeforces.com/problemset/problem/1301/C 1700
https://codeforces.com/problemset/problem/1644/D 1700
https://codeforces.com/problemset/problem/1672/D 1700
https://codeforces.com/problemset/problem/1759/G 1900 求字典序最小，通常可以从大往小思考
https://codeforces.com/problemset/problem/1638/D 2000
https://codeforces.com/problemset/problem/571/A 2100
https://codeforces.com/problemset/problem/1919/D 2100
https://codeforces.com/problemset/problem/369/E 2200
https://codeforces.com/problemset/problem/1677/D 2500
https://codeforces.com/problemset/problem/505/E 2900

奇偶性
https://codeforces.com/problemset/problem/763/B
https://codeforces.com/problemset/problem/1270/E
https://codeforces.com/problemset/problem/1332/E 配对法：将合法局面与非法局面配对
LC932 https://leetcode.cn/problems/beautiful-array/ 分治

相邻 传递性
https://codeforces.com/problemset/problem/1582/E

归纳：solve(n)->solve(n-1) 或者 solve(n-1)->solve(n)
https://codeforces.com/problemset/problem/1517/C
https://codeforces.com/problemset/problem/412/D
https://codeforces.com/problemset/problem/266/C

见微知著：考察单个点的规律，从而推出全局规律
https://codeforces.com/problemset/problem/1510/K
LC1806 https://leetcode.cn/problems/minimum-number-of-operations-to-reinitialize-a-permutation/ 1491

「恰好」转换成「至少/至多」
https://codeforces.com/problemset/problem/1188/C

反悔贪心
另见 heap.go 中的「反悔堆」
https://djy-juruo.blog.luogu.org/qian-tan-fan-hui-tan-xin
https://www.jvruo.com/archives/1844/
https://www.cnblogs.com/nth-element/p/11768155.html
题单 https://www.luogu.com.cn/training/8793
LC1388 双向链表反悔贪心 https://leetcode.cn/problems/pizza-with-3n-slices/
LC2813 https://leetcode.cn/problems/maximum-elegance-of-a-k-length-subsequence/

集合哈希
https://codeforces.com/problemset/problem/1394/B
https://www.luogu.com.cn/problem/P6688

操作树
和莫队类似，通过改变查询的顺序来优化复杂度
https://codeforces.com/problemset/problem/707/D

===========================================================================================================================

Golang 卡常技巧（注：关于 IO 的加速见 io.go）
对于存在海量小对象的情况（如 trie, treap 等），使用 debug.SetGCPercent(-1) 来禁用 GC，能明显减少耗时
对于可以回收的情况（如 append 在超过 cap 时），使用 debug.SetGCPercent(-1) 虽然会减少些许耗时，但若有大量内存没被回收，会有 MLE 的风险
其他情况下使用 debug.SetGCPercent(-1) 对耗时和内存使用无明显影响
对于多组数据的情况，若禁用 GC 会 MLE，可在每组数据的开头或末尾调用 runtime.GC() 或 debug.FreeOSMemory() 手动 GC
还可以用一个全局 mem 数组当作内存池，避免动态扩容浪费额外空间，例如 https://codeforces.com/problemset/submission/2026/328011070
参考 https://draveness.me/golang/docs/part3-runtime/ch07-memory/golang-garbage-collector/
    https://zhuanlan.zhihu.com/p/77943973

128MB ~1e7 个 int64
256MB ~3e7 个 int64
512MB ~6e7 个 int64
1GB   ~1e8 个 int64

如果没有禁用 GC 但 MLE，可以尝试 1.19 新增的 debug.SetMemoryLimit
例如 debug.SetMemoryLimit(200<<20)，其中 200 可以根据题目的约束来修改
具体见如下测试：
180<<20 1996ms 255100KB https://codeforces.com/contest/1800/submission/203769679
195<<20  779ms 257800KB https://codeforces.com/contest/1800/submission/203768086
200<<20  654ms 259300KB https://codeforces.com/contest/1800/submission/203768768
205<<20  764ms 220100KB https://codeforces.com/contest/1800/submission/203771041
210<<20        MLE
Referință https://go.dev/doc/gc-guide#Memory_limit

Pentru matrici 2D, utilizarea make([][mx]int, n) este mai eficientă decât make([][]int, n) cu make([]int, m) imbricat (economisește ~150ms când depășește 100MB)
Dar trebuie remarcat că această metodă poate solicita OS-ului memorie dublă suplimentară
Comparație https://codeforces.com/problemset/submission/375/118043978
         https://codeforces.com/problemset/submission/375/118044262

Lambda recursivă în funcție consumă foarte multă memorie suplimentară (100~200MB / 1e6 adâncime recursie)
În main + slice MLE      https://codeforces.com/contest/767/submission/174193385
Extern main + slice 188364KB https://codeforces.com/contest/767/submission/174194380
Anexă:
În main + array 257424KB https://codeforces.com/contest/767/submission/174194515
Extern main + array 154500KB https://codeforces.com/contest/767/submission/174193693

În cazuri speciale, simularea manuală a stivei poate economisi > 100MB de memorie
Vezi submiterile Go pentru această problemă https://codeforces.com/problemset/problem/163/E

Test: hash map este de 13 ori mai lent decât array (bottleneck la această problemă)
slice    249ms https://codeforces.com/problemset/submission/570/209063267
hashmap 3259ms https://codeforces.com/problemset/submission/570/209063603

Go1.22 map dacă se execută multe delete, amintește-ți să reduci manual capacitatea, altfel la iterare se vor parcurge multe bucket-uri invalide
Reducere manuală capacitate: mp = maps.Clone(mp) https://codeforces.com/contest/1082/submission/337206798

bool to int
int(*(*uint8)(unsafe.Pointer(&boolVal)))

[]int to []int64
*(*[]int64)(unsafe.Pointer(&nums))

*/

// slice ca cheie pentru map
// slice cu lungimea 0 corespunde șirului vid
func intSliceAsMapKeyExample(cnt map[string]int, a []int) {
	// Dacă a va fi modificat mai târziu, fă o copie mai întâi
	// a = slices.Clone(a)
	sh := (*reflect.SliceHeader)(unsafe.Pointer(&a))
	sh.Len *= bits.UintSize / 8 // 装作 byte slice
	s := *(*string)(unsafe.Pointer(sh))
	cnt[s]++
}

func _() {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	pow10 := func(x int) int { return int(math.Pow10(x)) } // implementarea internă folosește lookup table, nu necesită round

	// TIPS: dir4[i] și dir4[i^1] sunt direcții opuse
	dir4 := []struct{ x, y int }{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} // sus jos stânga dreapta (grilă)
	// TIPS: dir4[i] și dir4[i^2] sunt direcții opuse
	dir4 = []struct{ x, y int }{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}     // dreapta jos stânga sus (grilă, sens orar)
	dir4 = []struct{ x, y int }{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}     // dreapta sus stânga jos (grilă, sens antiorar)
	dir4 = []struct{ x, y int }{{1, 0}, {0, -1}, {-1, 0}, {0, 1}}     // dreapta jos stânga sus (sistem coordonate, sens orar)
	dir4 = []struct{ x, y int }{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}     // dreapta sus stânga jos (sistem coordonate, sens antiorar)
	dir4R := []struct{ x, y int }{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}} // diagonal

	/* Direcții
	- [1041. 困于环中的机器人](https://leetcode.cn/problems/robot-bounded-in-circle/) 1521
	- [874. 模拟行走机器人](https://leetcode.cn/problems/walking-robot-simulation/) 1846
	- [2069. 模拟行走机器人 II](https://leetcode.cn/problems/walking-robot-simulation-ii/) 1919
	- [3443. K 次修改后的最大曼哈顿距离](https://leetcode.cn/problems/maximum-manhattan-distance-after-k-changes/) ~1900
	*/
	dir4 = []struct{ x, y int }{'W': {-1, 0}, 'E': {1, 0}, 'S': {0, -1}, 'N': {0, 1}} // Vest Est Sud Nord (sistem coordonate)
	dir4 = []struct{ x, y int }{'W': {0, -1}, 'E': {0, 1}, 'S': {1, 0}, 'N': {-1, 0}} // Vest Est Sud Nord (grilă, matrice)
	dir4 = []struct{ x, y int }{'L': {-1, 0}, 'R': {1, 0}, 'D': {0, -1}, 'U': {0, 1}} // Stânga Dreapta Jos Sus (sistem coordonate)
	dir4 = []struct{ x, y int }{'L': {0, -1}, 'R': {0, 1}, 'U': {-1, 0}, 'D': {1, 0}} // Stânga Dreapta Jos Sus (grilă, matrice)

	dir8 := []struct{ x, y int }{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}  // sens antiorar (sistem coordonate)
	dir8 = []struct{ x, y int }{{-1, -1}, {-1, 0}, {-1, 1}, {0, 1}, {1, 1}, {1, 0}, {1, -1}, {0, -1}}   // sens orar (matrice)
	dir8 = []struct{ x, y int }{{2, 1}, {1, 2}, {-1, 2}, {-2, 1}, {-2, -1}, {-1, -2}, {1, -2}, {2, -1}} // mutare cal (șah)

	// https://codeforces.com/problemset/problem/1983/C 1400
	perm3 := [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}}
	perm4 := [][]int{
		{0, 1, 2, 3}, {0, 1, 3, 2}, {0, 2, 1, 3}, {0, 2, 3, 1}, {0, 3, 1, 2}, {0, 3, 2, 1},
		{1, 0, 2, 3}, {1, 0, 3, 2}, {1, 2, 0, 3}, {1, 2, 3, 0}, {1, 3, 0, 2}, {1, 3, 2, 0},
		{2, 0, 1, 3}, {2, 0, 3, 1}, {2, 1, 0, 3}, {2, 1, 3, 0}, {2, 3, 0, 1}, {2, 3, 1, 0},
		{3, 0, 1, 2}, {3, 0, 2, 1}, {3, 1, 0, 2}, {3, 1, 2, 0}, {3, 2, 0, 1}, {3, 2, 1, 0},
	}

	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}

	// Demonstrația formulei de conversie între rotunjire sus și rotunjire jos https://zhuanlan.zhihu.com/p/1890356682149838951
	// - [1936. 新增的最少台阶数](https://leetcode.cn/problems/add-minimum-number-of-rungs/) 1323
	// - [1785. 构成特定和需要添加的最少元素](https://leetcode.cn/problems/minimum-elements-to-add-to-form-a-given-sum/) 1432
	ceil := func(a, b int) int {
		return (a + b - 1) / b
	}

	// Rotește matricea 90° în sens orar
	// Returnează o copie
	// Python3: list(zip(*reversed(a))) sau list(zip(*a[::-1]))
	// Notă: Rotire 90° în sens antiorar este list(zip(*a))[::-1]
	rotateCopy := func(a [][]int) [][]int {
		n, m := len(a), len(a[0])
		b := make([][]int, m)
		for i := range b {
			b[i] = make([]int, n)
		}
		for i, r := range a {
			for j, v := range r {
				b[j][n-1-i] = v
			}
		}
		return b
	}
	rotate := rotateCopy

	// Transpunere
	transposeCopy := func(a [][]int) [][]int {
		n, m := len(a), len(a[0])
		b := make([][]int, m)
		for i := range b {
			b[i] = make([]int, n)
			for j, r := range a {
				b[i][j] = r[i]
			}
		}
		return b
	}

	// Generează toate numerele palindrom în ordine de la mic la mare
	// https://oeis.org/A002113
	// LC2967 https://leetcode.cn/problems/minimum-cost-to-make-array-equalindromic/
	// LC906 https://leetcode.cn/problems/super-palindromes/
	// LC2081 https://leetcode.cn/problems/sum-of-k-mirror-numbers/
	// - https://atcoder.jp/contests/abc414/tasks/abc414_c
	// LC3272 https://leetcode.cn/problems/find-the-count-of-good-integers/
	// EXTRA: cazul cu o singură cifră LC564 https://leetcode.cn/problems/find-the-closest-palindrome/
	// https://codeforces.com/problemset/problem/688/B 1000
	// https://codeforces.com/problemset/problem/897/B 1300
	initPalindromeNumber := func() {
		const mx int = 1e9
		pal := []int{}

		// Santinelă. Depinde de problemă, poate fi setat și la -2e9 etc
		pal = append(pal, 0) // 0 este de asemenea palindrom

	outer:
		for base := 1; ; base *= 10 {
			// Generează palindromuri de lungime impară, ex: base = 10, generează intervalul 101 ~ 999
			for i := base; i < base*10; i++ {
				x := i
				for t := i / 10; t > 0; t /= 10 {
					x = x*10 + t%10
				}
				if x > mx {
					break outer
				}
				pal = append(pal, x)
			}
			// Generează palindromuri de lungime pară, ex: base = 10, generează intervalul 1001 ~ 9999
			for i := base; i < base*10; i++ {
				x := i
				for t := i; t > 0; t /= 10 {
					x = x*10 + t%10
				}
				if x > mx {
					break outer
				}
				pal = append(pal, x)
			}
		}

		// Santinelă. Ajustează în funcție de mx, dacă mx este 2e9, scrie mx+2 (palindrom)
		pal = append(pal, mx+1)
	}

	// Verifică dacă x este palindrom
	// https://leetcode.cn/problems/palindrome-number/solutions/3682487/bi-guan-fang-ti-jie-shao-xun-huan-yi-ci-02nkc/
	// https://projecteuler.net/problem=4
	isPalindrome := func(x int) bool {
		if x < 0 || x > 0 && x%10 == 0 {
			return false
		}
		rev := 0
		for rev < x/10 {
			rev = rev*10 + x%10
			x /= 10
		}
		return rev == x || rev == x/10
	}

	// Oglindește jumătatea stângă a lui x pe dreapta, obține numărul rezultat
	getPalindrome := func(x int) int {
		s := strconv.Itoa(x)
		m := len(s)
		right := []byte(s[:(m+1)/2])
		slices.Reverse(right)
		revS := s[:(m+1)/2] + string(right[m%2:])
		pal, _ := strconv.Atoi(revS)
		return pal
	}

	//

	// Îmbină array-uri sortate, păstrează elementele duplicate
	// a și b trebuie să fie sortate (pot fi goale)
	merge := func(a, b []int) []int {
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
			if a[i] < b[j] { // schimbă în > pentru descrescător
				res = append(res, a[i])
				i++
			} else {
				res = append(res, b[j])
				j++
			}
		}
	}

	// 另一种写法
	merge2 := func(a, b []int) []int {
		res := make([]int, 0, len(a)+len(b))
		i, j := 0, 0
		for i < len(a) || j < len(b) {
			if j == len(b) || i < len(a) && a[i] < b[j] {
				res = append(res, a[i])
				i++
			} else {
				res = append(res, b[j])
				j++
			}
		}
		return res
	}

	// Îmbină array-uri sortate, păstrează cel mult k elemente
	// https://codeforces.com/problemset/problem/587/C
	// https://codeforces.com/problemset/problem/1665/E
	mergeWithLimit := func(a, b []int, k int) []int {
		i, n := 0, len(a)
		j, m := 0, len(b)
		res := make([]int, 0, min(n+m, k))
		for len(res) < k {
			if i == n {
				res = append(res, b[j:min(j+k-len(res), m)]...)
				break
			}
			if j == m {
				res = append(res, a[i:min(i+k-len(res), n)]...)
				break
			}
			if a[i] < b[j] {
				res = append(res, a[i])
				i++
			} else {
				res = append(res, b[j])
				j++
			}
		}
		return res
	}

	// Returnează suma elementelor pentru fiecare submulțime a lui a
	// DP push-based, adaugă indexul i în mulțimea mask
	// Complexitate O(1+2+4+...+2^(n-1)) = O(2^n)
	// https://codeforces.com/contest/1209/problem/E2
	// https://www.luogu.com.cn/problem/P3694
	// LC3116 https://leetcode.cn/problems/kth-smallest-amount-with-single-denomination-combination/
	// LC3444 https://leetcode.cn/problems/minimum-increments-for-target-multiples-in-an-array/
	subsetSum := func(a []int) []int {
		subSum := make([]int, 1<<len(a))
		// lcms[0] = 1
		for i, v := range a {
			highBit := 1 << i
			for mask, s := range subSum[:highBit] {
				subSum[highBit|mask] = s + v // + poate fi înlocuit cu alte operații, ex: gcd lcm etc
			}
		}
		return subSum
	}

	// O altă variantă (rezultatele benchmark sunt similare cu cele de mai sus)
	subsetSum = func(a []int) []int {
		sum := make([]int, 1<<len(a))
		for i, v := range a {
			sum[1<<i] = v
		}
		for i := range sum {
			lb := i & -i // ia un element oarecare din i (chiar și o submulțime proprie nevid merge)
			sum[i] = sum[i^lb] + sum[lb]
		}
		return sum
	}

	// Aplicație: dat array-ul a format din întregi nenegativi, având sumele submulțimilor sum, returnează a
	// Se garantează că input-ul are soluție și len(sum) = 2^len(a)
	// Variantă: sum conține numere negative LC1982 https://leetcode.cn/problems/find-array-given-subset-sums/ 2872
	// Metoda este să adăugăm -min(sum) la toate sum[i], ceea ce duce la:
	// - Dacă sum[i] conține negative a[i], atunci noul sum'[i] nu va conține a[i]
	// - Dacă sum[i] nu conține negative a[i], atunci noul sum'[i] va conține -a[i]
	// Deci noul sum' are de asemenea soluție
	// Găsim a' din sum'
	// Deoarece -min(sum) este suma tuturor numerelor negative din a, găsim o sumă de submulțime a lui a' care egalează -min(sum), apoi inversăm semnul elementelor acelei submulțimi în a', obținând a
	recoverArrayFromSubsetSum := func(sum []int) []int {
		slices.Sort(sum)
		n := bits.TrailingZeros(uint(len(sum)))
		skip := map[int]int{}
		ans := make([]int, 0, n)
		for j := 0; n > 0; n-- {
			for j++; skip[sum[j]] > 0; j++ {
				skip[sum[j]]--
			}
			s := sum[j]
			_s := make([]int, 1<<len(ans))
			for i, v := range ans {
				for m, b := 0, 1<<i; m < b; m++ {
					_s[b|m] = _s[m] + v
					skip[_s[b|m]+s]++
				}
			}
			ans = append(ans, s)
		}
		return ans
	}

	// Returnează sumele submulțimilor lui a sortate
	// Dacă am calculat sumele submulțimilor sortate b pentru primele i-1 numere, atunci sumele submulțimilor sortate pentru primele i numere pot fi obținute prin îmbinarea lui b cu {fiecare număr din b plus a[i]}
	// Complexitate O(1+2+4+...+2^(n-1)) = O(2^n)
	// Referință https://leetcode.cn/problems/closest-subsequence-sum/solution/o2n2de-zuo-fa-by-heltion-0yn7/
	subSumSorted := func(a []int) []int {
		sum := []int{0}
		for _, v := range a {
			b := make([]int, len(sum))
			for i, w := range sum {
				b[i] = w + v
			}
			sum = merge(sum, b)
		}
		return sum
	}

	// Sumă de prefixe
	// Problemă template LC303 https://leetcode.cn/problems/range-sum-query-immutable/
	// https://codeforces.com/problemset/problem/2053/B 1200
	// https://codeforces.com/problemset/problem/932/B 1300
	// https://codeforces.com/problemset/problem/1922/C 1300
	// https://codeforces.com/problemset/problem/2033/D 1300
	// https://codeforces.com/problemset/problem/2169/C 1300
	// https://codeforces.com/problemset/problem/1923/C 1400 construcție
	// https://codeforces.com/problemset/problem/1141/C 1500
	// https://codeforces.com/problemset/problem/2009/F 1700
	// https://codeforces.com/problemset/problem/901/C 2300
	// https://www.luogu.com.cn/problem/P12246 anulare-actualizare-restaurare
	prefixSum := func(arr []int) {
		slices.Sort(arr)
		sum := make([]int, len(arr)+1)
		for i, v := range arr {
			sum[i+1] = sum[i] + v
		}

		// Returnează suma distanțelor tuturor numerelor din a până la target, adică sum(abs(a[i]-target))
		// ! Asigură-te că a este sortat
		// LC2602 https://leetcode.cn/problems/minimum-operations-to-make-all-array-elements-equal/
		// - Problema originală este https://atcoder.jp/contests/abc255/tasks/abc255_d
		// https://www.luogu.com.cn/problem/P5094 mulțime sortată/BIT https://www.luogu.com.cn/problem/P2345
		distanceSum := func(target int) int {
			// Numărul de elemente mai mici decât target
			i := sort.SearchInts(arr, target)
			// Suma distanțelor [0,i-1] până la target
			s1 := target*i - sum[i]
			// Suma distanțelor [i,n-1] până la target
			s2 := sum[len(arr)] - sum[i] - target*(len(arr)-i)
			return s1 + s2
		}

		// Returnează suma distanțelor tuturor a[i] cu indexul în intervalul închis-deschis [left,right) până la target
		// ! Asigură-te că a este sortat
		// LC2968 https://leetcode.cn/problems/apply-operations-to-maximize-frequency-score/
		// LC3086 https://leetcode.cn/problems/minimum-moves-to-pick-k-ones/
		distanceSumRange := func(left, right, target int) int {
			i := sort.SearchInts(arr, target)
			if i <= left { // target <= a[i] <= a[left]
				return sum[right] - sum[left] - target*(right-left)
			}
			if i >= right { // target > a[i-1] >= a[right-1]
				return target*(right-left) - (sum[right] - sum[left])
			}
			s1 := target*(i-left) - (sum[i] - sum[left])
			s2 := sum[right] - sum[i] - target*(right-i)
			return s1 + s2
		}

		// Returnează suma distanțelor de mutare pentru toate numerele din a în intervalul [low, high]
		// ! Asigură-te că a este sortat
		moveSum := func(low, high int) int {
			i := sort.SearchInts(arr, low)
			j := sort.SearchInts(arr, high+1)
			s1 := low*i - sum[i]
			s2 := sum[len(arr)] - sum[j] - high*(len(arr)-j)
			return s1 + s2
		}

		// Operația +1 executată de maxOp ori, maximizează minimul   fill
		// ! Asigură-te că a este sortat
		// LC3081 https://leetcode.cn/problems/replace-question-marks-in-string-to-minimize-its-value/
		maxLow := func(maxOp int) int {
			i := sort.Search(len(arr), func(i int) bool { return arr[i]*i-sum[i] > maxOp })
			// low * i - sum[i] <= maxOp, se aplică și pentru i=n
			low := (sum[i] + maxOp) / i
			// Notă: dacă există cazul sum[i] + maxOp < 0, implementează direct cu % i == 0 if else
			return low
		}

		// Operația -1 executată de maxOp ori, minimizează maximul    remove
		// ! Asigură-te că a este sortat
		// - [1300. 转变数组后最接近目标值的数组和](https://leetcode.cn/problems/sum-of-mutated-array-closest-to-target/) 1607
		// Problemă similară https://codeforces.com/problemset/problem/1065/C 1600
		minHigh := func(maxOp int) int {
			n := len(arr)
			i := sort.Search(n, func(i int) bool { return sum[n]-sum[n-i]-arr[n-1-i]*i > maxOp })
			// Notă: aici i reprezintă reducerea celor mai mari i numere la high
			// sum[n] - sum[n-i] - high * i <= maxOp, se aplică și pentru i=n
			high := (sum[n] - sum[n-i] - maxOp + i - 1) / i
			// Notă: dacă există cazul sum[n] - sum[n-i] - maxOp < 0, implementează direct cu % i == 0 if else
			return high
		}

		// EXTRA: Broască sărind în fântână
		// O interogare (index începe de la 1) https://codeforces.com/problemset/problem/1141/E
		// Interogări multiple (index începe de la 0) https://codeforces.com/problemset/problem/1490/G

		_ = []any{distanceSum, distanceSumRange, moveSum, maxLow, minHigh}
	}

	// Sumă de prefixe modulo, indexul lui a începe de la 0, md este modulul
	// Calculează a[i]+a[i+md]+a[i+2*md]+...
	// Utilizare detaliată vezi comentariul de la query
	// LC1664 https://leetcode.cn/problems/ways-to-make-a-fair-array/
	// LC2902 https://leetcode.cn/problems/count-of-sub-multisets-with-bounded-sum/
	// https://atcoder.jp/contests/abc288/tasks/abc288_d
	groupPrefixSum := func(arr []int, md int) {
		_sum := make([]int, len(arr)+md)
		for i, v := range arr {
			_sum[i+md] = _sum[i] + v
		}
		_pre := func(x, t int) int {
			if x%md <= t {
				return _sum[x/md*md+t]
			}
			return _sum[(x+md-1)/md*md+t]
		}
		// Calculează suma tuturor elementelor cu index în [l,r) și index modulo md congruent cu rem
		query := func(l, r, rem int) int {
			rem %= md
			return _pre(r, rem) - _pre(l, rem) // % mod
		}
		_ = query
	}

	// Suma intervalului [l,r) pentru array ciclic infinit
	circularRangeSum := func(arr []int, md int) {
		_n := len(arr)
		sum := make([]int, _n+1)
		for i, v := range arr {
			sum[i+1] = sum[i] + v
		}
		pre := func(p int) int { return sum[_n]*(p/_n) + sum[p%_n] }
		// [l,r)
		query := func(l, r int) int { return pre(r) - pre(l) }

		_ = query
	}

	// Sumă de prefixe ponderată, ponderile formează o progresie aritmetică
	// Explicație video: https://www.bilibili.com/video/BV1hQ4y1L7Tk/
	// https://codeforces.com/problemset/problem/1016/C 1800
	// https://codeforces.com/problemset/problem/1921/F 1900 +bucketizare
	// https://codeforces.com/problemset/problem/2026/D 1900
	// Versiune 2D https://codeforces.com/problemset/problem/2044/H
	weightedPrefixSum := func(a []int) {
		n := len(a)
		sum := make([]int, n+1)
		iSum := make([]int, n+1)
		for i, v := range a {
			sum[i+1] = sum[i] + v
			iSum[i+1] = iSum[i] + (i+1)*v
		}
		query := func(l, r int) int { return iSum[r] - iSum[l] - l*(sum[r]-sum[l]) } // [l,r)

		_ = query
	}

	// Sumă de prefixe pe biți (descompunere)
	bitSum := func(a []int) {
		m := bits.Len(uint(slices.Max(a)))
		sum := make([][]int, len(a))
		for i, v := range a {
			sum[i] = make([]int, m)
			for j := range sum[i] {
				sum[i+1][j] = sum[i][j] + v>>j&1
			}
		}

		// Returnează AND pe intervalul [l,r]
		queryAnd := func(l, r int) (res int) {
			for j, s := range sum[r+1] {
				if s-sum[l][j] == r-l+1 { // toți sunt 1
					res |= 1 << j
				}
			}
			return
		}

		// Returnează OR pe intervalul [l,r]
		queryOr := func(l, r int) (res int) {
			for j, s := range sum[r+1] {
				if s > sum[l][j] { // există 1
					res |= 1 << j
				}
			}
			return
		}

		_ = []any{queryAnd, queryOr}
	}

	// Sumă de prefixe 2D
	// LC304 https://leetcode.cn/problems/range-sum-query-2d-immutable/ problemă template
	// https://www.luogu.com.cn/problem/P2004 problemă template
	// https://codeforces.com/problemset/problem/611/C 1500
	// https://codeforces.com/problemset/problem/835/C 1600
	// https://codeforces.com/problemset/problem/1731/D 1700
	// https://codeforces.com/problemset/problem/2113/C 1700
	// https://codeforces.com/problemset/problem/1107/D 1800
	// https://codeforces.com/problemset/problem/2044/H 2100 sumă prefixe 2D ponderată
	// https://codeforces.com/problemset/problem/1301/E 2500 gândire extinsă: cum se face pentru romb
	// https://www.luogu.com.cn/problem/P3625 discuție cazuri
	// - https://atcoder.jp/contests/abc347/tasks/abc347_f
	// https://atcoder.jp/contests/agc015/tasks/agc015_c 2241=CF2406
	sum2d := func(a [][]int) {
		n, m := len(a), len(a[0])
		// sum prima linie și prima coloană sunt toate 0
		sum := make([][]int, n+1)
		for i := range sum {
			sum[i] = make([]int, m+1)
			//for j := range sum[i] { sum[i][j] = 1e18 }
		}
		for i, row := range a {
			for j, v := range row {
				sum[i+1][j+1] = sum[i+1][j] + sum[i][j+1] - sum[i][j] + v
			}
		}
		// Scriere închis-deschis r1<=r<r2 && c1<=c<c2
		query := func(r1, c1, r2, c2 int) int {
			return sum[r2][c2] - sum[r2][c1] - sum[r1][c2] + sum[r1][c1]
		}
		// 左闭右闭写法 r1<=r<=r2 && c1<=c<=c2
		query2 := func(r1, c1, r2, c2 int) int {
			return sum[r2+1][c2+1] - sum[r2+1][c1] - sum[r1][c2+1] + sum[r1][c1]
		}

		_ = []any{query, query2}
	}

	/* Sumă regiune romb (distanță Manhattan)
	Matricea originală n rânduri m coloane

	Coordonatele originale rotite 45° în sens orar, apoi mutate în sus cu n-1
	(x,y) -> (x+y,y-x+n-1)
	Restaurare la coordonatele originale (mutare în jos cu n-1, apoi rotire 45° în sens antiorar)
	Fie y' = y - n + 1
	(x,y') -> ((x-y')/2, (x+y')/2)

	Înainte de mapare (ordine sistem coordonate, nu ordine matrice)
	n=4, m=3
	(0,2) (1,2) (2,2) (3,2)
	(0,1) (1,1) (2,1) (3,1)
	(0,0) (1,0) (2,0) (3,0)

	După mapare
	Interval coordonate x și y [0, n+m-2]
	Fie y' = y - n + 1
	Satisface -x <= y' <= x și -(2n-2-x) <= y' <= 2m-2-x și (x+y')%2 == 0
	y^
	5|            (0,2)
	4|      (0,1)       (1,2)
	3|(0,0)       (1,1)       (2,2)
	2|      (1,0)       (2,1)       (3,2)   <- (n+m-2, m-1)
	1|            (2,0)       (3,1)
	0|                  (3,0)
	 |------------------------------------> x
	    0     1     2     3     4     5

	Dacă parcurgi în ordine for x for y, va traversa coloană cu coloană de la stânga la dreapta, fiecare coloană de jos în sus

	Înainte de mapare: regiune romb cu centrul în (x,y), distanță Manhattan r
	După mapare: regiune pătrată cu colțul stânga-sus în (x'-r,y'-r), colțul dreapta-jos în (x'+r,y'+r)
	Notă: indexul ia max cu 0, ia min cu n+m-2
	*/
	rhombusSum := func(a [][]int) {
		n, m := len(a), len(a[0])
		size := n + m - 1
		b := make([][]int, size)
		for i := range b {
			b[i] = make([]int, size)
		}
		for i, r := range a {
			for j, v := range r {
				b[i+j][j-i+n-1] = v // mapare
			}
		}

		sum := make([][]int, size+1)
		for i := range sum {
			sum[i] = make([]int, size+1)
		}
		for i, row := range b {
			for j, v := range row {
				sum[i+1][j+1] = sum[i+1][j] + sum[i][j+1] - sum[i][j] + v
			}
		}
		// Returnează suma elementelor pentru celule cu distanță Manhattan <= r față de (x,y)
		// Scriere închis-închis r1<=r<=r2 && c1<=c<=c2
		query := func(x, y, r int) int {
			x, y = x+y, y-x+n-1
			r1, c1 := max(x-r, 0), max(y-r, 0)
			r2, c2 := min(x+r, size-1), min(y+r, size-1)
			return sum[r2+1][c2+1] - sum[r2+1][c1] - sum[r1][c2+1] + sum[r1][c1]
		}

		_ = query
	}

	// Sumă de prefixe pentru fiecare rând și fiecare coloană a matricei
	rowColSum := func(a [][]int) (sumR, sumC [][]int) {
		n, m := len(a), len(a[0])
		sumR = make([][]int, n)
		for i, row := range a {
			sumR[i] = make([]int, m+1)
			for j, v := range row {
				sumR[i][j+1] = sumR[i][j] + v
			}
		}
		sumC = make([][]int, n+1)
		for i := range sumC {
			sumC[i] = make([]int, m)
		}
		for j := 0; j < m; j++ {
			for i, row := range a {
				sumC[i+1][j] = sumC[i][j] + row[j]
			}
		}
		// Utilizare:
		// (i,j) k numere consecutive la dreapta: sumR[i][j+k] - sumR[i][j]
		// (i,j) k numere consecutive în jos: sumC[i+k][j] - sumC[i][j]
		return
	}

	// Sumă de prefixe diagonală pentru matrice / sumă margine romb  ⃟
	// Pentru suma regiunii romb vezi rhombusSum mai jos
	// LC1878 https://leetcode.cn/problems/get-biggest-three-rhombus-sums-in-a-grid/ 1898
	diagonalSum := func(a [][]int) {
		n, m := len(a), len(a[0])
		ds := make([][]int, n+1) // sumă prefixe direcție diagonală principală ↘
		as := make([][]int, n+1) // sumă prefixe direcție diagonală secundară ↙
		for i := range ds {
			ds[i] = make([]int, m+1)
			as[i] = make([]int, m+1)
		}
		for i, r := range a {
			for j, v := range r {
				ds[i+1][j+1] = ds[i][j] + v // ↘
				as[i+1][j] = as[i][j+1] + v // ↙
			}
		}
		// Pornind de la (x,y), suma a k numere consecutive în direcția ↘ (asigură-te că există cel puțin k numere în ↘)
		queryDiagonal := func(x, y, k int) int { return ds[x+k][y+k] - ds[x][y] }
		// Pornind de la (x,y), suma a k numere consecutive în direcția ↙ (asigură-te că există cel puțin k numere în ↙)
		queryAntiDiagonal := func(x, y, k int) int { return as[x+k][y+1-k] - as[x][y+1] }

		// Suma marginii rombului cu centrul în (x,y), extins k unități în exterior  ⃟
		// Vârf superior romb (x-k,y)
		// Vârf inferior romb (x+k,y)
		// Vârf stâng romb (x,y-k)
		// Vârf drept romb (x,y+k)
		// ! Trebuie să asiguri că toate cele patru vârfuri sunt în matrice
		// Pentru k=0 returnează a[x][y]
		// Pentru k=1 returnează suma celor patru celule sus jos stânga dreapta din (x,y), și așa mai departe
		// Echivalent cu lungimea marginii rombului k+1
		queryRhombus := func(x, y, k int) int {
			if !(k <= x && x+k < n && k <= y && y+k < m) {
				panic(-1) // depășește limitele
			}
			if k == 0 {
				return a[x][y]
			}
			s1 := queryDiagonal(x-k, y, k)           // latură oblică dreapta-sus romb ↘
			s2 := queryDiagonal(x, y-k, k)           // latură oblică stânga-jos romb ↘
			s3 := queryAntiDiagonal(x-k+1, y-1, k-1) // latură oblică stânga-sus romb ↙
			s4 := queryAntiDiagonal(x, y+k, k+1)     // latură oblică dreapta-jos romb ↙
			return s1 + s2 + s3 + s4
		}

		_ = queryRhombus
	}

	// ◣ Sumă regiune triunghi dreptunghic isoscel / ▲ Sumă regiune piramidă / ⯁ Sumă regiune romb / Sumă regiune moară de vânt
	// Piramidă LC2088 https://leetcode.cn/problems/count-fertile-pyramids-in-a-land/ 2105
	// Romb https://codeforces.com/problemset/problem/1393/D 2100
	rightTriangleSum := func(a [][]int) {
		n, m := len(a), len(a[0])

		// Sumă de prefixe 2D pentru dreptunghi
		sumRect := make([][]int, n+1)
		sumRect[0] = make([]int, m+1)
		for i, row := range a {
			sumRect[i+1] = make([]int, m+1)
			for j, v := range row {
				sumRect[i+1][j+1] = sumRect[i+1][j] + sumRect[i][j+1] - sumRect[i][j] + v
			}
		}
		// Sumă regiune dreptunghiulară arbitrară
		// Colț stânga-sus (r1,c1), colț dreapta-jos (r2,c2)
		queryRect := func(r1, c1, r2, c2 int) int {
			return sumRect[r2+1][c2+1] - sumRect[r2+1][c1] - sumRect[r1][c2+1] + sumRect[r1][c1]
		}

		// Divizare în patru cadrane
		// ◢ ◣
		// ◥ ◤

		// Tip 1: ◣ vârf drept
		// ts1[i+1][j+1] = suma regiunii ◣ cu vârful superior pe primul rând sau prima coloană, vârf drept în (i,j)
		// todo https://www.codechef.com/problems/TRIQUERY
		ts1 := make([][]int, n+1)
		for i := range ts1 {
			ts1[i] = make([]int, m+1)
		}
		for i, row := range a {
			s := 0
			for j, v := range row {
				s += v
				ts1[i+1][j+1] = ts1[i][j] + s
				if j >= i {
					s -= row[j-i]
				}
			}
		}

		// Tip 2: ◢ vârf stâng
		// ts2[i+1][j] = suma regiunii ◢ cu vârful superior pe primul rând sau ultima coloană, vârf stâng în (i,j)
		ts2 := make([][]int, n+1)
		for i := range ts2 {
			ts2[i] = make([]int, m+1)
		}
		for i, row := range a {
			s := 0
			for j := m - 1; j >= 0; j-- {
				s += row[j]
				ts2[i+1][j] = ts2[i][j+1] + s
				if i+j < m {
					s -= row[j+i]
				}
			}
		}

		// Tip 3: ◥ vârf stâng
		// ts3[i][j] = suma regiunii ◥ cu vârful inferior pe ultimul rând sau ultima coloană, vârf stâng în (i,j)
		ts3 := make([][]int, n+1)
		for i := range ts3 {
			ts3[i] = make([]int, m+1)
		}
		for i := n - 1; i >= 0; i-- {
			row := a[i]
			s := 0
			for j := m - 1; j >= 0; j-- {
				s += row[j]
				ts3[i][j] = ts3[i+1][j+1] + s
				if m-j >= n-i {
					s -= row[j+(n-1-i)]
				}
			}
		}

		// Tip 4: ◤ vârf drept
		// ts4[i][j+1] = suma regiunii ◤ cu vârful inferior pe ultimul rând sau prima coloană, vârf drept în (i,j)
		ts4 := make([][]int, n+1)
		for i := range ts4 {
			ts4[i] = make([]int, m+1)
		}
		for i := n - 1; i >= 0; i-- {
			row := a[i]
			s := 0
			for j, v := range row {
				s += v
				ts4[i][j+1] = ts4[i+1][j] + s
				if j >= n-1-i {
					s -= row[j-(n-1-i)]
				}
			}
		}

		// Sumă regiune ◣ arbitrară
		// Vârf unghi drept (i,j), vârf drept (i,j+k), vârf superior (i-k,j)
		queryTri1 := func(i, j, k int) int {
			if !(k <= i && i < n && 0 <= j && j+k < m) {
				panic(-1)
			}
			// (i-k,j+1) merge în direcția ↘ până la coordonata y min(j+1+n-1-(i-k),m-1)
			s1 := queryRect(i-k, j, i, min(j+n-i+k, m-1))
			s2 := ts3[i-k][j+1] // (i-k,j+1)
			if j+k+2 >= m {
				return s1 - s2
			}
			s3 := ts3[i+1][j+k+2] // (i+1, j+k+2)
			return s1 - s2 + s3
		}

		// Sumă regiune ◢ arbitrară
		// Vârf unghi drept (i,j), vârf stâng (i,j-k), vârf superior (i-k,j)
		queryTri2 := func(i, j, k int) int {
			if !(k <= i && i < n && k <= j && j < m) {
				panic(-1)
			}
			// (i-k,j-1) merge în direcția ↙ până la coordonata y max(j-1-(n-1-(i-k)),0)
			s1 := queryRect(i-k, max(j-n+i-k, 0), i, j)
			s2 := ts4[i-k][j] // (i-k,j-1)
			if j-k <= 1 {
				return s1 - s2
			}
			s3 := ts4[i+1][j-k-1] // (i+1, j-k-2)
			return s1 - s2 + s3
		}

		// Sumă regiune ◥ arbitrară
		// Vârf unghi drept (i,j), vârf stâng (i,j-k), vârf inferior (i+k,j)
		queryTri3 := func(i, j, k int) int {
			if !(0 <= i && i+k < n && k <= j && j < m) {
				panic(-1)
			}
			// (i+k,j-1) 向 ↖ 走到纵坐标 max(j-1-i-k,0)
			s1 := queryRect(i, max(j-1-i-k, 0), i+k, j)
			s2 := ts1[i+k+1][j] // (i+k, j-1)
			if j-k <= 1 {
				return s1 - s2
			}
			s3 := ts1[i][j-k-1] // (i-1, j-k-2)
			return s1 - s2 + s3
		}

		// Sumă regiune ◤ arbitrară
		// Vârf unghi drept (i,j), vârf drept (i,j+k), vârf inferior (i+k,j)
		queryTri4 := func(i, j, k int) int {
			if !(0 <= i && i+k < n && 0 <= j && j+k < m) {
				panic(-1)
			}
			// (i+k,j+1) 向 ↗ 走到纵坐标 min(j+1+i+k,m-1)
			s1 := queryRect(i, j, i+k, min(j+1+i+k, m-1))
			s2 := ts2[i+k+1][j+1] // (i+k, j+1)
			if j+k+2 >= m {
				return s1 - s2
			}
			s3 := ts2[i][j+k+2] // (i-1, j+k+2)
			return s1 - s2 + s3
		}

		// ▲ Sumă regiune piramidă
		// Vârf superior (i,j), înălțime h, adică cel mai de jos strat este i+h-1
		// 1 <= h <= min(n-i, j+1, m-j)
		pyramidSum := func(i, j, h int) int {
			if !(0 <= i && i+h <= n && h-1 <= j && j+h <= m) {
				panic(-1)
			}
			if h == 1 {
				return a[i][j]
			}
			s1 := queryTri2(i+h-1, j, h-1)
			s2 := queryTri1(i+h-1, j+1, h-2)
			return s1 + s2
		}

		// ▼ Sumă regiune piramidă inversată
		// Vârf inferior (i,j), înălțime h, adică cel mai de sus strat este i-h+1
		// 1 <= h <= min(i+1, j+1, m-j)
		invPyramidSum := func(i, j, h int) int {
			if !(h-1 <= i && i < n && h-1 <= j && j+h <= m) {
				panic(-1)
			}
			if h == 1 {
				return a[i][j]
			}
			s1 := queryTri3(i-h+1, j, h-1)
			s2 := queryTri4(i-h+1, j+1, h-2)
			return s1 + s2
		}

		// ⯁ Sumă regiune romb
		// Centrul rombului (i,j)
		// Vârf superior romb (i-k,j)
		// Vârf inferior romb (i+k,j)
		// Vârf stâng romb (i,j-k)
		// Vârf drept romb (i,j+k)
		// 0 <= k <= min(i, n-i-1, j, m-1-j)
		rhombusSum := func(i, j, k int) int {
			if !(k <= i && i+k < n && k <= j && j+k < m) {
				panic(-1)
			}
			if k == 0 {
				return a[i][j]
			}
			s1 := queryTri1(i, j+1, k-1)
			s2 := queryTri2(i-1, j, k-1)
			s3 := queryTri3(i, j-1, k-1)
			s4 := queryTri4(i+1, j, k-1)
			return a[i][j] + s1 + s2 + s3 + s4
		}

		// todo permite depășire limite (elementele care depășesc sunt 0)

		_ = []any{pyramidSum, invPyramidSum, rhombusSum}
	}

	// Calculează ∑|ai-aj|, i!=j folosind contribuția fiecărui număr
	// https://codeforces.com/contest/1311/problem/F
	contributionSum := func(a []int) (sum int) {
		slices.Sort(a)
		for i, v := range a {
			sum += v * (2*i + 1 - len(a))
		}
		return
	}

	/* Array de diferențe
	【Lecție mică de algoritmi】Array de diferențe https://leetcode.cn/circle/discuss/FfMCgb/
	https://codeforces.com/problemset/problem/816/B 1400
	https://codeforces.com/problemset/problem/2014/D 1400 也可以用定长滑窗做
	https://codeforces.com/problemset/problem/276/C 1500
	https://codeforces.com/problemset/problem/1700/C 1700
	https://codeforces.com/problemset/problem/1884/C 1700 结论
	https://codeforces.com/problemset/problem/1955/E 1700
	https://codeforces.com/problemset/problem/1707/B 1900 复杂度分析
	https://codeforces.com/problemset/problem/2037/F 2100
	https://codeforces.com/problemset/problem/1852/C 2400 差分思想
	- 一图解释 https://cdn.luogu.com.cn/upload/image_hosting/3k25nf8y.png
	https://codeforces.com/problemset/problem/1887/C 2400 差分思想
	https://codeforces.com/problemset/problem/407/C 2500 k 阶差分
	https://codeforces.com/problemset/problem/1634/F 2700 差分思想
	https://codeforces.com/problemset/problem/79/D 2800 差分思想
	https://atcoder.jp/contests/abc274/tasks/abc274_f 浮点数差分（也可以用扫描线）
	LC1526 https://leetcode.cn/problems/minimum-number-of-increments-on-subarrays-to-form-a-target-array/ 差分思想
	- 扩展 LC3229 https://leetcode.cn/problems/minimum-operations-to-make-array-equal-to-target/
	https://www.lanqiao.cn/problems/17164/learning/?contest_id=179
	https://www.luogu.com.cn/problem/P2882
	https://www.luogu.com.cn/problem/P1083
	*/

	/* Tabel hash de diferențe
	O altă variantă este sweep line, mai complicată decât hash map
	https://www.luogu.com.cn/problem/P1496
	*/
	diffHashMap := func(a []struct{ l, r int }) (ans int) {
		// Returnează numărul de puncte acoperite de intervalul închis [l,r]
		diff := map[int]int{}
		for _, p := range a {
			l, r := p.l, p.r
			diff[l]++
			diff[r+1]--
		}

		xs := slices.Sorted(maps.Keys(diff))
		sumD := 0
		for i, x := range xs {
			if sumD > 0 {
				ans += x - xs[i-1]
			}
			sumD += diff[x]
		}
		return
	}

	// Diferențe de ordin 2
	// De exemplu, actualizare în formă de piramidă +1 +2 +3 +4 +3 +2 +1
	// https://codeforces.com/problemset/problem/1661/D 1900 simplificat
	// https://codeforces.com/problemset/problem/1710/B 2100
	// https://www.luogu.com.cn/problem/U318099?contestId=123900
	// todo LC2735 https://leetcode.cn/problems/collecting-chocolates/
	// https://ac.nowcoder.com/acm/contest/56446/C
	diffOfDiff := func(n int) {
		diff := make([]int, n+1)
		diff2 := make([]int, n+1)

		// 下标从 0 开始
		// a[l]+=base
		// a[l+1]+=base+step
		// a[l+2]+=base+step*2
		// ...
		// a[r] += base+step*(r-l)
		// 一般题目中的 step 会取 1 或者 -1
		update := func(l, r, base, step int) {
			diff[l] += base
			diff[r+1] -= base + step*(r-l) // 修正

			// 差分数组从 l+1 到 r 都加上了 step
			diff2[l+1] += step
			diff2[r+1] -= step
		}

		// 金字塔式更新
		// 下标从 0 开始
		// a[j] += max(base-|i-j|, 0)
		update2 := func(i, base int) {
			update(max(i-base+1, 0), i, max(base-i, 1), 1)
			if base > 1 && i < n-1 {
				update(i+1, min(i+base-1, n-1), base-1, -1)
			}
		}

		// 更新完后，恢复原数组
		sd2, sd := 0, 0
		ori := make([]int, n)
		for i := range ori {
			sd2 += diff2[i]
			sd += diff[i] + sd2
			ori[i] = sd
		}

		_ = update2
	}

	// 离散差分，传入闭区间列表 a，不要求有序
	// 例如，求被 n 个区间覆盖的整点个数：https://leetcode.cn/problems/count-days-without-meetings/
	// https://codeforces.com/problemset/problem/1884/C 1700
	// https://codeforces.com/problemset/problem/1420/D 1800
	diffMap := func(a []struct{ l, r int }) {
		diff := map[int]int{}
		for _, p := range a {
			diff[p.l]++
			diff[p.r+1]--
		}
		xs := slices.Sorted(maps.Keys(diff))

		// 左闭右开区间 [posAndCnt[i].x, posAndCnt[i+1].x) 中的值都是 posAndCnt[i].c
		// 特别地：
		// posAndCnt[0].x 是最小的区间左端点
		// posAndCnt[len(posAndCnt)-1].x-1 是最大的区间右端点
		type _pair struct{ x, c int }
		posAndCnt := make([]_pair, len(xs))
		sd := 0
		for _, x := range xs {
			sd += diff[x]
			posAndCnt = append(posAndCnt, _pair{x, sd})
		}
		// 返回 x 被多少个 a 中的区间包含（由于 a 是闭区间，端点也算包含）
		query := func(x int) int {
			i := sort.Search(len(posAndCnt), func(i int) bool { return posAndCnt[i].x > x }) - 1
			if i < 0 {
				return 0
			}
			return posAndCnt[i].c
		}

		{
			// 有多少个整点被至少一个区间覆盖？
			coveredCnt := 0
			for i := 0; i < len(posAndCnt)-1; i++ {
				if posAndCnt[i].c > 0 {
					coveredCnt += posAndCnt[i+1].x - posAndCnt[i].x
				}
			}
		}

		{
			// 如果只对左端点感兴趣，可以改为如下写法
			preCnt := make(map[int]int, len(xs)) // 前缀和
			sd := 0
			for _, x := range xs {
				sd += diff[x]
				preCnt[x] = sd
			}
		}

		_ = query
	}

	// 二维差分
	// 【图解】从一维差分到二维差分 https://leetcode.cn/problems/stamping-the-grid/solution/wu-nao-zuo-fa-er-wei-qian-zhui-he-er-wei-zwiu/
	// 模板题 LC2536 https://leetcode.cn/problems/increment-submatrices-by-one/ 1583
	// LC2132 https://leetcode.cn/problems/stamping-the-grid/ 2364（也可以不用差分）
	// https://www.luogu.com.cn/problem/P3397
	// LCP74 离散化 https://leetcode.cn/problems/xepqZ5/
	// https://codeforces.com/problemset/problem/1985/H2
	diff2D := func(n, m int) {
		diff := make([][]int, n+2)
		for i := range diff {
			diff[i] = make([]int, m+2)
		}
		// 将区域 r1<=r<=r2 && c1<=c<=c2 内的数都加上 val（额外 +1 是为了方便求前缀和）
		update := func(r1, c1, r2, c2, val int) {
			diff[r1+1][c1+1] += val
			diff[r1+1][c2+2] -= val
			diff[r2+2][c1+1] -= val
			diff[r2+2][c2+2] += val
		}
		// 直接在 diff 上还原原始矩阵（计算二维前缀和）
		for i := 0; i < n; i++ {
			for j := 0; j < m; j++ {
				diff[i+1][j+1] += diff[i+1][j] + diff[i][j+1] - diff[i][j]
				// 此时 diff[i+1][j+1] 就是区域更新后的矩阵的 a[i][j]
			}
		}
		// 切出中间 n*m 的结果矩阵
		diff = diff[1 : n+1]
		for i, row := range diff {
			diff[i] = row[1 : m+1]
		}

		// EXTRA: 计算矩阵 a 的二维差分矩阵 d
		// https://codeforces.com/problemset/problem/1592/F1 2600
		diffA := func(a [][]int) [][]int {
			n, m := len(a), len(a[0])
			d := make([][]int, n)
			for i := range d {
				d[i] = make([]int, m)
			}
			d[0][0] = a[0][0]
			for j := 1; j < m; j++ {
				d[0][j] = a[0][j] - a[0][j-1]
			}
			// NOTE: 根据题目的不变量，可能要考虑 i=n 和 j=m 的差分值
			for i := 1; i < n; i++ {
				d[i][0] = a[i][0] - a[i-1][0]
				for j := 1; j < m; j++ {
					d[i][j] = a[i][j] - a[i][j-1] - a[i-1][j] + a[i-1][j-1]
				}
			}
			return d
		}

		_ = []any{update, diffA}
	}

	// 菱形（曼哈顿距离）差分
	// 原矩阵 n 行 m 列
	// 原理见上面的 rhombusSum
	// https://ac.nowcoder.com/acm/contest/83687/F
	// https://codeforces.com/problemset/problem/1864/D 也有更简单的做法
	diffRhombus := func(n, m, q int) [][]int {
		size := n + m - 1
		diff := make([][]int, size+2)
		for i := range diff {
			diff[i] = make([]int, size+2)
		}
		// 将映射后的区域 r1<=r<=r2 && c1<=c<=c2 内的数都加上 val（额外 +1 是为了方便求前缀和）
		update := func(r1, c1, r2, c2, val int) {
			diff[r1+1][c1+1] += val
			diff[r1+1][c2+2] -= val
			diff[r2+2][c1+1] -= val
			diff[r2+2][c2+2] += val
		}
		for ; q > 0; q-- {
			var x, y, r, val int
			//Fscan(in, &x, &y, &r, &val);x--;y--
			x, y = x+y, y-x+n-1 // 映射
			update(max(x-r, 0), max(y-r, 0), min(x+r, size-1), min(y+r, size-1), val)
		}

		ans := make([][]int, n)
		for i := range ans {
			ans[i] = make([]int, m)
		}
		for i := 0; i < size; i++ {
			for j := 0; j < size; j++ {
				diff[i+1][j+1] += diff[i+1][j] + diff[i][j+1] - diff[i][j]
				x, y := i, j-(n-1)
				if -x <= y && y <= x && -(2*n-2-x) <= y && y <= 2*n-2-x && (x+y)%2 == 0 {
					ans[(x-y)/2][(x+y)/2] = diff[i+1][j+1] // 复原
				}
			}
		}
		return ans
	}

	// 求差集 A-B, B-A 和交集 A∩B
	// EXTRA: 求并集 union: A∪B = A-B+A∩B = merge(differenceA, intersection) 或 merge(differenceB, intersection)
	// EXTRA: 求对称差 symmetric_difference: A▲B = A-B ∪ B-A = merge(differenceA, differenceB)
	// a b 必须是有序的（可以为空）
	// 与图论结合 https://codeforces.com/problemset/problem/243/B
	splitDifferenceAndIntersection := func(a, b []int) (differenceA, differenceB, intersection []int) {
		i, n := 0, len(a)
		j, m := 0, len(b)
		for {
			if i == n {
				differenceB = append(differenceB, b[j:]...)
				return
			}
			if j == m {
				differenceA = append(differenceA, a[i:]...)
				return
			}
			x, y := a[i], b[j]
			if x < y { // 改成 > 为降序
				differenceA = append(differenceA, x)
				i++
			} else if x > y { // 改成 < 为降序
				differenceB = append(differenceB, y)
				j++
			} else {
				intersection = append(intersection, x)
				i++
				j++
			}
		}
	}

	// 求交集简洁写法
	intersection := func(a, b []int) []int {
		mp := map[int]bool{}
		for _, v := range a {
			mp[v] = true
		}
		mp2 := map[int]bool{}
		for _, v := range b {
			if mp[v] {
				mp2[v] = true
			}
		}
		mp = mp2

		keys := make([]int, 0, len(mp))
		for k := range mp {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		return keys
	}

	// a 是否为 b 的子集（相当于 differenceA 为空）
	// a b 需要是有序的
	isSubset := func(a, b []int) bool {
		i, n := 0, len(a)
		j, m := 0, len(b)
		for {
			if i == n {
				return true
			}
			if j == m {
				return false
			}
			x, y := a[i], b[j]
			if x < y { // 改成 > 为降序
				return false
			} else if x > y { // 改成 < 为降序
				j++
			} else {
				i++
				j++
			}
		}
	}

	// 是否为不相交集合（相当于 intersection 为空）
	// a b 需要是有序的
	isDisjoint := func(a, b []int) bool {
		i, n := 0, len(a)
		j, m := 0, len(b)
		for {
			if i == n || j == m {
				return true
			}
			x, y := a[i], b[j]
			if x < y { // 改成 > 为降序
				i++
			} else if x > y { // 改成 < 为降序
				j++
			} else {
				return false
			}
		}
	}

	xorSet := func(x, y map[int]bool) map[int]bool { // xorMap
		res := make(map[int]bool, len(x)+len(y))
		for v := range x {
			res[v] = true
		}
		for v := range y {
			if res[v] {
				delete(res, v)
			} else {
				res[v] = true
			}
		}
		return res
	}

	//

	// 离散化 · 其一（排序+去重+二分查找）
	// 如果不要求下标连续，也可以不去重
	// https://codeforces.com/problemset/problem/1045/G
	// https://www.luogu.com.cn/problem/P1712
	discrete := func(a []int, startIndex int) []int {
		b := slices.Clone(a)
		slices.Sort(b)
		b = slices.Compact(b)
		for i, v := range a {
			a[i] = sort.SearchInts(b, v) + startIndex
		}
		return a
	}

	// 离散化 · 其二（不用二分）
	// 返回离散化后的序列（名次）
	// discrete2([]int{100,20,50,50}, 1) => []int{3,1,2,2}
	// 对比，相差 ~10%（Go 1.14.1）
	// discrete   333ms/11748KB https://atcoder.jp/contests/abc221/submissions/35791225
	// discrete2  296ms/14952KB https://atcoder.jp/contests/abc221/submissions/35791381
	// 有些题目需要把 0 加进去离散化，请特别注意 https://atcoder.jp/contests/jsc2021/tasks/jsc2021_f
	// LC1331 https://leetcode.cn/problems/rank-transform-of-an-array/
	discrete2 := func(a []int, startIndex int) (kth []int) {
		type vi struct{ v, i int }
		ps := make([]vi, len(a))
		for i, v := range a {
			ps[i] = vi{v, i}
		}
		slices.SortFunc(ps, func(a, b vi) int { return a.v - b.v }) // or SortStableFunc
		kth = make([]int, len(a))

		// a 有重复元素
		k := startIndex
		for i, p := range ps {
			if i > 0 && p.v != ps[i-1].v {
				k++
			}
			kth[p.i] = k
		}

		// 若需要用 kth 值访问原始值，可以将 ps 去重后求 kth

		// a 无重复元素，或者给相同元素也加上顺序（例如某些求 kth 的题目）
		for i, p := range ps {
			kth[p.i] = i + startIndex
		}

		return
	}

	// 离散化，返回一个名次 map
	// discreteMap([]int{100,20,20,50}, 1) => map[int]int{20:1, 50:2, 100:3}
	// 例题：LC327 https://leetcode.cn/problems/count-of-range-sum/
	discreteMap := func(a []int, startIndex int) (kth map[int]int) {
		sorted := slices.Clone(a)
		slices.Sort(sorted)

		// 有重复元素
		kth = map[int]int{}
		curIdx := startIndex
		for i, v := range sorted {
			if i == 0 || v != sorted[i-1] {
				kth[v] = curIdx
				curIdx++
			}
		}

		// 无重复元素
		kth = make(map[int]int, len(sorted))
		for i, v := range sorted {
			kth[v] = i + startIndex
		}

		// EXTRA: 第 k 小元素在原数组中的下标 kthPos
		pos := make(map[int][]int, curIdx-startIndex)
		for i, v := range a {
			pos[v] = append(pos[v], i)
		}
		kthPos := make([][]int, curIdx+1)
		for v, k := range kth {
			kthPos[k] = pos[v]
		}

		return
	}

	// 哈希编号，也可以理解成另一种离散化（无序）
	// 编号从 0 开始
	indexMap := func(a []string) map[string]int {
		mp := map[string]int{}
		for _, v := range a {
			if _, ok := mp[v]; !ok {
				mp[v] = len(mp)
			}
		}
		return mp
	}

	// a 相对于 [0,n) 的补集
	// a 必须是升序且无重复元素
	complement := func(n int, a []int) (res []int) {
		j := 0
		for i := 0; i < n; i++ {
			if j == len(a) || i < a[j] {
				res = append(res, i)
			} else {
				j++
			}
		}
		return
	}

	// 数组第 k 小 (Quick Select)       kthElement nthElement
	// 0 <= k < len(a)
	// 调用会改变数组中元素顺序
	// 代码实现参考算法第四版 p.221
	// 算法的平均比较次数为 ~2n+2kln(n/k)+2(n-k)ln(n/(n-k))
	// https://en.wikipedia.org/wiki/Quickselect
	// https://www.geeksforgeeks.org/quickselect-algorithm/
	// 模板题 LC215 https://leetcode.cn/problems/kth-largest-element-in-an-array/
	//       LC973 https://leetcode.cn/problems/k-closest-points-to-origin/submissions/
	// 模板题 https://codeforces.com/contest/977/problem/C
	quickSelect := func(a []int, k int) int {
		//k = len(a) - 1 - k // 求第 k 大
		rand.Shuffle(len(a), func(i, j int) { a[i], a[j] = a[j], a[i] })
		for l, r := 0, len(a)-1; l < r; {
			v := a[l] // 切分元素
			i, j := l, r+1
			for {
				for i++; i < r && a[i] < v; i++ { // less(i, l)
				}
				for j--; j > l && a[j] > v; j-- { // less(l, j)
				}
				if i >= j {
					break
				}
				a[i], a[j] = a[j], a[i]
			}
			a[l], a[j] = a[j], v
			if j == k {
				break
			} else if j < k {
				l = j + 1
			} else {
				r = j - 1
			}
		}
		return a[k] //  a[:k+1]  a[k:]
	}

	// 扫描线 Events Sorting + Sweep Line
	// 常与树状数组、线段树、平衡树等数据结构结合
	// https://en.wikipedia.org/wiki/Sweep_line_algorithm
	// https://cses.fi/book/book.pdf 30.1
	//
	// https://www.luogu.com.cn/problem/P1502 窗口的星星
	// https://www.luogu.com.cn/problem/P1856 矩形周长
	// LC218 https://leetcode.cn/problems/the-skyline-problem/ 天际线问题
	// LC850 https://leetcode.cn/problems/rectangle-area-ii/ 矩形面积并
	// https://codeforces.com/problemset/problem/2051/E 1600
	// https://codeforces.com/problemset/problem/1000/C 1700 经典题
	// https://codeforces.com/problemset/problem/1278/D 2100 线段相交统计（栈）
	// https://codeforces.com/problemset/problem/610/D 2300 统计水平方向的线段与垂直方向的线段的交点个数 
	// https://codeforces.com/problemset/problem/1285/E 2300 转换求解目标 
	// https://codeforces.com/problemset/problem/1379/D 2300
	// https://atcoder.jp/contests/arc068/tasks/arc068_c 转换
	// 力扣套题 https://leetcode.cn/tag/line-sweep/
	// http://poj.org/problem?id=1177 矩形周长并
	// http://poj.org/problem?id=2932
	sweepLine := func(ranges [][]int) {
		n := len(ranges)
		type event struct{ pos, delta int }
		events := make([]event, 0, 2*n)
		for _, p := range ranges {
			l, r := p[0], p[1]
			events = append(events, event{l, 1}, event{r, -1})
		}
		sort.Slice(events, func(i, j int) bool {
			a, b := events[i], events[j]
			return a.pos < b.pos || a.pos == b.pos && a.delta < b.delta // 先出后进。改成 a.delta > b.delta 为先进后出
		})

		for _, e := range events {
			if e.delta > 0 {

			} else {

			}
		}
	}

	// 扫描线另一种写法，把 delta 压缩进 pos
	// 这样可以避免写一个复杂的排序
	sweepLine2 := func(ranges [][]int) {
		n := len(ranges)
		events := make([]int, 0, 2*n)
		for _, p := range ranges {
			l, r := p[0], p[1]
			events = append(events, l<<1|1, r<<1) // 先出后进
			//events = append(events, l<<1, r<<1|1) // 先进后出
		}
		slices.Sort(events)

		for _, e := range events {
			pos, delta := e>>1, e&1
			_ = pos
			if delta > 0 { // 根据上面的写法来定义何为出何为进

			} else {

			}
		}
	}

	// 扫描线：一维格点刷漆，返回被刷到的格点数
	countCoveredPoints := func(ranges [][]int) int {
		type pair struct{ p, d int }
		m := len(ranges)
		es := make([]pair, 0, 2*m)
		for _, p := range ranges {
			l, r := p[0], p[1]
			es = append(es, pair{l, 1}, pair{r, -1})
		}
		// assert len(es) > 0
		sort.Slice(es, func(i, j int) bool { return es[i].p < es[j].p })
		ans := es[len(es)-1].p - es[0].p + 1
		// 减去没被刷到的格点
		eventCnt, st := 0, es[0].p
		for _, e := range es {
			if eventCnt == 0 {
				if d := e.p - st - 1; d > 0 {
					ans -= d
				}
			}
			eventCnt += e.d
			if eventCnt == 0 {
				st = e.p
			}
		}
		return ans
	}

	// 二维离散化
	// 代码来源 https://atcoder.jp/contests/abc168/tasks/abc168_f
	discrete2D := func(n, m int) (ans int) {
		type line struct{ a, b, c int }
		lr := make([]line, n)
		du := make([]line, m)
		// read ...

		xs := []int{-2e9, 0, 2e9}
		ys := []int{-2e9, 0, 2e9}
		for _, l := range lr {
			a, b, c := l.a, l.b, l.c
			xs = append(xs, a, b)
			ys = append(ys, c)
		}
		for _, l := range du {
			a, b, c := l.a, l.b, l.c
			xs = append(xs, a)
			ys = append(ys, b, c)
		}
		slices.Sort(xs)
		xs = slices.Compact(xs)
		xi := discreteMap(xs, 0) // todo
		slices.Sort(ys)
		ys = slices.Compact(ys)
		yi := discrete(ys, 0) // todo

		lx, ly := len(xi), len(yi)
		glr := make([][]int, lx)
		gdu := make([][]int, lx)
		vis := make([][]bool, lx)
		for i := range glr {
			glr[i] = make([]int, ly)
			gdu[i] = make([]int, ly)
			vis[i] = make([]bool, ly)
		}
		for _, p := range lr {
			glr[xi[p.a]][yi[p.c]]++
			glr[xi[p.b]][yi[p.c]]--
		}
		for _, p := range du {
			gdu[xi[p.a]][yi[p.b]]++
			gdu[xi[p.a]][yi[p.c]]--
		}
		for i := 1; i < lx-1; i++ {
			for j := 1; j < ly-1; j++ {
				glr[i][j] += glr[i-1][j]
				gdu[i][j] += gdu[i][j-1]
			}
		}

		type pair struct{ x, y int }
		q := []pair{{xi[0], yi[0]}}
		for len(q) > 0 {
			p := q[0]
			q = q[1:]
			x, y := p.x, p.y
			if x == 0 || x == lx-1 || y == 0 || y == ly-1 {
				return -1 // 无穷大
			}
			if !vis[x][y] {
				vis[x][y] = true
				ans += (xs[x+1] - xs[x]) * (ys[y+1] - ys[y])
				if glr[x][y] == 0 {
					q = append(q, pair{x, y - 1})
				}
				if glr[x][y+1] == 0 {
					q = append(q, pair{x, y + 1})
				}
				if gdu[x][y] == 0 {
					q = append(q, pair{x - 1, y})
				}
				if gdu[x+1][y] == 0 {
					q = append(q, pair{x + 1, y})
				}
			}
		}
		return
	}

	// https://leetcode.cn/problems/maximum-value-sum-by-placing-three-rooks-ii/
	// 矩阵题目，维护前 i 排的最大、次大、第三大的格子及其列号，并保证三个列号互不相同
	maintainTop3 := func(board [][]int) {
		type pair struct{ x, j int }
		p := [3]pair{} // 最大、次大、第三大
		for i := range p {
			p[i].x = math.MinInt / 3
			p[i].j = -i - 1
		}
		update := func(row []int) {
			for j, x := range row {
				if x > p[0].x {
					if p[0].j != j {
						if p[1].j != j {
							p[2] = p[1]
						}
						p[1] = p[0]
					}
					p[0] = pair{x, j}
				} else if x > p[1].x && j != p[0].j {
					if p[1].j != j {
						p[2] = p[1]
					}
					p[1] = pair{x, j}
				} else if x > p[2].x && j != p[0].j && j != p[1].j {
					p[2] = pair{x, j}
				}
			}
		}

		// 另一种写法，支持维护 top N
		update = func(row []int) {
			for j, x := range row {
			outer:
				for k := range p {
					if x <= p[k].x {
						continue
					}
					for k2 := range p[:k] {
						if j == p[k2].j {
							continue outer
						}
					}
					p[k].x, x = x, p[k].x
					p[k].j, j = j, p[k].j
				}
			}
		}

		_ = update
	}

	//

	// 维护滑动窗口的 max(cnt.values())
	// 若用有序集合维护，需要 O(nlogn)，而下面的写法只需要 O(n)
	// 这里是定长滑窗，也支持不定长滑窗
	// https://codeforces.com/problemset/problem/2009/G2 2200
	slidingWindowMaxFreq := func(a []int, windowSize int) []int {
		n := len(a)
		ans := make([]int, n-windowSize+1)
		cnt := map[int]int{}
		cc := make([]int, n+1)
		maxC := 0 // max(cnt.values())
		for r, v := range a {
			cc[cnt[v]]--
			cnt[v]++
			cc[cnt[v]]++
			maxC = max(maxC, cnt[v])

			l := r + 1 - windowSize
			if l < 0 {
				continue
			}
			ans[l] = maxC // 记录每个窗口的 max(cnt.values())

			v = a[l]
			cc[cnt[v]]--
			cnt[v]--
			cc[cnt[v]]++
			if cc[maxC] == 0 { // 注意不用写 for，因为 max(cnt.values()) 只会一点一点变化
				maxC--
			}
		}
		return ans
	}

	// 滑动窗口还可以维护没有逆运算的运算（但是有单调性），例如 OR AND GCD LCM
	// 循环次数 O(n)，考虑每个元素入栈出栈各至多一次
	// 讲解 https://leetcode.cn/problems/find-subarray-with-bitwise-or-closest-to-k/solutions/2798206/li-yong-and-de-xing-zhi-pythonjavacgo-by-gg4d/
	// 如果有二分的需求，可以对从 bottom+1 到 right 的这段单独开个栈（右栈）
	// https://leetcode.cn/problems/find-subarray-with-bitwise-or-closest-to-k/
	// https://leetcode.cn/problems/smallest-subarrays-with-maximum-bitwise-or/ 比较特殊，需要用窗口外的数据来判断是否要滑
	// https://leetcode.cn/problems/minimum-stability-factor-of-array/
	slidingWindowWithStack := func(a []int, k int) int {
		ans := math.MaxInt
		var left, bottom, rightOr int
		for right, x := range a {
			rightOr |= x
			for left <= right && a[left]|rightOr > k {
				ans = min(ans, (a[left]|rightOr)-k)
				left++
				// bottom 离开窗口，栈为空
				if bottom < left {
					// 重新构建一个栈，栈顶为 left，栈底为 bottom
					for i := right - 1; i >= left; i-- {
						a[i] |= a[i+1]
					}
					bottom = right
					rightOr = 0
				}
			}
			if left <= right {
				ans = min(ans, k-(a[left]|rightOr))
			}
		}
		return ans
	}

	// 注：这个代码不是 O(n)，而是 O(nlogU) 
	// - https://leetcode.cn/problems/find-subarray-with-bitwise-or-closest-to-k/submissions/571152848/
	// - 构造方法：左边一串 2^i(i=2~m-1), 中间很多 2^m，右边一串 2^i(i=1~m-1)    这里「一串」指每个 2^i 出现一次

	// 关于倍增，见 dp.go 中的 binaryLifting

	_ = []any{
		alphabet,
		pow10, dir4, dir4R, dir8, perm3, perm4,
		abs, ceil,
		rotateCopy, rotate, transposeCopy,
		initPalindromeNumber, isPalindrome, getPalindrome, // 回文数

		// 子集和、前缀和应用
		subsetSum, recoverArrayFromSubsetSum, subSumSorted,
		prefixSum, groupPrefixSum, circularRangeSum, weightedPrefixSum, bitSum,
		sum2d, rhombusSum, rowColSum, diagonalSum, rightTriangleSum, contributionSum,

		diffHashMap, diffOfDiff, diffMap, diff2D, diffRhombus,

		merge, merge2, mergeWithLimit, splitDifferenceAndIntersection, intersection, isSubset, isDisjoint, xorSet,

		discrete, discrete2, discreteMap, indexMap,
		complement, quickSelect, sweepLine, sweepLine2, countCoveredPoints,
		discrete2D,
		maintainTop3,

		slidingWindowMaxFreq, slidingWindowWithStack,
	}
}
