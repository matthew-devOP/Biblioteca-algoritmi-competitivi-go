package main

import (
	"bufio"
	. "fmt"
	"io"
	"sort"
)

func Sol520C(reader io.Reader, writer io.Writer) {
	in := bufio.NewReader(reader)
	out := bufio.NewWriter(writer)
	defer out.Flush()

	var n int
	var s string
	Fscan(in, &n, &s)

	// Găsind pattern-ul, observăm că pentru AAG unde doar o literă apare cel mai mult, t are doar un caz (AAA);
	// Pentru AAGGT unde m litere apar cu aceeași frecvență maximă, datorită caracteristicii de rotație ciclică, fiecare poziție de potrivire are A și G în număr egal (ambele de două ori),
	// deci nu contează dacă fiecare caracter din t este A sau G pentru rezultatul calculului, astfel răspunsul este pow(m,n).
	cnts := make([]int, 26)
	for _, c := range s {
		cnts[c-'A']++
	}
	sort.Ints(cnts)
	m := int64(0)
	for _, c := range cnts {
		if c == cnts[25] {
			m++
		}
	}
	const mod = int64(1e9 + 7)
	ans := int64(1)
	for ; n > 0; n >>= 1 {
		if n&1 == 1 {
			ans = ans * m % mod
		}
		m = m * m % mod
	}
	Fprintln(out, ans)
}

//func main() {
//	Sol520C(os.Stdin, os.Stdout)
//}
