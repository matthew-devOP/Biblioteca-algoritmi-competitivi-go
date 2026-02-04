package main

import "strings"

// https://space.bilibili.com/206214
func largestPalindromic(num string) string {
	cnt := ['9' + 1]int{}
	for _, d := range num {
		cnt[d]++
	}
	if cnt['0'] == len(num) { // Caz special: num conține doar 0-uri
		return "0"
	}

	s := []byte{}
	for i := '9'; i > '0' || i == '0' && len(s) > 0; i-- { // Dacă s-au completat cifre, se poate completa 0
		s = append(s, strings.Repeat(string(i), cnt[i]/2)...)
	}

	j := len(s) - 1
	for i := byte('9'); i >= '0'; i-- {
		if cnt[i]&1 > 0 { // Mai poate fi adăugată o cifră pentru palindrom impar
			s = append(s, i)
			break
		}
	}
	for ; j >= 0; j-- { // Adaugă partea oglindită
		s = append(s, s[j])
	}
	return string(s)
}
