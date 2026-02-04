package copypasta

import (
	"math/big"
	"math/bits"
	"slices"
)

/* NTT: Number-Theoretic Transform - Transformata Teoretică a Numerelor
https://en.wikipedia.org/wiki/Discrete_Fourier_transform_(general)#Number-theoretic_transform
De la Transformata Fourier la 998244353 https://www.bilibili.com/read/cv2289955/
Înțelegere hardcore a NTT https://www.bilibili.com/video/BV1eT411M7Fp/

NTT este similară cu FFT, implementarea de mai jos modifică ușor codul FFT
https://oi-wiki.org/math/poly/ntt/
Include aplicații și exerciții https://cp-algorithms.com/algebra/fft.html#toc-tgt-6
Numere prime și rădăcini primitive des folosite http://blog.miskcoo.com/2014/07/fft-prime-table
2281701377 =  17*2^27+1, g = 3, invG = 760567126
1004535809 = 479*2^21+1, g = 3, invG = 334845270
 998244353 = 119*2^23+1, g = 3, invG = 332748118
 167772161 =   5*2^25+1, g = 3, invG = 55924054
P-1 conține mulți factori de 2, convenabil pentru divide et impera

Soluție pentru modulo arbitrar http://blog.miskcoo.com/2015/04/polynomial-multiplication-and-fast-fourier-transform
NTT cu modulo arbitrar https://www.luogu.com.cn/problem/P4245

NTT vs FFT: pentru problema șablon https://www.luogu.com.cn/problem/P3803 NTT=1.98s(750ms) FFT=3.63s(1.36s) Parantezele conțin timpul de rulare pentru ultimul caz

Trucuri de optimizare a constantelor
A modulo multiplication method that is 2x faster than compiler implementation https://codeforces.com/blog/entry/111566

Setul complet de operații pe polinoame
【Recomandat】https://www.luogu.com.cn/blog/command-block/ntt-yu-duo-xiang-shi-quan-jia-tong
https://blog.orzsiyuan.com/search/%E5%A4%9A%E9%A1%B9%E5%BC%8F/2/
Șablon https://blog.orzsiyuan.com/archives/Polynomial-Template/
Șablon jiangly https://atcoder.jp/contests/arc163/submissions/45737810
https://blog.csdn.net/weixin_43973966/article/details/88996932
https://cp-algorithms.com/algebra/polynomial.html
http://blog.miskcoo.com/2015/05/polynomial-inverse
http://blog.miskcoo.com/2015/05/polynomial-division
http://blog.miskcoo.com/2015/05/polynomial-multipoint-eval-and-interpolation
Despre constantele metodei Newton pentru optimizarea calculului seriilor de puteri formale http://negiizhao.blog.uoj.ac/blog/4671
todo Șablon optimizat pentru constante https://judge.yosupo.jp/submission/65290

Algoritmul Bostan-Mori
https://codeforces.com/blog/entry/111862
https://codeforces.com/blog/entry/98525?#comment-876559
https://codeforces.com/blog/entry/100158
https://codeforces.com/blog/entry/96199
https://noshi91.hatenablog.com/entry/2023/03/29/215553

De la interpolare Lagrange la interpolare/evaluare rapidă https://www.luogu.com.cn/blog/command-block/zong-la-cha-dao-kuai-su-cha-zhi-qiu-zhi
Discuție despre compoziția polinoamelor și inversiunea Lagrange https://www.luogu.com.cn/blog/your-alpha1022/qian-tan-duo-xiang-shi-fu-ge-hu-la-ge-lang-ri-fan-yan
Algoritm rapid pentru factoriali https://www.luogu.com.cn/problem/P5282
Suma seriei armonice https://www.luogu.com.cn/problem/P5702

Funcții generatoare GF (Generating Function)
https://en.wikipedia.org/wiki/Generating_function
todo generatingfunctionology https://www2.math.upenn.edu/~wilf/gfologyLinked2.pdf

Deplasare la dreapta cu k poziții pentru GF: înmulțește cu x^k, exemplu [3,1,4,1,5] * [0,0,1] = [0,0,3,1,4,1,5]
Deplasare la stânga cu k poziții pentru GF: scade primele k terme, apoi împarte la x^k

Sumă prefix pentru GF: împarte la 1-x, exemplu [3,1,4,1,5] * [1,1,1,...] = [3,4,8,9,14,14,14,...]
Diferență pentru GF: înmulțește cu 1-x, exemplu [3,1,4,1,5] * [1,-1] = [3,-2,3,-3,4,-5] (elimină primul și ultimul termen pentru diferența de ordin 1)

Funcție generatoare ordinară OGF (Ordinary Generating Function)
Funcție generatoare exponențială EGF (Exponential Generating Function) 
- Problemă de început https://codeforces.com/problemset/problem/891/E 3000
狄利克雷生成函数 DGFs
todo 【Recomandat】https://www.luogu.com.cn/blog/command-block/sheng-cheng-han-shuo-za-tan
 【Recomandat】Introducere în numărare https://www.luogu.com.cn/blog/CJL/conut-ru-men
 https://www.bilibili.com/video/BV1Zg411T7Eq
https://oi-wiki.org/math/gen-func/intro/
[Tutorial] Generating Functions in Competitive Programming https://codeforces.com/blog/entry/77468 https://codeforces.com/blog/entry/77551
Some useful power series https://www2.math.upenn.edu/~wilf/gfologyLinked2.pdf
Mod de extindere OGF https://oi-wiki.org/math/gen-func/ogf/#_5
【Teorie matematică】Discuție despre legalitatea și corectitudinea operațiilor cu funcții generatoare în OI https://rqy.moe/Math/gf_correct/ https://www.luogu.com.cn/blog/lx-2003/gf-correct
Derivarea funcțiilor generatoare pentru șiruri comune https://www.luogu.com.cn/blog/nederland/girl-friend
Legate de Dirichlet (include DGFs) https://www.luogu.com.cn/blog/command-block/gcd-juan-ji-xiao-ji
Discuție despre funcțiile generatoare Dirichlet https://www.luogu.com.cn/blog/gxy001/di-li-ke-lei-sheng-cheng-han-shuo-qian-tan
Aplicarea funcțiilor generatoare în problema rucsacului https://zykykyk.github.io/post/%E7%94%9F%E6%88%90%E5%87%BD%E6%95%B0%E5%9C%A8%E8%83%8C%E5%8C%85%E9%97%AE%E9%A2%98%E4%B8%AD%E7%9A%84%E5%BA%94%E7%94%A8/
Problema numărării rucsacului cu funcții generatoare https://www.cnblogs.com/ErkkiErkko/p/10838697.html
OGFs, EGFs, differentiation and Taylor shifts https://codeforces.com/blog/entry/99646
A problem collection of ODE and differential technique https://codeforces.com/blog/entry/76447
Optimal Algorithm on Polynomial Composite Set Power Series https://codeforces.com/blog/entry/92183
On linear recurrences and the math behind them https://codeforces.com/blog/entry/100158
Discuție Binomial Sum: compoziție polinoame, interpolare și expansiune Taylor https://www.luogu.com.cn/blog/EntropyIncreaser/zai-tan-binomial-sum-duo-xiang-shi-fu-ge-cha-zhi-yu-tai-lei-zhan-kai
How to composite (some) polynomials faster? https://codeforces.com/blog/entry/126124
https://maspypy.com/%e5%a4%9a%e9%a0%85%e5%bc%8f%e3%83%bb%e5%bd%a2%e5%bc%8f%e7%9a%84%e3%81%b9%e3%81%8d%e7%b4%9a%e6%95%b0%e6%95%b0%e3%81%88%e4%b8%8a%e3%81%92%e3%81%a8%e3%81%ae%e5%af%be%e5%bf%9c%e4%bb%98%e3%81%91
https://maspypy.com/%e5%a4%9a%e9%a0%85%e5%bc%8f%e3%83%bb%e5%bd%a2%e5%bc%8f%e7%9a%84%e3%81%b9%e3%81%8d%e7%b4%9a%e6%95%b0%ef%bc%88%ef%bc%92%ef%bc%89%e5%bc%8f%e5%a4%89%e5%bd%a2%e3%81%ab%e3%82%88%e3%82%8b%e8%a7%a3%e6%b3%95
https://maspypy.com/%e5%a4%9a%e9%a0%85%e5%bc%8f%e3%83%bb%e5%bd%a2%e5%bc%8f%e7%9a%84%e3%81%b9%e3%81%8d%e7%b4%9a%e6%95%b0%ef%bc%88%ef%bc%93%ef%bc%89%e7%b7%9a%e5%bd%a2%e6%bc%b8%e5%8c%96%e5%bc%8f%e3%81%a8%e5%bd%a2%e5%bc%8f

Magia spectaculoasă a inversiunii https://www.luogu.com.cn/blog/command-block/xuan-ku-fan-yan-mo-shu

Principiul includerii-excluderii Min-Max
https://www.luogu.com.cn/blog/Troverld/Min-Max-Inclusion-and-Exclusion
https://www.luogu.com.cn/blog/command-block/min-max-rong-chi-xiao-ji
https://lnrbhaw.github.io/2019/01/05/Min-Max%E5%AE%B9%E6%96%A5%E5%AD%A6%E4%B9%A0%E7%AC%94%E8%AE%B0/

Inversiunea Lagrange și inversiunea Lagrange extinsă
Demonstrație https://www.cnblogs.com/judge/p/10652738.html
Inversiunea Lagrange pentru polinoame și inversul compoziției https://blog.csdn.net/C20190102/article/details/107279319
Numărarea grafurilor biconexe pe noduri https://www.luogu.com.cn/problem/P5827
Numărarea grafurilor biconexe pe muchii https://www.luogu.com.cn/problem/P5828

FFT divide et impera
todo Notițe despre convoluția semi-online https://www.luogu.com.cn/blog/command-block/ban-zai-xian-juan-ji-xiao-ji
CDQ FFT algoritm O(nlog^2/loglogn) pentru convoluție semi-online https://www.qaq-am.com/cdqFFT/
Problemă șablon https://www.luogu.com.cn/problem/P4721
https://atcoder.jp/contests/abc267/tasks/abc267_h

---

Problemă de început https://atcoder.jp/contests/abc248/tasks/abc248_c
- Soluție cu includere-excludere https://atcoder.jp/contests/abc248/editorial/3818
https://atcoder.jp/contests/abc276/tasks/abc276_g https://atcoder.jp/contests/abc276/editorial/5185
Recurență liniară omogenă cu coeficienți constanți https://www.luogu.com.cn/problem/P4723
Lista de probleme https://zhuanlan.zhihu.com/p/575825170
Lista de probleme https://ac.nowcoder.com/acm/contest/24710#question
https://codeforces.com/problemset/problem/958/F3
todo https://codeforces.com/contest/438/problem/E
todo https://leetcode.cn/contest/hust_1024_2023/problems/kzxnaX/
 https://leetcode.cn/circle/discuss/NEDYEC/ 
 https://oi-wiki.org/math/combinatorics/partition/#%E4%BA%94%E8%BE%B9%E5%BD%A2%E6%95%B0%E5%AE%9A%E7%90%86
 https://leetcode.cn/circle/discuss/Qvv72W/view/DJalmi/
Lista de probleme https://www.luogu.com.cn/training/128735
Lista de probleme https://www.luogu.com.cn/training/1008
Lista de probleme https://www.luogu.com.cn/training/3295
*/

