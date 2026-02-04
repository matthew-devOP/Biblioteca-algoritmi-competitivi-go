package main

/* Programare Dinamică

Mai întâi calculăm piramidele normale.

Definim $\textit{dp}[i][j]$ ca numărul maxim de niveluri când vârful piramidei se află la $(i,j)$ (nivel $1$ este inclus). Dacă piramida cu vârful la $(i,j)$ poate avea maxim $x$ niveluri, atunci poate avea și $x-1,x-2,\cdots,1$ niveluri. Deoarece cerința este ca numărul de celule din zonă să fie mai mare decât $1$, atunci când numărăm răspunsul final eliminăm nivelul $1$, deci la $(i,j)$ pot exista $x-1$ piramide.

Calculăm recursiv de la ultima linie a $\textit{grid}$ în sus. Strategia de tranziție este de a adăuga un "strat exterior" în formă de **V inversat** pe piramidă. Mai specific, pornind de la $(i,j)$ în direcția stânga-jos, calculăm numărul de $1$ consecutive la care putem ajunge, conform definiției $\textit{dp}$, acesta este $\textit{dp}[i+1][j-1]+1$; similar, în direcția dreapta-jos, numărul de $1$ consecutive la care putem ajunge este $\textit{dp}[i+1][j+1]+1$.

Așadar avem:

$$
\textit{dp}[i][j] = \min(\textit{dp}[i+1][j]+1, \textit{dp}[i+1][j-1]+1, \textit{dp}[i+1][j+1]+1)
$$

Pentru piramidele inverse, putem inversa $\textit{grid}$ sus-jos și apoi să calculăm din nou piramidele normale.

*/

// github.com/EndlessCheng/codeforces-go
func countPyramids(grid [][]int) (ans int) {
	m, n := len(grid), len(grid[0])
	dp := make([][]int, m)
	for i := range dp {
		dp[i] = make([]int, n)
	}

	f := func() {
		dp[m-1] = grid[m-1]
		for i := m - 2; i >= 0; i-- {
			dp[i][0] = grid[i][0]
			dp[i][n-1] = grid[i][n-1]
			for j := 1; j < n-1; j++ {
				if grid[i][j] == 0 {
					dp[i][j] = 0
				} else {
					dp[i][j] = min(min(dp[i+1][j-1], dp[i+1][j]), dp[i+1][j+1]) + 1
					ans += dp[i][j] - 1
				}
			}
		}
	}
	f()
	for i := 0; i < m/2; i++ {
		grid[i], grid[m-1-i] = grid[m-1-i], grid[i]
	}
	f()
	return
}

func min(a, b int) int {
	if a > b {
		return b
	}
	return a
}
