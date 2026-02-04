package main

import (
	"math"
	"strings"
)

// https://space.bilibili.com/206214
// calculare array pi pentru șirul p
func calcPi(p string) []int {
	pi := make([]int, len(p))
	match := 0
	for i := 1; i < len(pi); i++ {
		v := p[i]
		for match > 0 && p[match] != v {
			match = pi[match-1]
		}
		if p[match] == v {
			match++
		}
		pi[i] = match
	}
	return pi
}

// caută pattern-ul p în textul s, returnează toate pozițiile de potrivire cu succes (indicele lui p[0] în s)
func kmpSearch(s, p string) (pos []int) {
	if p == "" {
		// toate pozițiile din s pot potrivi șirul gol, inclusiv len(s)
		pos = make([]int, len(s)+1)
		for i := range pos {
			pos[i] = i
		}
		return
	}
	pi := calcPi(p)
	match := 0
	for i := range s {
		v := s[i]
		for match > 0 && p[match] != v {
			match = pi[match-1]
		}
		if p[match] == v {
			match++
		}
		if match == len(p) {
			pos = append(pos, i-len(p)+1)
			match = pi[match-1]
		}
	}
	return
}

func shortestMatchingSubstring(s, p string) int {
	sp := strings.Split(p, "*")
	p1, p2, p3 := sp[0], sp[1], sp[2]

	// toate pozițiile de potrivire ale celor trei segmente în s
	pos1 := kmpSearch(s, p1)
	pos2 := kmpSearch(s, p2)
	pos3 := kmpSearch(s, p3)

	ans := math.MaxInt
	i, k := 0, 0
	// enumerează mijlocul (al doilea segment), menține cele mai apropiate stânga și dreapta (primul și al treilea segment)
	for _, j := range pos2 {
		// caută în dreapta subșirul cel mai apropiat de j (dar fără suprapunere)
		for k < len(pos3) && pos3[k] < j+len(p2) {
			k++
		}
		if k == len(pos3) { // nu există în dreapta
			break
		}
		// caută în stânga subșirul cel mai apropiat de j (dar fără suprapunere)
		for i < len(pos1) && pos1[i] <= j-len(p1) {
			i++
		}
		// după terminarea buclei, posL[i-1] este indicele subșirului cel mai apropiat de j în stânga (indicele primei litere în s)
		if i > 0 {
			ans = min(ans, pos3[k]+len(p3)-pos1[i-1])
		}
	}
	if ans == math.MaxInt {
		return -1
	}
	return ans
}