const P = 998244353

func nttPow(x, n int) (res int) {
	res = 1
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			res = res * x % P
		}
		x = x * x % P
	}
	return
}

var omega, omegaInv [31]int // Alocă puțin spațiu suplimentar

func init() {
	const g, invG = 3, 332748118
	for i := 1; i < len(omega); i++ {
		omega[i] = nttPow(g, (P-1)/(1<<i))
		omegaInv[i] = nttPow(invG, (P-1)/(1<<i))
	}
}

type ntt struct {
	n    int
	invN int
}

func newNTT(n int) ntt { return ntt{n, nttPow(n, P-2)} }

// Notă: pentru codul swap de mai jos, o altă implementare inițializează j-ul corespunzător fiecărui i https://blog.csdn.net/Flag_z/article/details/99163939
// Deoarece nu este un bottleneck de performanță, testele arată că impactul asupra performanței este mic
func (t ntt) transform(a, omega []int) {
	for i, j := 0, 0; i < t.n; i++ {
		if i > j {
			a[i], a[j] = a[j], a[i]
		}
		for l := t.n >> 1; ; l >>= 1 {
			j ^= l
			if j >= l {
				break
			}
		}
	}
	for l, li := 2, 1; l <= t.n; l <<= 1 {
		m := l >> 1
		wn := omega[li]
		li++
		for st := 0; st < t.n; st += l {
			b := a[st:]
			for i, w := 0, 1; i < m; i++ {
				d := b[m+i] * w % P
				b[m+i] = (b[i] - d + P) % P
				b[i] = (b[i] + d) % P
				w = w * wn % P
			}
		}
	}
}

