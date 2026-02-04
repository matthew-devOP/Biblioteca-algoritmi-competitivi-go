package main

import (
	"bufio"
	. "fmt"
	"io"
	"math"
	"os"
)

// github.com/EndlessCheng/codeforces-go
func run(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var n, totCost int
	Fscan(in, &n)
	type pair struct{ x, y int }
	city := make([]pair, n)
	for i := range city {
		Fscan(in, &city[i].x, &city[i].y)
	}
	cityCost := make([]int, n)
	for i := range cityCost {
		Fscan(in, &cityCost[i])
	}
	lineCost := make([]int, n)
	for i := range lineCost {
		Fscan(in, &lineCost[i])
	}

	// 构建距离（费用）矩阵
	dis := make([][]int, n+1)
	for i := range dis {
		dis[i] = make([]int, n+1)
	}
	for i, c := range cityCost {
		dis[i][n] = c // Creează nodul virtual n, conectează toate orașele la nodul n, cu costul construirii unei centrale electrice în acel oraș
		dis[n][i] = c
		for j := i + 1; j < n; j++ {
			// Costul construirii cablului electric
			dis[i][j] = (abs(city[i].x-city[j].x) + abs(city[i].y-city[j].y)) * (lineCost[i] + lineCost[j])
			dis[j][i] = dis[i][j]
		}
	}

	ansCity := []interface{}{}
	ansConn := []pair{}

	// Deoarece este un graf dens, folosește algoritmul Prim pentru a găsi arborele de acoperire minimal
	type pair2 struct{ cost, city int }
	minCost := make([]pair2, n+1)
	for i := range minCost {
		minCost[i].cost = math.MaxInt64
	}
	minCost[0].cost = 0
	used := make([]bool, n+1)
	for {
		v := -1
		for w, b := range used {
			if !b && (v < 0 || minCost[w].cost < minCost[v].cost) {
				v = w
			}
		}
		if v < 0 {
			break
		}
		used[v] = true
		totCost += minCost[v].cost
		if v == n { // Construire centrală electrică
			ansCity = append(ansCity, minCost[v].city+1)
		} else if minCost[v].city == n { // Construire centrală electrică
			ansCity = append(ansCity, v+1)
		} else if minCost[v].city != v { // Conectare cablu electric
			ansConn = append(ansConn, pair{minCost[v].city + 1, v + 1})
		}
		for w, d := range dis[v] {
			if d < minCost[w].cost {
				minCost[w] = pair2{d, v}
			}
		}
	}

	Fprintln(out, totCost)
	Fprintln(out, len(ansCity))
	Fprintln(out, ansCity...)
	Fprintln(out, len(ansConn))
	for _, conn := range ansConn {
		Fprintln(out, conn.x, conn.y)
	}
}

func main() { run(os.Stdin, os.Stdout) }

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
