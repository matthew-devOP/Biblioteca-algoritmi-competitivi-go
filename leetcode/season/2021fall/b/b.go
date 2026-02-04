package main

import "sort"

/*
Sortare + Greedy

Sortăm $\textit{cards}$ descrescător și însumăm primele $\textit{cnt}$ elemente, rezultatul fiind $\textit{sum}$. Dacă $\textit{sum}$ este par, îl returnăm direct. Dacă nu este par, trebuie să alegem un element $x$ din primele $\textit{cnt}$ elemente și să găsim un element maxim din cele rămase cu paritate diferită față de $x$ pentru a-l înlocui, astfel încât $\textit{sum}$ să devină par.

Pentru a face $\textit{sum}$ cât mai mare posibil, trebuie să minimizăm modificarea înainte și după înlocuire. Discutăm două cazuri:

- înlocuim $\textit{card}[\textit{cnt}-1]$;
- înlocuim din primele $\textit{cnt}$ elemente, cel mai mic element cu paritate diferită față de $\textit{card}[\textit{cnt}-1]$.

*/

// github.com/EndlessCheng/codeforces-go
func maxmiumScore(cards []int, cnt int) (ans int) {
	sort.Sort(sort.Reverse(sort.IntSlice(cards)))
	sum := 0
	for _, v := range cards[:cnt] {
		sum += v
	}
	if sum&1 == 0 {
		return sum
	}
	// în cards[cnt:] găsește un element maxim cu paritate diferită față de x, înlocuiește x
	replace := func(x int) {
		for _, v := range cards[cnt:] {
			if v&1 != x&1 {
				ans = max(ans, sum-x+v)
				break
			}
		}
	}
	replace(cards[cnt-1]) // înlocuiește cards[cnt-1]
	for i := cnt - 2; i >= 0; i-- {
		if cards[i]&1 != cards[cnt-1]&1 { // găsește cel mai mic element cu paritate diferită față de cards[cnt-1], înlocuiește-l
			replace(cards[i])
			break
		}
	}
	return
}

func max(a, b int) int {
	if b > a {
		return b
	}
	return a
}