func (t ntt) dft(a []int) {
	t.transform(a, omega[:])
}

func (t ntt) idft(a []int) {
	t.transform(a, omegaInv[:])
	for i, v := range a {
		a[i] = v * t.invN % P
	}
}

type poly []int

func (a poly) resize(n int) poly {
	b := make(poly, n)
	copy(b, a)
	return b
}

// Calculează convoluția lui A(x) și B(x)
// c[k] = ∑a[i]*b[k-i], i=0..k
// Dacă calculezi ∑a[i]*b[i], poți inversa b apoi calculează convoluția
// Parametrii de intrare și ieșire sunt coeficienți de la gradul cel mai mic la cel mai mare
// Problemă șablon https://judge.yosupo.jp/problem/convolution_mod
//       https://www.luogu.com.cn/problem/P3803
//       https://www.luogu.com.cn/problem/P1919 
//       https://atcoder.jp/contests/practice2/tasks/practice2_f
func (a poly) conv(b poly) poly {
	n, m := len(a), len(b)
	limit := 1 << bits.Len(uint(n+m-1))
	A := a.resize(limit)
	B := b.resize(limit)
	t := newNTT(limit)
	t.dft(A)
	t.dft(B)
	for i, v := range A {
		A[i] = v * B[i] % P
	}
	t.idft(A)
	return A[:n+m-1]
}

