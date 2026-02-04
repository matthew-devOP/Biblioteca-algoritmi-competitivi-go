package main

// https://space.bilibili.com/206214
const mx = 50

var comb [mx + 1][mx + 1]int64

func init() {
	// Precalculăm numerele combinatoriale
	for i := range comb {
		comb[i][0] = 1
		for j := 1; j <= i; j++ {
			comb[i][j] = comb[i-1][j-1] + comb[i-1][j]
		}
	}
}

func nthSmallest(n int64, k int) (ans int64) {
	for i := mx - 1; k > 0; i-- {
		c := comb[i][k] // Numărul de moduri de a pune 0 la bitul i
		if n > c { // n este destul de mare, bitul i trebuie să fie 1
			n -= c
			ans |= 1 << i
			k-- // Menținem numărul rămas de 1-uri
		}
	}
	return
}
