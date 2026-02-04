package main

import (
	"cmp"
	"slices"
)

// https://space.bilibili.com/206214
func calc(a []int) []int {
	f := make([]int, len(a)) // f[i] reprezintă lungimea celui mai lung subarray alternant care se termină în i
	for i, x := range a {
		if i == 0 || a[i-1] == x {
			f[i] = 1
		} else if i > 1 && a[i-2] != a[i-1] && (a[i-2] < a[i-1]) == (a[i-1] > x) {
			f[i] = f[i-1] + 1
		} else {
			f[i] = 2
		}
	}
	return f
}

func longestAlternating1(nums []int) int {
	n := len(nums)
	pre := calc(nums) // pre[i] reprezintă lungimea celui mai lung subarray alternant care se termină în i

	slices.Reverse(nums)
	suf := calc(nums) // suf[i] reprezintă lungimea celui mai lung subarray alternant care începe în i
	slices.Reverse(suf)
	slices.Reverse(nums)

	// Lungimea celui mai lung subarray alternant fără ștergere de elemente
	ans := slices.Max(pre)

	// Enumerăm ștergerea lui nums[i]
	for i := 1; i < n-1; i++ {
		if nums[i-1] == nums[i+1] { // Nu se poate concatena
			continue
		}

		// Calculăm relația de mărime dintre (i-2,i-1), (i-1,i+1), (i+1,i+2)
		x := 0
		if i > 1 {
			x = cmp.Compare(nums[i-2], nums[i-1])
		}

		y := cmp.Compare(nums[i-1], nums[i+1])

		z := 0
		if i < n-2 {
			z = cmp.Compare(nums[i+1], nums[i+2])
		}

		if x == -y && x == z { // Cele două părți stânga și dreapta pot fi concatenate
			ans = max(ans, pre[i-1]+suf[i+1])
		} else {
			if x == -y {
				ans = max(ans, pre[i-1]+1) // Concatenăm doar nums[i+1]
			}
			if z == -y {
				ans = max(ans, suf[i+1]+1) // Concatenăm doar nums[i-1]
			}
		}
	}

	return ans
}

func longestAlternating(a []int) int {
	n := len(a)
	f := make([][2][2]int, n)
	for i := range f {
		f[i] = [2][2]int{{1, 1}, {1, 1}}
	}

	ans := 1
	for i := 1; i < n; i++ {
		if a[i-1] != a[i] {
			inc := 0
			if a[i-1] < a[i] {
				inc = 1
			}
			f[i][0][inc] = f[i-1][0][inc^1] + 1
			f[i][1][inc] = f[i-1][1][inc^1] + 1
		}
		if i > 1 && a[i-2] != a[i] {
			inc := 0
			if a[i-2] < a[i] {
				inc = 1
			}
			f[i][1][inc] = max(f[i][1][inc], f[i-2][0][inc^1]+1)
		}
		ans = max(ans, f[i][1][0], f[i][1][1])
	}
	return ans
}
