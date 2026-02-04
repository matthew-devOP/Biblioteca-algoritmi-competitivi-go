package main

func countSquares0(matrix [][]int) (ans int) {
	sum := make([][]int, len(matrix)+1)
	sum[0] = make([]int, len(matrix[0])+1)
	for i, mi := range matrix {
		sum[i+1] = make([]int, len(mi)+1)
		for j, mij := range mi {
			sum[i+1][j+1] = sum[i+1][j] + sum[i][j+1] - sum[i][j] + mij
		}
	}
	query := func(r1, c1, r2, c2 int) int {
		return sum[r2][c2] - sum[r2][c1] - sum[r1][c2] + sum[r1][c1]
	}
	for i, mi := range matrix {
		for j := range mi {
			for sz := 1; i+sz <= len(matrix) && j+sz <= len(mi) && query(i, j, i+sz, j+sz) == sz*sz; sz++ {
				ans++
			}
		}
	}
	return ans
}

func countSquares1(matrix [][]int) (ans int) {
	m, n := len(matrix), len(matrix[0])
	for top := range m { // enumerăm marginea superioară
		a := make([]int, n)
		for bottom := top; bottom < m; bottom++ { // enumerăm marginea inferioară
			h := bottom - top + 1 // înălțime
			// 2348. Numărul de subarray-uri cu toate elementele h
			last := -1
			for j := range n {
				a[j] += matrix[bottom][j] // adăugăm valorile din rândul bottom la a
				if a[j] != h {
					last = j // memorăm poziția ultimului element diferit de h
				} else if j-last >= h { // subarray-ul de lungime h cu capătul drept în j conține doar h
					ans++
				}
			}
		}
	}
	return
}

func countSquares2(matrix [][]int) (ans int) {
	for i, row := range matrix {
		for j, x := range row {
			if x > 0 && i > 0 && j > 0 {
				row[j] += min(matrix[i-1][j], matrix[i-1][j-1], row[j-1])
			}
			ans += row[j]
		}
	}
	return
}

func countSquare(heights []int) (ans int) {
	st := []int{-1} // când stiva are un singur număr, „numărul de dedesubt" e -1, corespunde cazului left[i] = -1
	for r, hr := range heights {
		for len(st) > 1 && heights[st[len(st)-1]] >= hr {
			h := heights[st[len(st)-1]] // înălțimea dreptunghiului
			st = st[:len(st)-1]
			l := st[len(st)-1] // numărul de sub vârful stivei este l
			w := r - l - 1
			upper := min(h, w)
			lower := hr + 1
			if l >= 0 {
				lower = max(heights[l], hr) + 1
			}
			if lower <= upper {
				ans += (w*2 + 2 - lower - upper) * (upper - lower + 1) / 2
			}
		}
		st = append(st, r)
	}
	return
}

func countSquares(matrix [][]int) (ans int) {
	heights := make([]int, len(matrix[0])+1) // un 0 suplimentar la final, explicație în soluția mea la problema 84
	for _, row := range matrix {
		// calculăm înălțimea coloanelor cu baza în row
		for j, x := range row {
			if x == 0 {
				heights[j] = 0 // înălțimea coloanei e 0
			} else {
				heights[j]++ // creștem înălțimea coloanei cu 1
			}
		}
		ans += countSquare(heights)
	}
	return
}
