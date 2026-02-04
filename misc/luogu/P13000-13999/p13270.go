package main

import (
	. "fmt"
	"io"
)

// https://space.bilibili.com/206214
func p13270(in io.Reader, out io.Writer) {
	var n int
	var s string
	Fscan(in, &n, &s)
	s += s
	// Dacă vrem să returnăm un șir diferit de original, inițializăm i=1, j=2
	i := 0
	for j := 1; j < n; {
		// Comparație brută: începând cu i e mai mic lexicografic sau începând cu j?
		// Dacă sunt egale continuăm, maxim n iterații (dacă n iterații, toate literele sunt identice)
		k := 0
		for k < n && s[i+k] == s[j+k] {
			k++
		}
		if k >= n {
			break
		}

		if s[i+k] < s[j+k] { // schimbă în > pentru cel mai mare lexicografic
			// începând de la i e mai mic decât de la j, eliminăm j
			// în plus:
			// începând de la i+1 e mai mic decât de la j+1, deci j+1 nu poate fi răspuns, eliminat
			// începând de la i+2 e mai mic decât de la j+2, deci j+2 nu poate fi răspuns, eliminat
			// ...
			// începând de la i+k e mai mic decât de la j+k, deci j+k nu poate fi răspuns, eliminat
			// deci următoarea poziție "posibil răspuns" este j+k+1
			j += k + 1
		} else {
			// începând de la j e mai mic decât de la i, actualizăm i=j
			// în plus:
			// începând de la j+1 e mai mic decât de la i+1, deci i+1 nu poate fi răspuns, eliminat
			// începând de la j+2 e mai mic decât de la i+2, deci i+2 nu poate fi răspuns, eliminat
			// ...
			// începând de la j+k e mai mic decât de la i+k, deci i+k nu poate fi răspuns, eliminat
			// deci sărim j la i+k+1, dar poate fi mai mic decât j+1, luăm max cu j+1
			// în concluzie, următoarea poziție "posibil răspuns" este max(j+1,i+k+1)
			i, j = j, max(j, i+k)+1
		}
		// de fiecare dată fie eliminăm k+1 poziții legate de i (maxim n astfel), fie k+1 poziții legate de j (maxim n astfel)
		// deci bucla pentru k de mai sus, ∑k <= 2n, deci bucla dublă are complexitate totală O(n)
	}
	Fprintf(out, "%s", s[i:i+n])
}

//func main() { p13270(bufio.NewReader(os.Stdin), os.Stdout) }
