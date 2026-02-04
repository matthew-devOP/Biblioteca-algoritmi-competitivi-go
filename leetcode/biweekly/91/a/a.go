package main

import "sort"

// https://space.bilibili.com/206214
// comentariu: după sortare, se poate enumera un element de la stânga și unul de la dreapta, atenție nu e nevoie să împarți la 2.
func distinctAverages(nums []int) int {
	set := map[int]struct{}{}
	sort.Ints(nums)
	for i, n := 0, len(nums); i < n/2; i++ {
		set[nums[i]+nums[n-1-i]] = struct{}{}
	}
	return len(set)
}
