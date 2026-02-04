package copypasta

import (
	"cmp"
	"fmt"
	"io"
	"math"
	"math/big"
	"math/rand"
	"slices"
	"sort"
)

/*
https://oi-wiki.org/geometry/2d/
https://oi-wiki.org/geometry/3d/
Recomandat https://vlecomte.github.io/cp-geo.pdf
https://www.cnblogs.com/Xing-Ling/p/12102489.html
jiangly https://ac.nowcoder.com/acm/contest/view-submission?submissionId=62808640
kuangbin https://kuangbin.github.io/2019/04/28/20190428/

Deoarece numerele cu virgulă mobilă sunt afișate implicit cu %g, modul corect este Fprintf(out, "%.15f", ans), acest lucru facilitează și testarea

NOTE: always add `eps` when do printf rounding
Sprintf("%.1f", 0.25) == "0.2"
Sprintf("%.1f", 0.25+eps) == "0.3"

Pentru compararea numerelor cu virgulă mobilă mici, se folosește eroarea absolută
a < b    a+eps < b
a <= b   a-eps < b
a == b   math.Abs(a-b) < eps

Pentru compararea numerelor cu virgulă mobilă mari, se folosește eroarea relativă (deoarece chiar dacă a și b sunt apropiate, eroarea lui a-b poate fi mai mare decât eps, vezi CF1059D)
a < b    a*(1+eps) < b
a <= b   a*(1-eps) < b
a == b   a*(1-eps) < b && b < a*(1+eps)

Prima lecție de geometrie computațională: Cum să evitați problemele de precizie? Cum să setați o precizie rezonabilă?
Evitarea adunării/scăderii numerelor cu virgulă mobilă de ordine de mărime diferite poate reduce eroarea
Vezi diferența între aceste două cod-uri
https://codeforces.com/problemset/submission/621/116068024
https://codeforces.com/problemset/submission/621/116068186
Ajustarea preciziei https://codeforces.com/contest/1826/problem/F

dot (dot product, produs scalar, produs punct, produs intern)
https://en.wikipedia.org/wiki/Dot_product
https://en.wikipedia.org/wiki/Inner_product_space
Manualele școlare introduc produsul scalar prin lucrul mecanic (când un corp este deplasat cu s sub acțiunea forței F, lucrul efectuat de F este |F||s|cosθ)
Pe baza acesteia, manualul definește dot(a,b) = a·b = |a||b|cosθ, apoi demonstrează că este egal cu x1x2+y1y2
a·b > 0: unghiul este [0°,90°)
a·b = 0: unghiul este 90°
a·b < 0: unghiul este (90°,180°]
Poate fi folosit pentru a determina dacă doi vectori sunt în aceeași direcție, perpendiculari sau în direcții opuse

det (determinant, determinant, aria orientată a paralelogramului, valoarea componentei z a produsului vectorial bidimensional)
https://en.wikipedia.org/wiki/Determinant#Geometric_meaning
Valoarea componentei z a a×b = |a||b|sinθ = x1y2-y1x2, unde θ este unghiul de la a la b
Considerați valoarea lui det(a,b) = x1y2-y1x2:
> 0: b este în stânga lui a
< 0: b este în dreapta lui a
= 0: a și b sunt paraleli sau suprapuși (coliniari)
Despre aria orientată https://cp-algorithms.com/geometry/oriented-triangle-area.html
https://codeforces.com/gym/105139/problem/B

1° = (π/180)rad
1rad = (180/π)°
De obicei, radianul este 2*math.Pi*(cât din 360° reprezintă unghiul, notat a) = math.Pi/180*a

Intervalele unor funcții trigonometrice inverse
Arcsinus -1 ~ 1 => -π/2 ~ π/2
Asin(-1) = -π/2
Asin( 0) = 0
Asin( 1) = π/2
Arccosinus 1 ~ -1 => 0 ~ π
Acos( 1) = 0
Acos( 0) = π/2
Acos(-1) = π
Arctangentă cadrane trei patru unu doi => (-π, π]
( x, y) = Atan2(y,x)
(-1,-1) = -3π/4
( 0,-1) = -π/2
( 1,-1) = -π/4
( 1, 0) = 0
( 1, 1) = π/4
( 0, 1) = π/2
(-1, 1) = 3π/4
(-1, 0) = π
( 0, 0) = 0   se recomandă tratare specială

todo Ordonare parțială bidimensională https://ac.nowcoder.com/acm/contest/4853/F
- Soluție https://ac.nowcoder.com/discuss/394080

Teorema Pick
https://en.wikipedia.org/wiki/Pick%27s_theorem
https://oi-wiki.org/geometry/pick/
https://cp-algorithms.com/geometry/picks-theorem.html
https://cp-algorithms.com/geometry/lattice-points.html
A=i+b/2-1, A este aria poligonului, i este numărul de puncte de grilă interioare, b este numărul de puncte de grilă de pe margine
Folosind această teoremă se poate demonstra: nu există triunghi echilateral, hexagon regulat etc. cu toate coordonatele întregi
https://codeforces.com/problemset/problem/1548/D1
https://codeforces.com/problemset/problem/1548/D2

Distanța Manhattan
TIPS: Rotirea coordonatelor
【Diagrama】https://leetcode.cn/problems/minimize-manhattan-distances/solution/tu-jie-man-ha-dun-ju-chi-heng-deng-shi-b-op84/
Rotație în sensul acelor de ceasornic cu 45° (x,y) -> (x+y,y-x) notat (x',y')
Transformarea distanței Manhattan în distanța Chebyshev (distanța pe tablă de șah) |x1-x2|+|y1-y2| = max(|x1'-x2'|,|y1'-y2'|)
Problemă model https://atcoder.jp/contests/abc178/tasks/abc178_e
LC3102 https://leetcode.cn/problems/minimize-manhattan-distances/ 2216
https://codeforces.com/problemset/problem/1689/D 1900
https://codeforces.com/problemset/problem/1979/E 2400
https://codeforces.com/problemset/problem/314/D 2500
https://www.luogu.com.cn/problem/P5098
todo LC1956 https://leetcode.cn/problems/minimum-time-for-k-virus-variants-to-spread/
Distanța Manhattan maximă de la punct la un set de puncte https://codeforces.com/problemset/problem/491/B
Mai multe dimensiuni https://codeforces.com/problemset/problem/1093/G
- http://poj.org/problem?id=2926
LC1131 Tridimensional https://leetcode.cn/problems/maximum-of-absolute-value-expression/
Invers: Transformarea distanței Chebyshev în distanța Manhattan https://www.luogu.com.cn/problem/P3964
- Rotație în sens invers acelor de ceasornic cu 45° (x,y) -> ((x-y)/2, (x+y)/2)
- Expresie echivalentă pentru distanța Chebyshev: distanța de la un punct la punctele adiacente în cele opt direcții este 1
https://atcoder.jp/contests/abc351/tasks/abc351_e

TIPS: O altă metodă este să discutați patru cazuri, și anume
|a-b|+|c-d|
= max(a-b, b-a) + max(c-d, d-c)
= max((a-b)+(c-d), (b-a)+(c-d), (a-b)+(d-c), (b-a)+(d-c))
https://leetcode.com/problems/reverse-subarray-to-maximize-array-value/discuss/489882/O(n)-Solution-with-explanation
Demonstrație pur matematică https://leetcode.cn/problems/reverse-subarray-to-maximize-array-value/solution/bu-hui-hua-jian-qing-kan-zhe-pythonjavac-c2s6/
LC1330 https://leetcode.cn/problems/reverse-subarray-to-maximize-array-value/
- todo Problema de mai sus pentru minim https://atcoder.jp/contests/arc119/tasks/arc119_e
- https://codeforces.com/problemset/problem/1898/D
LC1131 Tridimensional https://leetcode.cn/problems/maximum-of-absolute-value-expression/

Cea mai apropiată pereche de puncte Manhattan
LC2613 https://leetcode.cn/problems/beautiful-pairs/

Altele
https://codeforces.com/problemset/problem/2119/B 1200

Numărul de trapeze
https://leetcode.cn/problems/count-number-of-trapezoids-ii/
Abordare similară https://codeforces.com/problemset/problem/1163/C2

https://oeis.org/A053411 Circle numbers
a(n)= number of points (i,j), i,j integers, contained in a circle of diameter n, centered at the origin

https://oeis.org/A136485 Number of unit square lattice cells enclosed by origin centered circle of diameter n

De ce pisica de pe mal nu poate prinde șoarecele din apă dacă raportul de viteză este mai mic de 4.6033? https://zhuanlan.zhihu.com/p/113905393

De ce algoritmul comun O(n) pentru găsirea celui mai mare triunghi înscris într-un poligon convex este greșit? https://www.zhihu.com/question/60726749

*/

