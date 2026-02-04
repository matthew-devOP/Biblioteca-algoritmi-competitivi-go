package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
	"sort"
)

type pair struct{ x, y int }

func gcd(a, b int) int {
	for a != 0 {
		a, b = b%a, a
	}
	return b
}

func frac(a, b int) pair {
	g := gcd(a, b)
	return pair{a / g, b / g}
}

func run(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	solve := func(_case int) (ans int) {
		var n, needs int
		Fscan(in, &n, &needs)
		a := make([]int, n)
		for i := range a {
			Fscan(in, &a[i])
		}
		sort.Ints(a)

		// Taiem fiecare felie in mod egal cu [0,needs-1] taieturi, obtinand [1,needs] felii, dimensiunea tinta finala este cu siguranta una dintre acestea
		mp := map[pair][]int{}
		for i, angle := range a {
			for cut := 1; cut <= needs; cut++ {
				sz := frac(angle, cut)
				mp[sz] = append(mp[sz], i)
			}
		}

		ans = 1e9
		used := make([]bool, n)
		// Pentru fiecare dimensiune tinta, verificam toate feliile >= dimensiunea tinta:
		// Cand dimensiunea feliei este multiplu al dimensiunii tinta, taiand egal k taieturi obtinem k+1 felii valide, altfel k taieturi dau doar k felii valide
		// Inainte de a depasi needs felii, o astfel de felie economiseste practic o taietura
		for sz, ids := range mp {
			x, y, made, cuts := sz.x, sz.y, 0, needs
			for _, i := range ids {
				md := a[i] * y / x
				if made+md <= needs {
					cuts--
				}
				made += md
				used[i] = true
			}
			// Verificam daca feliile ramase pot ajunge la needs felii
			// Fiecare felie poate fi impartita in a[i]/(x/y) = a[i]*y/x bucati
			for i := n - 1; i >= 0 && made < needs && a[i]*y >= x; i-- {
				if !used[i] {
					made += a[i] * y / x
				}
			}
			if made >= needs && cuts < ans {
				ans = cuts
			}
			for _, i := range ids {
				used[i] = false
			}
		}
		return
	}

	var t int
	Fscan(in, &t)
	for _case := 1; _case <= t; _case++ {
		Fprintf(out, "Case #%d: %d\n", _case, solve(_case))
	}
}

func main() { run(os.Stdin, os.Stdout) }
