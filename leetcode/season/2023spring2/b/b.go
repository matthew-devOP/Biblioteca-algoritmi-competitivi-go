package main

import (
	"math"
	"sort"
)

// https://space.bilibili.com/206214
func rampartDefensiveLine(rampart [][]int) int {
	n := len(rampart)
	s := rampart[n-1][0] - rampart[0][1]
	for _, p := range rampart[1 : n-1] {
		s -= p[1] - p[0]
	}
	return sort.Search(s/(n-2), func(m int) bool {
		m++
		preR := math.MinInt / 2
		for i, p := range rampart[:n-1] {
			r := p[1]
			space := m - (p[0] - preR) // lungimea rămasă după extinderea spre stânga
			if space > 0 {
				r += space // extindere spre dreapta
				if r > rampart[i+1][0] { // nu se poate extinde
					return true
				}
			}
			preR = r
		}
		return false
	})
}
