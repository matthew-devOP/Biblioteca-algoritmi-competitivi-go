package main

import (
	"slices"
	"sort"
)

// https://space.bilibili.com/206214
func minimizeArrayValue(nums []int) int {
	// funcția din librărie este interval închis-deschis la stânga-dreapta
	left, right := nums[0], slices.Max(nums)
	return left + sort.Search(right-left, func(limit int) bool {
		limit += left
		extra := 0
		for i := len(nums) - 1; i > 0; i-- {
			newNum := nums[i] + extra    // pune blocurile în plus pe nums[i]
			extra = max(newNum-limit, 0) // dacă newNum-limit > 0, atunci blocurile în plus continuă să fie mutate spre stânga
		}
		return nums[0]+extra <= limit
	})
}

func minimizeArrayValue2(nums []int) (ans int) {
	s := 0
	for i, x := range nums {
		s += x
		ans = max(ans, (s+i)/(i+1))
	}
	return
}
