package main

import (
	. "fmt"
	"io"
	"math/big"
	"os"
)

/* Puzzle logic
Deoarece $a_i\le b_i$, combinat cu cerința ca $a$ să fie crescător și $b$ să fie descrescător, dacă este satisfăcută condiția $a_m\le b_m$ atunci este satisfăcută și $a_i\le b_i$.

Astfel putem inversa complet $b$ și să-l concatenăm după $a$, problema se simplifică la determinarea numărului de array-uri monoton crescătoare (non-strict) de lungime $2m$, cu elemente în intervalul $[1,n]$.

Aceasta este o problemă clasică de matematică combinatorie, echivalentă cu plasarea a $2m$ bile identice în $n$ cutii distincte, permițând cutii goale, unde mingile din cutia $i$ reprezintă elementele cu valoarea $i$.

Folosim metoda separatoarelor: considerăm $n$ cutii ca fiind $n-1$ separatoare, mingile împreună cu separatoarele au în total $2m+n-1$ poziții, din care alegem $n-1$ poziții pentru separatoare, împărțind astfel cele $2m$ mingi în $n$ părți, care sunt plasate în cutiile corespunzătoare.

Prin urmare, numărul de soluții este $C(2m+n-1,n-1)$.
*/

// github.com/EndlessCheng/codeforces-go
func run(in io.Reader, out io.Writer) {
	var n, m int64
	Fscan(in, &n, &m)
	Fprint(out, new(big.Int).Rem(new(big.Int).Binomial(2*m+n-1, n-1), big.NewInt(1e9+7)))
}

func main() { run(os.Stdin, os.Stdout) }
