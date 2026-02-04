package main

// https://space.bilibili.com/206214
func minImpossibleOR(nums []int) int {
	mask := 0
	for _, x := range nums {
		if x&(x-1) == 0 { // x este putere a lui 2
			mask |= x
		}
	}
	// după inversare, folosește lowbit pentru a găsi primul bit 0
	mask = ^mask
	return mask & -mask
}
