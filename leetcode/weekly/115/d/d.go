package main

import "slices"

// github.com/EndlessCheng/codeforces-go
func minDeletionSize(strs []string) int {
	// pentru fiecare rând, literele din coloana j sunt <= literele din coloana i?
	lessEq := func(j, i int) bool {
		for _, s := range strs {
			if s[j] > s[i] {
				return false
			}
		}
		return true
	}

	m := len(strs[0])
	f := make([]int, m)
	for i := range m {
		for j := range i {
			// dacă f[j] <= f[i], nu mai trebuie să rulăm lessEq care e O(n)
			if f[j] > f[i] && lessEq(j, i) {
				f[i] = f[j]
			}
		}
		f[i]++
	}
	return m - slices.Max(f)
}
