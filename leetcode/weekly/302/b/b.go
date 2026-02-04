package main

import "math"

// https://space.bilibili.com/206214/
func maximumSum(nums []int) int {
	ans := -1
	mx := [82]int{} // Cel mult 9 cifre de 9 adunate
	for i := range mx {
		mx[i] = math.MinInt
	}
	for _, num := range nums { // Enumeră num = nums[j]
		s := 0 // Suma cifrelor lui num
		for x := num; x > 0; x /= 10 { // Enumeră fiecare cifră a lui num
			s += x % 10
		}
		ans = max(ans, mx[s]+num) // Găsește în stânga cel mai mare nums[i] cu sumă de cifre s
		mx[s] = max(mx[s], num)   // Menține elementul maxim cu suma cifrelor egală cu s
	}
	return ans
}
