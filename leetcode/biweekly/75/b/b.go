package main

import "math/bits"

// github.com/EndlessCheng/codeforces-go
func triangularSum1(nums []int) int {
	// la fiecare iterație, lungimea array-ului scade cu unu
	for n := len(nums) - 1; n > 0; n-- {
		for i := range n {
			nums[i] = (nums[i] + nums[i+1]) % 10
		}
	}
	return nums[0]
}

const mod = 10

func pow(x, n int) int {
	res := 1
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			res = res * x % mod
		}
		x = x * x % mod
	}
	return res
}

const mx = 1000

// calculează numărul de combinări, trebuie calculate factorial și inversul său
var (
	f    [mx + 1]int // f[n] = n! (elimină factorii primi 2 și 5)
	invF [mx + 1]int // invF[n] = n!^-1 (elimină factorii primi 2 și 5)
	p2   [mx + 1]int // puterea lui 2 în n!
	p5   [mx + 1]int // puterea lui 5 în n!
)

func init() {
	f[0] = 1
	invF[0] = 1
	for i := 1; i <= mx; i++ {
		x := i

		// separă factorul prim 2, calculează puterea lui 2
		e2 := bits.TrailingZeros(uint(x))
		x >>= e2

		// separă factorul prim 5, calculează puterea lui 5
		e5 := 0
		for x%5 == 0 {
			e5++
			x /= 5
		}

		f[i] = f[i-1] * x % mod
		invF[i] = pow(f[i], 3) // teorema lui Euler pentru inversul modular
		p2[i] = p2[i-1] + e2
		p5[i] = p5[i-1] + e5
	}
}

var pow2 = [4]int{2, 4, 8, 6}

func comb(n, k int) int {
	res := f[n] * invF[k] * invF[n-k]
	e2 := p2[n] - p2[k] - p2[n-k]
	if e2 > 0 {
		res *= pow2[(e2-1)%4]
	}
	if p5[n]-p5[k]-p5[n-k] > 0 {
		res *= 5
	}
	return res
}

func triangularSum(nums []int) (ans int) {
	for i, x := range nums {
		ans += comb(len(nums)-1, i) * x
	}
	return ans % mod
}
