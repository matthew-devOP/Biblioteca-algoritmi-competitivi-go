package main

import "bytes"

// github.com/EndlessCheng/codeforces-go
func findLexSmallestString(s string, a int, b int) string {
	n := len(s)
	step := gcd(b, n)
	g := gcd(a, 10)
	var ans []byte

	for i := 0; i < n; i += step {
		t := []byte(s[i:] + s[:i])
		modify := func(start int) {
			ch := t[start] - '0' // cifra cea mai din față, cu cât e mai mică, cu atât e mai bine
			// valoarea minimă în care se poate transforma ch este ch%g
			// exemplu: ch=5, g=2, atunci ch+2+2+2 (modulo 10) devine 1, nu poate deveni mai mic
			// de la ch la ch%g, trebuie să adăugăm inc, unde +10 garantează că inc e non-negativ (în buclă %10 garantează rezultat în [0,9])
			inc := ch%byte(g) + 10 - ch
			for j := start; j < n; j += 2 {
				t[j] = '0' + (t[j]-'0'+inc)%10
			}
		}
		modify(1) // operație de acumulare (toate indicii impari)
		if step%2 > 0 { // după o rotație, indicii pari devin impari, deci putem efectua operație de acumulare pe indicii pari
			modify(0) // operație de acumulare (toți indicii pari)
		}
		if ans == nil || bytes.Compare(t, ans) < 0 {
			ans = t
		}
	}

	return string(ans)
}

func gcd(a, b int) int {
	for a != 0 {
		a, b = b%a, a
	}
	return b
}