// Calculează convoluția mai multor polinoame
// Parametrii de intrare și ieșire sunt coeficienți de la gradul cel mai mic la cel mai mare
func polyConvNTTs(coefs []poly) poly {
	n := len(coefs)
	if n == 1 {
		return coefs[0]
	}
	return polyConvNTTs(coefs[:n/2]).conv(polyConvNTTs(coefs[n/2:]))
}

func (a poly) reverse() poly {
	slices.Reverse(a)
	return a
}

func (a poly) reverseCopy() poly {
	b := slices.Clone(a)
	slices.Reverse(b)
	return b
}

func (a poly) neg() poly {
	b := make(poly, len(a))
	for i, v := range a {
		if v > 0 {
			b[i] = P - v
		}
	}
	return b
}

func (a poly) add(b poly) poly {
	c := make(poly, len(a))
	for i, v := range a {
		c[i] = (v + b[i]) % P
	}
	return c
}

func (a poly) sub(b poly) poly {
	c := make(poly, len(a))
	for i, v := range a {
		c[i] = (v - b[i] + P) % P
	}
	return c
}

func (a poly) mul(k int) poly {
	k %= P
	b := make(poly, len(a))
	for i, v := range a {
		b[i] = v * k % P
	}
	return b
}

func (a poly) lsh(k int) poly {
	b := make(poly, len(a))
	if k > len(a) {
		return b
	}
	copy(b[k:], a)
	return b
}

func (a poly) rsh(k int) poly {
	b := make(poly, len(a))
	if k > len(a) {
		return b
	}
	copy(b, a[k:])
	return b
}

