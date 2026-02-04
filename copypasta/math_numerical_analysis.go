package copypasta

import (
	"math"
	"math/big"
)

// Analiză Numerică
// https://en.wikipedia.org/wiki/Numerical_analysis

type mathF func(x float64) float64

// Regula lui Simpson 1/3
// https://en.wikipedia.org/wiki/Simpson%27s_rule
// Proces de demonstrație https://phqghume.github.io/2018/05/19/%E8%87%AA%E9%80%82%E5%BA%94%E8%BE%9B%E6%99%AE%E6%A3%AE%E6%B3%95/
func simpson(l, r float64, f mathF) float64 {
	h := (r - l) / 2
	return h * (f(l) + 4*f(l+h) + f(r)) / 3
}

// Dacă nu ești sigur, poți seta și o adâncime maximă de recurență maxDeep
// Procesul de demonstrație pentru 15eps http://www2.math.umd.edu/~mariakc/teaching/adaptive.pdf
func asr(l, r, eps, A float64, f mathF) float64 {
	mid := l + (r-l)/2
	L := simpson(l, mid, f)
	R := simpson(mid, r, f)
	if math.Abs(L+R-A) <= 15*eps {
		return L + R + (L+R-A)/15
	}
	return asr(l, mid, eps/2, L, f) + asr(mid, r, eps/2, R, f)
}

// Integrare Simpson Adaptivă Adaptive Simpson's Rule
// https://en.wikipedia.org/wiki/Adaptive_Simpson%27s_method
// https://oi-wiki.org/math/integral/
// https://cp-algorithms.com/num_methods/simpson-integration.html
// Probleme șablon https://www.luogu.com.cn/problem/P4525 https://www.luogu.com.cn/problem/P4526 https://www.acwing.com/problem/content/3077/
func Asr(a, b, eps float64, f mathF) float64 {
	return asr(a, b, eps, simpson(a, b, f), f)
}

//

// Interpolare polinomială
// https://en.wikipedia.org/wiki/Polynomial_interpolation

// Interpolare Lagrange
// Dat fiind n puncte (xi,yi) pe un polinom (modulo), putem obține un polinom de grad n-1,
// Folosind interpolarea Lagrange, putem calcula valoarea lui f(k) fără a folosi eliminare Gauss
// Complexitate temporală O(n^2)
//
// https://en.wikipedia.org/wiki/Lagrange_polynomial
// https://oi-wiki.org/math/poly/lagrange/
// Discuție scurtă despre câteva metode de interpolare https://www.luogu.com.cn/blog/zhang-xu-jia/ji-zhong-cha-zhi-fang-fa-yang-xie
//
// Problemă șablon https://www.luogu.com.cn/problem/P4781
// todo https://www.luogu.com.cn/problem/P5667
// https://codeforces.com/problemset/problem/1155/E 2200 interactiv, găsirea punctului zero
// https://codeforces.com/problemset/problem/622/F 2600 suma puterilor egale
// https://codeforces.com/problemset/problem/995/F 2700
// https://projecteuler.net/problem=101
func lagrangePolynomialInterpolation(xs, ys []int, k int) (fk int) {
	for i, xi := range xs {
		a, b := 1, 1
		for j, xj := range xs {
			if j != i {
				a = a * (k - xj) % mod  // numărător
				b = b * (xi - xj) % mod // numitor
			}
		}
		fk += a * pow(b, mod-2) % mod * ys[i] % mod // se poate și inițializa a cu ys[i]%mod
	}
	fk = (fk%mod + mod) % mod
	return
}

func lagrangePolynomialInterpolationBig(xs, ys []int, k int) *big.Rat {
	fk := big.NewRat(0, 1)
	for i, xi := range xs {
		a, b := big.NewInt(int64(ys[i])), big.NewInt(1)
		for j, xj := range xs {
			if j != i {
				a.Mul(a, big.NewInt(int64(k-xj)))  // numărător
				b.Mul(b, big.NewInt(int64(xi-xj))) // numitor
			}
		}
		fk.Add(fk, new(big.Rat).SetFrac(a, b))
	}
	return fk
}
