package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
)

func run(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	solve := func(_case int) {
		var r, s int
		Fscan(in, &r, &s)
		ans := (r*(s-1) + 1) / 2
		Fprintln(out, ans)
		a := make([]int, 0, r*s)
		for i := 0; i < s; i++ {
			for j := 1; j <= r; j++ {
				a = append(a, j)
			}
		}
		n := len(a)
		for ; ans > 0; ans-- {
			for i := 1; i < n; i++ {
				// Elemente adiacente diferite, notam aceasta pereche ca (w,v)
				if v := a[i]; v != a[i-1] {
					st := i
					for i++; i < n && a[i] == v; i++ {
					}
					found := false
					for j := i; j < n; j++ {
						// Gasim pozitia urmatoarei perechi (w,v), simulam schimbarea
						if a[j] == v {
							found = true
							Fprintln(out, i, j-i)
							a = append(append(append([]int{}, a[i:j]...), a[:i]...), a[j:]...)
							break
						}
					}
					// Daca nu gasim, schimbam direct cu restul
					if !found {
						Fprintln(out, st, n-st)
					}
					break
				}
			}
		}
	}

	var t int
	Fscan(in, &t)
	for _case := 1; _case <= t; _case++ {
		Fprintf(out, "Case #%d: ", _case)
		solve(_case)
	}
}

func main() { run(os.Stdin, os.Stdout) }
