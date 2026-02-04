package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1144G(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var n int
	Fscan(in, &n)
	a := make([]int, n+1)
	for i := range n {
		Fscan(in, &a[i])
	}

	inc, dec := -1, int(1e9)
	for i, v := range a[:n] {
		// Daca a[i+1] > v, punem v in secventa crescatoare astfel incat a[i+1] are inca o sansa sa intre in crescatoare (deoarece a[i+1] > v = noul last_inc),
		// Daca punem v in descrescatoare, atunci a[i+1] ar putea sa nu intre nici in descrescatoare (depinde de last_dec), deci de obicei este mai avantajos sa punem v in crescatoare
		// Daca a[i+1] <= v, urmatorul element nu poate intra in secventa crescatoare cu v ca last,
		// dar poate intra in secventa descrescatoare cu v ca last; deci este mai potrivit sa punem v in descrescatoare
		if v > inc && (v >= dec || v < a[i+1]) {
			inc = v
			a[i] = 0
		} else if v < dec {
			dec = v
			a[i] = 1
		} else {
			Fprint(out, "NO")
			return
		}
	}

	Fprintln(out, "YES")
	for _, v := range a[:n] {
		Fprint(out, v, " ")
	}
}

//func main() { cf1144G(bufio.NewReader(os.Stdin), os.Stdout) }
