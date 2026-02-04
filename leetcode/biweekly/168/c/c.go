package main

import "math"

// https://space.bilibili.com/206214
func minOperations(nums1, nums2 []int) int64 {
	target := nums2[len(nums2)-1]
	ans := 1 // adăugarea elementului la sfârșitul nums1 necesită o operație
	mn := math.MaxInt
	for i, x := range nums1 {
		y := nums2[i]
		if x > y {
			x, y = y, x
		}
		ans += y - x
		// dacă target este în [x,y], atunci în procesul de transformare de la x la y, putem adăuga target la sfârșitul nums1, cost 0
		// dacă target < x, costul este x-target
		// dacă target > y, costul este target-y
		mn = min(mn, max(x-target, target-y))
	}
	return int64(ans + max(mn, 0))
}
