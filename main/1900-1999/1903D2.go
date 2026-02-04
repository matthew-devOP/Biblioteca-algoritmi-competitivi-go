package main

import (
	"bufio"
	. "fmt"
	"io"
	"math/bits"
)

// https://github.com/EndlessCheng
func cf1903D2(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var n, q, v, k, total, maxVal int
	Fscan(in, &n, &q)

	const w = 20
	const u = 1 << w
	cnt := [u]int{}
	f := [u][w]int{}
	for range n {
		Fscan(in, &v)
		total += v
		maxVal = max(maxVal, v)
		cnt[v]++
		// Parcurge fiecare 0 din v
		for j := uint32(u - 1 ^ v); j > 0; j &= j - 1 {
			i := bits.TrailingZeros32(j)
			f[v][i] += v & (1<<i - 1) // Adună biții inferiori i ai lui v
		}
	}

	// După calculul SOS DP (tranziție de la supramulțime la starea curentă):
	// Elemente care conțin în binar pe s: cnt[s] bucăți
	// Pentru elementele care conțin în binar pe s și au bitul i la 0, adună suma biților inferiori i ai acestor elemente, adică f[s][i]
	for i := range w {
		for s := 0; s < u; s++ {
			s |= 1 << i
			cnt[s^1<<i] += cnt[s]
			for j := range w {
				f[s^1<<i][j] += f[s][j]
			}
		}
	}

	for range q {
		Fscan(in, &k)
		avg := (total + k) / n
		if avg >= maxVal {
			Fprintln(out, avg)
			continue
		}
		ans := 0
		for i := w - 1; i >= 0; i-- {
			// Acum calculăm costul pentru a face bitul i al răspunsului 1. Adică elementele trebuie să conțină ans|1<<i
			// Pentru elementele care (înainte de toate operațiile) conțin deja ans|1<<i, nu este necesară operație, costul este 0. Fie cnt[ans|1<<i] astfel de elemente
			// Pentru celelalte n-cnt[ans|1<<i] elemente? Pot fi împărțite în două categorii:
			// Prima categorie: elemente care (înainte de toate operațiile) conțin ans, dar nu conțin 1<<i. Aceste elemente trebuie mărire, de ex. de la 001 la 100, necesită +3, nu +4
			// A doua categorie: elemente care (înainte de toate operațiile) nu conțin ans. Deoarece am mărit deja aceste numere în buclele anterioare, biții inferiori i ai acestor elemente sunt acum 0. Aceste elemente trebuie mărire, de ex. de la 000 la 100, direct +4
			// Putem adăuga mai întâi n-cnt * 2^i, apoi scădem numărul de operații în plus pentru prima categorie, adică suma biților inferiori i ai primei categorii, notată f[ans][i]
			// În concluzie, preprocesând cnt și f, putem calcula în O(1) costul pentru a face bitul i al răspunsului 1: (n-cnt[ans|1<<i])<<i - f[ans][i]
			cost := (n-cnt[ans|1<<i])<<i - f[ans][i]
			if cost <= k {
				k -= cost
				ans |= 1 << i
			}
		}
		Fprintln(out, ans)
	}
}

//func main() { cf1903D2(bufio.NewReader(os.Stdin), os.Stdout) }
