package main

// github.com/EndlessCheng/codeforces-go
func buildArray(nums []int) []int {
	for i, x := range nums {
		if x < 0 { // deja marcat, înseamnă că a fost calculat anterior
			continue
		}
		cur := i
		for nums[cur] != i {
			nxt := nums[cur]
			nums[cur] = ^nums[nxt] // mutăm numărul următor aici, marcând simultan (prin negare)
			cur = nxt
		}
		nums[cur] = ^x // ultimul număr din acest ciclu, următorul său număr e punctul de start nums[i]
	}
	for i, x := range nums {
		nums[i] = ^x // restaurăm
	}
	return nums
}

func buildArray1(nums []int) []int {
	ans := make([]int, len(nums))
	for i, x := range nums {
		ans[i] = nums[x]
	}
	return ans
}