// isqrt returnează floor(sqrt(x))
// Deoarece float64 nu poate reprezenta【exact】int-uri prea mari (peste 2^53-1), este necesară ajustarea
// Notă:【exact】înseamnă că float64 din cod trebuie să corespundă unui int unic pentru a garanta corectitudinea rezultatului https://www.zhihu.com/question/29010688
//
// Exemplu (eroare de rotunjire în sus)
// x                  floor(sqrt(x)) Atenție, acesta este rezultatul greșit, trebuie ajustat cu if, vezi codul de mai jos
// 999999999999999999 1000000000
// 999996000003999999 999998000
// 880200476099999999 938190000
//
// Notă: https://www.binaryconvert.com/convert_double.html
// 0b1(Mantissa) * 2 ** (0b(Exponent) - 1075)
//
// Poate fi testat cu următoarele probleme:
// https://atcoder.jp/contests/abc191/tasks/abc191_d 
// https://atcoder.jp/contests/abc243/tasks/abc243_g
// https://codeforces.com/problemset/problem/1612/C 1300
// https://codeforces.com/problemset/problem/1862/D 1300
// https://codeforces.com/problemset/problem/1036/F 2400
func isqrt(x int) int {
	rt := int(math.Sqrt(float64(x))) // Ar putea fi calculat puțin mai mare
	if rt*rt > x {
		rt--
	}
	return rt
}

// ceilSqrt returnează ceil(sqrt(x))
// https://codeforces.com/problemset/problem/1612/C 1300
func ceilSqrt(x int) int {
	rt := int(math.Sqrt(float64(x)))
	if rt*rt < x {
		rt++
	}
	return rt
}

// isSQ returnează dacă x este pătrat perfect
func isSQ(x int) bool {
	rt := isqrt(x)
	return rt*rt == x
}

// Returnează floor(pow(x, 1/n))
// x>=0, n>1
func floorRootN(x, n int) int {
	if x == 0 {
		return 0
	}
	if n > 62 {
		return 1
	}
	res := int(math.Pow(float64(x), 1/float64(n)))
	// Corectarea erorii
	if pow(res, n) > x {
		res--
	} else if pow(res+1, n) <= x {
		res++
	}
	return res
}

// Când (i-1)/i == (i-2)/(i-1) ?
// Cel mai mic întreg pozitiv i este un număr puțin mai mic decât 1e8, puțin mai mare decât floor(2^(53/2)) = 94906265
// 94911151
// 94917164
// 94920884
// 94923833
// 94926354
// 94928593
// 94930626
// 94932503
// 94934254
// 94935901
// De ce? Dacă diferența dintre două numere este mai mică de 2^-52, ar putea fi rotunjite la același număr cu virgulă mobilă
// LC2280 https://leetcode.cn/problems/minimum-lines-to-represent-a-line-chart/
//
// Notă: i=134229312 și i=134229313 aceste două numere consecutive satisfac ambele, fiind cele mai mici numere consecutive care satisfac
//
// Notă: Cele mai mari câteva numere negative, puțin mai mici decât -2^(52/2) = -67108864
// -67114657
// -67118898
// -67121818
// -67124192
// -67126245
func roundErrorExample() {
	cnt := 0
	for i := 10; cnt < 10; i++ {
		if float64(i-1)/float64(i) == float64(i)/float64(i+1) {
			fmt.Println(i)
			cnt++
		}
	}
}

// GCD pentru numere cu virgulă mobilă
// https://codeforces.com/problemset/problem/1/C 2100
func gcdf(a, b float64) float64 {
	// Notă: analizați valoarea eps conform restricțiilor problemei
	// De exemplu CF1C, deoarece este garantat că poligonul regulat are maximum 100 laturi, rezultatul lui gcdf nu va fi mai mic decât 2*math.Pi/100, eps poate fi 1e-2
	for a > eps { // Dacă există numere negative, schimbați în math.Abs(a) > eps
		a, b = math.Mod(b, a), a
	}
	return b
}

const eps = 1e-8

/*
Vector bidimensional (Punct)
Punct cu punct
*/
type vec struct{ x, y int }

func (a vec) sub(b vec) vec { return vec{a.x - b.x, a.y - b.y} }
func (a vec) dot(b vec) int { return a.x*b.x + a.y*b.y } // Produs scalar, folosit pentru a determina dacă vectorii sunt în aceeași direcție/direcții opuse
func (a vec) det(b vec) int { return a.x*b.y - a.y*b.x } // Valoarea componentei z a produsului vectorial, folosită pentru a determina relația stânga/dreapta a doi vectori   cross
func (a vec) detCmp(b vec) int {
	v := new(big.Int).Mul(big.NewInt(int64(a.x)), big.NewInt(int64(b.y)))
	w := new(big.Int).Mul(big.NewInt(int64(a.y)), big.NewInt(int64(b.x)))
	return v.Cmp(w)
}

func (a vec) add(b vec) vec       { return vec{a.x + b.x, a.y + b.y} }
func (a vec) mul(k int) vec       { return vec{a.x * k, a.y * k} }
func (a vecF) div(k float64) vecF { return vecF{a.x / k, a.y / k} }
func (a vec) len2() int           { return a.x*a.x + a.y*a.y }                     // Pătratul lungimii
func (a vec) len() float64        { return math.Sqrt(float64(a.x*a.x + a.y*a.y)) } // Lungimea
func (a vec) dis2(b vec) int      { return b.sub(a).len2() }
func (a vec) dis(b vec) float64   { return b.sub(a).len() }

func (a *vec) adds(b vec)      { a.x += b.x; a.y += b.y }
func (a *vec) subs(b vec)      { a.x -= b.x; a.y -= b.y }
func (a *vec) muls(k int)      { a.x *= k; a.y *= k }
func (a *vecF) divs(k float64) { a.x /= k; a.y /= k }

func (a vec) less(b vec) bool     { return a.x < b.x || a.x == b.x && a.y < b.y }
func (a vecF) less(b vecF) bool   { return a.x+eps < b.x || a.x < b.x+eps && a.y+eps < b.y }
func (a vecF) equals(b vecF) bool { return math.Abs(a.x-b.x) < eps && math.Abs(a.y-b.y) < eps }
func (a vec) parallel(b vec) bool { return a.det(b) == 0 }
func (a vec) mulVec(b vec) vec    { return vec{a.x*b.x - a.y*b.y, a.x*b.y + b.x*a.y} }
func (a vec) polarAngle() float64 { return math.Atan2(float64(a.y), float64(a.x)) }
func (a vec) reverse() vec        { return vec{-a.x, -a.y} } // Inversat
func (a vec) sign() int {
	if a.y < 0 || a.y == 0 && a.x < 0 {
		return -1
	}
	return 1
}
func (a vec) up() vec {
	if a.y < 0 || a.y == 0 && a.x < 0 {
		return a.reverse()
	}
	return a
}
func (a vec) rotateCCW90() vec { return vec{-a.y, a.x} } // Rotație în sens invers acelor de ceasornic cu 90°
func (a vec) rotateCW90() vec  { return vec{a.y, -a.x} } // Rotație în sensul acelor de ceasornic cu 90°

// Rotație în sens invers acelor de ceasornic, se transmite radianul de rotație
// https://codeforces.com/problemset/problem/618/E 2500
// Notă: Dacă se transmite unghiul angle, atunci rad = float64(angle%360) / 180 * math.Pi, modulul 360 este foarte important pentru a evita erori prea mari de virgulă mobilă
func (a vec) rotateCCW(rad float64) vecF {
	sin, cos := math.Sincos(rad)
	return vecF{
		float64(a.x)*cos - float64(a.y)*sin,
		float64(a.x)*sin + float64(a.y)*cos,
	}
}

// Vector unitate
// https://en.wikipedia.org/wiki/Unit_vector
func (a vecF) unit() vecF { return a.div(a.len()) }

// Normala unitară a lui a (a nu poate fi vectorul zero)
// https://en.wikipedia.org/wiki/Normal_(geometry)
func (a vecF) normal() vecF { return vecF{-a.y, a.x}.unit() }

// Transformare în vector cu lungimea x
func (a vecF) trunc(x float64) vecF { return a.unit().mul(x) }

// Unghiul dintre doi vectori
//    det = |A||B|sinθ
//    dot = |A||B|cosθ
// => tanθ = det / dot
// Returnează valoare pozitivă când b este în stânga lui a
// Returnează valoare negativă când b este în dreapta lui a
func (a vec) angleTo(b vec) float64 { return math.Atan2(float64(a.det(b)), float64(a.dot(b))) }

