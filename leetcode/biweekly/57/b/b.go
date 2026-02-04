package main

import (
	"container/heap"
	"sort"
)

// Linie de scanare evenimente + Heap

// github.com/EndlessCheng/codeforces-go
func smallestChair(times [][]int, targetFriend int) int {
	// în ordine cronologică, înregistrează numărul prietenului corespunzător fiecărui eveniment de sosire și plecare
	events := make([][2][]int, 1e5+1)
	for i, t := range times {
		l, r := t[0], t[1]
		events[l][1] = append(events[l][1], i) // prieten sosește
		events[r][0] = append(events[r][0], i) // prieten pleacă
	}

	// inițializează scaunele neocupate
	n := len(times)
	unoccupied := hp{make([]int, n)}
	for i := range unoccupied.IntSlice {
		unoccupied.IntSlice[i] = i
	}

	// scanează fiecare eveniment în ordine cronologică
	belong := make([]int, n)
	for _, e := range events {
		for _, id := range e[0] { // prieten pleacă
			heap.Push(&unoccupied, belong[id]) // returnează scaunul
		}
		for _, id := range e[1] { // prieten sosește
			belong[id] = heap.Pop(&unoccupied).(int) // înregistrează numărul prietenului care ocupă scaunul
			if id == targetFriend {
				return belong[id]
			}
		}
	}
	return 0
}

type hp struct{ sort.IntSlice }

func (h *hp) Push(v interface{}) { h.IntSlice = append(h.IntSlice, v.(int)) }
func (h *hp) Pop() interface{}   { a := h.IntSlice; v := a[len(a)-1]; h.IntSlice = a[:len(a)-1]; return v }
