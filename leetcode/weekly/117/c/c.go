package main

import (
	"slices"
	"strings"
)

// https://space.bilibili.com/206214
func spellchecker(wordlist, queries []string) []string {
	n := len(wordlist)
	origin := make(map[string]bool, n) // pre-alocăm spațiu
	lowerToOrigin := make(map[string]string, n)
	vowelToOrigin := make(map[string]string, n)
	// înlocuim toate vocalele cu '?'
	vowelReplacer := strings.NewReplacer("a", "?", "e", "?", "i", "?", "o", "?", "u", "?")

	for _, s := range slices.Backward(wordlist) {
		origin[s] = true
		lower := strings.ToLower(s)
		lowerToOrigin[lower] = s // exemplu: kite -> KiTe
		vowelToOrigin[vowelReplacer.Replace(lower)] = s // exemplu: k?t? -> KiTe
	}

	for i, q := range queries {
		if origin[q] { // potrivire exactă
			continue
		}
		lower := strings.ToLower(q)
		if s, ok := lowerToOrigin[lower]; ok { // potrivire case-insensitive
			queries[i] = s
		} else { // potrivire case-insensitive + vocale aproximative
			queries[i] = vowelToOrigin[vowelReplacer.Replace(lower)]
		}
	}

	return queries
}
