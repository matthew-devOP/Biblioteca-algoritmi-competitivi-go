package main

/*
deoarece ne interesează doar paritatea numărului de apariții pentru fiecare literă, putem converti "numărul de apariții al literei" în "paritatea numărului de apariții", reprezentat ca un șir binar de lungime $10$, unde bitul $i$ este $0$ dacă litera mică $i$ apare de un număr par de ori, și $1$ dacă apare de un număr impar de ori.

considerând suma prefix a numărului de apariții, deoarece ne interesează doar paritatea, o putem trata ca un șir binar de lungime $10$. dacă două sume prefix cu indici diferiți sunt identice, înseamnă că toate literele din substring-ul dintre cei doi indici apar de un număr par de ori, satisfăcând cerința problemei.

prin urmare, în timp ce calculăm suma prefix, folosim un array $cnt$ de lungime $2^{10}=1024$ pentru a număra de câte ori apare fiecare șir binar al sumei prefix, obținând astfel numărul de perechi cu aceeași sumă prefix.

pentru "cel mult o literă apare de un număr impar de ori", putem inversa fiecare bit al sumei prefix curente și apoi căuta în $cnt$ numărul de apariții al acelei sume prefix.

suma tuturor contorizărilor este răspunsul.

această tehnică este frecvent folosită în problemele cu sumă prefix, de exemplu ["560. Subarray Sum Equals K"](https://leetcode-cn.com/problems/subarray-sum-equals-k/).

*/

// github.com/EndlessCheng/codeforces-go
func wonderfulSubstrings(word string) int64 {
	cnt := [1024]int{1} // șirul vid corespunde șirului binar 0, cu numărul de apariții 1
	ans, pre := 0, 0
	for _, b := range word {
		pre ^= 1 << (b - 'a') // calculăm suma prefix curentă
		ans += cnt[pre] // toate literele apar de un număr par de ori
		for i := 1; i < 1024; i <<= 1 { // enumerăm cazul în care o literă apare de un număr impar de ori
			ans += cnt[pre^i] // inversăm paritatea numărului de apariții pentru litera i
		}
		cnt[pre]++
	}
	return int64(ans)
}
