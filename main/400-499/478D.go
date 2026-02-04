package main

import (
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF478D(in io.Reader, out io.Writer) {
	const mod int = 1e9 + 7
	max := func(a, b int) int {
		if a > b {
			return a
		}
		return b
	}

	var r, g, ans int
	Fscan(in, &r, &g)
	h := 1
	for ; (h+1)*(h+2)/2 <= r+g; h++ {
	}
	dp := make([]int, r+1)
	dp[0] = 1
	for i := 1; i <= h; i++ {
		for j := r; j >= i; j-- {
			dp[j] = (dp[j] + dp[j-i]) % mod
		}
	}
	// acum dp[i] reprezintă numărul de moduri de a construi h nivele folosind i blocuri roșii
	// pentru a asigura că numărul de blocuri verzi folosite nu depășește g, i nu poate fi mai mic decât max(0, h*(h+1)/2-g)
	for _, v := range dp[max(0, h*(h+1)/2-g):] {
		ans = (ans + v) % mod
	}
	Fprint(out, ans)
}

//func main() { CF478D(os.Stdin, os.Stdout) }
