package main

// https://space.bilibili.com/206214
func minMoves(balance []int) int64 {
	negIdx := -1
	total := 0
	for i, x := range balance {
		total += x
		if x < 0 {
			negIdx = i
		}
	}
	if total < 0 { // Suma totală trebuie să fie non-negativă
		return -1
	}
	if negIdx < 0 { // Nu există numere negative, nu sunt necesare operații
		return 0
	}

	n := len(balance)
	need := -balance[negIdx]
	ans := 0
	for dis := 1; ; dis++ { // Mutăm numerele la distanță dis de negIdx către negIdx
		s := balance[(negIdx-dis+n)%n] + balance[(negIdx+dis)%n]
		if s >= need {
			ans += need * dis // need numere de 1 mutate de dis ori
			return int64(ans)
		}
		ans += s * dis // s numere de 1 mutate de dis ori
		need -= s
	}
}
