package copypasta

import (
	"container/heap"
	"math"
	"sort"
)

/* Flux în Rețea·Rezumat·Listă Probleme ################################################################################

Demonstrația că Flux Maxim este egal cu Tăietură Minimă
https://seineo.github.io/%E5%9B%BE%E8%AE%BA%EF%BC%9A%E6%9C%80%E5%A4%A7%E6%B5%81%E6%9C%80%E5%B0%8F%E5%89%B2%E8%AF%A6%E8%A7%A3.html

Worst-Case Graphs for Maximum Flow Algorithms
https://codeforces.com/blog/entry/145343

Subgraf Închis cu Greutate Maximă "Profit-Dependență-Cost"
  Partea stângă conține punctele pentru care trebuie să decidem dacă le selectăm sau nu (sau altceva), selectarea punctului i are profitul earn[i]
  Partea dreaptă conține dependențele punctului i, adică selectarea punctului i necesită și selectarea punctului g[i][j]
  Selectarea punctului j din partea dreaptă are costul cost[j] (sau profitul -cost[j])
Modul de construire a grafului:
  Super-Sursa S se conectează la i, capacitate earn[i]
  j se conectează la Super-Destinația T, capacitate cost[j]
  g[i][j] are capacitate inf (muchiile între cele două părți nu pot fi tăiate)
Profit = sum(earn) - sum(earn neselectat) - sum(cost corespunzător punctelor selectate)
       = sum(earn) - tăierea earn-urilor neselectate și cost-urile punctelor din dreapta corespunzătoare punctelor selectate din stânga      după tăiere graful se divide exact în două părți
Subgraf Închis cu Greutate Maximă = sum(earn) - Tăietură Minimă
https://codeforces.com/problemset/problem/2026/E 2500
https://atcoder.jp/contests/abc326/tasks/abc326_g 2470=CF2579

Solving Problems with Min Cut Max Flow Duality https://codeforces.com/blog/entry/136761
Trei tehnici pentru rezolvarea rapidă a problemelor de Tăietură Minimă https://www.bilibili.com/video/BV1jt4y1t7pd/

todo
 https://www.cnblogs.com/victorique/p/8560656.html
 https://blog.bill.moe/network-flow-models/
 NOI prima rundă de revizuire I: Graf Bipartit și Flux în Rețea https://www.luogu.com.cn/blog/ix-35/noi-yi-lun-fu-xi-i-er-fen-tu-wang-lao-liu
 Lucrare 2016 echipa națională de antrenament "Câteva metode de modelare pentru Flux în Rețea" de Jiang Zhihao https://github.com/enkerewpo/OI-Public-Library/blob/master/IOI%E4%B8%AD%E5%9B%BD%E5%9B%BD%E5%AE%B6%E5%80%99%E9%80%89%E9%98%9F%E8%AE%BA%E6%96%87/%E5%9B%BD%E5%AE%B6%E9%9B%86%E8%AE%AD%E9%98%9F2016%E8%AE%BA%E6%96%87%E9%9B%86.pdf

todo Flux în Rețea 24 de probleme https://loj.ac/p?tagIds=30 https://www.luogu.com.cn/problem/list?tag=332
 Programare Liniară și Flux în Rețea 24 de probleme - Raport de rezolvare https://byvoid.com/zhs/blog/lpf24-solution/

todo Listă de probleme https://www.zybuluo.com/xzyxzy/note/992041
 Flux în Rețea de la începător la avansat #1 https://www.luogu.com.cn/training/12097#problems
 Flux în Rețea de la începător la avansat #2 https://www.luogu.com.cn/training/12098#problems
 Flux în Rețea de la începător la avansat #3 https://www.luogu.com.cn/training/12099#problems
 Probleme clasice de modelare pentru Flux în Rețea https://www.luogu.com.cn/training/1230#problems
 Probleme clasice de Flux în Rețea https://www.luogu.com.cn/training/3144#problems

Max-Flow in almost linear time https://codeforces.com/blog/entry/100510

CF Tag https://codeforces.com/problemset?order=BY_RATING_ASC&tags=flows
*/

