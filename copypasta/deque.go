package copypasta

import "sort"

// Deque (Coadă Dublu-Încheiată)
// Implementată cu două slice-uri cap la cap
// Dacă știi cantitatea de date dinainte, poți crea un slice de 2x mărimea datelor, folosind doi indici pentru cap/coadă, inițializați la mijloc
// Aplicație: Drum Minim 0-1 în graph.go
// https://codeforces.com/problemset/problem/1584/E 2300 Deque Monotonă

// l-1,...1,0,0,1...,r-1
type deque struct{ l, r []int }

func (q deque) empty() bool {
	return len(q.l) == 0 && len(q.r) == 0
}

func (q deque) size() int {
	return len(q.l) + len(q.r)
}

func (q *deque) pushFront(v int) {
	q.l = append(q.l, v)
}

func (q *deque) pushBack(v int) {
	q.r = append(q.r, v)
}

func (q *deque) popFront() (v int) {
	if len(q.l) > 0 {
		q.l, v = q.l[:len(q.l)-1], q.l[len(q.l)-1]
	} else {
		v, q.r = q.r[0], q.r[1:]
	}
	return
}

func (q *deque) popBack() (v any) {
	if len(q.r) > 0 {
		q.r, v = q.r[:len(q.r)-1], q.r[len(q.r)-1]
	} else {
		v, q.l = q.l[0], q.l[1:]
	}
	return
}

func (q deque) front() int {
	if len(q.l) > 0 {
		return q.l[len(q.l)-1]
	}
	return q.r[0]
}

func (q deque) back() int {
	if len(q.r) > 0 {
		return q.r[len(q.r)-1]
	}
	return q.l[0]
}

// 0 <= i < q.size()
func (q deque) get(i int) int {
	if i < len(q.l) {
		return q.l[len(q.l)-1-i]
	}
	return q.r[i-len(q.l)]
}

// Presupune că q este sortat, căutare binară pentru primul număr >= v
func (q deque) search(v int) int {
	if len(q.l) > 0 && v <= q.l[0] {
		// q.l este descrescător
		i := sort.Search(len(q.l), func(i int) bool { return q.l[i] < v })
		return len(q.l) - i
	}
	return len(q.l) + sort.SearchInts(q.r, v)
}
