package main

import (
	. "fmt"
	"io"
	"os"
)

/*

Consideră care valori ale $n$ conduc la o înfrângere sigură pentru primul jucător.

Dacă luăm în considerare doar scoaterea a $1$ și $2$ pietre, atunci dacă $n$ este multiplu de $3$, primul jucător scoate $x$ pietre, al doilea jucător poate scoate $3-x$ pietre, astfel pietrele rămase sunt încă un multiplu de $3$, deci primul jucător pierde sigur; dacă $n$ nu este multiplu de $3$, primul jucător poate transforma numărul de pietre într-un multiplu de $3$, astfel al doilea jucător pierde sigur, primul jucător câștigă sigur.

Apoi considerăm $k$. Discuția de mai sus ne inspiră să discutăm relația dintre $k$ și $3$:

- Dacă $k$ nu este multiplu de $3$, atunci dacă $n$ este multiplu de $3$, primul jucător scoate $x$ pietre, al doilea jucător poate scoate $3-(x\bmod 3)$ pietre, astfel pietrele rămase sunt încă un multiplu de $3$, deci primul jucător pierde sigur; dacă $n$ nu este multiplu de $3$, primul jucător poate transforma numărul de pietre într-un multiplu de $3$, astfel al doilea jucător pierde sigur, primul jucător câștigă sigur. Prin urmare, în cazul în care $k$ nu este multiplu de $3$, tot ca mai sus, când $n$ este multiplu de $3$ primul jucător pierde sigur, altfel primul jucător câștigă sigur.
- Dacă $k$ este multiplu de $3$, atunci evident când $n=k$ primul jucător câștigă sigur, iar când $n=k+1$ deoarece pozițiile accesibile $k$, $k-1$ și $1$ sunt toate câștigătoare pentru primul jucător, deci în acest caz primul jucător pierde sigur. Când $n=k+2$ și $n=k+3$, deoarece se poate ajunge la $k+1$, acestea sunt câștigătoare pentru primul jucător, iar discuția ulterioară este la fel ca mai sus, până când $n=2k+1$ când se poate ajunge direct la starea pierzătoare $k+1$ deci în acest caz primul jucător câștigă sigur, astfel se formează un ciclu de lungime $k+1$, ultima cifră din ciclu este câștigătoare, celelalte cifre se judecă câștigătoare/pierzătoare conform rezultatului discuției modulo $3$ de mai sus.

*/

// github.com/EndlessCheng/codeforces-go
func run(in io.Reader, out io.Writer) {
	var T, n, k int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &k)
		if k%3 == 0 {
			n %= k + 1
			if n == k {
				Fprintln(out, "Alice")
				continue
			}
		}
		if n%3 > 0 {
			Fprintln(out, "Alice")
		} else {
			Fprintln(out, "Bob")
		}
	}
}

func main() { run(os.Stdin, os.Stdout) }