/* Flux Maxim·Modelare·Transformare ################################################################################

Max-Flow, prescurtat MF

Vizualizare https://visualgo.net/zh/maxflow
Selectați graficul din stânga jos - CS4234 MF Demo sau CP4 8.15*, apoi selectați Dinic din stânga jos - înainte

https://en.wikipedia.org/wiki/Maximum_flow

Cuplaj Maxim în Graf Bipartit
Super-Sursa se conectează la partea stângă, partea dreaptă se conectează la Super-Destinație, toate muchiile au capacitate 1, fluxul maxim este cuplajul maxim
Problemă șablon https://www.luogu.com.cn/problem/P3386
Cod https://www.luogu.com.cn/record/123020820
https://codeforces.com/problemset/problem/489/B 1200
https://codeforces.com/problemset/problem/2026/E 2500 Subgraf Închis cu Greutate Maximă / Teorema Hall

Flux Maxim·Modelare·Transformare
https://www.luogu.com.cn/problem/P2891 http://poj.org/problem?id=3281
https://loj.ac/p/6005 https://www.luogu.com.cn/problem/P2766 【Flux în Rețea 24 de probleme】Cea mai lungă subsecvență necrescătoare
- Notă: această problemă folosește tehnica de manipulare a super-sursei: limitare de capacitate și ridicare a limitării
NWERC07 B https://codeforces.com/gym/100723 http://poj.org/problem?id=3498 UVa12125 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=243&page=show_problem&problem=3277
https://codeforces.com/problemset/problem/1360/G 1900 model pe grilă
https://codeforces.com/problemset/problem/498/C 2100 problemă de modelare, recomandat
https://codeforces.com/problemset/problem/546/E 2100
https://codeforces.com/problemset/problem/653/D 2200 transformare
https://codeforces.com/problemset/problem/1913/E 2400 todo
https://atcoder.jp/contests/arc085/tasks/arc085_c transformare todo
http://poj.org/problem?id=1149 transformare

Descompunerea nodului în nod de intrare și nod de ieșire (v și v+n), transformă constrângerile pe noduri în constrângeri pe muchii

Capacitate pe noduri
Descompuneți nodul în două (nod de intrare x și nod de ieșire y), nodurile de intrare se conectează la x, y se conectează la nodurile de ieșire, x se conectează la y cu capacitate egală cu capacitatea nodului

Graf neorientat
Privit ca două muchii orientate, ambele cu capacitate cap (implementarea specifică este în comentariile addEdge din codul de mai jos)

Flux Maxim cu Surse și Destinații Multiple
Creați Super-Sursa S și Super-Destinația T, S se conectează la toate sursele, toate destinațiile se conectează la T, fiecare muchie are capacitate inf sau limitarea de capacitate corespunzătoare
https://www.acwing.com/problem/content/2236/

Poate trece prin această muchie doar o dată ⇔ capacitate 1
http://poj.org/problem?id=2455 https://www.acwing.com/problem/content/2279/

Flux Fezabil cu Limite Superioare și Inferioare·Rezumat
https://oi-wiki.org/graph/flow/bound/
https://www.acwing.com/solution/content/17067/
https://zhuanlan.zhihu.com/p/324507636
todo listă probleme https://www.luogu.com.cn/training/8462

Flux Fezabil cu Limite Superioare și Inferioare fără Sursă-Destinație (Flux Circular)
Presupunând că există o soluție f care conservă fluxul, prin scăderea lui low din fluxul fiecărei muchii, se obține un flux al unui nou graf, dar acesta nu satisface neapărat conservarea fluxului
Pentru fiecare nod v, notăm d(v) = ∑lowIn(v) - ∑lowOut(v)
- Dacă d(v) > 0, înseamnă că intrarea a scăzut mai mult, deci trebuie să creștem intrarea lui v cu d(v), ceea ce se realizează prin crearea Super-Sursei S și adăugarea muchiei S->v cu capacitate d(v)
- Dacă d(v) < 0, înseamnă că ieșirea a scăzut mai mult, deci trebuie să creștem ieșirea lui v cu d(v), ceea ce se realizează prin crearea Super-Destinației T și adăugarea muchiei v->T cu capacitate -d(v)
Rulați flux maxim de la S la T, dacă este flux complet (adică fluxul maxim este egal cu suma capacităților care pleacă din S), atunci noul graf poate conserva fluxul, demonstrând că graful original are un flux fezabil f, unde fluxul fiecărei muchii este low plus fluxul muchiei corespunzătoare din noul graf; dacă nu este flux complet, nu există soluție
Problemă șablon https://loj.ac/p/115 https://www.acwing.com/problem/content/2190/

Flux Fezabil cu Limite Superioare și Inferioare cu Sursă-Destinație
Conectați o muchie de la destinație la sursă cu capacitate inf, transformându-se astfel în flux fezabil cu limite superioare și inferioare fără sursă-destinație

Flux Maxim cu Limite Superioare și Inferioare cu Sursă-Destinație
1. Rulați o iterație de flux fezabil cu limite superioare și inferioare cu sursă-destinație, dacă există soluție, notați fluxul de la sursă la destinație ca f1 (obținut prin fluxul muchiei inverse de la destinație la sursă)
2. Ștergeți muchia de la destinație la sursă (sau setați capacitatea acesteia la 0, în implementarea specifică puteți adăuga ultima muchie destinație->sursă sau folosiți un pointer pentru a înregistra muchia și muchia sa inversă)
3. Continuați augmentarea pe rețeaua reziduală, notați fluxul maxim suplimentar ca f2, atunci răspuns este f1+f2
Problemă șablon https://loj.ac/p/116 https://www.luogu.com.cn/problem/P5192

Flux Minim cu Limite Superioare și Inferioare cu Sursă-Destinație
Modificați pasul 3 de mai sus pentru a returna flux, adică scădeți fluxul maxim de la destinație la sursă pe rețeaua reziduală
Problemă șablon https://loj.ac/p/117 https://www.luogu.com.cn/problem/P4843

Graf Stratificat
Notă: puteți adăuga muchii / crește capacitățile pe graful original, apoi continuați să căutați drumuri de augmentare
【Flux în Rețea 24 de probleme】Transfer Interstelar https://loj.ac/p/6015 https://www.luogu.com.cn/problem/P2754

Muchii Critice
Muchia critică v-w trebuie să satisfacă, după rularea fluxului maxim:
1. Fluxul acestei muchii este egal cu capacitatea sa
2. Pe rețeaua reziduală, se poate ajunge de la sursă la v, și de la w se poate ajunge la destinație (adică de la destinație urmând muchiile inverse se poate ajunge la w)
http://poj.org/problem?id=3204 https://www.acwing.com/problem/content/2238/
Implementarea specifică este în secțiunea EXTRA din codul de mai jos
*/

