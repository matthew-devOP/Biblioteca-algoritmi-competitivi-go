package main

import "strconv"

// https://space.bilibili.com/206214
func countBalanced(low, high int64) int64 {
	// Cel mai mic număr care satisface cerința este 11
	if high < 11 {
		return 0
	}

	low = max(low, 11)
	lowS := strconv.FormatInt(low, 10)
	highS := strconv.FormatInt(high, 10)
	n := len(highS)
	diffLH := n - len(lowS)
	memo := make([][]int64, n)
	for i := range memo {
		// diff este cel puțin floor(n/2) * 9, cel mult ceil(n/2) * 9, dimensiunea domeniului este n * 9
		memo[i] = make([]int64, n*9+1)
	}

	var dfs func(int, int, bool, bool) int64
	dfs = func(i, diff int, limitLow, limitHigh bool) (res int64) {
		if i == n {
			if diff != 0 { // Nu este valid
				return 0
			}
			return 1
		}
		if !limitLow && !limitHigh {
			p := &memo[i][diff+n/2*9] // Garantăm că indexul este non-negativ
			if *p > 0 {
				return *p - 1
			}
			defer func() { *p = res + 1 }() // La memorizare adăugăm unu, astfel memo poate fi inițializat cu 0
		}

		lo := 0
		if limitLow && i >= diffLH {
			lo = int(lowS[i-diffLH] - '0')
		}
		hi := 9
		if limitHigh {
			hi = int(highS[i] - '0')
		}

		for d := lo; d <= hi; d++ {
			// Următoarea poziție inversează paritatea
			res += dfs(i+1, diff+(1-i%2*2)*d,
				limitLow && d == lo, limitHigh && d == hi)
		}
		return
	}
	return dfs(0, 0, true, true)
}