// Sortare după unghi polar
// todo Dați 1e5 puncte, găsiți numărul de triunghiuri care conțin originea https://www.luogu.com.cn/problem/P2992
// - Considerați complementul
// - Conectați punctele cu originea printr-o linie, un triunghi format din două puncte de o parte a liniei nu va conține originea
// - Întreținere cu doi pointeri
// Selectați unii vectori din n vectori astfel încât lungimea sumei vectorilor să fie maximă https://atcoder.jp/contests/abc139/tasks/abc139_f
// https://codeforces.com/contest/1841/problem/F
func polarAngleSort(ps []vec) {
	// (-π, π]
	// (-1e9,-1) -> (-1e9, 0)
	// Puteți calcula mai întâi unghiul polar al fiecărui vector, apoi sortați
	sort.Slice(ps, func(i, j int) bool { return ps[i].polarAngle() < ps[j].polarAngle() })

	// EXTRA: Dacă este permis să aplicați up() tuturor vectorilor, deoarece intervalul vectorilor după up() este [0°, 180°), puteți sorta cu produs vectorial, iar după sortare vectorii coliniari vor fi adiacenți
	for i := range ps {
		ps[i] = ps[i].up()
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].det(ps[j]) > 0 })
}

// Teorema cosinusului, intrare: două laturi și unghiul dintre ele, calculează lungimea laturii opuse
func cosineRule(a, b, angle float64) float64 {
	return math.Sqrt(a*a*b*b - 2*a*b*math.Cos(angle))
}
func cosineRuleVec(va, vb vecF, angle float64) float64 {
	return math.Sqrt(va.len2() + vb.len2() - 2*va.len()*vb.len()*math.Cos(angle))
}

// Circumcentrul triunghiului (centrul cercului circumscris, punctul de intersecție al mediatoarelor celor trei laturi)
// O altă metodă este să găsiți intersecția a două mediatoare
// https://en.wikipedia.org/wiki/Circumscribed_circle
// https://codeforces.com/problemset/problem/1/C
func circumcenter(a, b, c vecF) vecF {
	a1, b1, a2, b2 := b.x-a.x, b.y-a.y, c.x-a.x, c.y-a.y
	c1, c2, d := a1*a1+b1*b1, a2*a2+b2*b2, 2*(a1*b2-a2*b1)
	if math.Abs(d) < eps { // Trei puncte colineare (necesită tratare specială în funcție de cerințele problemei)
		return vecF{math.NaN(), math.NaN()}
	}
	// Puteți de asemenea deschide parantezele, împărțiți la d mai întâi, apoi înmulțiți, pentru a îmbunătăți precizia
	return vecF{a.x + (c1*b2-c2*b1)/d, a.y + (a1*c2-a2*c1)/d}
}

// EXTRA: Raza cercului circumscris R
// Mai jos am schimbat ordinea înmulțirii și împărțirii pentru a reduce pierderea de precizie
// todo https://codeforces.com/problemset/problem/274/C
func circumcenterR(a, b, c vecF) float64 {
	ab, ac := b.sub(a), c.sub(a)
	return 0.5 * a.dis(b) * a.dis(c) / math.Abs(ab.det(ac)) * b.dis(c)
}
func circumcenterR2(a, b, c vecF) float64 {
	ab, ac := b.sub(a), c.sub(a)
	return 0.25 * a.dis2(b) / ab.det(ac) * a.dis2(c) / ab.det(ac) * b.dis2(c)
}

// Ortocentrul triunghiului (punctul de intersecție al celor trei înălțimi)
// https://en.wikipedia.org/wiki/Altitude_(triangle)#Orthocenter
// Dintre cele patru puncte de pe linia lui Euler, centrul cercului celor nouă puncte este la distanță egală de ortocentru și circumcentru, iar distanța de la centrul de greutate la circumcentru este jumătate din distanța de la centrul de greutate la ortocentru. Notă: incentrul nu este în general pe linia lui Euler, cu excepția triunghiurilor isoscele
// https://en.wikipedia.org/wiki/Euler_line
// https://baike.baidu.com/item/%E4%B8%89%E8%A7%92%E5%BD%A2%E4%BA%94%E5%BF%83%E5%AE%9A%E5%BE%8B
func orthocenter(a, b, c vecF) vecF {
	return a.add(b).add(c).sub(circumcenter(a, b, c).mul(2))
}

// Incentrul triunghiului (punctul de intersecție al celor trei bisectoare)
// Coordonatele celor trei puncte calculate ca medie ponderată după lungimea laturilor opuse
// https://en.wikipedia.org/wiki/Incenter
func incenter(a, b, c vecF) vecF {
	bc, ac, ab := b.dis(c), a.dis(c), a.dis(b)
	sum := bc + ac + ab
	return vecF{(bc*a.x + ac*b.x + ab*c.x) / sum, (bc*a.y + ac*b.y + ab*c.y) / sum}
}

/*
Linie bidimensională (Segment)
Punct bidimensional cu linie, linie cu linie
*/
type line struct{ p1, p2 vec }

// Vector direcțional directional vector
func (a line) vec() vec              { return a.p2.sub(a.p1) }
func (a lineF) point(t float64) vecF { return a.p1.add(a.vec().mul(t)) }

// Punctul a este strict în stânga lui l
func (a vecF) onLeft(l lineF) bool { return l.vec().det(a.sub(l.p1)) > eps }

// Punctul a este pe linia l
// Metoda de verificare: a-p1 și a-p2 sunt colineare
func (a vec) onLine(l line) bool {
	p1, p2 := l.p1.sub(a), l.p2.sub(a)
	return p1.det(p2) == 0
}

// Punctul a este pe segmentul l
// Metoda de verificare: a-p1 și a-p2 sunt colineare și în direcții opuse
func (a vec) onSeg(l line) bool {
	p1, p2 := l.p1.sub(a), l.p2.sub(a)
	return p1.det(p2) == 0 && p1.dot(p2) <= 0 // Include capetele
}

func (a vecF) onSegF(l lineF) bool {
	p1, p2 := l.p1.sub(a), l.p2.sub(a)
	return math.Abs(p1.det(p2)) < eps && p1.dot(p2) < eps // Include capetele
}

// Punctul a este pe raza o-d (d este vector)
// Metoda de verificare: o-a și d sunt colineare și în aceeași direcție
func (a vec) onRay(o, d vec) bool {
	a = a.sub(o)
	return d.det(a) == 0 && d.dot(a) >= 0 // Include capătul
}

// Distanța de la punctul a la linia l
// Dacă nu se ia valoarea absolută, se obține distanța orientată
func (a vecF) disToLine(l lineF) float64 {
	v, p1a := l.vec(), a.sub(l.p1)
	return math.Abs(v.det(p1a)) / v.len()
}

// Distanța de la punctul a la segmentul l
func (a vecF) disToSeg(l lineF) float64 {
	if l.p1 == l.p2 {
		return a.sub(l.p1).len()
	}
	v, p1a, p2a := l.vec(), a.sub(l.p1), a.sub(l.p2)
	if v.dot(p1a) < eps {
		return p1a.len()
	}
	if v.dot(p2a) > -eps {
		return p2a.len()
	}
	return math.Abs(v.det(p1a)) / v.len()
}

// Verifică dacă distanța de la punctul a la segmentul l este <= r, evitând operații cu virgulă mobilă
func (a vec) withinRange(l line, r int) bool {
	v, p1a, p2a := l.vec(), a.sub(l.p1), a.sub(l.p2)
	if v.dot(p1a) <= 0 {
		return p1a.len2() <= r*r
	}
	if v.dot(p2a) >= 0 {
		return p2a.len2() <= r*r
	}
	return v.det(p1a)*v.det(p1a) <= v.len2()*r*r
}

// Proiecția punctului a pe linia l
// https://codeforces.com/contest/1826/problem/F
func (a vecF) projection(l lineF) vecF {
	v, p1a := l.vec(), a.sub(l.p1)
	t := v.dot(p1a) / v.len2()
	return l.p1.add(v.mul(t))
}

// Punctul simetric al lui a în raport cu linia l
// Găsiți proiecția p, apoi prelungiți ap de două ori
func (a vecF) symmetry(l lineF) vecF {
	return a.add(a.projection(l).sub(a).mul(2))
}

// Verifică dacă punctul a este în interiorul dreptunghiului cu diagonala segmentul l (laturile dreptunghiului sunt paralele cu axele de coordonate)
func (a vec) inRect(l line) bool {
	return (a.x >= l.p1.x || a.x >= l.p2.x) &&
		(a.x <= l.p1.x || a.x <= l.p2.x) &&
		(a.y >= l.p1.y || a.y >= l.p2.y) &&
		(a.y <= l.p1.y || a.y <= l.p2.y)
}

// Punctul de intersecție al liniilor a și b - formă parametrică
// Pentru punctul de intersecție al segmentelor, după calculare verificați dacă este pe ambele segmente: deoarece intersecția este deja pe linia de bază, trebuie doar să verificați dacă intersecția este în dreptunghiul cu segmentul ca diagonală
// NOTĂ: Dacă intrările sunt toate numere raționale, atunci ieșirea este de asemenea rațională, pentru cerințe mari de precizie se poate folosi clasa de fracții
func (a lineF) intersection(b lineF) vecF {
	va, vb, u := a.vec(), b.vec(), a.p1.sub(b.p1)
	d := va.det(vb)
	if math.Abs(d) < eps { // Cele două linii sunt paralele (caz special)
		return vecF{math.NaN(), math.NaN()}
	}
	t := vb.det(u) / d
	return a.point(t)
}

