package main

// dacă fiecare componentă a $(a_i,b_i,c_i)$ nu depășește $(x,y,z)$, atunci putem executa operația de actualizare
// deci pentru toate $(a_i,b_i,c_i)$ care satisfac cerința, dacă fiecare componentă a apărut $x,y,z$, în final fiecare componentă poate fi actualizată la $x,y,z$

// github.com/EndlessCheng/codeforces-go
func mergeTriplets(a [][]int, t []int) bool {
	found := [3]bool{}
	for _, p := range a {
		if p[0] <= t[0] && p[1] <= t[1] && p[2] <= t[2] {
			found[0] = found[0] || p[0] == t[0]
			found[1] = found[1] || p[1] == t[1]
			found[2] = found[2] || p[2] == t[2]
		}
	}
	return found[0] && found[1] && found[2]
}