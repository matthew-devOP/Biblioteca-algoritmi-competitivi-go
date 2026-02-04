package main

// https://space.bilibili.com/206214
func reservoir(shape []string) int {
	n, m := len(shape), len(shape[0])
	// fiecare celulă se împarte în patru regiuni (sus jos stânga dreapta), marcate cu un număr, pentru a facilita conectarea cu union-find
	// presupunem că există un cerc de celule în stânga, dreapta și jos, conectate direct la super-sink-ul 0
	u := make([][]int, n+1)
	d := make([][]int, n+1)
	l := make([][]int, n+1)
	r := make([][]int, n+1)
	for i := range u {
		u[i] = make([]int, m+2)
		d[i] = make([]int, m+2)
		l[i] = make([]int, m+2)
		r[i] = make([]int, m+2)
	}
	c := 1
	for i := 0; i < n; i++ {
		for j := 1; j <= m; j++ { // presupunem că numerele de coloană ale celulelor încep de la 1, pentru a reprezenta ușor marginile stânga-dreapta
			u[i][j] = c; c++
			d[i][j] = c; c++
			l[i][j] = c; c++
			r[i][j] = c; c++
		}
	}

	// șablon Union-Find
	fa := make([]int, n)
	for i := range fa {
		fa[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if fa[x] != x {
			fa[x] = find(fa[x])
		}
		return fa[x]
	}
	merge := func(x, y int) { fa[find(x)] = find(y) }

	ok := make([]bool, c) // poate conține apă
	// verifică fiecare rând în ordine inversă, căutând regiuni care ar putea conține apă
	for i := n - 1; i >= 0; i-- {
		for j := 0; j <= m; j++ {
			merge(r[i][j], l[i][j+1]) // conectează stânga-dreapta
		}
		for j := 1; j <= m; j++ {
			merge(d[i][j], u[i+1][j]) // conectează jos
			// conectează cele patru regiuni din interiorul celulei în funcție de tipul celulei
			switch shape[i][j-1] {
			case '.':
				merge(l[i][j], u[i][j])
				merge(l[i][j], d[i][j])
				merge(l[i][j], r[i][j])
			case 'l':
				merge(l[i][j], d[i][j])
				merge(r[i][j], u[i][j])
			default:
				merge(l[i][j], u[i][j])
				merge(r[i][j], d[i][j])
			}
		}
		for j := 1; j <= m; j++ {
			// fără conectarea rândului i-1, nu se poate ajunge la marginile stânga-dreapta-jos => poate conține apă
			ok[l[i][j]] = find(l[i][j]) != find(0)
			ok[r[i][j]] = find(r[i][j]) != find(0)
			ok[u[i][j]] = find(u[i][j]) != find(0)
			ok[d[i][j]] = find(d[i][j]) != find(0)
		}
	}

	// conectează primul rând la super-sink, pentru a verifica uniform mai târziu dacă se află în regiunea închisă
	for j := 1; j <= m; j++ {
		merge(u[0][j], 0)
	}

	ans := 0
	for i, b := range ok {
		if b && find(i) == find(0) {
			ans++
		}
	}
	return ans / 2
}
