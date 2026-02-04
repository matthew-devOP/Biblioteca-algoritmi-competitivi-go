package main

import (
	"fmt"
	"math"
	"math/bits"
)

/* Împărțim în patru probleme: calcul logaritm + modulo 1e5 + calcul zerouri finale + verificare lungime cifre rămase

Împărțim în patru probleme de calculat:

- Calculăm $\textit{pre}$;
- Calculăm $\textit{suf}$;
- Calculăm $C$;
- Verificăm dacă lungimea cifrelor rămase depășește $10$.

#### 1. Calculăm $\textit{pre}$

Putem transforma înmulțirea în adunare prin luarea logaritmului în baza $10$, adică următoarea regulă:

$$
a\cdot b = 10^{\log_{10}a}\cdot 10^{\log_{10}b} = 10^{\log_{10}a+\log_{10}b}
$$

Notăm exponentul final obținut cu $e$, atunci avem

$$
\textit{pre} = 10^{e-\lfloor e \rfloor} \cdot 10000 = 10^{e-\lfloor e \rfloor + 4}
$$

#### 2. Calculăm $C$

Să vedem mai întâi cum calculăm zerourile finale. Aceasta echivalează cu găsirea numărului de $10$ care pot fi descompuse din produs.

Putem descompune toate numerele întregi în factori primi, atunci suma puterilor lui $2$ descompuse, precum și suma puterilor lui $5$ descompuse, minimul dintre acestea două este numărul de $10$ care pot fi descompuse din produsul final.

#### 3. Calculăm $\textit{suf}$

Putem elimina toți factorii $2$ și $5$ din fiecare număr, apoi înmulțim numerele rămase. Deoarece luăm doar ultimele $5$ cifre, putem lua modulo $10^5$ în timpul înmulțirii.

Deoarece ar putea exista $2$ sau $5$ eliminați în plus, după parcurgerea $[\textit{left},\textit{right}]$ trebuie să înmulțim din nou cu $2$ sau $5$ eliminați în plus.

#### 4. Verificăm dacă lungimea cifrelor rămase depășește $10$

În procesul anterior calculăm suplimentar un produs pentru a verifica dacă este mai mare sau egal cu $10^{10}$.

*/

// github.com/EndlessCheng/codeforces-go
func abbreviateProduct(left, right int) string {
	e, cnt2, cnt5, suf, mul := 0.0, 0, 0, 1, 1
	update := func(x int) {
		suf = suf * x % 1e5
		if mul != -1 {
			mul *= x
			if mul >= 1e10 {
				mul = -1
			}
		}
	}

	for i := left; i <= right; i++ {
		e += math.Log10(float64(i))
		x := i
		tz := bits.TrailingZeros(uint(x)) // numărul de factori 2
		cnt2 += tz
		x >>= tz
		for ; x%5 == 0; x /= 5 {
			cnt5++ // numărul de factori 5
		}
		update(x)
	}
	cnt10 := min(cnt2, cnt5)
	for i := cnt10; i < cnt2; i++ {
		update(2) // compensează 2-ii descompuși în plus
	}
	for i := cnt10; i < cnt5; i++ {
		update(5) // compensează 5-ii descompuși în plus
	}

	if mul != -1 { // nu e nevoie de abreviere
		return fmt.Sprintf("%de%d", mul, cnt10)
	}
	pre := int(math.Pow(10, e-math.Floor(e)+4))
	return fmt.Sprintf("%d...%05de%d", pre, suf, cnt10)
}

func min(a, b int) int { if a > b { return b }; return a }
