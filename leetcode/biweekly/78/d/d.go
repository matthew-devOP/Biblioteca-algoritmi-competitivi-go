package main

import "math"

func largestVariance(s string) (ans int) {
	var f0, f1 [26][26]int
	for i := range f1 {
		for j := range f1[i] {
			f1[i][j] = math.MinInt
		}
	}

	for _, ch := range s {
		ch -= 'a'
		// când parcurgem ch, trebuie să calculăm doar stările cu a=ch sau b=ch, celelalte stări nu au legătură cu ch, valoarea f nu se schimbă
		for i := range 26 {
			if i == int(ch) {
				continue
			}
			// presupunem că litera cu cele mai multe apariții a=ch, actualizează toate stările cu b=i
			f0[ch][i] = max(f0[ch][i], 0) + 1
			f1[ch][i] += 1
			// presupunem că litera cu cele mai puține apariții b=ch, actualizează toate stările cu a=i
			f0[i][ch] = max(f0[i][ch], 0) - 1
			f1[i][ch] = f0[i][ch]
			ans = max(ans, f1[ch][i], f1[i][ch])
		}
	}
	return
}

func largestVariance1(s string) (ans int) {
	for a := 'a'; a <= 'z'; a++ {
		for b := 'a'; b <= 'z'; b++ {
			if a == b {
				continue
			}
			f0, f1 := 0, math.MinInt
			for _, ch := range s {
				if ch == a {
					f0 = max(f0, 0) + 1
					f1++
				} else if ch == b {
					f1, f0 = max(f0, 0)-1, max(f0, 0)-1
				} // else { f0 = max(f0, 0) } poate fi calculat când ch este egal cu a sau b, f1 nu se schimbă
				ans = max(ans, f1)
			}
		}
	}
	return
}
