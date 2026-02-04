package main

/*

Live la ora 14:00 pe B Station prezentând problemele de la Weekly Contest, cei interesați pot să [urmărească](https://space.bilibili.com/206214/dynamic)~

---

*/

// https://space.bilibili.com/206214
func minimumOperations(nums []int) int {
	set := map[int]struct{}{}
	for _, x := range nums {
		if x > 0 {
			set[x] = struct{}{}
		}
	}
	return len(set)
}
