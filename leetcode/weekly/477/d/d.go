package main

import "math/bits"

// https://space.bilibili.com/206214
const mod = 1_000_000_007
const maxN = 100_001

var pow2 = [maxN]int{1}

func init() {
	// Precalculăm puterile lui 2
	for i := 1; i < maxN; i++ {
		pow2[i] = pow2[i-1] * 2 % mod
	}
}

func countEffective(nums []int) int {
	or := 0
	for _, x := range nums {
		or |= x
	}

	w := bits.Len(uint(or))
	f := make([]int, 1<<w)
	for _, x := range nums {
		f[x]++
	}
	for i := range w {
		if or>>i&1 == 0 { // Optimizare: biții care sunt 0 în or nu necesită calcul
			continue
		}
		for s := 0; s < 1<<w; s++ {
			s |= 1 << i
			f[s] += f[s^1<<i]
		}
	}
	// După calcul, f[s] reprezintă numărul de elemente din nums care sunt submulțimi ale lui s

	ans := pow2[len(nums)] // Numărul total de subsecvențe
	// Enumerăm toate submulțimile lui or (inclusiv mulțimea vidă)
	for sub, ok := or, true; ok; ok = sub != or {
		sign := 1 - bits.OnesCount(uint(or^sub))%2*2
		ans -= sign * pow2[f[sub]]
		sub = (sub - 1) & or
	}
	return (ans%mod + mod) % mod // Garantăm că rezultatul este non-negativ
}
