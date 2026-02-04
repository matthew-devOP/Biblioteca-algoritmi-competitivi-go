package main

import "slices"

// https://space.bilibili.com/206214
func smallestSubarrays1(nums []int) []int {
	ans := make([]int, len(nums))
	for i, x := range nums { // calculează valoarea OR a sub-array-ului cu capătul drept în i
		ans[i] = 1 // lungimea sub-array-ului este cel puțin 1
		// buclează până când nums[j] nu mai poate crește, elementele din stânga sa de asemenea nu mai pot crește
		for j := i - 1; j >= 0 && nums[j]|x != nums[j]; j-- {
			nums[j] |= x       // nums[j] crește, acum nums[j] = valoarea OR de la nums[j] original până la nums[i]
			ans[j] = i - j + 1 // lungimea sub-array-ului când nums[j] crește ultima dată este răspunsul
		}
	}
	return ans
}

func smallestSubarrays(nums []int) []int {
	n := len(nums)
	ans := make([]int, n)
	leftOr, sufOr := 0, 0
	right, bottom := n-1, n-1
	for left, x := range slices.Backward(nums) {
		sufOr |= x
		leftOr |= x
		for right >= left && leftOr|nums[right] == sufOr {
			right--
			// stiva este goală
			if bottom > right {
				// reconstruiește o stivă, baza stivei este left, vârful stivei este right
				for i := left + 1; i <= right; i++ {
					nums[i] |= nums[i-1]
				}
				bottom = left
				leftOr = 0
			}
		}
		// după terminarea buclei [left,right] nu satisface cerința, dar [left, right+1] satisface cerința
		ans[left] = right - left + 2
	}
	return ans
}