func (a poly) derivative() poly {
	n := len(a)
	d := make(poly, n)
	for i := 1; i < n; i++ {
		d[i-1] = a[i] * i % P
	}
	return d
}

func (a poly) integral() poly {
	n := len(a)
	s := make(poly, n)
	s[0] = 0 // C
	// Calculează inverși modular liniar, vezi initAllInv din math.go
	inv := make([]int, n)
	inv[1] = 1
	for i := 2; i < n; i++ {
		inv[i] = (P - P/i) * inv[P%i] % P
	}
	for i := 1; i < n; i++ {
		s[i] = a[i-1] * inv[i] % P
	}
	return s
}

// Inversul multiplicativ al polinomului (mod x^n, la fel mai jos)
// Referință https://blog.orzsiyuan.com/archives/Polynomial-Inversion/
// https://oi-wiki.org/math/poly/inv/
// Notă: se poate folosi și metoda Newton
// Problemă șablon https://www.luogu.com.cn/problem/P4238
func (a poly) inv() poly {
	n := len(a)
	m := 1 << bits.Len(uint(n))
	A := a.resize(m)
	invA := make(poly, m)
	invA[0] = nttPow(A[0], P-2)
	for l := 2; l <= m; l <<= 1 {
		ll := l << 1
		b := A[:l].resize(ll)
		iv := invA[:l].resize(ll)
		t := newNTT(ll)
		t.dft(b)
		t.dft(iv)
		for i, v := range iv {
			b[i] = v * (2 - v*b[i]%P + P) % P
		}
		t.idft(b)
		copy(invA, b[:l])
	}
	return invA[:n]
}

// Împărțirea polinoamelor
// https://blog.orzsiyuan.com/archives/Polynomial-Division-and-Modulo/
// https://oi-wiki.org/math/poly/div-mod/
// Problemă șablon https://www.luogu.com.cn/problem/P4512
func (a poly) div(b poly) poly {
	k := len(a) - len(b) + 1
	if k <= 0 {
		return make(poly, 1)
	}
	A := a.reverseCopy().resize(k)
	B := b.reverseCopy().resize(k)
	return A.conv(B.inv())[:k].reverse()
}

// Modulo pentru polinoame
func (a poly) mod(b poly) poly {
	m := len(b)
	return a[:m-1].sub(a.div(b).conv(b)[:m-1])
}

func (a poly) divmod(b poly) (quo, rem poly) {
	m := len(b)
	quo = a.div(b)
	rem = a[:m-1].sub(quo.conv(b)[:m-1])
	return
}

// Radical al polinomului
// Referință https://blog.orzsiyuan.com/archives/Polynomial-Square-Root/
// https://oi-wiki.org/math/poly/sqrt/
// Problemă șablon https://www.luogu.com.cn/problem/P5205
// Problemă șablon (resturi pătratice) https://www.luogu.com.cn/problem/P5277
func (a poly) sqrt() poly {
	const inv2 = (P + 1) / 2
	n := len(a)
	m := 1 << bits.Len(uint(n))
	A := a.resize(m)
	rt := make(poly, m)
	rt[0] = 1
	if a[0] != 1 {
		rt[0] = int(new(big.Int).ModSqrt(big.NewInt(int64(a[0])), big.NewInt(P)).Int64())
		//if 2*rt[0] > P { // Necesar pentru P5277
		//	rt[0] = P - rt[0]
		//}
	}
	for l := 2; l <= m; l <<= 1 {
		ll := l << 1
		b := A[:l].resize(ll)
		r := rt[:l].resize(ll)
		ir := rt[:l].inv().resize(ll)
		t := newNTT(ll)
		t.dft(b)
		t.dft(r)
		t.dft(ir)
		for i, v := range r {
			b[i] = (b[i] + v*v%P) * inv2 % P * ir[i] % P
		}
		t.idft(b)
		copy(rt, b[:l])
	}
	return rt[:n]
}

