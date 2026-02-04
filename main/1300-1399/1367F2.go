package main

import (
	. "fmt"
	"io"
	"slices"
	"sort"
)

// https://github.com/EndlessCheng
func cf1367F2(in io.Reader, out io.Writer) {
	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		a := make([]int, n)
		for i := range a {
			Fscan(in, &a[i])
		}
		b := slices.Clone(a)
		slices.Sort(b)
		b = slices.Compact(b)

		m := len(b)
		tot := make([]int, m)
		for i, v := range a {
			a[i] = sort.SearchInts(b, v)
			tot[a[i]]++
		}

		// f[v] reprezintă lungimea celei mai lungi subsecvențe care se termină cu valoarea v
		f := make([]int, m)
		// full[v] înregistrează lungimea celei mai lungi subsecvențe care se termină cu un bloc complet de valori v
		// „Bloc complet" înseamnă că subsecvența include toate valorile v din array
		// Această stare are sens doar când toate v-urile au fost parcurse, reprezentând o stare „completă" care poate fi transferată în siguranță la v+1
		full := make([]int, m)
		cnt := make([]int, m)
		for _, v := range a {
			if v > 0 {
				if cnt[v-1] == tot[v-1] {
					f[v] = max(f[v], full[v-1])
				} else {
					f[v] = max(f[v], cnt[v-1])
				}
			}
			f[v]++ // Deși +1 pe baza cnt[v-1] nu este neapărat corect, aceasta nu este soluția optimă
			if cnt[v] > 0 {
				full[v]++
			} else {
				full[v] = f[v]
			}
			cnt[v]++
		}
		Fprintln(out, n-slices.Max(f))
	}
}

//func main() { cf1367F2(bufio.NewReader(os.Stdin), os.Stdout) }
