package main

import (
	. "fmt"
	"io"
	"slices"
)

// https://space.bilibili.com/206214
const mod364 = 1_000_000_007

func pow364(x, n int) int {
	res := 1
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			res = res * x % mod364
		}
		x = x * x % mod364
	}
	return res
}

func kitamasa(coef, a []int, n int) (ans int) {
	defer func() { ans = (ans%mod364 + mod364) % mod364 }()
	if n < len(a) {
		return a[n]
	}

	k := len(coef)
	if k == 0 {
		return
	}
	if k == 1 {
		return a[0] * pow364(coef[0], n)
	}

	// Cunoscând coeficienții a pentru f(n) și b pentru f(m)
	// Calculează și returnează coeficienții c pentru f(n+m)
	compose := func(a, b []int) []int {
		c := make([]int, k)
		for _, v := range a {
			// Acumulează coeficienții lui a[i] * f(m+i)
			for j, w := range b {
				c[j] = (c[j] + v*w) % mod364
			}
			// De la f(m+i) la f(m+i+1)
			bk1 := b[k-1]
			for j := k - 1; j > 0; j-- {
				b[j] = (b[j-1] + bk1*coef[j]) % mod364
			}
			b[0] = bk1 * coef[0] % mod364
		}
		return c
	}

	// Calculează resC pentru a exprima f(n) = resC[k-1] * a[k-1] + resC[k-2] * a[k-2] + ... + resC[0] * a[0]
	resC := make([]int, k)
	resC[0] = 1
	c := make([]int, k)
	c[1] = 1
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			resC = compose(c, resC)
		}
		c = compose(c, slices.Clone(c))
	}

	for i, c := range resC {
		ans = (ans + c*a[i]) % mod364
	}
	return
}

func berlekampMassey(a []int) (coef []int) {
	var preC []int
	preI, preD := -1, 0
	for i, v := range a {
		// d = a[i] - valoarea calculată de formula de recurență
		d := v
		for j, c := range coef {
			d = (d - c*a[i-1-j]) % mod364
		}
		if d == 0 { // formula de recurență e corectă
			continue
		}

		// Prima eroare, inițializează coef cu i+1 zerouri
		if preI < 0 {
			coef = make([]int, i+1)
			preI, preD = i, d
			continue
		}

		bias := i - preI
		oldLen := len(coef)
		newLen := bias + len(preC)
		var tmp []int
		if newLen > oldLen { // formula de recurență s-a lungit
			tmp = slices.Clone(coef)
			coef = slices.Grow(coef, newLen-oldLen)[:newLen] // coef.resize(newLen)
		}

		// Eroarea istorică: preD = a[preI] - sum_j preC[j]*a[preI-1-j]
		// Acum a[i] = sum_j coef[j]*a[i-1-j] + d
		// Combinând: a[i] = sum_j coef[j]*a[i-1-j] + d/preD * (a[preI] - sum_j preC[j]*a[preI-1-j])
		// Coeficientul lui a[preI] este d/preD la poziția bias-1 = i-preI-1
		// Notă: datele înainte de preI respectă formula veche, adică a[(<preI)] = sum_j preC[j]*a[(<preI)-1-j]
		//       Pentru noua formulă, fiecare formulă înainte de i adaugă d/preD * (a[(<preI)] - sum_j preC[j]*a[(<preI)-1-j]) = d/preD * 0 = 0, deci respectă și noua formulă
		delta := d * pow364(preD, mod364-2) % mod364
		coef[bias-1] = (coef[bias-1] + delta) % mod364
		for j, c := range preC {
			coef[bias+j] = (coef[bias+j] - delta*c) % mod364
		}

		if newLen > oldLen {
			preC = tmp
			preI, preD = i, d
		}
	}

	// După calcul, coef poate avea 0 la sfârșit, nu le putem elimina
	// De ex, secvența (1,2,4,2,4,2,4,...) are coeficienți [0,1,0], reprezentând f(n) = 0*f(n-1) + 1*f(n-2) + 0*f(n-3) = f(n-2)   (n >= 3)
	// Dacă eliminăm 0 de la sfârșit, devine [0,1], reprezentând f(n) = 0*f(n-1) + f(n-2) = f(n-2)   (n >= 2)
	// Pare la fel, dar secvența calculată e greșită (1,2,1,2,1,2,...)

	// Pentru găsirea manuală a pattern-ului
	for i, c := range coef {
		if c < -mod364/2 {
			c += mod364
		} else if c > mod364/2 {
			c -= mod364
		}
		coef[i] = c
	}

	return
}

func guessNth(a []int, n int) int {
	coef := berlekampMassey(a)
	slices.Reverse(coef)
	return kitamasa(coef, a, n)
}

func p5364(in io.Reader, out io.Writer) {
	var n, k int
	Fscan(in, &n, &k)
	a := []int{}
	s := 0
	for i := 1; i <= k*2+2; i++ {
		a = append(a, (s+pow364(i, k))%mod364)
		s = (s + a[len(a)-1]) % mod364
	}
	Fprint(out, guessNth(a, n-1))
}

//func main() { p5364(bufio.NewReader(os.Stdin), os.Stdout) }
