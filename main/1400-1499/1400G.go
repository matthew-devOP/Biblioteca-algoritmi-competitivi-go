package main

import (
	. "fmt"
	"io"
	"math/bits"
)

func cf1400G(in io.Reader, out io.Writer) {
	const mod = 998244353
	pow := func(x, n int) int {
		x %= mod
		res := 1 % mod
		for ; n > 0; n /= 2 {
			if n%2 > 0 {
				res = res * x % mod
			}
			x = x * x % mod
		}
		return res
	}
	var n, m int
	Fscan(in, &n, &m)

	// Șablon pentru numere combinatoriale
	F := make([]int, n+1)
	F[0] = 1
	for i := 1; i <= n; i++ {
		F[i] = F[i-1] * i % mod
	}
	invF := make([]int, n+1)
	invF[n] = pow(F[n], mod-2)
	for i := n; i > 0; i-- {
		invF[i-1] = invF[i] * i % mod
	}
	C := func(n, k int) int {
		if k < 0 || k > n {
			return 0
		}
		return F[n] * invF[k] % mod * invF[n-k] % mod
	}

	// Citire + calcul diferențe
	a := make([]struct{ l, r int }, n+1)
	diff := make([]int, n+2)
	for i := 1; i <= n; i++ {
		Fscan(in, &a[i].l, &a[i].r)
		diff[a[i].l]++
		diff[a[i].r+1]--
	}
	ban := make([]struct{ x, y int }, m)
	for i := range ban {
		Fscan(in, &ban[i].x, &ban[i].y)
	}

	// Calculăm sumele prefix
	sum := make([][41]int, n+1)
	cnt := 0
	for i := 1; i <= n; i++ {
		cnt += diff[i]
		for j := 0; j < 41; j++ {
			sum[i][j] = (sum[i-1][j] + C(cnt-j, i-j)) % mod
		}
	}

	// Principiul Includerii-Excluderii
	ans := sum[n][0]
	has := make([]uint, n+1)
	for i := uint(1); i < 1<<m; i++ {
		l, r, k := 1, n, 0
		for j := i; j > 0; j &= j - 1 {
			p := ban[bits.TrailingZeros(j)]
			// Calculăm intersecția intervalelor
			l = max(l, a[p.x].l, a[p.y].l)
			r = min(r, a[p.x].r, a[p.y].r)
			// Calculăm câte persoane sunt
			if has[p.x] != i {
				has[p.x] = i // Timestamp, astfel evităm folosirea unei tabele hash
				k++
			}
			if has[p.y] != i {
				has[p.y] = i
				k++
			}
		}
		if r < l {
			continue
		}
		res := sum[r][k] - sum[l-1][k]
		if bits.OnesCount(i)%2 > 0 {
			res = -res
		}
		ans += res
	}
	Fprint(out, (ans%mod+mod)%mod) // Asigurăm că răspunsul este non-negativ
}

//func main() { cf1400G(bufio.NewReader(os.Stdin), os.Stdout) }
