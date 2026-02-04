package main

import (
	. "fmt"
	"io"
)

/*
deoarece j si k nu au relatie de ordine
putem nega unele elemente din a, notandu-l a'
fie b[0]=0, construim b ca suma de prefix a lui a'[:n-1]
daca exista un subinterval in a'[:n-1] a carui suma este egala cu a'[n-1]
deoarece b este suma de prefix a lui a'[:n-1], a'[n-1] poate fi reprezentat si prin scaderea a doua elemente din b
deci a' trebuie sa satisfaca a'[l]+...+a'[r] = a'[n-1]
mutand termenii obtinem a'[l]+...+a'[r] - a'[n-1] = 0
de fapt, deoarece ordinea elementelor din a' nu conteaza, aceasta este o submultime a lui a', cu suma elementelor 0
prin urmare, concluzia: trebuie sa gasim in a o submultime, care dupa negarea unor elemente, suma elementelor devine 0, daca gasim o astfel de submultime afisam YES, altfel NO

mai departe, trebuie doar sa verificam daca exista doua submultimi cu sume egale in a
fie aceste doua submultimi A si B, atunci A[0]+A[1]+... = B[0]+B[1]+...
mutand termenii obtinem A[0]+A[1]+... -B[0]-B[1]-... = 0
atentie, daca cele doua submultimi au elemente comune, se vor elimina in expresia de mai sus
partea ramasa dupa eliminare este o submultime a lui a, cu unele elemente negate
*/

// github.com/EndlessCheng/codeforces-go
func CF1552D(in io.Reader, out io.Writer) {
	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		a := make([]int, n)
		for i := range a {
			Fscan(in, &a[i])
		}
		has := map[int]bool{}
		for i := 0; i < 1<<n; i++ {
			sum := 0
			for j, v := range a {
				sum += i >> j & 1 * v
			}
			has[sum] = true
		}
		if len(has) < 1<<n {
			Fprintln(out, "YES")
		} else {
			Fprintln(out, "NO")
		}
	}
}

//func main() { CF1552D(os.Stdin, os.Stdout) }
