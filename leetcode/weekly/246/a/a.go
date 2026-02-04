package main

/*
deoarece ultima cifră a unui număr impar este impară, căutăm de la dreapta la stânga prima cifră impară, ștergem șirul de după ea, și ce rămâne e cel mai mare număr impar
*/

// github.com/EndlessCheng/codeforces-go
func largestOddNumber(s string) string {
	i := len(s) - 1
	for ; i >= 0 && s[i]&1 == 0; i-- {
	}
	return s[:i+1]
}
