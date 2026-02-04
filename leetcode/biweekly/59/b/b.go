package main

import "math"

// github.com/EndlessCheng/codeforces-go
func maxMatrixSum(matrix [][]int) int64 {
	total, negCnt, mn := 0, 0, math.MaxInt
	for _, row := range matrix {
		for _, x := range row {
			if x < 0 {
				negCnt++
				x = -x // transformă toate numerele negative în pozitive
			}
			mn = min(mn, x)
			total += x
		}
	}

	if negCnt%2 > 0 { // trebuie să existe un număr negativ
		total -= mn * 2 // adaugă semn negativ la cel mai mic număr
	}
	return int64(total)
}
