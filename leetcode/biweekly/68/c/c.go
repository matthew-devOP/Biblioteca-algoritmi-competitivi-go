package main

// https://space.bilibili.com/206214
func canBeValid(s, locked string) bool {
	if len(s)%2 > 0 {
		return false
	}
	mn, mx := 0, 0
	for i, lock := range locked {
		if lock == '1' { // nu poate fi schimbat
			d := 1 - int(s[i]%2*2) // paranteza stângă este 1, paranteza dreaptă este -1
			mx += d
			if mx < 0 { // c nu poate fi negativ
				return false
			}
			mn += d
		} else { // poate fi schimbat
			mx++ // schimbă în paranteză dreaptă
			mn-- // schimbă în paranteză stângă
		}
		if mn < 0 { // c nu poate fi negativ
			mn = 1 // în acest moment, intervalul de valori pentru c este număr impar, cel mai mic impar este 1
		}
	}
	return mn == 0 // înseamnă că în final c poate fi 0
}