/* Tăietură Minimă·Modelare·Transformare ################################################################################

https://en.wikipedia.org/wiki/Max-flow_min-cut_theorem
Rezumat modele de Tăietură Minimă https://blog.csdn.net/qq_35649707/article/details/77482691
Următoarele subiecte se referă la Hu Botao "Aplicarea Modelelor de Tăietură Minimă în Competițiile de Informatică" (PDF vezi https://github.com/EndlessCheng/cp-pdf)

Cum să afișați Tăietura Minimă (doar este nevoie de o soluție)
1. Calculați fluxul maxim
2. Plecând de la sursă, faceți DFS pe rețeaua reziduală, marcați toate punctele care pot fi atinse
3. Parcurgeți setul original de muchii edges, dacă un capăt are marcaj și celălalt nu, atunci această muchie face parte din tăietura minimă

Tehnică 1: folosiți muchii cu capacitate inf pentru a preveni tăierea
Tehnică 2: adăugați un număr mare la greutatea muchiilor pentru a restricționa numărul de ștergeri
https://codeforces.com/problemset/problem/700/C 2600 recomandat

Modelare·Transformare
https://atcoder.jp/contests/arc074/tasks/arc074_d problemă standard pe grilă
https://www.luogu.com.cn/problem/P1345
https://atcoder.jp/contests/abc326/tasks/abc326_g
https://www.acwing.com/problem/content/2282/
Greutate Medie Minimă pe Muchii https://www.acwing.com/problem/content/2281/
Conectivitate pe Noduri SEERC04 F https://codeforces.com/gym/101461 http://poj.org/problem?id=1966 UVa1660 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=825&page=show_problem&problem=4535
   https://en.wikipedia.org/wiki/Connectivity_(graph_theory)
   https://en.wikipedia.org/wiki/Menger%27s_theorem
LCP38/21primăvară·competiție pe echipe F https://leetcode.cn/problems/7rLGCR/
todo https://atcoder.jp/contests/arc085/tasks/arc085_c

todo Muchii obligatorii ale tăieturii minime?

Graf Închis cu Greutate Maximă Maximum Weight Closure of a Graph
https://en.wikipedia.org/wiki/Closure_problem
Sursa se conectează la toate nodurile cu greutate pozitivă, capacitate egală cu greutatea nodului
Toate nodurile cu greutate negativă se conectează la destinație, capacitate egală cu opusul greutății nodului
Muchiile grafului original au capacitate inf (pentru a garanta că nu vor fi în tăietura minimă)
În final, suma greutăților pozitive minus tăietura minimă de la sursă la destinație este răspunsul
Pentru a explica cu problema "Profit Maxim" (subgraf cu suma greutăților muchiilor minus suma greutăților nodurilor maximă), tăierea muchiei de la sursă la nod cu greutate pozitivă înseamnă renunțarea la profitul utilizatorului corespunzător; tăierea muchiei de la nod cu greutate negativă la destinație înseamnă construirea stației de bază corespunzătoare
NOI06 Profit Maxim https://www.luogu.com.cn/problem/P4174
- https://codeforces.com/problemset/problem/1082/G 2400
【Flux în Rețea 24 de probleme】Plan de Zbor Spațial https://loj.ac/p/6001 https://www.luogu.com.cn/problem/P2762

Subgraf cu Densitate Maximă Maximum Density Subgraph
https://en.wikipedia.org/wiki/Dense_subgraph
Referință https://www.luogu.com.cn/problem/solution/UVA1389
Căutare binară pe limite: densitatea minimă este 1/n, densitatea maximă este m
Precizia căutării binare: oricare două subgrafuri cu densități diferite au diferența de densitate >= 1/n^2
todo NEERC06 H https://codeforces.com/gym/100287 https://codeforces.com/gym/100532 http://poj.org/problem?id=3155 UVa1389 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=446&page=show_problem&problem=4135

Mulțime de Acoperire cu Greutate Minimă pe Noduri în Graf Bipartit Minimum Weight Vertex Covering Set (MinWVCS) in a Bipartite Graph
Mulțime Independentă cu Greutate Maximă pe Noduri în Graf Bipartit Maximum Weight Vertex Independent Set (MaxWVIS) in a Bipartite Graph
Creați o sursă s, conectați-o la fiecare nod din partea X; creați o destinație t, conectați fiecare nod din partea Y la destinația t, privind muchiile grafului bipartit ca orientate,
atunci orice drum de la s la t are neapărat forma s->v->w->t (v∈X, w∈Y).
Proprietatea tăieturii este că nu există un drum de la s la t. Deci din cele trei muchii de pe drum s-v, v-w, w-t cel puțin una trebuie să fie în tăietură.
Dacă setăm artificial ca v-w să nu poată fi în tăietura minimă, adică îi setăm capacitatea la infinit pozitiv,
condiția se simplifică la faptul că cel puțin una dintre s-v, w-t trebuie să fie în tăietura minimă, ceea ce corespunde exact cu condiția mulțimii de acoperire (cel puțin unul din cele două capete ale muchiei este în mulțimea de acoperire),
iar obiectivul este să minimizăm suma greutăților nodurilor, ceea ce este exact obiectivul de optimizare al tăieturii minime.
Pentru mulțimea independentă cu greutate maximă pe noduri, aceasta este echivalentă cu suma greutăților nodurilor minus mulțimea de acoperire cu greutate minimă pe noduri.
【Flux în Rețea 24 de probleme】Coexistența Cavalerilor https://loj.ac/p/6226 https://www.luogu.com.cn/problem/P3355
todo https://codeforces.com/contest/808/problem/F
NEERC03 D https://codeforces.com/gym/100725 https://codeforces.com/gym/101651 http://poj.org/problem?id=2125
Colorare alb-negru transformată în graf bipartit https://www.acwing.com/problem/content/2328/
todo https://atcoder.jp/contests/abc285/tasks/abc285_g

Muchii Fezabile și Muchii Obligatorii ale Tăieturii Minime (Reuniunea și Intersecția tuturor mulțimilor de tăietură minimă)
Rulați flux maxim, apoi calculați SCC pentru întreaga rețea reziduală, obținând:
- Muchii fezabile: cele două capete nu sunt în același SCC, adică nu există alt drum de la v la w
- Muchii obligatorii: un capăt este în SCC-ul lui S, celălalt capăt este în SCC-ul lui T
AHOI09 https://www.luogu.com.cn/problem/P4126
*/

