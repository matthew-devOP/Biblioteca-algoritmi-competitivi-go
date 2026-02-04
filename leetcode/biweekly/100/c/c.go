package main

// https://space.bilibili.com/206214
func findScore(nums []int) (ans int64) {
	for i, n := 0, len(nums); i < n; i += 2 { // Dacă i este ales, i+1 nu poate fi ales
		i0 := i
		for i+1 < n && nums[i] > nums[i+1] { // Găsește fundul pantei descendente
			i++
		}
		for j := i; j >= i0; j -= 2 { // De la fundul i la vârful i0, acumulează din 2 în 2
			ans += int64(nums[j])
		}
	}
	return
}
