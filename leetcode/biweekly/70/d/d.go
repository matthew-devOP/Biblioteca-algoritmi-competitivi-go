package main

// github.com/EndlessCheng/codeforces-go
func numberOfWays(corridor string) int {
	const mod = 1_000_000_007
	ans, cntS, lastS := 1, 0, 0
	for i, ch := range corridor {
		if ch == 'S' {
			cntS++
			// pentru al 3-lea, al 5-lea, al 7-lea,... scaun, se poate pune paravan în orice spațiu între acesta și cel mai apropiat scaun din stânga
			if cntS >= 3 && cntS%2 > 0 {
				ans = ans * (i - lastS) % mod
			}
			lastS = i // înregistrează poziția scaunului anterior
		}
	}
	if cntS == 0 || cntS%2 > 0 { // numărul de scaune nu poate fi 0 sau impar
		return 0
	}
	return ans
}
