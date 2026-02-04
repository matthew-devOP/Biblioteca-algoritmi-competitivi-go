package main

import (
	"bufio"
	. "fmt"
	"io"
	"slices"
)

// https://space.bilibili.com/206214
const mod487 = 998244353

func pow487(x, n int) int {
	res := 1
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			res = res * x % mod487
		}
		x = x * x % mod487
	}
	return res
}

func berlekampMassey487(a []int) (coef []int) {
	var preC []int
	preI, preD := -1, 0
	for i, v := range a {
		// d = a[i] - valoarea calculată de formula de recurență
		d := v
		for j, c := range coef {
			d = (d - c*a[i-1-j]) % mod487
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
		oldSz := len(coef)
		sz := bias + len(preC)
		var tmp []int
		if sz > oldSz { // formula de recurență s-a lungit
			tmp = slices.Clone(coef)
			coef = slices.Grow(coef, sz-oldSz)[:sz]
		}

		// Eroarea anterioară ne spune că preD = a[preI] - sum_j preC[j]*a[preI-1-j]
		// Acum a[i] = sum_j coef[j]*a[i-1-j] + d
		// Combinând: a[i] = sum_j coef[j]*a[i-1-j] + d/preD * (a[preI] - sum_j preC[j]*a[preI-1-j])
		// Coeficientul lui a[preI] este d/preD la poziția bias-1 = i-preI-1
		// Notă: datele înainte de preI respectă formula veche, adică a[(<preI)] = sum_j preC[j]*a[(<preI)-1-j]
		//       Pentru noua formulă, fiecare formulă înainte de i adaugă d/preD * (a[(<preI)] - sum_j preC[j]*a[(<preI)-1-j]) = d/preD * 0 = 0, deci respectă și noua formulă
		delta := d * pow487(preD, mod487-2) % mod487
		coef[bias-1] = (coef[bias-1] + delta) % mod487
		for j, c := range preC {
			coef[bias+j] = (coef[bias+j] - delta*c) % mod487
		}

		if sz > oldSz {
			preC = tmp
			preI, preD = i, d
		}
	}

	// După calcul, coef poate avea 0 la sfârșit, nu le putem elimina
	// De ex, secvența {1,2,4,2,4,2,4,...} are coeficienți [0,1,0], reprezentând f_n = 0*f_{n-1} + f_{n-2} + 0*f_{n-3} = f_{n-2} (n>=3)
	// Dacă eliminăm 0 de la sfârșit, devine [0,1], reprezentând f_n = 0*f_{n-1} + f_{n-2} = f_{n-2} (n>=2)
	// Pare la fel, dar secvența calculată e greșită {1,2,1,2,1,2,...}

	// Ajustează numerele negative la valori non-negative (opțional)
	for i, c := range coef {
		coef[i] = (c + mod487) % mod487
	}

	return
}

func kitamasa487(a, coef []int, n int) (ans int) {
	defer func() { ans = (ans%mod487 + mod487) % mod487 }()
	if n < len(a) {
		return a[n]
	}

	k := len(coef)
	if k == 0 {
		return
	}
	if k == 1 {
		return a[0] * pow487(coef[0], n)
	}

	// De ex, f(4) = 3*f(2) + 2*f(1) + f(0)
	// sau f(n) = 3*f(n-2) + 2*f(n-3) + f(n-4)
	// atunci f(8) = 3*f(6) + 2*f(5) + f(4)
	// unde f(5) = 3*f(3) + 2*f(2) + f(1)
	//           = 3*(exprimat cu f(2) f(1) f(0)) + 2*f(2) + f(1)
	// similar pentru f(6)
	// astfel putem exprima f(8) cu f(2) f(1) f(0), adică a[2] a[1] a[0]
	mul := func(a, b []int) []int {
		c := make([]int, k)
		for _, v := range a {
			for j, w := range b {
				c[j] = (c[j] + v*w) % mod487
			}
			// Calculează in-place următorii coeficienți, ex cunoscând coeficienții lui f(4), calculăm pentru f(5)
			bk := b[k-1]
			for i := k - 1; i > 0; i-- {
				b[i] = (b[i-1] + bk*coef[i]) % mod487
			}
			b[0] = bk * coef[0] % mod487
		}
		return c
	}

	// Calculează resC pentru a exprima f(n) = recC[k-1] * a[k-1] + recC[k-2] * a[k-2] + ... + resC[0] + a[0]
	resC := make([]int, k)
	resC[0] = 1
	c := make([]int, k)
	c[1] = 1
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			resC = mul(c, resC)
		}
		c = mul(c, slices.Clone(c))
	}

	for i, c := range resC {
		ans = (ans + c*a[i]) % mod487
	}
	return
}

func p5487(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var n, m int
	Fscan(in, &n, &m)
	a := make([]int, n)
	for i := range a {
		Fscan(in, &a[i])
	}

	coef := berlekampMassey487(a)
	for _, v := range coef {
		Fprint(out, v, " ")
	}
	Fprintln(out)

	slices.Reverse(coef)
	Fprint(out, kitamasa487(a, coef, m))
}

//func main() { p5487(bufio.NewReader(os.Stdin), os.Stdout) }