/* Flux cu Cost Minim·Modelare·Transformare ################################################################################

https://en.wikipedia.org/wiki/Minimum-cost_flow_problem MCFP
https://en.wikipedia.org/wiki/Assignment_problem
https://en.wikipedia.org/wiki/Network_simplex_algorithm

NOTĂ: Pentru cazurile de modificare a capacității, deoarece EK este un algoritm greedy bazat pe cel mai scurt drum, nu poate continua direct pe rețeaua reziduală ca fluxul maxim, trebuie să reconstruiți graful și să rulați din nou EK
todo https://codeforces.com/problemset/problem/362/E

Modelare·Transformare
De la sursă la fiecare punct din mulțimea A conectați muchii, capacitate 1, cost 0
De la fiecare punct din mulțimea B la destinație conectați muchii, capacitate 1, cost 0
Mulțimile A și B se conectează perechi, capacitate inf (sau specificat de problemă), cost F(Ai,Bj) (specificat de problemă)
Rezultatul rulării MCMF este costul minim de a cupla întreaga mulțime A (sau B)
Problemă reprezentativă https://codeforces.com/problemset/problem/237/E 2000 | Cod https://codeforces.com/problemset/submission/237/241222973
https://codeforces.com/problemset/problem/1437/C 1800
LC2172 https://leetcode.cn/problems/maximum-and-sum-of-array/ 2392
【Flux în Rețea 24 de probleme】Problema de Transport https://loj.ac/p/6011 https://www.luogu.com.cn/problem/P4015
【Flux în Rețea 24 de probleme】Trapez de Cifre https://loj.ac/p/6010 https://www.luogu.com.cn/problem/P4013
【Flux în Rețea 24 de probleme】Robot Subacvatic https://loj.ac/p/6224 https://www.luogu.com.cn/problem/P4012
k Numere din Grilă https://www.luogu.com.cn/problem/P2045 http://poj.org/problem?id=3422
    Tehnică cheie: la descompunerea nodului, conectați două muchii de la nodul de intrare la nodul de ieșire, prima muchie cu capacitate 1, cost greutatea nodului, a doua muchie cu capacitate k-1, cost 0
    Aceasta înseamnă că la prima trecere prin acest nod, numărul poate fi luat, iar la trecerile ulterioare nu mai este calculat
【Flux în Rețea 24 de probleme】Planul de Șervețele https://loj.ac/p/6008 https://www.luogu.com.cn/problem/P1251

Cost Maxim
Inversați costul fiecărei muchii, răspunsul este -MCMF

Flux Fezabil cu Cost Minim cu Limite Superioare și Inferioare fără Sursă-Destinație
Construirea grafului este la fel ca "Flux Fezabil cu Limite Superioare și Inferioare fără Sursă-Destinație" de mai sus
NOI08 Recrutarea Voluntarilor https://www.luogu.com.cn/problem/P3980 (se poate face și cu programare liniară)
- Deoarece nu există limită superioară, la construirea grafului nu este necesar să scădeți limita inferioară
- Privind cerința de persoane pe zi ca limită inferioară a fluxului muchiei (conectați de la ziua i la ziua i+1)
- Deoarece trebuie să satisfaceți conservarea fluxului, pentru fiecare persoană i, trebuie să conectați de la data de încheiere la data de început, capacitate inf, cost ci. Aceasta echivalează cu fiecare persoană având o unitate de flux care trece printr-un ciclu în rețeaua de flux
- Implementare cod https://www.luogu.com.cn/record/56398769
AHOI14/JSOI14 Poveste Secundară https://www.luogu.com.cn/problem/P4043
- "Vizionarea tuturor poveștilor" poate fi transformată în fiecare muchie având limita inferioară de flux 1, capacitate inf, cost timpul petrecut pentru poveste
- "Începerea unui joc nou" poate fi transformată în fiecare nod conectat la nodul 1, capacitate inf, cost 0
- Implementare cod https://www.luogu.com.cn/record/56402617

Problema de Circulație circulation problem
Problema de Circulație cu Cost Minim minimum-cost-circulation problem
https://en.wikipedia.org/wiki/Circulation_problem
Problema de circulație și variantele sale sunt o generalizare a problemelor de flux în rețea,
cu constrângerea adăugată a unei limite inferioare pe fluxurile muchiilor,
și cu conservarea fluxului fiind cerută și pentru sursă și destinație (adică nu există noduri speciale).
"Introducere în Algoritmi" problema de gândire 29-5
todo https://codeforces.com/contest/1455/problem/E
 https://codeforces.com/blog/entry/85186?#comment-728533
*/

/* Tehnici de Modelare pentru Flux în Rețea/Tehnici de Transformare ################################################################################
todo integrare în alte blocuri
todo revizuire provocări

Modelare Standard (Problema de Asignare):
	http://poj.org/problem?id=2175
	http://poj.org/problem?id=3686
Reducerea Capacității Muchiilor:
	Dacă flow<=cap' atunci fluxul maxim nu se schimbă; dacă flow>cap' trebuie să returnați fluxul în exces todo
    Tăietură Minimă + Returnare Flux https://www.luogu.com.cn/problem/P3308
Flux Arbitrar:
	todo
Capacitate Negativă:
	todo
Cost Negativ:
	todo provocări:228
Calcularea Tăieturii Minime divizată în două mulțimi:
	Dual Core CPU http://poj.org/problem?id=3469
Drum Minim Dus-Întors fără Muchii Repetate:
	http://poj.org/problem?id=2135
	Transformare în flux cu cost minim cu flux 2
Transformare Nod-Muchie
   Descompuneți nodul în nod de intrare și nod de ieșire (v și v+n), astfel proprietățile nodului devin proprietăți ale muchiei, facilitând aplicarea fluxului maxim, tăieturii minime etc.
   Adăugați un nod la mijlocul muchiei, astfel proprietățile muchiei sunt reflectate în nodul din mijloc
Flux cu Cost și Limite Superioare și Inferioare
	Pentru fiecare muchie adăugați o muchie nouă e'
	e.cap-=minCap
	e'.cap=minCap
	e'.cost=e.cost-M // o constantă suficient de mare
	După rularea MCMF adăugați M*∑minCap

Drumuri Disjuncte Disjoint paths
Drumuri Disjuncte pe Muchii Edge-disjoint paths: Se dovedește că numărul maxim de drumuri disjuncte pe muchii este egal cu fluxul maxim al grafului, presupunând că capacitatea fiecărei muchii este unu.
Drumuri Disjuncte pe Noduri Node-disjoint paths: Metoda descompunerii nodurilor

Problema Acoperirii cu Drumuri Path cover + Afișare
todo https://zhuanlan.zhihu.com/p/125759333
todo Competitive Programmer's Handbook Ch.20
todo Programare Liniară și Flux în Rețea 24 de probleme - Problema Acoperirii Minime cu Drumuri https://byvoid.com/zhs/blog/lpf24-3/

Dat un DAG, găsiți dimensiunea lanțului antimonoton maxim, o construcție a lanțului antimonoton maxim și reuniunea tuturor lanțurilor antimonotone maxime
https://yhx-12243.github.io/OI-transit/records/lydsy1143%3Blg4298.html
*/

