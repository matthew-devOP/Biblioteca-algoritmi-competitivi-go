package main

// https://space.bilibili.com/206214
func minimumPrefixLength(nums []int) int {
	for i := len(nums) - 1; i > 0; i-- {
		if nums[i-1] >= nums[i] {
			return i // Eliminăm prefixul [0, i-1], lungimea este i
		}
	}
	return 0
}
