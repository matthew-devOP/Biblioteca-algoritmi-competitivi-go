package copypasta

import (
	"math"
	"math/bits"
	"slices"
)

/* FFT: Fast Fourier Transform - Transformata Fourier Rapidă
https://en.wikipedia.org/wiki/Fast_Fourier_transform

Explicație video https://www.youtube.com/watch?v=h7apO7q16V0
Traducere chineză https://www.bilibili.com/video/BV1za411F76U/
Referință cod: Învață FFT într-o oră https://zhuanlan.zhihu.com/p/31584464
todo Optimizare https://github.com/atcoder/ac-library/blob/master/atcoder/convolution.hpp
https://www.luogu.com.cn/blog/105254/qian-tan-fft-zong-ft-dao-fft
Bazele polinoamelor: interpolare, aproximare funcții, FFT (Jiang Yanyan) https://www.bilibili.com/video/BV1a14y1M7v1/
De la înmulțirea polinoamelor la FFT http://blog.miskcoo.com/2015/04/polynomial-multiplication-and-fast-fourier-transform
Marsul lung al înmulțirii întregilor by EI https://www.cnblogs.com/Elegia/p/18020040/integer-multiplication
https://codeforces.com/blog/entry/43499 https://codeforces.com/blog/entry/48798
https://oi-wiki.org/math/poly/fft/
https://cp-algorithms.com/algebra/fft.html
https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/FFT.java.html
https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/Polynomial.java.html
Complex FFT is not as bad as you think https://codeforces.com/blog/entry/142860
Potrivirea șirurilor cu FFT https://zhuanlan.zhihu.com/p/267765026
Arrow product: How to enumerate directed graphs https://codeforces.com/blog/entry/115617
Este posibilă conversia bazei numerelor mari în O(nlogn)? https://www.zhihu.com/question/395557989
Înțelegere din perspectiva teoriei informației https://www.zhihu.com/question/394657296/answer/2302858330

todo https://github.com/OI-wiki/gitment/discussions/670#discussioncomment-4496021
 Dacă coeficienții polinomului nu conțin numere complexe, se poate construi polinomul H(x)=F(x)+G(x)i, pune F(x) în partea reală, pune G(x) în partea imaginară, apoi rulează DFT pe H(x), după care ridică H(x) la pătrat, obținând
 H2(x)=F2(x)−G2(x)+2F(x)G(x)i
 Se observă că partea imaginară este produsul polinoamelor, deci rulează IDFT pe H2(x), apoi extrage partea imaginară și împarte la 2, obținând F(x)G(x)
 Astfel este nevoie să rulezi doar 2 FFT-uri, constanta este mai mică (dacă rulezi DFT separat pe F(x) și G(x), apoi le înmulțești, apoi rulezi IDFT, ai nevoie de 3 FFT-uri)
https://www.luogu.com.cn/blog/command-block/fft-xue-xi-bi-ji

Pentru NTT (Transformata Teoretică a Numerelor) și operații cu polinoame vezi math_ntt.go

Problemă șablon https://www.luogu.com.cn/problem/P3803
https://leetcode.cn/problems/multiply-two-polynomials/
todo Derivare formule https://www.luogu.com.cn/problem/P3338 Anecdote https://zhuanlan.zhihu.com/p/349249817
 https://codeforces.com/problemset/problem/993/E
 https://codeforces.com/gym/104081/problem/K
 https://atcoder.jp/contests/abc196/tasks/abc196_f Numărul de nepotriviri în substring
*/

type fft struct {
	n        int
	omega    []complex128
	omegaInv []complex128
}

func newFFT(n int) *fft {
	omega := make([]complex128, n)
	omegaInv := make([]complex128, n)
	for i := range omega {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(n))
		omega[i] = complex(cos, sin)
		omegaInv[i] = complex(cos, -sin)
	}
	return &fft{n, omega, omegaInv}
}

// Notă: pentru codul swap de mai jos, o altă implementare inițializează j-ul corespunzător fiecărui i https://blog.csdn.net/Flag_z/article/details/99163939
func (t *fft) transform(a, omega []complex128) {
	n := t.n
	for i, j := 0, 0; i < n; i++ {
		if i > j { // Garantează că aceeași pereche de elemente se schimbă o singură dată
			a[i], a[j] = a[j], a[i]
		}
		for l := n / 2; ; l /= 2 {
			j ^= l
			if j >= l {
				break
			}
		}
	}
	for l := 2; l <= n; l *= 2 {
		m := l / 2
		for st := 0; st < n; st += l {
			b := a[st:]
			for i := range m {
				v := omega[n/l*i] * b[m+i]
				b[m+i] = b[i] - v
				b[i] += v
			}
		}
	}
}

