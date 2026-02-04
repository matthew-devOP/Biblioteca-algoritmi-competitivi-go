package main

func numSub(s string) (ans int) {
	const mod = 1_000_000_007
	last0 := -1
	for i, ch := range s {
		if ch == '0' {
			last0 = i // memorăm poziția ultimului 0
		} else {
			ans += i - last0 // numărul de substring-uri cu doar 1 având capăt drept în i
		}
	}
	return ans % mod
}
