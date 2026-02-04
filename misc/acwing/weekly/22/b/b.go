package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
	"sort"
)

// github.com/EndlessCheng/codeforces-go
func run(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var n, k, x, y int
	Fscan(in, &n, &k)
	r := make([]int, n)
	rs := make([][]int, n)
	for i := range r {
		Fscan(in, &r[i])
	}
	for ; k > 0; k-- {
		Fscan(in, &x, &y)
		x--
		y--
		rs[x] = append(rs[x], r[y]) // Stochează puterea de luptă a războinicilor aflați în conflict cu fiecare războinic
		rs[y] = append(rs[y], r[x])
	}

	// Sortare
	for _, r := range rs {
		sort.Ints(r)
	}
	sortedR := append([]int(nil), r...)
	sort.Ints(sortedR)

	// Căutare binară pentru a obține numărul de războinici cu putere de luptă mai mică decât a acestui războinic, și numărul dintre aceștia care sunt în conflict cu acest războinic, diferența este răspunsul
	for i, v := range r {
		Fprint(out, sort.SearchInts(sortedR, v)-sort.SearchInts(rs[i], v), " ")
	}
}

func main() { run(os.Stdin, os.Stdout) }
