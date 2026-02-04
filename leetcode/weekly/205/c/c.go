package main

// github.com/EndlessCheng/codeforces-go
func minCost(colors string, neededTime []int) (ans int) {
	maxT := 0
	for i, t := range neededTime {
		ans += t
		maxT = max(maxT, t)
		if i == len(colors)-1 || colors[i] != colors[i+1] {
			// Am parcurs până la sfârșitul segmentului de culoare continuă
			ans -= maxT // Nu elimină balonul cu timpul maxim
			maxT = 0    // Pregătire pentru calcularea timpului maxim al următorului segment
		}
	}
	return
}
