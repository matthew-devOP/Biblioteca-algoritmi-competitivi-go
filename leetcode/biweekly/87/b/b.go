package main

import "slices"

// https://space.bilibili.com/206214
func matchPlayersAndTrainers1(players, trainers []int) int {
	slices.Sort(players)
	slices.Sort(trainers)
	j, m := 0, len(trainers)
	for i, p := range players {
		for j < m && trainers[j] < p {
			j++
		}
		if j == m { // nu se poate găsi antrenor potrivit
			return i
		}
		j++ // potrivește cu un antrenor
	}
	return len(players) // toți sportivii au antrenor potrivit
}

func matchPlayersAndTrainers(players, trainers []int) int {
	slices.Sort(players)
	slices.Sort(trainers)
	j, m := 0, len(players)
	for _, t := range trainers {
		if j < m && players[j] <= t {
			j++
		}
	}
	return j
}
