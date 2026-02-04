package main

// github.com/EndlessCheng/codeforces-go
func minDays(n int) int {
	min := func(a, b int) int {
		if a < b {
			return a
		}
		return b
	}
	dp := map[int]int{}
	var f func(int) int
	f = func(n int) (res int) {
		if n == 0 {
			return
		}
		if v, ok := dp[n]; ok {
			return v
		}
		defer func() { dp[n] = res }()
		res = 1e9
		if n%6 > 0 { // Când 6|n este mai bine să alegi una dintre cele două strategii de mai jos
			res = min(res, 1+f(n-1))
		}
		if n%2 == 0 {
			res = min(res, 1+f(n/2))
		}
		if n%3 == 0 {
			res = min(res, 1+f(n/3))
		}
		return
	}
	return f(n)
}
