package main

import "slices"

func canMakeArithmeticProgression1(arr []int) bool {
	slices.Sort(arr)
	d := arr[1] - arr[0] // rația
	for i := 2; i < len(arr); i++ {
		if arr[i]-arr[i-1] != d {
			return false
		}
	}
	return true
}

func canMakeArithmeticProgression2(arr []int) bool {
	mx := slices.Max(arr)
	mn := slices.Min(arr)
	if mn == mx { // caz special: progresie aritmetică cu rația 0
		return true
	}

	if (mx-mn)%(len(arr)-1) > 0 { // rația trebuie să fie întreagă
		return false
	}
	d := (mx - mn) / (len(arr) - 1) // rația

	has := map[int]bool{}
	for _, x := range arr {
		has[x] = true
	}
	// verificăm dacă fiecare număr din mn, mn+d, mn+2d, ..., mx există (observăm că sunt n numere în total)
	// mn și mx există deja, nu trebuie verificate
	for x := mn + d; x < mx; x += d {
		if !has[x] {
			return false
		}
	}
	return true
}

func canMakeArithmeticProgression(arr []int) bool {
	mx := slices.Max(arr)
	mn := slices.Min(arr)
	if mn == mx { // caz special: progresie aritmetică cu rația 0
		return true
	}

	n := len(arr)
	if (mx-mn)%(n-1) > 0 { // rația trebuie să fie întreagă
		return false
	}
	d := (mx - mn) / (n - 1) // rația

	has := make([]bool, n)
	for _, x := range arr {
		k := (x - mn) / d
		if (x-mn)%d > 0 || has[k] { // k nu e întreg sau l-am întâlnit înainte
			return false
		}
		has[k] = true
	}
	return true
}
