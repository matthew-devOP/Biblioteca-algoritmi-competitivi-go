package main

/* Preprocesare + Programare Dinamică

Definim $f[i][j]$ ca numărul de moduri când primele $j$ caractere din $\textit{num}$ sunt împărțite astfel încât ultimul întreg începe la poziția $i$. Răspunsul căutat este $\sum\limits_{i=0}^{n-1} f[i][n-1]$.

Definim $\textit{lcp}(i,j)$ ca lungimea celui mai lung prefix comun al sufixului $\textit{num}[i:]$ și sufixului $\textit{num}[j:]$.

Putem calcula tranziția de stare prin compararea penultimului întreg împărțit cu ultimul întreg împărțit.

Pentru penultimul întreg împărțit, având poziția de început $k$ și poziția de sfârșit $i-1$:

- Dacă lungimea sa este mai mică decât ultimul întreg împărțit, atunci putem adăuga toate modurile sale la $f[i][j]$, adică $f[i][j] += \sum f[k][i-1]$, unde $i-k<j-i+1$;
- Dacă lungimea sa este egală cu ultimul întreg împărțit, trebuie să comparăm cele două întregi, ceea ce se poate face prin compararea caracterului următor celui mai lung prefix comun al celor doi întregi (subșiruri);
- Dacă lungimea sa este mai mare decât ultimul întreg împărțit, nu se poate face tranziția deoarece nu îndeplinește cerințele problemei.

*/

// github.com/EndlessCheng/codeforces-go
const mod int = 1e9 + 7

func numberOfCombinations(s string) (ans int) {
	if s[0] == '0' {
		return
	}

	n := len(s)
	// calculare lcp
	lcp := make([][]int, n+1)
	for i := range lcp {
		lcp[i] = make([]int, n+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if s[i] == s[j] {
				lcp[i][j] = lcp[i+1][j+1] + 1
			}
		}
	}
	// returnează s[l1:l2] <= s[l2:r2]
	lessEq := func(l1, l2, r2 int) bool {
		l := lcp[l1][l2]
		return l >= r2-l2 || s[l1+l] < s[l2+l]
	}

	f := make([][]int, n)
	for i := range f {
		f[i] = make([]int, n)
	}
	for j := 0; j < n; j++ {
		f[0][j] = 1
	}
	for i := 1; i < n; i++ {
		if s[i] == '0' {
			continue
		}
		// k și j se extind simultan la stânga și la dreapta
		for j, k, sum := i, i-1, 0; j < n; j++ {
			f[i][j] = sum // corespunde lungimii mai mici decât ultimul întreg împărțit
			if k < 0 {
				continue
			}
			if s[k] > '0' && lessEq(k, i, j+1) {
				f[i][j] = (f[i][j] + f[k][i-1]) % mod // corespunde lungimii egale cu ultimul întreg împărțit
			}
			sum = (sum + f[k][i-1]) % mod
			k--
		}
	}
	for _, row := range f {
		ans = (ans + row[n-1]) % mod
	}
	return
}
