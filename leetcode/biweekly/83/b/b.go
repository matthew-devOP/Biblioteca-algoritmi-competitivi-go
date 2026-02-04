package main

// https://space.bilibili.com/206214/dynamic
func zeroFilledSubarray1(nums []int) (ans int64) {
	last := -1
	for i, x := range nums {
		if x != 0 {
			last = i // înregistrează poziția ultimului element diferit de 0
		} else {
			ans += int64(i - last)
		}
	}
	return
}

func zeroFilledSubarray(nums []int) (ans int64) {
	cnt0 := 0
	for _, x := range nums {
		if x != 0 {
			cnt0 = 0
		} else {
			cnt0++ // sub-array-ul de numai 0 cu capăt drept în i are cu unul mai mult decât sub-array-ul cu capăt drept în i-1
			ans += int64(cnt0)
		}
	}
	return
}
