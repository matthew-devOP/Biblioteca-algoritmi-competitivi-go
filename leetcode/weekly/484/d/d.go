package main

import (
	"math/bits"
	"slices"
)

// https://space.bilibili.com/206214
func maximumAND1(nums []int, k, m int) (ans int) {
	ops := make([]int, len(nums)) // Numărul de operații pentru fiecare număr
	maxWidth := bits.Len(uint(slices.Max(nums) + k/m))
	for bit := maxWidth - 1; bit >= 0; bit-- {
		target := ans | 1<<bit // Atenție: target trebuie să conțină și 1-urile deja completate în ans
		for i, x := range nums {
			j := bits.Len(uint(target &^ x))
			// j-1 este primul bit de la stânga la dreapta unde target este 1 și x este 0
			// target = 10110
			//      x = 11010
			//            ^
			//           j-1
			// Biții mai mari decât j-1 din x rămân neschimbați, restul devin la fel ca target
			// Exemplul de mai sus transformă 010 în 110
			mask := 1<<j - 1
			ops[i] = target&mask - x&mask
		}

		// Greedy, luăm cele mai mici m operații
		slices.Sort(ops)
		sum := 0
		for _, x := range ops[:m] {
			sum += x
		}
		if sum <= k {
			ans = target // Bitul de răspuns poate fi completat cu 1
		}
	}
	return
}

func maximumAND(nums []int, k, m int) (ans int) {
	slices.Sort(nums)
	n := len(nums)
	maxAns := nums[n-1] + k/m
	if nums[n-m] == nums[n-1] {
		return maxAns
	}

	ops := make([]int, n) // Numărul de operații pentru fiecare număr
	maxWidth := bits.Len(uint(maxAns))
	for bit := maxWidth - 1; bit >= 0; bit-- {
		target := ans | 1<<bit // Atenție: target trebuie să conțină și 1-urile deja completate în ans
		for i, x := range nums {
			j := bits.Len(uint(target &^ x))
			// j-1 este primul bit de la stânga la dreapta unde target este 1 și x este 0
			// target = 10110
			//      x = 11010
			//            ^
			//           j-1
			// Biții mai mari decât j-1 din x rămân neschimbați, restul devin la fel ca target
			// Exemplul de mai sus transformă 010 în 110
			mask := 1<<j - 1
			ops[i] = target&mask - x&mask
		}

		// Greedy, luăm cele mai mici m operații
		slices.Sort(ops)
		sum := 0
		for _, x := range ops[:m] {
			sum += x
		}
		if sum <= k {
			ans = target // Bitul de răspuns poate fi completat cu 1
		}
	}
	return
}
