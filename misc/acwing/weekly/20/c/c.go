package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
)

// github.com/EndlessCheng/codeforces-go
func run(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	var n int
	Fscan(in, &n)
	a := make([]int, n)
	for i := range a {
		Fscan(in, &a[i])
	}
	// Combină blocurile consecutive de aceeași culoare într-un singur bloc, astfel încât la calcularea tranziției de mai jos, să garantăm că culoarea intervalului sursă de tranziție diferă de culoarea capetelor intervalului curent
	k := 0
	for _, w := range a[1:] {
		if a[k] != w {
			k++
			a[k] = w
		}
	}

	// dp[l][r] reprezintă numărul minim de operații pentru a face ca intervalul [l,r] să aibă aceeași culoare
	dp := make([][]int, k+1)
	for i := range dp {
		dp[i] = make([]int, k+1)
	}
	for sz := 1; sz <= k; sz++ {
		for l, r := 0, sz; r <= k; r++ {
			if a[l] == a[r] { // Dacă l și r au aceeași culoare, se poate face tranziția din intervalul [l+1,r-1], colorat în culoarea lui l
				dp[l][r] = dp[l+1][r-1] + 1
			} else { // Dacă l și r au culori diferite, se ia o decizie: colorează în culoarea lui l sau în culoarea lui r, ia minimul
				dp[l][r] = min(dp[l+1][r], dp[l][r-1]) + 1
			}
			l++
		}
	}
	Fprint(out, dp[0][k])
}

func main() { run(os.Stdin, os.Stdout) }

func min(a, b int) int {
	if a > b {
		return b
	}
	return a
}
