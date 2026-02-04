package main

import "strings"

// github.com/EndlessCheng/codeforces-go
func numberOfWays(s string) int64 {
	tot0 := strings.Count(s, "0")
	ans, c0 := 0, 0
	for i, ch := range s {
		if ch == '1' {
			ans += c0 * (tot0 - c0) // pentru fiecare 1, numără câți 0 sunt la stânga și la dreapta
		} else {
			c1 := i - c0
			ans += c1 * (len(s) - tot0 - c1) // pentru fiecare 0, numără câți 1 sunt la stânga și la dreapta
			c0++
		}
	}
	return int64(ans)
}
