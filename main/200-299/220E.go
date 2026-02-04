package main

import (
	. "fmt"
	"io"
	"slices"
	"sort"
)

// https://github.com/EndlessCheng
type fenwick20 []int

func (f fenwick20) update(i, val int) {
	for ; i < len(f); i += i & -i {
		f[i] += val
	}
}

// Suma intervalului [1,i]
func (f fenwick20) sum(i int) (res int) {
	for ; i > 0; i &= i - 1 {
		res += f[i]
	}
	return
}

func cf220E(in io.Reader, out io.Writer) {
	var n, k, ans int
	Fscan(in, &n, &k)
	a := make([]int, n)
	for i := range a {
		Fscan(in, &a[i])
	}

	b := slices.Clone(a)
	slices.Sort(b)
	b = slices.Compact(b)
	m := len(b)

	// Calculează inversiunile fără ștergere (scadem direct din k)
	suf := make(fenwick20, m+1)
	for i := n - 1; i >= 0; i-- {
		a[i] = sort.SearchInts(b, a[i]) + 1 // Discretizare
		k -= suf.sum(a[i] - 1)
		suf.update(a[i], 1)
	}

	pre := make(fenwick20, m+1)
	l := 0
	for r := 1; r < n; r++ {
		// Șterge a[r-1] din sufix, anulează inversiunile (inversiunile lui a[r-1] cu pre și suf)
		suf.update(a[r-1], -1)
		k += l - pre.sum(a[r-1]) + suf.sum(a[r-1]-1)
		for l < r {
			// Încercăm să adăugăm a[l] la prefix
			inv := l - pre.sum(a[l]) + suf.sum(a[l]-1)
			if inv > k { // Prea multe inversiuni, nu se poate adăuga
				break
			}
			// După adăugare, numărul total de inversiuni <= k, deci (l,r) îndeplinește cerința
			k -= inv
			pre.update(a[l], 1)
			l++
		}
		// Când capătul drept este r, capătul stâng poate fi 0,1,...,l-1, în total l valori
		ans += l
	}
	Fprint(out, ans)
}

//func main() { cf220E(bufio.NewReader(os.Stdin), os.Stdout) }
