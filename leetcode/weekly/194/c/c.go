package main

import "github.com/emirpasic/gods/v2/trees/redblacktree"

func avoidFlood1(rains []int) []int {
	ans := make([]int, len(rains))
	fullDay := map[int]int{}                    // lac -> zi când s-a umplut
	dryDay := redblacktree.New[int, struct{}]() // zile nefolosite de uscare
	for i, lake := range rains {
		if lake == 0 {
			ans[i] = 1                // alegem mai întâi un lac oarecare pentru uscare
			dryDay.Put(i, struct{}{}) // salvăm ziua de uscare
			continue
		}
		if j, ok := fullDay[lake]; ok {
			// trebuie să uscăm lake-ul după j și înainte de i
			// alegem cea mai devreme zi de uscare nefolosită; dacă alegem mai târziu, ar putea duce la lipsa de zile disponibile pentru alte lacuri
			node, _ := dryDay.Ceiling(j)
			if node == nil {
				return nil // nu putem preveni inundația
			}
			ans[node.Key] = lake
			dryDay.Remove(node.Key) // node.Key a fost folosit, îl eliminăm
		}
		ans[i] = -1
		fullDay[lake] = i // inserare sau actualizare zi de umplere
	}
	return ans
}

func avoidFlood(rains []int) []int {
	n := len(rains)
	// Union-Find nerecursiv
	fa := make([]int, n+1)
	for i := range fa {
		fa[i] = i
	}
	find := func(x int) int {
		rt := x
		for fa[rt] != rt {
			rt = fa[rt]
		}
		for fa[x] != rt {
			fa[x], x = rt, fa[x]
		}
		return rt
	}

	ans := make([]int, n)
	fullDay := map[int]int{} // lac -> zi când s-a umplut
	for i, lake := range rains {
		if lake == 0 {
			ans[i] = 1 // alegem mai întâi un lac oarecare pentru uscare
			continue
		}
		if j, ok := fullDay[lake]; ok {
			// trebuie să uscăm lake-ul după j și înainte de i
			// alegem cea mai devreme zi de uscare nefolosită; dacă alegem mai târziu, ar putea duce la lipsa de zile disponibile pentru alte lacuri
			dryDay := find(j + 1)
			if dryDay >= i {
				return nil // nu putem preveni inundația
			}
			ans[dryDay] = lake
			fa[dryDay] = find(dryDay + 1) // ștergem dryDay
		}
		ans[i] = -1
		fa[i] = i + 1 // ștergem i
		fullDay[lake] = i // inserare sau actualizare zi de umplere
	}
	return ans
}
