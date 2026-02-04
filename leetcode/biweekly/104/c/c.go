package main

// https://space.bilibili.com/206214
func maximumOr(nums []int, k int) int64 {
	allOr, fixed := 0, 0
	for _, x := range nums {
		// dacă înainte de a calcula allOr |= x, allOr și x au biți comuni de 1
		// atunci înseamnă că mai mulți nums[i] au 1 pe aceste poziții de biți
		fixed |= allOr & x // înregistrează biții comuni de 1 în fixed
		allOr |= x         // OR pentru toate numerele
	}

	ans := 0
	for _, x := range nums {
		ans = max(ans, (allOr^x)|fixed|x<<k)
	}
	return int64(ans)
}

func maximumOr2(nums []int, k int) int64 {
	n := len(nums)
	suf := make([]int, n)
	for i := n - 2; i >= 0; i-- {
		suf[i] = suf[i+1] | nums[i+1]
	}

	ans, pre := 0, 0
	for i, x := range nums {
		ans = max(ans, pre|x<<k|suf[i])
		pre |= x
	}
	return int64(ans)
}
