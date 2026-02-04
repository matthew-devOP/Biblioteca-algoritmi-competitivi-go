package main

import "slices"

const mod = 1_000_000_007

var pow2 = [100_000]int{1}

func init() {
	for i := 1; i < len(pow2); i++ {
		pow2[i] = pow2[i-1] * 2 % mod
	}
}

func numSubseq(nums []int, target int) (ans int) {
	slices.Sort(nums)
	left, right := 0, len(nums)-1
	for left <= right {
		if nums[left]+nums[right] <= target {
			// nums[left] poate fi valoarea minimă a subsecvenței
			// restul numerelor cu indici în [left+1,right] pot fi alese sau nu
			ans += pow2[right-left]
			left++
		} else {
			// nums[right] este prea mare, chiar și adunând cu valoarea minimă rămasă nums[left] nu satisface cerința
			right--
		}
	}
	return ans % mod
}
