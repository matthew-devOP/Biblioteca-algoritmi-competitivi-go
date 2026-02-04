package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://space.bilibili.com/206214
func CF148E(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	min := func(a, b int) int {
		if a > b {
			return b
		}
		return a
	}
	max := func(a, b int) int {
		if b > a {
			return b
		}
		return a
	}

	var n, m, k, t int
	Fscan(in, &n, &m)
	f := make([]int, m+1)
	for ; n > 0; n-- {
		Fscan(in, &k)
		s := make([]int, k+1) // Sumă de prefixe
		for i := 1; i <= k; i++ {
			Fscan(in, &s[i])
			s[i] += s[i-1]
		}
		mx := make([]int, k+1)
		for i := 1; i <= k; i++ { // Calculează suma maximă de valoare când alegem i obiecte
			for j := 0; j <= i; j++ { // Enumerăm lungimea prefixului
				mx[i] = max(mx[i], s[j]+s[k]-s[k-i+j])
			}
		}
		t = min(t+k, m) // Optimizează limita superioară a buclei
		for c := t; c >= 0; c-- {
			for j := 1; j <= k && j <= c; j++ {
				f[c] = max(f[c], f[c-j]+mx[j])
			}
		}
	}
	Fprint(out, f[m])
}

//func main() { CF148E(os.Stdin, os.Stdout) }
