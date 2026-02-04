package main

import "math/bits"

// github.com/EndlessCheng/codeforces-go
var mp = []int{'E': 0, 'S': 1, 'W': 2, 'N': 3} // mapează caracterele de direcție la 0~3
var valid = [4][4][4]int{ // direcția mașinii curente, direcția de sosire a celeilalte mașini, direcția de plecare a celeilalte mașini
	{},
	{
		{},
		{1},
		{0, 0, 0, 1},
		{0, 0, 1},
	},
	{
		{},
		{1},
		{1, 1},
	},
	{
		{},
		{1, 0, 1},
		{1, 1},
		{1, 1, 1},
	},
}

// două mașini X și Y, rotește X la direcția 0, Y se rotește odată cu X
// astfel nu este nevoie să scriem un array valid foarte mare mai sus
func ok(fromX, toX, fromY, toY int) bool {
	toX = (toX - fromX + 4) % 4
	fromY = (fromY - fromX + 4) % 4
	toY = (toY - fromX + 4) % 4
	return valid[toX][fromY][toY] == 1
}

func trafficCommand(ds []string) int {
	n0, n1, n2, n3 := len(ds[0]), len(ds[1]), len(ds[2]), len(ds[3])
	dp := [21][21][21][21]int{}
	vis := [21][21][21][21]bool{}

	var f func(int, int, int, int) int
	f = func(p0, p1, p2, p3 int) (res int) {
		if p0 == n0 && p1 == n1 && p2 == n2 && p3 == n3 {
			return
		}
		dv := &dp[p0][p1][p2][p3]
		if vis[p0][p1][p2][p3] {
			return *dv
		}
		vis[p0][p1][p2][p3] = true
		defer func() { *dv = res }()
		ps := [4]int{p0, p1, p2, p3}
		res = 1e9
	outer:
		for sub := uint(1); sub < 16; sub++ {
			a := [][2]int{}
			for s := sub; s > 0; s &= s - 1 {
				from := bits.TrailingZeros(s)
				if ps[from] == len(ds[from]) {
					continue outer
				}
				to := mp[ds[from][ps[from]]]
				for _, q := range a {
					if !ok(from, to, q[0], q[1]) {
						continue outer
					}
				}
				a = append(a, [2]int{from, to})
			}
			for _, p := range a {
				ps[p[0]]++
			}
			res = min(res, f(ps[0], ps[1], ps[2], ps[3])+1)
			for _, p := range a {
				ps[p[0]]--
			}
		}
		return
	}
	return f(0, 0, 0, 0)
}

func min(a, b int) int {
	if a > b {
		return b
	}
	return a
}
