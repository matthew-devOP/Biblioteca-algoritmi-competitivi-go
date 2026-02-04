package main

func maxSideLength(mat [][]int, threshold int) (ans int) {
	m, n := len(mat), len(mat[0])
	sum := make([][]int, m+1)
	sum[0] = make([]int, n+1)
	for i, row := range mat {
		sum[i+1] = make([]int, n+1)
		for j, x := range row {
			sum[i+1][j+1] = sum[i+1][j] + sum[i][j+1] - sum[i][j] + x
		}
	}

	// returnează suma elementelor submatricei cu colțul stânga-sus în (r1, c1) și colțul dreapta-jos în (r2, c2)
	query := func(r1, c1, r2, c2 int) int {
		return sum[r2+1][c2+1] - sum[r2+1][c1] - sum[r1][c2+1] + sum[r1][c1]
	}

	for i := range m {
		for j := range n {
			// pătrat cu latura ans+1, colț stânga-sus în (i, j), colț dreapta-jos în (i+ans, j+ans)
			for i+ans < m && j+ans < n && query(i, j, i+ans, j+ans) <= threshold {
				ans++
			}
		}
	}
	return
}
