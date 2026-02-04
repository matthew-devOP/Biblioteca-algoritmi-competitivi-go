package main

// github.com/EndlessCheng/codeforces-go
func sumOddLengthSubarrays2(a []int) (ans int) {
	for i := range a {
		s := 0
		for j := i; j < len(a); j++ {
			s += a[j]
			if (j-i)&1 == 0 {
				ans += s
			}
		}
	}
	return
}

// Soluție O(n), calculare contribuția fiecărui număr:
// pentru un număr a[i], dacă apare într-un subarray de lungime impară
// există două cazuri: atât în stânga cât și în dreapta lui a[i] sunt numere impare, sau atât în stânga cât și în dreapta sunt numere pare
func sumOddLengthSubarrays(a []int) (ans int) {
	n := len(a)
	for i, v := range a {
		ans += ((i+1)/2*((n-i)/2) + (i/2+1)*((n-1-i)/2+1)) * v
	}
	return
}
