package main

// https://space.bilibili.com/206214
func distMoney(money, children int) int {
	money -= children // Fiecare persoană primește cel puțin 1 dolar
	if money < 0 {
		return -1
	}
	ans := min(money/7, children) // Alocare inițială, cât mai mulți copii primesc 8 dolari (atenție: deja s-a alocat 1 dolar)
	money -= ans * 7
	children -= ans
	if children == 0 && money > 0 || // Trebuie găsit un copil care a primit 8 dolari și să i se aloce restul banilor
		children == 1 && money == 3 { // Niciun copil nu poate primi exact 4 dolari
		ans--
	}
	return ans
}

func min(a, b int) int { if a > b { return b }; return a }