// Punctul de intersecție al liniilor a și b - forma cu două puncte
// Punct de intersecție întreg pentru segmente https://codeforces.com/problemset/problem/1036/E
// Similar https://leetcode.cn/problems/intersection-lcci/
func (a lineF) intersection2(b lineF) vecF {
	va := a.vec()
	d1 := va.det(b.p1.sub(a.p1))
	d2 := va.det(b.p2.sub(a.p1))
	if math.Abs(d1-d2) < eps { // Cele două linii sunt paralele (caz special)
		return vecF{math.NaN(), math.NaN()}
	}
	return vecF{b.p1.x*d2 - b.p2.x*d1, b.p1.y*d2 - b.p2.y*d1}.div(d2 - d1)
}

// Punctul de intersecție c al razelor a și b
// Returnează timpul necesar pentru a și b să ajungă la primul punct de intersecție (viteza razei este determinată de .vec().len())
// Returnează -1 când nu există intersecție
// Punctul de intersecție este a.point(ta) sau b.point(tb)
// Dacă problema dă vectorul de direcție și viteza: https://codeforces.com/problemset/problem/1359/F
func (a lineF) rayIntersection(b lineF) (ta, tb float64) {
	va, vb, u := a.vec(), b.vec(), a.p1.sub(b.p1)
	if d := va.det(vb); d != 0 {
		d1, d2 := vb.det(u), va.det(u)
		if d > 0 && d1 >= 0 && d2 >= 0 || d < 0 && d1 <= 0 && d2 <= 0 {
			return d1 / d, d2 / d
		}
		return -1, -1
	}
	if u.det(va) != 0 { // Paralele dar nu colineare
		return -1, -1
	}
	if l := u.len(); va.dot(vb) > 0 { // Aceeași direcție
		if u.dot(vb) >= 0 {
			return 0, l / vb.len()
		}
		return l / va.len(), 0
	} else { // Direcții opuse
		if u.dot(vb) >= 0 {
			t := l / (va.len() + vb.len())
			return t, t
		}
		return -1, -1
	}
}

// segIntersection returnează starea de intersecție state a segmentelor a și b, precum și punctul de intersecție
// Dacă există infinite puncte de intersecție, returnează punctul cu x minim (pentru linie verticală y minim) left și punctul cu x maxim (pentru linie verticală y maxim) right
// 0: Nu se intersectează
// 1: Intersecție proprie (punctul de intersecție nu este capăt de segment)
// 2: Intersecție în capăt
// 3: Suprapunere (infinite puncte de intersecție)
// Problemă interviu 16.03. Intersecție https://leetcode.cn/problems/intersection-lcci/
// https://leetcode.cn/contest/autox2023/problems/TcdlJS/
func (a lineF) segIntersection(b lineF) (state int, left, right vecF) {
	if max(a.p1.x, a.p2.x) < min(b.p1.x, b.p2.x) ||
		min(a.p1.x, a.p2.x) > max(b.p1.x, b.p2.x) ||
		max(a.p1.y, a.p2.y) < min(b.p1.y, b.p2.y) ||
		min(a.p1.y, a.p2.y) > max(b.p1.y, b.p2.y) {
		return // Nu se intersectează (dreptunghiurile celor două segmente nu se intersectează)
	}

	va, vb := a.vec(), b.vec()
	if va.det(vb) == 0 { // Paralele
		if va.det(b.p1.sub(a.p1)) != 0 {
			return // Nu se intersectează (cele două segmente nu sunt pe aceeași linie de bază)
		}
		minAx, maxAx := min(a.p1.x, a.p2.x), max(a.p1.x, a.p2.x)
		minAy, maxAy := min(a.p1.y, a.p2.y), max(a.p1.y, a.p2.y)
		minBx, maxBx := min(b.p1.x, b.p2.x), max(b.p1.x, b.p2.x)
		minBy, maxBy := min(b.p1.y, b.p2.y), max(b.p1.y, b.p2.y)
		left = vecF{max(minAx, minBx), max(minAy, minBy)}
		right = vecF{min(maxAx, maxBx), min(maxAy, maxBy)}
		if left == right {
			return 2, left, left // Intersecție în capăt
		}
		//if !left.onSegF(a) {
		//	left.y, right.y = right.y, left.y
		//}
		return 3, left, right // Infinite puncte de intersecție
	}

	//d1, d2 := va.det(b.p1.sub(a.p1)), va.det(b.p2.sub(a.p1))
	//d3, d4 := vb.det(a.p1.sub(b.p1)), vb.det(a.p2.sub(b.p1))
	//if sign(d1)*sign(d2) < 0 && sign(d3)*sign(d4) < 0 { return 1 }
	d1 := b.p1.sub(a.p1).det(b.p2.sub(a.p1))
	d2 := b.p1.sub(a.p2).det(b.p2.sub(a.p2))
	if d1 > 0 && d2 > 0 || d1 < 0 && d2 < 0 {
		return // Nu se intersectează
	}
	d3 := a.p1.sub(b.p1).det(a.p2.sub(b.p1))
	d4 := a.p1.sub(b.p2).det(a.p2.sub(b.p2))
	if d3 > 0 && d4 > 0 || d3 < 0 && d4 < 0 {
		return // Nu se intersectează
	}

	p := a.intersection(b)
	if d1 == 0 || d2 == 0 || d3 == 0 || d4 == 0 {
		return 2, p, p // Intersecție în capăt
	}
	return 1, p, p // Intersecție proprie
}

// Linie perpendiculară pe l care trece prin punctul a
func (a vec) perpendicular(l line) line {
	return line{a, a.add(vec{l.p1.y - l.p2.y, l.p2.x - l.p1.x})}
}

/*
Cerc
Linie cu cerc
Cerc cu cerc

https://codeforces.com/problemset/problem/908/C 1500

*/
type circle struct {
	vec
	r int
}

// Punctul corespunzător unghiului central
func (o circle) point(rad float64) vecF {
	sin, cos := math.Sincos(rad)
	return vecF{float64(o.x) + float64(o.r)*cos, float64(o.y) + float64(o.r)*sin}
}
func (o circleF) point(rad float64) vecF {
	sin, cos := math.Sincos(rad)
	return vecF{o.x + o.r*cos, o.y + o.r*sin}
}

// Trei puncte determină un cerc
// Rezolvat folosind circumcentrul triunghiului, vezi circumcenter

// Dat fiind raza și o coardă orientată, găsiți centrul cercului în dreapta coardei (adică ao este în dreapta lui ab)
func getCircleCenter(a, b vec, r int) vecF {
	disAB2 := b.sub(a).len2()
	if disAB2 > 4*r*r { // Nu există
		return vecF{math.NaN(), math.NaN()}
	}
	midX, midY := float64(a.x+b.x)/2, float64(a.y+b.y)/2
	d := math.Sqrt(float64(r*r) - float64(disAB2/4))
	angle := math.Atan2(float64(b.y-a.y), float64(b.x-a.x))
	return vecF{midX + d*math.Sin(angle), midY - d*math.Cos(angle)}
}

// Punctele de intersecție ale liniei cu cercul
// t1 <= t2
// Raza se intersectează cu cercul: t2 >= 0
// - https://www.acwing.com/problem/content/4502/
// Segmentul se intersectează cu cercul: 0 <= t1, t2 <= 1
// - https://leetcode.cn/contest/autox2023/problems/TcdlJS/
func (o circleF) intersectionLine(l lineF) (ps []vecF, t1, t2 float64) {
	v := l.vec()
	// Trebuie să ne asigurăm că v nu degenerează într-un punct
	if v.x == 0 && v.y == 0 {
		// Tratare specială conform cerințelor problemei
	}
	a, b, c, d := v.x, l.p1.x-o.x, v.y, l.p1.y-o.y
	e, f, g := a*a+c*c, 2*(a*b+c*d), b*b+d*d-o.r*o.r
	delta := f*f - 4*e*g // Notă: aceasta poate ajunge la a 4-a putere a domeniului de valori
	switch {
	case delta < -eps: // Disjuncte
		return
	case delta < eps: // Tangente
		t := -f / (2 * e)
		return []vecF{l.point(t)}, t, t
	default: // Se intersectează
		t1 = (-f - math.Sqrt(delta)) / (2 * e)
		t2 = (-f + math.Sqrt(delta)) / (2 * e)
		ps = []vecF{l.point(t1), l.point(t2)}
		return
	}
}

