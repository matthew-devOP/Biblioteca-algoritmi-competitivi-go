package main

import (
	"bufio"
	. "fmt"
	"io"
	"strings"
)

// github.com/EndlessCheng/codeforces-go
func CF1493E(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var n int
	var l, r string
	Fscan(in, &n, &l, &r)
	if l[0] != r[0] {
		Fprint(out, strings.Repeat("1", n))
		return
	}
	// Metodă de verificare r-l > 1 fără bigint
	// Metoda constă în găsirea primului bit diferit și verificarea că ulterior nu este cazul l=011...1, r=100...0
	// În acest caz r-l > 1 este adevărat
	i := 0
	for ; i < n; i++ {
		if r[i] == '1' && l[i] == '0' {
			break
		}
	}
	for i++; i < n; i++ {
		if r[i] == '1' || l[i] == '0' {
			Fprint(out, r[:n-1]+"1")
			return
		}
	}
	Fprint(out, r)
}

//func main() { CF1493E(os.Stdin, os.Stdout) }
