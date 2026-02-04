package main

// github.com/EndlessCheng/codeforces-go
func minCost(startPos, homePos, rowCosts, colCosts []int) int {
	x0, y0, x1, y1 := startPos[0], startPos[1], homePos[0], homePos[1]
	ans := -rowCosts[x0] - colCosts[y0] // rândul și coloana inițiale nu trebuie calculate
	if x0 > x1 { x0, x1 = x1, x0 } // schimbă pozițiile, asigură x0 <= x1
	if y0 > y1 { y0, y1 = y1, y0 } // schimbă pozițiile, asigură y0 <= y1
	for _, cost := range rowCosts[x0 : x1+1] { ans += cost } // calculează răspunsul
	for _, cost := range colCosts[y0 : y1+1] { ans += cost } // calculează răspunsul
	return ans
}
