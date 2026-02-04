package main

import (
	"sort"
	"strconv"
)

/* Greedy + sortare

Prin comparație se poate observa că împărțirea în două cifre + două cifre este optimă. Prin urmare, pentru a minimiza $\textit{new1}+\textit{new2}$, trebuie minimizate cifrele zecilor.

Putem sorta forma de string a lui $\textit{num}$ de la mic la mare, astfel primele două cifre sunt zecile, ultimele două cifre sunt unitățile.

*/

// github.com/EndlessCheng/codeforces-go
func minimumSum(num int) int {
	s := []byte(strconv.Itoa(num))
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return int(s[0]&15+s[1]&15)*10 + int(s[2]&15+s[3]&15)
}
