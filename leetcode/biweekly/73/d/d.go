package main

import "strings"

// github.com/EndlessCheng/codeforces-go
func minMovesToMakePalindrome(s string) (ans int) {
	for s != "" {
		i := strings.IndexByte(s, s[len(s)-1])
		if i == len(s)-1 { // caracter care apare o singură dată
			ans += i / 2 // schimbă la centrul palindromului
		} else {
			ans += i // schimbă la începutul string-ului
			s = s[:i] + s[i+1:] // elimină s[i]
		}
		s = s[:len(s)-1] // elimină ultimul caracter
	}
	return
}