func (t *fft) dft(a []complex128) {
	t.transform(a, t.omega)
}

func (t *fft) idft(a []complex128) {
	t.transform(a, t.omegaInv)
	cn := complex(float64(t.n), 0)
	for i := range a {
		a[i] /= cn
	}
}

// Calculează produsul (convoluția) a două polinoame A(x) și B(x)
// Polinomul rezultat C(x), unde coeficientul lui x^k este
//     c[k] = ∑a[i]*b[k-i], i=0~k
// Parametrii de intrare și ieșire sunt coeficienți de la gradul cel mai mic la cel mai mare
//
// EXTRA: Calculează autoconvoluția pentru array-ul de frecvențe F(x) al array-ului arr,
//        Rezultatul G(x) reprezintă numărul de moduri în care două numere din arr au suma x
//        Atenție: când x este par, (x/2,x/2) este numărat de două ori, și (a,b) și (b,a) sunt numărate de două ori
// https://atcoder.jp/contests/abc392/tasks/abc392_g
// https://leetcode.cn/problems/valid-triangle-number/
// https://leetcode.cn/problems/3sum-with-multiplicity/
// https://leetcode.cn/problems/3sum-smaller/
//
// Pentru produsul scalar al ferestrei glisante, vezi mai jos
func polyConvFFT(a, b []int) []int {
	n, m := len(a), len(b)
	limit := 1 << bits.Len(uint(n+m-1))
	A := make([]complex128, limit)
	for i, v := range a {
		A[i] = complex(float64(v), 0)
	}
	B := make([]complex128, limit)
	for i, v := range b {
		B[i] = complex(float64(v), 0)
	}

	t := newFFT(limit)
	t.dft(A)
	t.dft(B)
	for i := range A {
		A[i] *= B[i]
	}
	t.idft(A)

	conv := make([]int, n+m-1)
	for i := range conv {
		conv[i] = int(math.Round(real(A[i]))) // % mod
	}
	return conv
}

// Produsul scalar al ferestrei glisante, folosit frecvent pentru potrivirea șirurilor
// Pentru fiecare subarray continuu de lungime len(b) din a, calculează produsul scalar între subarray și b: c[i]
// Adică calculează c[i] = ∑a[i+j]*b[j], j=0~m-1
// Metodă: inversează b apoi calculează convoluția
// EXTRA: XOR fereastră glisantă 0-1, folosește identitatea a^b = a+b - (a&b)*2 pentru a transforma în adunare (sumă prefix) și înmulțire (convoluție)
// https://atcoder.jp/contests/abc196/tasks/abc196_f 2274=CF2431 字符串部分匹配
// https://codeforces.com/problemset/problem/528/D 2500
// https://codeforces.com/problemset/problem/827/E 2700
// LC835 https://leetcode.cn/problems/image-overlap/
// LC3078 https://leetcode.cn/problems/match-alphanumerical-pattern-in-matrix-i/ （会员题）
func slidingWindowDotProduct(a, b []int) []int {
	b = slices.Clone(b) // Evită modificarea array-ului original
	slices.Reverse(b)
	c := polyConvFFT(a, b)
	return c[len(b)-1 : len(a)]
}

// Calculează convoluția mai multor polinoame folosind divide et impera
// Parametrii de intrare și ieșire sunt coeficienți de la gradul cel mai mic la cel mai mare
// https://codeforces.com/contest/958/problem/F3 Numărul de subseturi distincte de mărime k dintr-un multiset
func polyConvFFTs(coefs [][]int) []int {
	n := len(coefs)
	if n == 1 {
		return coefs[0]
	}
	return polyConvFFT(polyConvFFTs(coefs[:n/2]), polyConvFFTs(coefs[n/2:]))
}

// Pentru NTT și mai multe operații cu polinoame vezi math_ntt.go
// Dacă problema nu necesită modulo, dar garantează răspunsul < mod, poți folosi NTT pentru viteză
// Comparație eficiență (go 1.20.6)
// FFT 789ms https://atcoder.jp/contests/abc196/submissions/62740907
// NTT 584ms https://atcoder.jp/contests/abc196/submissions/62740827