// Funcția logaritm a polinomului
// https://blog.orzsiyuan.com/archives/Polynomial-Natural-Logarithm/
// https://oi-wiki.org/math/poly/ln-exp/
// Problemă șablon https://www.luogu.com.cn/problem/P4725
func (a poly) ln() poly {
	if a[0] != 1 {
		panic(a[0])
	}
	return a.derivative().conv(a.inv())[:len(a)].integral()
}

// Funcția exponențială a polinomului
// https://blog.orzsiyuan.com/archives/Polynomial-Exponential/
// https://oi-wiki.org/math/poly/ln-exp/
// Problemă șablon https://www.luogu.com.cn/problem/P4726
func (a poly) exp() poly {
	if a[0] != 0 {
		panic(a[0])
	}
	n := len(a)
	m := 1 << bits.Len(uint(n))
	A := a.resize(m)
	e := make(poly, m)
	e[0] = 1
	for l := 2; l <= m; l <<= 1 {
		b := e[:l].ln()
		b[0]--
		for i, v := range b {
			b[i] = (A[i] - v + P) % P
		}
		copy(e, b.conv(e[:l])[:l])
	}
	return e[:n]
}

// Funcția putere a polinomului
// https://blog.orzsiyuan.com/archives/Polynomial-Power/
// https://oi-wiki.org/math/poly/ln-exp/#_5
// Problemă șablon https://www.luogu.com.cn/problem/P5245
// Problemă șablon (a[0] != 1) https://www.luogu.com.cn/problem/P5273
func (a poly) pow(k int) poly {
	n := len(a)
	if k >= n && a[0] == 0 {
		return make(poly, n)
	}
	k1 := k % (P - 1)
	k %= P
	if a[0] == 1 {
		return a.ln().mul(k).exp()
	}
	shift := 0
	for ; shift < n && a[shift] == 0; shift++ {
	}
	if shift*k >= n {
		return make(poly, n)
	}
	a = a.rsh(shift)         // a[0] != 0 (asigură)
	a.mul(nttPow(a[0], P-2)) // a[0] == 1 (normalizează)
	return a.ln().mul(k).exp().mul(nttPow(a[0], k1)).lsh(shift * k)
}

// Funcții trigonometrice pentru polinoame
// Rădăcina unității în sens modular i = w4 = g^((P-1)/4), unde g este rădăcina primitivă a lui P
// https://blog.orzsiyuan.com/archives/Polynomial-Trigonometric-Function/
// https://oi-wiki.org/math/poly/tri-func/
// Problemă șablon https://www.luogu.com.cn/problem/P5264
func (a poly) sincos() (sin, cos poly) {
	if a[0] != 0 {
		panic(a[0])
	}
	const i = 911660635    // pow(g, (P-1)/4)
	const inv2i = 43291859 // pow(2*i, P-2)
	const inv2 = (P + 1) / 2
	e := a.mul(i).exp()
	invE := e.inv()
	sin = e.sub(invE).mul(inv2i)
	cos = e.add(invE).mul(inv2)
	return
}

func (a poly) tan() poly {
	sin, cos := a.sincos()
	return sin.conv(cos.inv())
}

// Funcții trigonometrice inverse pentru polinoame
// https://oi-wiki.org/math/poly/inv-tri-func/
// Problemă șablon https://www.luogu.com.cn/problem/P5265
func (a poly) asin() poly {
	if a[0] != 0 {
		panic(a[0])
	}
	n := len(a)
	b := a.conv(a)[:n].neg()
	b[0] = 1
	return a.derivative().conv(b.sqrt().inv())[:n].integral()
}

func (a poly) acos() poly {
	return a.asin().neg()
}

func (a poly) atan() poly {
	if a[0] != 0 {
		panic(a[0])
	}
	n := len(a)
	b := a.conv(a)[:n]
	b[0] = 1
	return a.derivative().conv(b.inv())[:n].integral()
}

// Inversul compoziției polinomului
// todo https://blog.csdn.net/weixin_43973966/article/details/88998646
//  Problemă șablon https://www.luogu.com.cn/problem/P5809

// todo Diferență de ordin k
// https://chatgpt.com/c/67afdb47-d464-8011-adc1-0f8639d3a546
