package main

// O(n) 一次遍历 + O(1) 空间

// github.com/EndlessCheng/codeforces-go
func minimumBuckets(street string) (ans int) {
	bucketPos := -2 // poziția unde a fost plasat ultimul găleată
	for i, ch := range street {
		if ch == 'H' { // parcurge fiecare casă
			if bucketPos == i-1 { // găleată deja plasată în stânga, nu face nimic
			} else if i+1 < len(street) && street[i+1] == '.' { // greedy: mai întâi consideră plasarea găleții în dreapta
				bucketPos = i + 1
				ans++
			} else if i > 0 && street[i-1] == '.' { // apoi consideră plasarea găleții în stânga
				ans++
			} else { // fără soluție: nu există spațiu liber nici în stânga, nici în dreapta
				return -1
			}
		}
	}
	return
}