// Punctele de intersecție a două cercuri
// O altă metodă este să rezolvați un sistem de ecuații pătratice cu două variabile, cu precizie mai bună
// https://leetcode.cn/problems/check-if-the-rectangle-corner-is-reachable/
func (o circle) intersectionCircle(b circle) (ps []vecF, normal bool) {
	a := o
	if a.r < b.r {
		a, b = b, a // Notă: aici am făcut swap
	}
	ab := b.sub(a.vec)
	dab2 := ab.len2()
	diffR, sumR := a.r-b.r, a.r+b.r
	if dab2 == 0 { // Centrele coincid
		if diffR == 0 { // Cele două cercuri sunt identice
			return
		}
		return nil, true // Un cerc conține celălalt
	}
	normal = true
	if sumR*sumR < dab2 || diffR*diffR > dab2 {
		return
	}

	angleAB := ab.polarAngle()
	angleDelta := math.Acos(float64(sumR*diffR+dab2) / (float64(2*a.r) * ab.len())) // Teorema cosinusului
	p1, p2 := a.point(angleAB-angleDelta), a.point(angleAB+angleDelta)
	ps = append(ps, p1)
	if math.Abs(angleDelta) > eps {
		ps = append(ps, p2)
	}
	return
}

// Centrul cercului tangent extern la două cercuri
// Provocare p.275
// Notăm cu O1 cercul cu centrul în (x,y) și raza r,
// Mai avem un cerc O cu raza R, dacă O este tangent la O1,
// atunci locul geometric al centrului lui O formează un cerc cu centrul în (x,y) și raza R-r
// Prin urmare, problema se transformă în găsirea punctelor de intersecție ale două cercuri

// Uniunea ariei cercurilor - caz special pentru două cercuri
// Intersecția ariei a două cercuri = suma ariilor - uniunea ariilor
// todo https://codeforces.com/problemset/problem/600/D

// Uniunea ariei cercurilor
// todo

// Tangenta de la punct la cerc, returnează doar vectorul
func (o circle) tangents(p vec) (ls []vecF) {
	po := o.sub(p)
	d2 := po.len2()
	if d2 < o.r*o.r {
		return
	}
	if d2 == o.r*o.r {
		return []vecF{po.rotateCCW(math.Pi / 2)}
	} // Tangenta într-un punct de pe cerc
	ang := math.Asin(float64(o.r) / po.len())
	return []vecF{po.rotateCCW(-ang), po.rotateCCW(ang)}
}

// Tangente comune la două cercuri
// Returnează punctele de tangență pentru fiecare tangentă pe cercul o și cercul ob
// NOTĂ: Codul de mai jos este bazat pe int, nu verifică eps
func (o circle) tangents2(b circle) (ls []lineF, hasInf bool) {
	a := o
	if a.r < b.r {
		a, b = b, a
	}
	ab := b.sub(a.vec)
	dab2 := ab.len2()
	diffR, sumR := a.r-b.r, a.r+b.r
	if dab2 == 0 && diffR == 0 { // Suprapunere completă
		return nil, true
	}
	if dab2 < diffR*diffR { // Unul conține pe celălalt
		return
	}
	angleAB := ab.polarAngle()
	if dab2 == diffR*diffR { // Tangență internă
		return []lineF{{a.point(angleAB), b.point(angleAB)}}, false
	}

	dab := ab.len()
	ang := math.Acos(float64(diffR) / dab)
	ls = append(ls, lineF{a.point(angleAB + ang), b.point(angleAB + ang)}) // Două tangente externe comune
	ls = append(ls, lineF{a.point(angleAB - ang), b.point(angleAB - ang)})
	if dab2 == sumR*sumR { // O tangentă internă comună
		ls = append(ls, lineF{a.point(angleAB), b.point(angleAB + math.Pi)})
	} else if dab2 > sumR*sumR { // Două tangente interne comune
		ang = math.Acos(float64(sumR) / dab)
		ls = append(ls, lineF{a.point(angleAB + ang), b.point(angleAB + ang + math.Pi)})
		ls = append(ls, lineF{a.point(angleAB - ang), b.point(angleAB - ang + math.Pi)})
	}
	return
}

// Cel mai mic cerc de acoperire Welzl's algorithm
// Metoda de incrementare aleatorie, complexitate așteptată O(n)
// Vezi detalii în《Computational Geometry: Algorithms and Applications (ed. 3)》secțiunea 4.7
// https://en.wikipedia.org/wiki/Smallest-circle_problem
// https://oi-wiki.org/geometry/random-incremental/
// Problemă model https://www.luogu.com.cn/problem/P1742
//       https://www.luogu.com.cn/problem/P2533
//       https://atcoder.jp/contests/abc151/tasks/abc151_f
//       LC1924 https://leetcode.cn/problems/erect-the-fence-ii/
// Elipsă (rotație și scalare a sistemului de coordonate) https://www.luogu.com.cn/problem/P4288
func smallestEnclosingDisc(ps []vecF) circleF {
	rand.Shuffle(len(ps), func(i, j int) { ps[i], ps[j] = ps[j], ps[i] })
	o := ps[0]
	r2 := 0.
	for i, p := range ps {
		if p.dis2(o) < r2+eps { // p este în interiorul sau pe marginea celui mai mic cerc
			continue
		}
		o, r2 = p, 0
		for j, q := range ps[:i] {
			if q.dis2(o) < r2+eps { // q este în interiorul sau pe marginea celui mai mic cerc
				continue
			}
			o = vecF{(p.x + q.x) / 2, (p.y + q.y) / 2}
			r2 = p.dis2(o)
			for _, x := range ps[:j] {
				if x.dis2(o) > r2+eps { // Garantează că cele trei puncte nu sunt colineare (demonstrație omisă)
					o = circumcenter(p, q, x)
					r2 = p.dis2(o)
				}
			}
		}
	}
	return circleF{o, math.Sqrt(r2)}
}

// Găsiți numărul maxim de puncte care pot fi acoperite de un cerc cu rază fixă (punctele de pe margine sunt de asemenea considerate acoperite) len(ps)>0 && r>0
// Algoritm Angular Sweep O(n^2logn)
// https://www.geeksforgeeks.org/angular-sweep-maximum-points-can-enclosed-circle-given-radius/
// LC1453 https://leetcode.cn/problems/maximum-number-of-darts-inside-of-a-circular-dartboard/solution/python3-angular-sweepsuan-fa-by-lih/
func maxCoveredPoints(ps []vec, r int) int {
	const eps = 1e-8
	type event struct {
		angle float64
		delta int
	}

	n := len(ps)
	ans := 1
	for i, a := range ps {
		events := make([]event, 0, 2*n-2)
		for j, b := range ps {
			if j == i {
				continue
			}
			ab := b.sub(a)
			if ab.len2() > 4*r*r {
				continue
			}
			at := math.Atan2(float64(ab.y), float64(ab.x))
			ac := math.Acos(ab.len() / float64(2*r))
			events = append(events, event{at - ac, 1}, event{at + ac, -1})
		}
		sort.Slice(events, func(i, j int) bool {
			a, b := events[i], events[j]
			return a.angle+eps < b.angle || a.angle < b.angle+eps && a.delta > b.delta
		})
		mx, cnt := 0, 1 // 1 indică punctul fix curent a
		for _, e := range events {
			cnt += e.delta
			mx = max(mx, cnt)
		}
		ans = max(ans, mx)
	}
	return ans
}

// Cercul și dreptunghiul se suprapun
// x1<x2, y1<y2
// https://www.zhihu.com/question/24251545/answer/27184960
// LC1401 https://leetcode.cn/problems/circle-and-rectangle-overlapping/
// todo Returnează care laturi ale dreptunghiului se intersectează/sunt tangente 
//   https://leetcode.cn/problems/check-if-the-rectangle-corner-is-reachable/
func isCircleRectangleOverlap(r, ox, oy, x1, y1, x2, y2 int) bool {
	cx, cy := float64(x1+x2)/2, float64(y1+y2)/2               // Centrul dreptunghiului
	hx, hy := float64(x2-x1)/2, float64(y2-y1)/2               // Semilungimea dreptunghiului
	x, y := math.Abs(float64(ox)-cx), math.Abs(float64(oy)-cy) // Transformă centrul cercului în primul cadran
	x, y = max(x-hx, 0), max(y-hy, 0)                          // Calculează vectorul distanței minime de la centrul cercului la dreptunghi
	return x*x+y*y < float64(r*r)+eps
}

// todo Punctul de intersecție al【liniei care conectează cele două puncte de intersecție】cu【linia care conectează centrele】
//  https://leetcode.cn/circle/discuss/GNUiDD/view/Q4wDFD/

// Cerc cu linie de scanare
// todo https://blog.csdn.net/hzj1054689699/article/details/87861808
//  http://openinx.github.io/2013/01/01/plane-sweep-thinking/
//  http://poj.org/problem?id=2932
//  https://ac.nowcoder.com/acm/contest/7613/D
//  https://codeforces.com/problemset/problem/814/D

// Transformare prin inversiune
// https://en.wikipedia.org/wiki/Inversive_geometry
// todo https://oi-wiki.org/geometry/inverse/

// Triangulare
// todo https://oi-wiki.org/geometry/triangulation/
//  https://cp-algorithms.com/geometry/delaunay.html
//  http://poj.org/problem?id=2986

