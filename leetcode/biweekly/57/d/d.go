package main

/* Aplicarea Stivei Monotone

Pentru persoana $i$, dintre persoanele pe care le poate vedea, cele din dreapta nu pot fi blocate de cele din stânga, deci înălțimile acestor persoane de la stânga la dreapta trebuie să fie strict crescătoare.

Prin urmare, putem parcurge $\textit{heights}$ în ordine inversă, folosind o stivă monotonă pentru a menține înălțimile persoanelor. În timp ce introducem $\textit{heights}[i]$ în stiva monotonă, numărăm câte persoane din stivă sunt mai scunde decât el. Când terminăm de introdus în stivă, dacă stiva nu este goală, înseamnă că persoana $i$ mai poate vedea încă o persoană.

La implementare, putem introduce în prealabil în stiva monotonă o persoană cu înălțime infinită, simplificând astfel logica de verificare.

Complexitate de timp: $O(n)$. Pentru că fiecare persoană intră și iese din stivă cel mult o dată.

*/

// github.com/EndlessCheng/codeforces-go
func canSeePersonsCount(heights []int) []int {
	n := len(heights)
	ans := make([]int, n)
	type pair struct{ h, i int }
	stack := []pair{{2e9, n}}
	for i := n - 1; i >= 0; i-- {
		for {
			if top := stack[len(stack)-1]; top.h >= heights[i] {
				if top.i < n { // mai poate vedea încă o persoană
					ans[i]++
				}
				break
			}
			stack = stack[:len(stack)-1]
			ans[i]++
		}
		stack = append(stack, pair{heights[i], i})
	}
	return ans
}
