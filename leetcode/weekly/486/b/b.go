package main

// https://space.bilibili.com/206214
func rotateElements(nums []int, k int) []int {
	// Extragem numerele non-negative
	a := []int{}
	for _, x := range nums {
		if x >= 0 {
			a = append(a, x)
		}
	}

	// Doi pointeri, completăm a în nums, sărim peste numerele negative
	j := k
	for i, x := range nums {
		if x >= 0 {
			nums[i] = a[j%len(a)]
			j++
		}
	}
	return nums
}