// Flux Maxim Dinic's algorithm O(n^2 * m)  pe Graf Bipartit O(m√n)
// https://en.wikipedia.org/wiki/Dinic%27s_algorithm
// https://oi-wiki.org/graph/flow/max-flow/#dinic
// https://cp-algorithms.com/graph/dinic.html
// [Tutorial] My way of understanding Dinitz's ("Dinic's") algorithm https://codeforces.com/blog/entry/104960
// https://www.bilibili.com/video/BV1j64y1R7yK/
// Demonstrația complexității temporale https://www.zhihu.com/question/34374412
// - O augmentare saturează cel puțin o muchie (cap = 0), deci există cel mult O(m) drumuri de augmentare, fiecare drum de augmentare are lungimea O(n), deci timpul pentru augmentare multi-drum este O(nm)
// - Deoarece fiecare BFS crește d[end], crește cel mult O(n) ori, complexitatea temporală totală este O(n) * O(nm) = O(n^2 * m)
// Despre complexitatea temporală pe graf bipartit, vezi https://www.cnblogs.com/Itst/p/12556871.html
//
// Problemă șablon https://www.luogu.com.cn/problem/P3376
//       https://www.luogu.com.cn/problem/P2740
// Plasare Domino/Dale + Afișare Soluție Specifică https://atcoder.jp/contests/practice2/tasks/practice2_d
func (*graph) maxFlowDinic(n, st, end int, edges [][]int, a, b []int) int {
	type neighbor struct{ to, rid, cap, eid int } // rid este indexul muchiei inverse în lista de adiacență
	g := make([][]neighbor, n)
	addEdge := func(from, to, cap, eid int) {
		g[from] = append(g[from], neighbor{to, len(g[to]), cap, eid})
		g[to] = append(g[to], neighbor{from, len(g[from]) - 1, 0, -1}) // pe graf neorientat 0 devine cap
	}
	for i, e := range edges {
		v, w, edgeCap := e[0], e[1], e[2]
		addEdge(v, w, edgeCap, i)
	}

	{
		// Construirea grafului pentru Cuplaj Maxim în Graf Bipartit (ignorați codul de mai sus)
		st := len(a) + len(b)
		end := st + 1
		type neighbor struct{ to, rid, cap int }
		g := make([][]neighbor, end+1)
		addEdge := func(from, to, cap int) {
			g[from] = append(g[from], neighbor{to, len(g[to]), cap})
			g[to] = append(g[to], neighbor{from, len(g[from]) - 1, 0})
		}

		// Super-Sursa se conectează la partea stângă, partea dreaptă se conectează la Super-Destinație, toate muchiile au capacitate 1, fluxul maxim este cuplajul maxim
		for i, v := range a {
			for j, w := range b {
				// Legat de problemă, dacă această constrângere este satisfăcută, se poate cupla a[i] și b[j]
				if v+w < 100 {
					addEdge(i, j+len(a), math.MaxInt) // muchiile dintre cele două părți nu pot fi tăiate
				}
			}
			// cap=1 înseamnă că fiecare a[i] poate fi selectat o singură dată (cuplat o dată)
			// Dacă problema permite unu-la-mulți, de exemplu unu-la-doi, schimbați 1 în 2
			addEdge(st, i, 1)
		}
		for j := range b {
			// cap=1 înseamnă că b[j] poate fi ocupat exclusiv de un singur a[i] (cuplat)
			// Dacă problema permite mulți-la-unu, de exemplu doi-la-unu, schimbați 1 în 2
			addEdge(j+len(a), end, 1)
		}

		// După calcularea fluxului maxim, dacă doriți să afișați soluția specifică, puteți parcurge muchiile de la partea stângă -> partea dreaptă, muchiile cu cap == 0 sunt muchiile din cuplajul maxim
	}

	d := make([]int, len(g))
	bfs := func() bool {
		clear(d) // d[i] = 0 înseamnă că nu a fost vizitat
		d[st] = 1
		q := []int{st}
		for len(q) > 0 {
			v := q[0]
			q = q[1:]
			for _, e := range g[v] {
				if w := e.to; e.cap > 0 && d[w] == 0 {
					d[w] = d[v] + 1
					q = append(q, w)
				}
			}
		}
		return d[end] > 0
	}
	// Arc curent, muchiile înainte de acesta nu mai sunt utile, evitând verificarea repetată a muchiilor inutile
	iter := make([]int, len(g))
	// Căutarea drumului de augmentare (augmentare multi-drum)
	var dfs func(int, int) int
	dfs = func(v, totalFlow int) (curFlow int) {
		if v == end {
			return totalFlow
		}
		for ; iter[v] < len(g[v]); iter[v]++ {
			e := &g[v][iter[v]]
			w := e.to
			if e.cap > 0 && d[w] > d[v] {
				f := dfs(w, min(totalFlow-curFlow, e.cap))
				if f == 0 {
					continue
				}
				e.cap -= f
				g[w][e.rid].cap += f
				curFlow += f
				if curFlow == totalFlow {
					break
				}
			}
		}
		return
	}
	maxFlow := 0
	for bfs() {
		clear(iter)
		maxFlow += dfs(st, math.MaxInt)
	}

	// EXTRA: Restaurarea capacității (scriere fără salvarea capacității originale)
	for _, es := range g {
		for i, e := range es {
			if e.eid >= 0 { // muchie directă
				es[i].cap += g[e.to][e.rid].cap
				g[e.to][e.rid].cap = 0
			}
		}
	}

	// EXTRA: Calcularea schemei de alocare a fluxului (adică cap pe muchia inversă)
	// https://loj.ac/p/115 https://www.acwing.com/problem/content/2190/
	ans := make([]int, len(edges))
	for _, es := range g { // v
		for _, e := range es {
			w, i := e.to, e.eid
			if i >= 0 { // muchie directă
				ans[i] = g[w][e.rid].cap
			}
		}
	}

	// EXTRA: Calcularea numărului de muchii critice (muchii care pot crește fluxul maxim după extinderea capacității)
	// Muchia critică v-w trebuie să satisfacă, după rularea fluxului maxim:
	// 1. Fluxul acestei muchii este egal cu capacitatea sa
	// 2. Pe rețeaua reziduală, se poate ajunge de la sursă la v, și de la w se poate ajunge la destinație (adică de la destinație urmând muchiile inverse se poate ajunge la w)
	// http://poj.org/problem?id=3204 https://www.acwing.com/problem/content/2238/
	{
		// Rulați DFS pe rețeaua reziduală, vedeți ce noduri pot fi accesate din sursă și destinație (plecând din destinație trebuie să judecați fluxul muchiei inverse)
		vis1 := make([]bool, len(g))
		var dfs1 func(int)
		dfs1 = func(v int) {
			vis1[v] = true
			for _, e := range g[v] {
				if w := e.to; e.cap > 0 && !vis1[w] {
					dfs1(w)
				}
			}
		}
		dfs1(st)

		vis2 := make([]bool, len(g))
		var dfs2 func(int)
		dfs2 = func(v int) {
			vis2[v] = true
			for _, e := range g[v] {
				if w := e.to; !vis2[w] && g[w][e.rid].cap > 0 {
					dfs2(w)
				}
			}
		}
		dfs2(end)

		ans := 0
		for v, es := range g {
			if !vis1[v] {
				continue
			}
			for _, e := range es {
				// Muchia din graful original, flux 0 (indicând că muchia este saturată), și cele două capete ale muchiei pot fi accesate separat din sursă și destinație
				if e.eid >= 0 && e.cap == 0 && vis2[e.to] {
					ans++
				}
			}
		}
	}

	return maxFlow
}

