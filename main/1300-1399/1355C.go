package main

import (
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF1355C(in io.Reader, out io.Writer) {
	var a, b, c, d, ans int64
	Fscan(in, &a, &b, &c, &d)
	const mx int = 1e6 + 5
	sum := [mx]int64{}
	for i := a; i <= b; i++ {
		sum[i+b]++
		sum[i+c+1]--
	}
	for i := 1; i < mx; i++ {
		sum[i] += sum[i-1]
	}
	for i := mx - 1; i > 0; i-- {
		sum[i-1] += sum[i] // În final obținem sum[i] care reprezintă cantitatea de x+y>=i
	}
	for i := c; i <= d; i++ {
		ans += sum[i+1] // Cantitatea de x+y>i
	}
	Fprint(out, ans)
}

//func main() { CF1355C(os.Stdin, os.Stdout) }
