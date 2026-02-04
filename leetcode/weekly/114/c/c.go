package main

// https://space.bilibili.com/206214
func minDeletionSize1(strs []string) (ans int) {
	n, m := len(strs), len(strs[0])
	a := make([]string, n) // array-ul final de șiruri obținut
next:
	for j := range m {
		for i := range n - 1 {
			if a[i]+string(strs[i][j]) > a[i+1]+string(strs[i+1][j]) {
				// coloana j nu e crescătoare, trebuie ștearsă
				ans++
				continue next
			}
		}
		// coloana j e crescătoare, e mai bine să nu o ștergem
		for i, s := range strs {
			a[i] += string(s[j])
		}
	}
	return
}

func minDeletionSize(strs []string) (ans int) {
	n, m := len(strs), len(strs[0])
	checkList := make([]int, n-1)
	for i := range checkList {
		checkList[i] = i
	}

next:
	for j := range m {
		for _, i := range checkList {
			if strs[i][j] > strs[i+1][j] {
				// coloana j nu e crescătoare, trebuie ștearsă
				ans++
				continue next
			}
		}
		// coloana j e crescătoare, e mai bine să nu o ștergem
		newCheckList := checkList[:0]
		for _, i := range checkList {
			if strs[i][j] == strs[i+1][j] {
				// literele adiacente sunt egale, în coloana următoare i și i+1 trebuie să continue comparația
				newCheckList = append(newCheckList, i)
			}
		}
		checkList = newCheckList
	}
	return
}