// ISAP, Improved Shortest Augmenting Path O(n^2 * m)
// https://oi-wiki.org/graph/flow/max-flow/#isap
// https://www.renfei.org/blog/isap.html
// Am testat performanța și este aproximativ la fel ca Dinic
func (*graph) maxFlowISAP(n, st, end int, edges [][]int) int {
	st--
	end--

	type neighbor struct{ to, rid, cap int } // rid este indexul muchiei inverse în lista de adiacență
	g := make([][]neighbor, n)
	addEdge := func(from, to, cap int) {
		g[from] = append(g[from], neighbor{to, len(g[to]), cap})
		g[to] = append(g[to], neighbor{from, len(g[from]) - 1, 0})
	}
	for _, e := range edges {
		v, w, edgeCap := e[0], e[1], e[2]
		addEdge(v, w, edgeCap)
	}

	// Calcularea distanțelor plecând de la destinația end
	d := make([]int, n)
	for i := range d {
		d[i] = -1
	}
	d[end] = 0
	cd := make([]int, n+1) // Notă: există cazul d[i] == n
	q := []int{end}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		cd[d[v]]++
		for _, e := range g[v] {
			if w := e.to; d[w] < 0 {
				d[w] = d[v] + 1
				q = append(q, w)
			}
		}
	}
	if d[st] < 0 {
		return -1
	}

	// Căutarea drumului de augmentare
	const inf int = 1e18
	maxFlow := 0
	iter := make([]int, n)
	type pair struct{ v, i int }
	fa := make([]pair, n)
o:
	for v := st; d[st] < n; {
		if v == end {
			minF := inf
			for v := end; v != st; {
				p := fa[v]
				if c := g[p.v][p.i].cap; c < minF {
					minF = c
				}
				v = p.v
			}
			for v := end; v != st; {
				p := fa[v]
				e := &g[p.v][p.i]
				e.cap -= minF
				g[v][e.rid].cap += minF
				v = p.v
			}
			maxFlow += minF
			v = st
		}
		for i := iter[v]; i < len(g[v]); i++ {
			e := g[v][i]
			if w := e.to; e.cap > 0 && d[w] < d[v] {
				fa[w] = pair{v, i}
				iter[v] = i
				v = w
				continue o
			}
		}
		if cd[d[v]] == 1 {
			break // optimizare gap
		}
		cd[d[v]]--
		minD := n - 1
		for _, e := range g[v] {
			if e.cap > 0 && d[e.to] < minD {
				minD = d[e.to]
			}
		}
		d[v] = minD + 1
		cd[d[v]]++
		iter[v] = 0
		if v != st {
			v = fa[v].v
		}
	}
	return maxFlow
}

// Împingere Preflux cu Cea Mai Mare Etichetă (HLPP, High Level Preflow Push)   O(n^2 * √m)
// Notă: deși în ceea ce privește complexitatea este mult mai avansat decât metoda drumurilor de augmentare, limita superioară a complexității algoritmului de împingere preflux este destul de strânsă, astfel încât uneori diferența nu este foarte mare
// https://en.wikipedia.org/wiki/Push%E2%80%93relabel_maximum_flow_algorithm
// https://en.wikipedia.org/wiki/Push%E2%80%93relabel_maximum_flow_algorithm#Highest_label_selection_rule
// https://oi-wiki.org/graph/flow/max-flow/#hlpp
// https://www.luogu.com.cn/blog/ONE-PIECE/jiu-ji-di-zui-tai-liu-suan-fa-isap-yu-hlpp
// Problemă șablon https://loj.ac/p/127 https://www.luogu.com.cn/problem/P4722
// todo optimizare deque + re-etichetare globală etc https://www.luogu.com.cn/problem/solution/P4722
type hlppHeap struct {
	sort.IntSlice
	d []int
}

func (h hlppHeap) Less(i, j int) bool { return h.d[h.IntSlice[i]] > h.d[h.IntSlice[j]] } // valoarea d a nodurilor în heap nu se va schimba, deci se poate compara direct
func (h *hlppHeap) Push(v any)        { h.IntSlice = append(h.IntSlice, v.(int)) }
func (h *hlppHeap) Pop() any          { a := h.IntSlice; v := a[len(a)-1]; h.IntSlice = a[:len(a)-1]; return v }
func (h *hlppHeap) push(v int)        { heap.Push(h, v) }
func (h *hlppHeap) pop() int          { return heap.Pop(h).(int) }