// Legate de poligoane
func _(abs func(int) int) {
	readVec := func(in io.Reader) vec {
		var x, y int
		fmt.Fscan(in, &x, &y)
		return vec{x, y}
	}

	leftMostVec := func(p0 vec, ps []vec) (idx int) {
		for i, p := range ps {
			if ps[idx].sub(p0).det(p.sub(p0)) > 0 {
				idx = i
			}
		}
		return
	}
	rightMostVec := func(p0 vec, ps []vec) (idx int) {
		for i, p := range ps {
			if ps[idx].sub(p0).det(p.sub(p0)) < 0 {
				idx = i
			}
		}
		return
	}

	// todo Linie de scanare: intersecția segmentelor O(nlogn)
	// https://en.wikipedia.org/wiki/Sweep_line_algorithm
	// Algoritmul liniei de scanare pentru intersecția a N segmente http://johnhany.net/2013/11/sweep-algorithm-for-segments-intersection/
	// https://codeforces.com/problemset/problem/1359/F
	// Aplicarea ideii de scanare planară în competițiile ACM http://openinx.github.io/2013/01/01/plane-sweep-thinking/

	// Fuzionare după y
	merge := func(a, b []vec) []vec {
		i, n := 0, len(a)
		j, m := 0, len(b)
		res := make([]vec, 0, n+m)
		for {
			if i == n {
				return append(res, b[j:]...)
			}
			if j == m {
				return append(res, a[i:]...)
			}
			if a[i].y < b[j].y {
				res = append(res, a[i])
				i++
			} else {
				res = append(res, b[j])
				j++
			}
		}
	}

	// Cea mai apropiată pereche de puncte în plan
	// Returnează pătratul distanței celei mai apropiate perechi de puncte
	// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/ClosestPair.java.html
	// Problemă model https://www.luogu.com.cn/problem/P1429
	// - https://www.luogu.com.cn/problem/P7883 Versiune întărită
	// - https://codeforces.com/problemset/problem/429/D
	// todo Lexicografic minim LC2613 https://leetcode.cn/problems/beautiful-pairs/
	// Variantă: schimbați problema pentru a găsi numărul de perechi de puncte「cu distanța de două ori mai mare decât cea mai apropiată pereche din plan」, abordarea ar trebui să fie similară
	// bichromatic closest pair au două tipuri de puncte, trebuie doar să verificați suplimentar dacă tipurile sunt diferite https://www.acwing.com/problem/content/121/ http://poj.org/problem?id=3714
	var closestPair func([]vec) int
	closestPair = func(ps []vec) int {
		// ! Înainte de a apela closestPair asigurați-vă că nu există puncte duplicate și tratați cazul special n == 1
		// ! ps trebuie sortate crescător după coordonata x:
		//   slices.SortFunc(ps, func(a, b vec) int { return a.x - b.x })
		n := len(ps)
		if n <= 1 {
			return math.MaxInt
		}
		m := n / 2
		x := ps[m].x
		d2 := min(closestPair(ps[:m]), closestPair(ps[m:]))
		copy(ps, merge(ps[:m], ps[m:])) // copy deoarece trebuie să modificăm conținutul slice-ului
		checkPs := []vec{}
		for _, pi := range ps {
			if (pi.x-x)*(pi.x-x) > d2 {
				continue
			}
			for j := len(checkPs) - 1; j >= 0; j-- {
				pj := checkPs[j]
				dy := pi.y - pj.y
				if dy*dy >= d2 {
					break
				}
				dx := pi.x - pj.x
				d2 = min(d2, dx*dx+dy*dy)
			}
			checkPs = append(checkPs, pi)
		}
		return d2
	}

	// Citirea poligonului
	// Punctele de intrare trebuie să fie în ordine în sensul acelor de ceasornic sau invers
	readPolygon := func(in io.Reader, n int) []line {
		ps := make([]vec, n)
		for i := range ps {
			fmt.Fscan(in, &ps[i].x, &ps[i].y)
		}
		ls := make([]line, n)
		for i := 0; i < n-1; i++ {
			ls[i] = line{ps[i], ps[i+1]}
		}
		ls[n-1] = line{ps[n-1], ps[0]}
		return ls
	}

	// Aria poligonului
	// https://cp-algorithms.com/geometry/area-of-simple-polygon.html
	polygonArea := func(ps []vec) float64 {
		area := 0
		p0 := ps[0]
		for i := 2; i < len(ps); i++ {
			area += ps[i-1].sub(p0).det(ps[i].sub(p0))
		}
		return float64(area) / 2
	}

	// Calculul înfășurătorii convexe Algoritmul Andrew (Andrew's monotone chain convex hull algorithm)
	// Folosește o stivă monotonă, vectorii salvați sunt în ordine de unghi polar
	// Calculul înfășurătorii convexe inferioare: începeți parcurgerea de la punctul cel mai din stânga, în același timp folosiți o frânghie pentru a înconjura în sens invers acelor de ceasornic, ordinea ideală este ca poziția punctului următor să fie în stânga direcției de înaintare a frânghiei, dacă un anumit punct face frânghia să meargă la dreapta, atunci este necesar să scoateți din stivă
	// Pentru înfășurătoarea convexă superioară continuați calculul de la al doilea punct de la sfârșit
	// Este permis ca ps să conțină puncte duplicate, algoritmul le va elimina
	// https://en.wikibooks.org/wiki/Algorithm_Implementation/Geometry/Convex_hull/Monotone_chain
	// https://en.wikipedia.org/wiki/Convex_hull_algorithms
	// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/GrahamScan.java.html
	// NOTĂ: Numărul de vârfuri al unui poligon convex cu coordonate întregi în intervalul M este O(M^(2/3))
	//
	// https://www.luogu.com.cn/problem/P2742 Problemă model
	// - LC587 https://leetcode.cn/problems/erect-the-fence/
	// LC3494 https://leetcode.cn/problems/find-the-minimum-amount-of-time-to-brew-potions/
	// https://codeforces.com/problemset/problem/1017/E 2400
	// https://codeforces.com/problemset/problem/1142/C 2400
	// https://codeforces.com/edu/course/2/lesson/6/4/practice/contest/285069/problem/A Problemă de medie maximă de interval cu lungime de interval limitată
	// https://atcoder.jp/contests/abc275/tasks/abc275_g Transformare (găsirea limitei rucsacului complet bidimensional lim_{maxW->∞} dp[maxW]/maxW)
	// Construcție LCP15 https://leetcode.cn/problems/you-le-yuan-de-mi-gong/
	// todo poj 2187 1113 1912 3608 2079 3246 3689
	convexHull := func(ps []vec) (q []vec) {
		slices.SortFunc(ps, func(a, b vec) int { return cmp.Or(a.x-b.x, a.y-b.y) })
		//sort.Slice(ps, func(i, j int) bool { return ps[i].less(ps[j]) })
		// Înfășurătoare convexă inferioară (de la stânga la dreapta)
		for _, p := range ps {
			for len(q) > 1 && q[len(q)-1].sub(q[len(q)-2]).det(p.sub(q[len(q)-1])) <= 0 {
				q = q[:len(q)-1]
			}
			q = append(q, p)
		}
		// Înfășurătoare convexă superioară (de la dreapta la stânga)
		downSize := len(q)
		// Notă: ultimul punct al înfășurătorii convexe inferioare este deja primul punct (din dreapta) al înfășurătorii convexe superioare, deci începem parcurgerea de la n-2
		for i := len(ps) - 2; i >= 0; i-- {
			p := ps[i]
			for len(q) > downSize && q[len(q)-1].sub(q[len(q)-2]).det(p.sub(q[len(q)-1])) <= 0 {
				q = q[:len(q)-1]
			}
			q = append(q, p)
		}
		// În acest moment capătul de început și sfârșit sunt același punct ps[0], trebuie eliminat
		q = q[:len(q)-1]
		return
	}

	// Calculează doar înfășurătoarea convexă superioară (de la stânga la dreapta)
	// https://leetcode.cn/problems/find-the-minimum-amount-of-time-to-brew-potions/
	convexHull2 := func(ps []vec) (q []vec) {
		//slices.SortFunc(ps, func(a, b vec) int { return cmp.Or(a.x-b.x, a.y-b.y) })
		sort.Slice(ps, func(i, j int) bool { return ps[i].less(ps[j]) })
		for _, p := range ps {
			for len(q) > 1 && q[len(q)-1].sub(q[len(q)-2]).det(p.sub(q[len(q)-1])) >= 0 { // Notă: aici este >=
				q = q[:len(q)-1]
			}
			q = append(q, p)
		}
		return
	}

	// Hash-ul înfășurătorii convexe, folosit pentru a determina dacă două înfășurători convexe sunt egale
	// Lungime latură - unghi - lungime latură - unghi - lungime latură - …… o rundă completă, trebuie să aibă n lungimi de laturi și n unghiuri
	// https://codeforces.com/problemset/problem/1017/E 2400
	convexHullHash := func(a []vec) []int {
		// ! Intrarea a trebuie să fie înfășurătoare convexă și să aibă cel puțin două puncte

		// Capătul de început și sfârșit sunt același punct, pentru calcule ușoare
		a = append(a, a[0])

		res := make([]int, 1, len(a)*2-2)
		res[0] = a[0].dis2(a[1])
		for i := 2; i < len(a); i++ {
			// Folosiți lungimea ipotenuzei în loc de unghi (SSS congruent), evitați numerele cu virgulă mobilă
			// Semnul negativ este pentru a distinge lungimea laturii de lungimea ipotenuzei
			res = append(res, -a[i-2].dis2(a[i]), a[i-1].dis2(a[i]))
		}
		res = append(res, -a[len(a)-2].dis2(a[1]))

		return res // Apoi calculați smallestRepresentation(res), vezi strings.go
	}

	// Înfășurătoare convexă dinamică
	// Adăugați puncte folosind un arbore echilibrat
	// https://en.wikipedia.org/wiki/Dynamic_convex_hull
	// Problemă model https://codeforces.com/problemset/problem/70/D 2700
	// https://codeforces.com/problemset/problem/932/F 2700 Fuzionare euristică
	// https://www.luogu.com.cn/problem/P2521
	// https://www.luogu.com.cn/problem/P4027
	dynamicConvexHull := func(ps []vec) {
		det := func(x1, y1, x2, y2 int) int { return x1*y2 - x2*y1 }
		_remove := func(t *treapM[int, int], i int) bool {
			if i <= 0 || i+1 >= t.size() {
				return false
			}
			pre := t.kth(i - 1)
			cur := t.kth(i)
			nxt := t.kth(i + 1)
			if det(cur.key-pre.key, cur.value-pre.value, nxt.key-pre.key, nxt.value-pre.value) >= 0 {
				t.delete(cur.key)
				return true
			}
			return false
		}
		contains := func(t *treapM[int, int], x, y int) bool {
			i := t.lowerBoundIndex(x)
			if i == t.size() {
				return false
			}
			cur := t.kth(i)
			if cur.key == x {
				return y <= cur.value
			}
			if i == 0 {
				return false
			}
			pre := t.kth(i - 1)
			return det(cur.key-pre.key, cur.value-pre.value, x-pre.key, y-pre.value) <= 0
		}
		insert := func(t *treapM[int, int], x, y int) bool {
			if contains(t, x, y) {
				return false
			}
			t.put(x, y)
			idx := t.lowerBoundIndex(x)
			for j := idx + 1; _remove(t, j); {
			}
			for j := idx - 1; _remove(t, j); j-- {
			}
			return true
		}

		topC := newMap[int, int]()  // Înfășurătoare convexă superioară
		downC := newMap[int, int]() // Înfășurătoare convexă inferioară
		addPoint := func(x, y int) bool {
			ok1 := insert(topC, x, y)
			ok2 := insert(downC, x, -y) // Trebuie inserat atât sus cât și jos
			return ok1 || ok2
		}
		hasPoint := func(x, y int) bool {
			return contains(topC, x, y) && contains(downC, x, -y)
		}

		_ = []any{addPoint, hasPoint}
	}

	// Rotirea etrierului pentru găsirea celei mai îndepărtate perechi de puncte (diametrul înfășurătorii convexe) Rotating calipers
	// https://en.wikipedia.org/wiki/Rotating_calipers
	// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/FarthestPair.java.html
	// Problemă model https://www.luogu.com.cn/problem/P1452
	rotatingCalipers := func(ps []vec) (p1, p2 vec) {
		ch := convexHull(ps)
		n := len(ch)
		if n == 2 {
			// maxD2 := ch[0].dis2(ch[1])
			return ch[0], ch[1]
		}
		i, j := 0, 0
		for k, p := range ch {
			if !ch[i].less(p) {
				i = k
			}
			if ch[j].less(p) {
				j = k
			}
		}
		maxD2 := 0
		for i0, j0 := i, j; i != j0 || j != i0; {
			if d2 := ch[i].dis2(ch[j]); d2 > maxD2 {
				maxD2 = d2
				p1, p2 = ch[i], ch[j]
			}
			if ch[(i+1)%n].sub(ch[i]).det(ch[(j+1)%n].sub(ch[j])) < 0 {
				i = (i + 1) % n
			} else {
				j = (j + 1) % n
			}
		}
		return
	}

	// todo Dreptunghi de acoperire minimă/Dreptunghi circumscris minim
	// https://www.luogu.com.cn/problem/P3187
	// UVa 10173 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=13&page=show_problem&problem=1114

	// todo Suma Minkowski Minkowski sum
	// https://en.wikipedia.org/wiki/Minkowski_addition
	// https://www.cnblogs.com/xzyxzy/p/10229921.html
	// https://www.luogu.com.cn/problem/P4557
	// https://codeforces.com/problemset/problem/87/E
	// https://codeforces.com/contest/1841/problem/F

	// todo Patrulaterul maxim al unui set de puncte
	// https://www.luogu.com.cn/problem/P4166
	// https://codeforces.com/contest/340/problem/B

	// Perimetrul înfășurătorii convexe
	convexHullPerimeter := func(ps []vec) (l float64) {
		ch := convexHull(ps) // Notă: convexHull trebuie să elimine linia q = q[:len(q)-1]
		for i := 1; i < len(ch); i++ {
			l += ch[i].dis(ch[i-1])
		}
		return
	}

	// Intersecția semiplanelor
	// O(nlogn), costul de timp principal este în sortare
	// Ideea generală: Mai întâi sortare după unghi polar, apoi folosiți o coadă pentru a menține vârfurile intersecției semiplanelor, la fiecare adăugare a unui semiplan, verificați continuu dacă capetele cozii sunt în afara semiplanului, eliminați dacă este cazul
	// Notă: trebuie să eliminați mai întâi capătul cozii, apoi capul cozii
	// Notă: Problema duală a înfășurătorii convexe este foarte apropiată de intersecția semiplanelor, astfel încât algoritmii sunt foarte asemănători
	// https://oi-wiki.org/geometry/half-plane/
	// https://www.luogu.com.cn/blog/105254/dui-ban-ping-mian-jiao-suan-fa-zheng-que-xing-xie-shi-di-tan-suo
	// Problemă model https://www.luogu.com.cn/problem/P4196 https://www.acwing.com/problem/content/2805/
	// todo https://www.luogu.com.cn/problem/P3256 https://www.acwing.com/problem/content/2960/
	type lp struct {
		l lineF
		p vecF // Punctul de intersecție al lui l cu următoarea linie
	}
	halfPlanesIntersection := func(ls []lineF) []lp { // Definim partea stângă ca semiplan
		sort.Slice(ls, func(i, j int) bool { return ls[i].vec().polarAngle() < ls[j].vec().polarAngle() })
		q := []lp{{l: ls[0]}}
		for i := 1; i < len(ls); i++ {
			l := ls[i]
			for len(q) > 1 && !q[len(q)-2].p.onLeft(l) {
				q = q[:len(q)-1]
			}
			for len(q) > 1 && !q[0].p.onLeft(l) {
				q = q[1:]
			}
			if math.Abs(l.vec().det(q[len(q)-1].l.vec())) < eps {
				// Deoarece au fost sortate după unghi polar, acum cele două linii orientate sunt paralele și în aceeași direcție, luați linia mai interioară
				if l.p1.onLeft(q[len(q)-1].l) {
					q[len(q)-1].l = l
				}
			} else {
				q = append(q, lp{l: l})
			}
			if len(q) > 1 {
				q[len(q)-2].p = q[len(q)-2].l.intersection(q[len(q)-1].l)
			}
		}
		// În final verificați capătul cozii cu capul cozii, eliminați semiplanele inutile
		for len(q) > 1 && !q[len(q)-2].p.onLeft(q[0].l) {
			q = q[:len(q)-1]
		}

		if len(q) < 3 {
			// Caz special când intersecția semiplanelor are mai puțin de trei puncte, returnați conform cerințelor problemei
			// Dacă trebuie să evitați această situație, puteți adăuga mai întâi cele patru semiplane corespunzătoare unui dreptunghi infinit, apoi să calculați intersecția semiplanelor
			// Dacă sunt mai puțin de trei puncte, înseamnă că aria este 0
			return nil
		}

		// Completați punctul de intersecție al primului și ultimului semiplan
		q[len(q)-1].p = q[len(q)-1].l.intersection(q[0].l)

		// Notă: Puteți folosi triangulare pentru a calcula aria intersecției semiplanelor

		return q
	}

	// Punctul p este în interiorul triunghiului △abc
	// De obicei sunt întregi, pentru comparații cu virgulă mobilă aveți grijă la precizie
	inTriangle := func(a, b, c, p vec) bool {
		pa, pb, pc := a.sub(p), b.sub(p), c.sub(p)
		return abs(b.sub(a).det(c.sub(a))) == abs(pa.det(pb))+abs(pb.det(pc))+abs(pc.det(pa))
	}

	// Verifică dacă punctul p este în interiorul poligonului convex ps O(logn)
	// ps trebuie să fie în ordine inversă acelor de ceasornic, ps[n-1] nu trebuie să fie egal cu ps[0]
	// 【Recomandat】https://www.cnblogs.com/yym2013/p/3673616.html
	// https://cp-algorithms.com/geometry/point-in-convex-polygon.html
	// Alte metode O(n) https://blog.csdn.net/WilliamSun0122/article/details/77994526
	//     Verifică dacă punctul este în stânga tuturor laturilor (presupunând ps în ordine inversă acelor de ceasornic)
	// EXTRA: Verifică dacă segmentul este în poligonul convex: verificați dacă ambele capete sunt în poligonul convex
	inConvexPolygon := func(ps []vec, p vec) bool {
		o := ps[0]
		op := p.sub(o)
		// p este în afara poligonului convex: o-p este în dreapta razei celei mai din dreapta o-ps[1] sau în stânga razei celei mai din stânga o-ps[n-1]
		// det: pozitiv stânga negativ dreapta
		if ps[1].sub(o).det(op) < 0 || ps[len(ps)-1].sub(o).det(op) > 0 { // Dacă punctele de pe latură nu sunt permise, adăugați =
			return false
		}
		// Căutare binară pentru a găsi un punct ps[i] astfel încât o-p să fie în dreapta sau să coincidă cu o-ps[i]
		i := sort.Search(len(ps), func(mid int) bool { return ps[mid].sub(o).det(op) <= 0 })
		// p este în stânga laturii ps[i-1]-ps[i] sau coincide cu această latură
		return ps[i].sub(ps[i-1]).det(p.sub(ps[i-1])) >= 0 // Dacă punctele de pe latură nu sunt permise, schimbați în >
	}

	// Verifică dacă punctul p este în interiorul poligonului ps (nu garantează convexitate)
	// https://oi-wiki.org/geometry/2d/#ray-casting-algorithm
	// https://leetcode.cn/contest/sf-tech/problems/uWWzsv/
	// http://acm.hdu.edu.cn/showproblem.php?pid=1756
	// Metoda 1: Metoda razei (algoritm Ray casting)  impar interior par exterior
	// Deoarece metoda unghiului este mai convenabilă, codul metodei razei este omis aici
	// Metoda 2: Metoda unghiului (metoda numărului de înfășurări, metoda numărului de rotații)
	// 【Diagram】https://blog.csdn.net/Form_/article/details/77855163
	// Codul de referință《Ghid de Antrenament》
	// Aici calculăm numărul de înfășurări Winding Number
	// Trageți o rază către dreapta din p, numărați de câte ori poligonul traversează această rază în față și în spate
	// 【Intrarea ps nu necesită să fie în ordine inversă sau în sensul acelor de ceasornic】
	inAnyPolygon := func(ps []vec, p vec) int {
		sign := func(x float64) int {
			if x < -eps {
				return -1
			}
			if x < eps {
				return 0
			}
			return 1
		}
		ps = append(ps, ps[0]) // Adăugați un punct suplimentar pentru a enumera ușor toate laturile
		wn := 0
		for i := 1; i < len(ps); i++ {
			p1, p2 := ps[i-1], ps[i]
			if p.onSeg(line{p1, p2}) {
				return -1 // Pe margine
			}
			// det: pozitiv stânga negativ dreapta
			k := sign(float64(p2.sub(p1).det(p.sub(p1)))) // Compatibil cu int și float64
			d1 := sign(float64(p1.y - p.y))
			d2 := sign(float64(p2.y - p.y))
			if k > 0 && d1 <= 0 && d2 > 0 { // Traversează raza în sens invers acelor de ceasornic (p trebuie să fie în stânga lui p1-p2)
				wn++
			} else if k < 0 && d2 <= 0 && d1 > 0 { // Traversează raza în sensul acelor de ceasornic (p trebuie să fie în dreapta lui p1-p2)
				wn--
			}
		}
		if wn != 0 {
			return 1 // În interior
		}
		return 0 // În exterior
	}

	// Verifică dacă oricare două poligoane sunt disjuncte O(n^2)
	// Oricare două laturi aparținând poligoanelor diferite nu se intersectează, și niciun vârf al unui poligon nu este conținut de celălalt poligon
	// https://www.luogu.com.cn/problem/UVA10256

	// Verifică dacă ∠abc este unghi drept
	// Dacă este vorba de segmente, trebuie de asemenea să verificați că sunt exact patru puncte și nu există intersecție strictă (include suprapunere)
	isOrthogonal := func(a, b, c vec) bool { return a.sub(b).dot(c.sub(b)) == 0 }

	isRectangle := func(a, b, c, d vec) bool {
		return isOrthogonal(a, b, c) &&
			isOrthogonal(b, c, d) &&
			isOrthogonal(c, d, a)
	}

	isRectangleAnyOrder := func(a, b, c, d vec) bool {
		return isRectangle(a, b, c, d) ||
			isRectangle(a, b, d, c) ||
			isRectangle(a, c, b, d)
	}

	// Găsiți dreptunghiul minim dintr-un set de puncte
	// vs nu poate conține puncte duplicate
	minAreaRect := func(vs []vec) (minArea float64) {
		mp := map[vec]bool{}
		for _, v := range vs {
			mp[v] = true
		}
		for i, va := range vs {
			for j, vb := range vs {
				if j == i {
					continue
				}
				for k, vc := range vs {
					if k == i || k == j {
						continue
					}
					if isOrthogonal(va, vb, vc) && mp[va.add(vc.sub(vb))] {
						// Dacă există overflow în mijloc, transformați fiecare în float64 și apoi înmulțiți
						if area := float64(va.sub(vb).len2() * vc.sub(vb).len2()); minArea == 0 || area < minArea {
							minArea = area
						}
					}
				}
			}
		}
		return math.Sqrt(minArea)
	}

	// Uniunea ariei dreptunghiurilor (discretizare + linie de scanare)
	// Vezi segment_tree_rect.go

	// todo Uniunea perimetrului dreptunghiurilor

	// todo Uniunea ariei triunghiurilor
	// Algoritmul liniei de scanare
	// https://www.acwing.com/video/2218/
	// Problemă model https://www.luogu.com.cn/problem/P4406
	// https://www.luogu.com.cn/problem/P1222
	// https://www.luogu.com.cn/problem/P3219

	_ = []any{
		readVec, leftMostVec, rightMostVec,
		readPolygon, polygonArea,
		convexHull, convexHull2, convexHullHash, dynamicConvexHull,
		rotatingCalipers, convexHullPerimeter,
		halfPlanesIntersection,
		inTriangle, inConvexPolygon, inAnyPolygon,
		isRectangleAnyOrder, minAreaRect,
	}
}

