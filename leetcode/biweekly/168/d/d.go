package main

import "slices"

// https://space.bilibili.com/206214
func countCoprime1(mat [][]int) int {
	const mod = 1_000_000_007
	mx := 0
	for _, row := range mat {
		mx = max(mx, slices.Max(row))
	}

	m := len(mat)
	memo := make([][]int, m)
	for i := range memo {
		memo[i] = make([]int, mx+1)
		for j := range memo[i] {
			memo[i][j] = -1 // -1 înseamnă că nu a fost calculat
		}
	}
	var dfs func(int, int) int
	dfs = func(i, g int) (res int) {
		if i < 0 {
			if g == 1 {
				return 1
			}
			return
		}
		p := &memo[i][g]
		if *p != -1 { // deja calculat
			return *p
		}
		for _, x := range mat[i] {
			res += dfs(i-1, gcd(g, x))
		}
		res %= mod
		*p = res // memorizare
		return
	}
	return dfs(m-1, 0)
}

func countCoprime2(mat [][]int) int {
	const mod = 1_000_000_007
	mx := 0
	for _, row := range mat {
		mx = max(mx, slices.Max(row))
	}

	m := len(mat)
	f := make([][]int, m+1)
	for i := range f {
		f[i] = make([]int, mx+1)
	}
	f[0][1] = 1
	for i, row := range mat {
		for g := 0; g <= mx; g++ {
			res := 0
			for _, x := range row {
				res += f[i][gcd(g, x)]
			}
			f[i+1][g] = res % mod
		}
	}
	return f[m][0]
}

func gcd(a, b int) int {
	for a != 0 {
		a, b = b%a, a
	}
	return b
}

const maxVal = 151

var divisors [maxVal][]int

func init() {
	for i := 1; i < maxVal; i++ {
		for j := i; j < maxVal; j += i {
			divisors[j] = append(divisors[j], i)
		}
	}
}

func countCoprime(mat [][]int) int {
	const mod = 1_000_000_007
	// preprocesare numărul de divizori pentru fiecare rând
	divisorCnt := make([][]int, len(mat))
	mx := 0
	for i, row := range mat {
		rowMax := slices.Max(row)
		mx = max(mx, rowMax)
		divisorCnt[i] = make([]int, rowMax+1)
		for _, x := range row {
			for _, d := range divisors[x] {
				divisorCnt[i][d]++
			}
		}
	}

	cntGcd := make([]int, mx+1)
	for i := mx; i > 0; i-- {
		// numărul de moduri de a alege un multiplu de i din fiecare rând
		res := 1
		for _, cnt := range divisorCnt {
			if i >= len(cnt) || cnt[i] == 0 {
				res = 0
				break
			}
			res = res * cnt[i] % mod // principiul înmulțirii
		}

		for j := i; j <= mx; j += i {
			res -= cntGcd[j] // atenție, aici avem scădere, res poate deveni negativ
		}

		cntGcd[i] = res % mod
	}
	return (cntGcd[1] + mod) % mod // asigură că rezultatul este nenegativ
}