func (*graph) maxFlowHLPP(n, st, end int, edges [][]int) int {
	st--
	end--

	type neighbor struct{ to, rid, cap int } // rid este indexul muchiei inverse în lista de adiacență
	g := make([][]neighbor, n)
	addEdge := func(from, to, cap int) {
		g[from] = append(g[from], neighbor{to, len(g[to]), cap})
		g[to] = append(g[to], neighbor{from, len(g[from]) - 1, 0})
	}
	for _, e := range edges {
		v, w, edgeCap := e[0], e[1], e[2]
		addEdge(v, w, edgeCap)
	}

	// Calcularea distanțelor plecând de la destinația end
	d := make([]int, n)
	for i := range d {
		d[i] = -1
	}
	d[end] = 0
	cd := make([]int, 2*n)
	_q := []int{end}
	for len(_q) > 0 {
		v := _q[0]
		_q = _q[1:]
		cd[d[v]]++
		for _, e := range g[v] {
			if w := e.to; d[w] < 0 {
				d[w] = d[v] + 1
				_q = append(_q, w)
			}
		}
	}
	if d[st] < 0 {
		return -1
	}
	d[st] = n

	exFlow := make([]int, n)
	q := hlppHeap{d: d}
	inQ := make([]bool, n)
	push := func(v, f int, e *neighbor) {
		w := e.to
		e.cap -= f
		g[w][e.rid].cap += f
		exFlow[v] -= f
		exFlow[w] += f
		if w != st && w != end && !inQ[w] {
			q.push(w)
			inQ[w] = true
		}
	}
	// Trimiteți toate muchiile sursei la flux complet
	for i := range g[st] {
		if e := &g[st][i]; e.cap > 0 {
			push(st, e.cap, e)
		}
	}
	for len(q.IntSlice) > 0 {
		v := q.pop()
		inQ[v] = false
	o:
		for {
			for i := range g[v] {
				if e := &g[v][i]; e.cap > 0 && d[e.to] < d[v] {
					push(v, min(e.cap, exFlow[v]), e)
					if exFlow[v] == 0 {
						break o
					}
				}
			}
			dv := d[v]
			cd[dv]--
			if cd[dv] == 0 { // optimizare gap
				for i, h := range d {
					if i != st && i != end && dv < h && h <= n {
						d[i] = n + 1 // peste n, pentru a returna fluxul la st cât mai repede posibil
					}
				}
			}
			// re-etichetare
			minD := int(1e9)
			for _, e := range g[v] {
				if w := e.to; e.cap > 0 && d[w] < minD {
					minD = d[w]
				}
			}
			d[v] = minD + 1
			cd[d[v]]++
		}
	}
	return exFlow[end]
}

// Tăietură Minimă Globală pentru Graf Neorientat
// Algoritmul Stoer-Wagner O(nm+n^2logn)
// https://en.wikipedia.org/wiki/Stoer%E2%80%93Wagner_algorithm
// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/GlobalMincut.java.html
// todo problemă șablon https://www.luogu.com.cn/problem/P5632 http://poj.org/problem?id=2914
func (*graph) minimumCutStoerWagner(dist [][]int) int {
	panic("todo")
}

// Flux cu Cost Minim MCFP
// Flux Maxim cu Cost Minim MCMF (adică costul la flux complet)
// Înlocuiți BFS din Edmonds-Karp cu SPFA O(fnm) sau Dijkstra O(fmlogn)
// Se cere ca rețeaua inițială să nu aibă cicluri cu greutate negativă
// Comparație de performanță (Luogu P3381, deoarece datele nu sunt puternice SPFA este foarte rapid): SPFA 1.05s(max 365ms)   Dijkstra 1.91s(max 688ms)
// https://en.wikipedia.org/wiki/Edmonds%E2%80%93Karp_algorithm
// https://oi-wiki.org/graph/flow/min-cost/
// https://cp-algorithms.com/graph/min_cost_flow.html
// Muzeul algoritmilor incompleți de Flux cu Cost Minim https://www.luogu.com.cn/blog/Atalod/zui-xiao-fei-yong-liu-di-fou-wan-quan-suan-fa-bo-wu-guan
//
// Problemă șablon https://www.luogu.com.cn/problem/P3381
// https://codeforces.com/problemset/problem/237/E 2000
//
// Modul comun de modelare (codul de mai jos este scris conform acestei modelări)
// La modelare, în general se poate înțelege ca pe o matrice a, fiecare rând și fiecare coloană selectează cel mult K numere, întrebarea fiind suma minimă a numerelor selectate
// Creați un graf bipartit (complet), partea stângă sunt rândurile, partea dreaptă sunt coloanele
// - rând -> coloană, capacitate 1, cost grid[i][j] (dacă același element poate fi selectat repetat, capacitatea este inf; dacă cel mult mx[i][j] pot fi selectate, capacitatea este mx[i][j])
// - Super-Sursă S -> rând, capacitate K, cost 0 (K înseamnă că fiecare rând selectează cel mult K numere)
// - coloană -> Super-Destinație T, capacitate K, cost 0 (K înseamnă că fiecare coloană selectează cel mult K numere)
// Dacă doriți să limitați la cel mult lim elemente în total, puteți adăuga un nod S0 înainte de super-sursă, conectat la super-sursă, capacitate lim, cost 0 (echivalent cu fluxul de ieșire al super-sursei fiind cel mult lim)
//     Dacă este flux complet, înseamnă că au fost selectate exact lim elemente
//
// Graf bipartit complet + unu-la-unu https://projecteuler.net/problem=345
// Graf bipartit complet + unu-la-unu LC3376 https://leetcode.cn/problems/minimum-time-to-break-locks-i/
// Graf bipartit complet + unu-la-mulți LC2850 https://leetcode.cn/problems/minimum-moves-to-spread-stones-over-grid/
// Graf bipartit complet + selectați cel mult k=3 numere LC3257 https://leetcode.cn/problems/maximum-value-sum-by-placing-three-rooks-ii/
// mulți-la-unu LC2172 https://leetcode.cn/problems/maximum-and-sum-of-array/
// Graf bipartit + matrice rară LC3276 https://leetcode.cn/problems/select-cells-in-grid-with-maximum-score/
// https://codeforces.com/problemset/problem/1107/F 2600
// Flux cu Cost Maxim + Afișare Soluție Specifică https://atcoder.jp/contests/practice2/tasks/practice2_e
// - Toate cost-urile sunt inversate, devine flux cu cost minim
// - Notă: posibil ca la o anumită augmentare cel mai scurt drum calculat să fie pozitiv, ducând la faptul că la flux complet nu este cost maxim
// - Deci trebuie să rulați MCMF o dată, înregistrând fluxul tarFlow corespunzător costului maxim în procesul de augmentare; apoi rulați MCMF încă o dată, limitând la cel mult tarFlow elemente selectate în total
// - Răspunsul final este -minCost
// - Cod https://atcoder.jp/contests/practice2/submissions/64239460
func (*graph) minCostFlowSPFA(a [][]int) (int, int) {
	n := len(a)
	m := len(a[0])
	S := n + m
	T := S + 1

	// rid este indexul muchiei inverse în lista de adiacență
	type neighbor struct{ to, rid, cap, cost int } // dacă input-ul este edges, puteți înregistra suplimentar indexul muchiei
	g := make([][]neighbor, T+1)
	addEdge := func(from, to, cap, cost int) {
		g[from] = append(g[from], neighbor{to, len(g[to]), cap, cost})
		g[to] = append(g[to], neighbor{from, len(g[from]) - 1, 0, -cost})
	}
	for i, row := range a {
		for j, v := range row {
			addEdge(i, n+j, 1, v) // dacă căutați maximul, schimbați în -v
		}
		addEdge(S, i, 1, 0) // dacă este unu-la-mulți, schimbați cap
		// În special, dacă toate v-urile din acest rând sunt aceleași, puteți schimba cost-ul S->i în v, cost-ul i->n+j în 0
	}
	for j := range a[0] {
		addEdge(n+j, T, 1, 0) // dacă este mulți-la-unu, schimbați cap
	}
	//addEdge(T+1, S, k, 0) // dacă doriți să limitați la cel mult k elemente (schimbați dimensiunea lui g în T+2)

	dis := make([]int, len(g))
	type vi struct{ v, i int }
	fa := make([]vi, len(g))
	inQ := make([]bool, len(g))
	spfa := func() bool {
		for i := range dis {
			dis[i] = math.MaxInt
		}
		dis[S] = 0
		inQ[S] = true
		q := []int{S}
		for len(q) > 0 {
			v := q[0]
			q = q[1:]
			inQ[v] = false
			for i, e := range g[v] {
				if e.cap == 0 {
					continue
				}
				w := e.to
				newD := dis[v] + e.cost
				if newD < dis[w] {
					dis[w] = newD
					fa[w] = vi{v, i}
					if !inQ[w] {
						inQ[w] = true
						q = append(q, w)
					}
				}
			}
		}
		// După terminarea buclei toate inQ[v] sunt false, nu este nevoie de resetare
		return dis[T] < math.MaxInt
	}

	maxFlow := 0 // opțional
	minCost := 0
	for spfa() {
		// Augmentați cât mai mult pe drumul cel mai scurt st-end
		// În special, dacă la construirea grafului toate muchiile au capacitate 1, atunci minF va fi cu siguranță 1, prima buclă for de mai jos poate fi omisă
		minF := math.MaxInt
		for v := T; v != S; {
			p := fa[v]
			minF = min(minF, g[p.v][p.i].cap)
			v = p.v
		}
		for v := T; v != S; {
			p := fa[v]
			e := &g[p.v][p.i]
			e.cap -= minF
			g[v][e.rid].cap += minF
			v = p.v
		}
		maxFlow += minF
		minCost += dis[T] * minF
	}

	// Afișarea soluției specifice
	for _, to := range g[:n] {
		for _, e := range to[:m] {
			if e.cap == 0 { // sau mai mic decât valoarea sa inițială
				// a fost selectat a[i][j]
			}
		}
	}

	return maxFlow, minCost
}