/*
Vector tridimensional (Punct)
*/
type vec3 struct{ x, y, z int }

func (a vec3) less(b vec3) bool {
	return a.x < b.x || a.x == b.x && (a.y < b.y || a.y == b.y && a.z < b.z)
}

/*
Linie tridimensională (Segment)
*/
type line3 struct{ p1, p2 vec3 }

// todo Introducere în geometria computațională tridimensională https://www.luogu.com.cn/blog/105254/ji-suan-ji-he-san-wei-ru-men
func vec3Collections() {
	var ps []vec3
	sort.Slice(ps, func(i, j int) bool {
		a, b := ps[i], ps[j]
		return a.x < b.x || a.x == b.x && (a.y < b.y || a.y == b.y && a.z < b.z)
	})

	// Înfășurătoare convexă tridimensională
	// todo Problemă model https://www.luogu.com.cn/problem/P4724
}

// Intersecția triunghiurilor în spațiu

// Următoarele servesc doar ca indicatori de poziție, în utilizarea efectivă copiați șablonul de mai sus, schimbați tipul în float64 și înlocuiți vecF cu vec etc.
// todo Cum să faceți mai elegant? Genericul nu pare să se potrivească atât de bine
type vecF struct{ x, y float64 }
type lineF struct{ p1, p2 vecF }
type vec3F struct{ x, y, z int }
type line3F struct{ p1, p2 vec3F }
type circleF struct {
	vecF
	r float64
}

func (vecF) add(vecF) (_ vecF)       { return }
func (vecF) sub(vecF) (_ vecF)       { return }
func (vecF) mul(float64) (_ vecF)    { return }
func (vecF) dot(vecF) (_ float64)    { return }
func (vecF) det(vecF) (_ float64)    { return }
func (vecF) len() (_ float64)        { return }
func (vecF) len2() (_ float64)       { return }
func (vecF) dis(vecF) (_ float64)    { return }
func (vecF) dis2(vecF) (_ float64)   { return }
func (vecF) polarAngle() (_ float64) { return }
func (lineF) vec() (_ vecF)          { return }
