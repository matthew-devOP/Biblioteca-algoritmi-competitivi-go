package main

import (
	"bufio"
	. "fmt"
	"io"
	"slices"
	"sort"
)

// https://github.com/EndlessCheng
func runE(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var T, n, m int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &m)
		a := make([]int, n)
		for i := range a {
			Fscan(in, &a[i])
		}
		u1 := (m + 1) / 2 * slices.Min(a)
		u2 := m / n * slices.Max(a)
		ans := sort.Search(min(u1, u2), func(low int) bool {
			// Căutare binară pentru cel mai mic low+1 care nu satisface cerința, astfel obținem cel mai mare low care satisface
			low++
			left := m
			pre := 0
			for i, p := range a {
				k := (low-1)/p + 1 - pre // numărul de operații necesare
				if i == n-1 && k <= 0 {  // ultimul număr satisface deja cerința
					break
				}
				k = max(k, 1)   // trebuie să facem cel puțin 1 pas
				left -= k*2 - 1 // sărim stânga-dreapta
				if left < 0 {
					return true
				}
				pre = k - 1 // numărul din dreapta a fost deja operat k-1 ori
			}
			return false
		})
		Fprintln(out, ans)
	}
}

//func main() { runE(bufio.NewReader(os.Stdin), os.Stdout) }
