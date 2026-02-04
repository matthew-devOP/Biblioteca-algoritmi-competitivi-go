package main

import "sort"

// https://space.bilibili.com/206214
func countStableSubarrays1(nums []int, queries [][]int) []int64 {
	n := len(nums)
	// Găsim segmentele crescătoare
	left := []int{}   // Capătul stâng al segmentului crescător
	sum := []int64{0} // Suma prefix a numărului de subarray-uri crescătoare
	start := 0
	for i, x := range nums {
		if i == n-1 || x > nums[i+1] {
			// Am găsit un segment crescător [start, i]
			left = append(left, start)
			m := int64(i - start + 1)
			// Un subarray de lungime m conține m*(m+1)/2 subarray-uri crescătoare
			// Calculăm suma prefix a m*(m+1)/2
			sum = append(sum, sum[len(sum)-1]+m*(m+1)/2)
			start = i + 1 // Capătul stâng al următorului segment crescător
		}
	}

	ans := make([]int64, len(queries))
	for k, q := range queries {
		l, r := q[0], q[1]
		i := sort.SearchInts(left, l+1)     // Primul interval cu capătul stâng strict mai mare decât l
		j := sort.SearchInts(left, r+1) - 1 // Ultimul interval care conține r

		// l și r sunt în același interval
		if i > j {
			m := int64(r - l + 1)
			ans[k] = m * (m + 1) / 2
			continue
		}

		// l și r sunt în intervale diferite
		// Împărțim în trei segmente [l, left[i]) + [left[i], left[j]) + [left[j], r]
		// Numărul de subarray-uri din segmentul de mijloc se calculează cu suma prefix
		m := int64(left[i] - l)
		m2 := int64(r - left[j] + 1)
		ans[k] = m*(m+1)/2 + (sum[j] - sum[i]) + m2*(m2+1)/2
	}
	return ans
}

func countStableSubarrays(nums []int, queries [][]int) []int64 {
	n := len(nums)
	// Calculăm suma prefix a numărului de subarray-uri crescătoare
	sum := make([]int64, n+1)
	cnt := 0
	for i, x := range nums {
		if i > 0 && x < nums[i-1] {
			cnt = 0
		}
		cnt++
		// Acum cnt reprezintă numărul de subarray-uri crescătoare cu capăt drept în i
		sum[i+1] = sum[i] + int64(cnt)
	}

	// nxt[i] reprezintă capătul stâng al următorului segment crescător la dreapta lui i, dacă nu există este n
	nxt := make([]int, n)
	nxt[n-1] = n
	for i := n - 2; i >= 0; i-- {
		if nums[i] <= nums[i+1] {
			nxt[i] = nxt[i+1]
		} else {
			nxt[i] = i + 1
		}
	}

	ans := make([]int64, len(queries))
	for k, q := range queries {
		l, r := q[0], q[1]
		l2 := nxt[l]
		if l2 > r { // l și r sunt în același interval
			m := int64(r - l + 1)
			ans[k] = m * (m + 1) / 2
		} else { // l și r sunt în intervale diferite
			// Împărțim în [l, l2) + [l2, r]
			// Deoarece fiecare capăt drept din [l2, r] are capătul stâng corespunzător în [l2, r], putem calcula cu suma prefix
			m := int64(l2 - l)
			ans[k] = m*(m+1)/2 + sum[r+1] - sum[l2]
		}
	}
	return ans
}
