package main

import (
	"bufio"
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF763B(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	Fprintln(out, "YES")
	var n, x1, y1, x2, y2 int
	for Fscan(in, &n); n > 0; n-- {
		Fscan(in, &x1, &y1, &x2, &y2)
		// Se garanteaza ca (x1,y1) este coltul stanga-sus
		// Deoarece toate laturile sunt impare, coordonatele x si y ale coltului stanga-sus al dreptunghiurilor adiacente au cu siguranta paritati diferite, deci se poate colora dupa paritate
		Fprintln(out, x1&1*2+y1&1+1)
	}
}

//func main() { CF763B(os.Stdin, os.Stdout) }