// Bazat pe metoda primal-dual (primal-dual method)
// https://blog.xehoth.cc/DurationPlan-Primal-Dual/
func (*graph) minCostFlowDijkstra(n, st, end, flowLimit int, edges [][]int) int {
	st--
	end--

	type neighbor struct{ to, rid, cap, cost int }
	g := make([][]neighbor, n)
	addEdge := func(from, to, cap, cost int) {
		g[from] = append(g[from], neighbor{to, len(g[to]), cap, cost})
		g[to] = append(g[to], neighbor{from, len(g[from]) - 1, 0, -cost})
	}
	for _, e := range edges {
		v, w, edgeCap, edgeCost := e[0], e[1], e[2], e[3]
		addEdge(v, w, edgeCap, edgeCost)
	}

	h := make([]int, len(g)) // potențialul nodurilor
	dist := make([]int, len(g))
	type pair struct{ v, i int }
	fa := make([]pair, len(g))
	dijkstra := func() bool {
		const _inf int = 1e18
		for i := range dist {
			dist[i] = _inf
		}
		dist[st] = 0
		q := dijkstraHeap{{st, 0}}
		for len(q) > 0 {
			p := q.pop()
			v := p.v
			if p.dis > dist[v] {
				continue
			}
			for i, e := range g[v] {
				if e.cap == 0 {
					continue
				}
				w := e.to
				if newD := dist[v] + e.cost + h[v] - h[w]; newD < dist[w] {
					dist[w] = newD
					fa[w] = pair{v, i}
					q.push(dijkstraPair{w, newD})
				}
			}
		}
		return dist[end] < _inf
	}
	minCost := 0
	for flowLimit > 0 && dijkstra() {
		for i, d := range dist {
			h[i] += d
		}
		minF := flowLimit // inf
		for v := end; v != st; {
			p := fa[v]
			if c := g[p.v][p.i].cap; c < minF {
				minF = c
			}
			v = p.v
		}
		for v := end; v != st; {
			p := fa[v]
			e := &g[p.v][p.i]
			e.cap -= minF
			g[v][e.rid].cap += minF
			v = p.v
		}
		flowLimit -= minF        // maxFlow += minF
		minCost += h[end] * minF // notă aici este h nu dist
	}
	if flowLimit > 0 {
		return -1
	}
	return minCost
}

// todo Algoritm de Flux cu Cost Minim cu Complexitate Polinomială Slabă bazat pe Capacity Scaling https://ouuan.github.io/post/%E5%9F%BA%E4%BA%8E-capacity-scaling-%E7%9A%84%E5%BC%B1%E5%A4%9A%E9%A1%B9%E5%BC%8F%E5%A4%8D%E6%9D%82%E5%BA%A6%E6%9C%80%E5%B0%8F%E8%B4%B9%E7%94%A8%E6%B5%81%E7%AE%97%E6%B3%95/

// Flux cu Cost ZKW
// https://artofproblemsolving.com/community/c1368h1020435
