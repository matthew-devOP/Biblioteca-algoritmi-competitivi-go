package main

// https://space.bilibili.com/206214
func maximumScore(grid [][]int) (ans int64) {
	n := len(grid)
	colSum := make([][]int64, n)
	for j := range colSum {
		colSum[j] = make([]int64, n+1)
		for i, row := range grid {
			colSum[j][i+1] = colSum[j][i] + int64(row[j])
		}
	}

	f := make([][][2]int64, n)
	for j := range f {
		f[j] = make([][2]int64, n+1)
	}
	for j := 0; j < n-1; j++ {
		// optimizare cu maxim prefix
		preMax := f[j][0][1] - colSum[j][0]
		for pre := 1; pre <= n; pre++ {
			f[j+1][pre][0] = max(f[j][pre][0], preMax+colSum[j][pre])
			f[j+1][pre][1] = f[j+1][pre][0]
			preMax = max(preMax, f[j][pre][1]-colSum[j][pre])
		}

		// optimizare cu maxim sufix
		sufMax := f[j][n][0] + colSum[j+1][n]
		for pre := n - 1; pre > 0; pre-- {
			f[j+1][pre][0] = max(f[j+1][pre][0], sufMax-colSum[j+1][pre])
			sufMax = max(sufMax, f[j][pre][0]+colSum[j+1][pre])
		}

		// calculează separat starea pentru pre=0
		f[j+1][0][0] = sufMax // nu trebuie să luăm în considerare f[j][0][0], pentru că nu pot fi trei coloane albe consecutive
		f[j+1][0][1] = max(f[j][0][0], f[j][n][0]) // coloana j este fie complet albă, fie complet neagră
	}

	for _, row := range f[n-1] {
		ans = max(ans, row[0])
	}
	return ans
}

func maximumScore2(grid [][]int) (ans int64) {
	n := len(grid)
	colSum := make([][]int64, n)
	for j := range colSum {
		colSum[j] = make([]int64, n+1)
		for i, row := range grid {
			colSum[j][i+1] = colSum[j][i] + int64(row[j])
		}
	}

	f := make([][][2]int64, n)
	for j := range f {
		f[j] = make([][2]int64, n+1)
	}
	for j := 0; j < n-1; j++ {
		// pre reprezintă numărul de celule negre din coloana j+1
		for pre := 0; pre <= n; pre++ {
			// dec=1 înseamnă că numărul de celule negre din coloana j+1 (pre) < numărul de celule negre din coloana j+2
			for dec := 0; dec < 2; dec++ {
				res := int64(0)
				// enumerăm coloana j cu cur celule negre
				for cur := 0; cur <= n; cur++ {
					if cur == pre { // situația unu: egal
						// nu sunt celule care pot fi adăugate la scor
						res = max(res, f[j][cur][0])
					} else if cur < pre { // situația doi: mai multe celule negre în dreapta
						// celulele din coloana j pe liniile [cur, pre) pot fi adăugate la scor
						res = max(res, f[j][cur][1]+colSum[j][pre]-colSum[j][cur])
					} else if dec == 0 { // situația trei: cur > pre >= numărul de celule negre din coloana j+2
						// celulele din coloana j+1 pe liniile [pre, cur) pot fi adăugate la scor
						res = max(res, f[j][cur][0]+colSum[j+1][cur]-colSum[j+1][pre])
					} else if pre == 0 { // situația patru (formă concavă): cur > pre < numărul de celule negre din coloana j+2
						// în acest caz, coloana j+2 complet neagră este optimă (poate fi enumerată în recursivitate)
						// coloana j+1 complet albă este optimă, deci trebuie să luăm în considerare doar pre=0
						// deoarece coloana j+1 a fost deja contorizată în situația doi din dfs(j+1), nu o numărăm din nou
						res = max(res, f[j][cur][0])
					}
				}
				f[j+1][pre][dec] = res
			}
		}
	}

	for _, row := range f[n-1] {
		ans = max(ans, row[0])
	}
	return ans
}

func maximumScore3(grid [][]int) (ans int64) {
	n := len(grid)
	colSum := make([][]int64, n)
	for j := range colSum {
		colSum[j] = make([]int64, n+1)
		for i, row := range grid {
			colSum[j][i+1] = colSum[j][i] + int64(row[j])
		}
	}

	memo := make([][][2]int64, n-1)
	for i := range memo {
		memo[i] = make([][2]int64, n+1)
		for j := range memo[i] {
			memo[i][j] = [2]int64{-1, -1} // -1 表示没有计算过
		}
	}
	var dfs func(int, int, int) int64
	dfs = func(j, pre, dec int) int64 {
		if j < 0 {
			return 0
		}
		p := &memo[j][pre][dec]
		if *p != -1 { // deja calculat
			return *p
		}
		res := int64(0)
		// enumerăm coloana j cu cur celule negre
		for cur := 0; cur <= n; cur++ {
			if cur == pre { // situația unu: egal
				// nu sunt celule care pot fi adăugate la scor
				res = max(res, dfs(j-1, cur, 0))
			} else if cur < pre { // situația doi: mai multe celule negre în dreapta
				// celulele din coloana j pe liniile [cur, pre) pot fi adăugate la scor
				res = max(res, dfs(j-1, cur, 1)+colSum[j][pre]-colSum[j][cur])
			} else if dec == 0 { // situația trei: cur > pre >= numărul de celule negre din coloana j+2
				// celulele din coloana j+1 pe liniile [pre, cur) pot fi adăugate la scor
				res = max(res, dfs(j-1, cur, 0)+colSum[j+1][cur]-colSum[j+1][pre])
			} else if pre == 0 { // situația patru (formă concavă): cur > pre < numărul de celule negre din coloana j+2
				// în acest caz, coloana j+2 complet neagră este optimă (poate fi enumerată în recursivitate)
				// coloana j+1 complet albă este optimă, deci trebuie să luăm în considerare doar pre=0
				// deoarece coloana j+1 a fost deja contorizată în situația doi din dfs(j+1), nu o numărăm din nou
				res = max(res, dfs(j-1, cur, 0))
			}
		}
		*p = res // memorizare
		return res
	}

	// enumerăm coloana n-1 cu i celule negre
	for i := 0; i <= n; i++ {
		ans = max(ans, dfs(n-2, i, 0))
	}
	return
}
