package main

import (
	"slices"
	"sort"
)

// https://space.bilibili.com/206214/dynamic
func successfulPairs1(spells, potions []int, success int64) []int {
	slices.Sort(potions)
	for i, x := range spells {
		spells[i] = len(potions) - sort.SearchInts(potions, (int(success)-1)/x+1)
	}
	return spells
}

func successfulPairs(spells, potions []int, success int64) []int {
	mx := slices.Max(potions)
	cnt := make([]int, mx+1)
	for _, y := range potions {
		cnt[y]++ // numără apariția fiecărei poțiuni
	}
	// calculează suma de sufixe pentru cnt
	for i := mx - 1; i >= 0; i-- {
		cnt[i] += cnt[i+1]
	}
	// după calcul, cnt[i] este numărul de poțiuni cu valoare >= i

	for i, x := range spells {
		low := (int(success)-1)/x + 1
		if low <= mx {
			spells[i] = cnt[low]
		} else {
			spells[i] = 0
		}
	}
	return spells
}
