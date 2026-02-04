package main

import (
	"bufio"
	. "fmt"
	"io"
)

// Abordare 1: deoarece căutăm cel mai lung 11...22...11...22..., putem enumera poziția din mijloc, împărțind în două părți, fiecare fiind 11...22..., rezolvat cu sume prefixe
// astfel complexitatea este O(n^2)
// Abordare 2: problema constă în esență în împărțirea array-ului în 4 părți (11... 22... 11... 22...), deci definim dp[i][j] ca fiind valoarea maximă pentru primele i numere formate în j părți
// o singură parcurgere poate calcula dp[n][4], complexitate O(n)
// referință https://www.luogu.com.cn/problem/solution/CF933A
// abordarea 2 corespunde problemei https://www.acwing.com/problem/content/3552/

// EXTRA: intervalul de date nu este doar [1,2] http://acm.hdu.edu.cn/showproblem.php?pid=6357

// github.com/EndlessCheng/codeforces-go
func CF933A(_r io.Reader, out io.Writer) {
	max := func(a, b int) int {
		if a > b {
			return a
		}
		return b
	}
	in := bufio.NewReader(_r)
	var n int
	Fscan(in, &n)
	a := make([]int, n)
	sum := make([][2]int, n+1)
	for i := range a {
		Fscan(in, &a[i])
		sum[i+1][0] = sum[i][0]
		sum[i+1][1] = sum[i][1]
		sum[i+1][a[i]-1]++
	}
	ans := 0
	for i := range a {
		maxL := 0
		for _, s := range sum[:i+1] {
			maxL = max(maxL, s[0]+sum[i][1]-s[1])
		}
		maxR := 0
		for _, s := range sum[i:] {
			maxR = max(maxR, s[0]-sum[i][0]+sum[n][1]-s[1])
		}
		ans = max(ans, maxL+maxR)
	}
	Fprint(out, ans)
}

func CF933A2(_r io.Reader, out io.Writer) {
	max := func(a, b int) int {
		if a > b {
			return a
		}
		return b
	}
	in := bufio.NewReader(_r)
	var n, v int
	Fscan(in, &n)
	dp := [5]int{}
	for ; n > 0; n-- {
		if Fscan(in, &v); v == 1 {
			dp[1]++
			dp[2] = max(dp[1], dp[2])
			dp[3] = max(dp[2], dp[3]+1)
			dp[4] = max(dp[3], dp[4])
		} else {
			dp[2] = max(dp[1], dp[2]+1)
			dp[3] = max(dp[2], dp[3])
			dp[4] = max(dp[3], dp[4]+1)
		}
	}
	Fprint(out, dp[4])
}

//func main() { CF933A(os.Stdin, os.Stdout) }
