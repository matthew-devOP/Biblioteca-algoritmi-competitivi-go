package copypasta

import (
	"container/heap"
	"sort"
)

/*
Problemele LeetCode de pe această pagină au fost organizate în [Lista de Probleme] Structuri de Date Comune
https://leetcode.cn/circle/discuss/mOr1u6/

Vizualizare https://visualgo.net/zh/heap
[Demonstrație] Complexitatea de timp pentru Heapify este O(n) https://leetcode.cn/problems/take-gifts-from-the-richest-pile/solution/yuan-di-dui-hua-o1-kong-jian-fu-ti-dan-p-fzdh/

Probleme de Bază
https://atcoder.jp/contests/abc212/tasks/abc212_d
https://atcoder.jp/contests/abc379/tasks/abc379_d

Menținere dinamică a celor mai mari k numere folosește Min Heap, menținere dinamică a celor mai mici k numere folosește Max Heap
https://codeforces.com/problemset/problem/1969/D 1900

Al K-lea cel mai Mic/Mare (Valoare/Sumă)
https://atcoder.jp/contests/abc297/tasks/abc297_e
https://codeforces.com/problemset/problem/1106/D 1500
https://codeforces.com/problemset/problem/1140/C 1600
- https://atcoder.jp/contests/abc376/tasks/abc376_e
https://codeforces.com/problemset/problem/1862/E 1600
https://codeforces.com/problemset/problem/1862/E 1600
https://codeforces.com/problemset/problem/1935/C 1800
https://codeforces.com/problemset/problem/1196/F 2200

Simulare
LC2532 https://leetcode.cn/problems/time-to-cross-a-bridge/
https://codeforces.com/problemset/problem/1985/F 1500
https://codeforces.com/problemset/problem/1945/G 2500

Gândire·Transformare
https://www.luogu.com.cn/problem/P5930
- 3D 接雨水 LC407 https://leetcode.cn/problems/trapping-rain-water-ii/
https://www.luogu.com.cn/problem/P2859
https://www.luogu.com.cn/problem/P4952 Enumerare Mediană
LC857 https://leetcode.cn/problems/minimum-cost-to-hire-k-workers/
https://codeforces.com/problemset/problem/912/D 2100 Contribuție
https://codeforces.com/problemset/problem/713/C 2300 Număr minim operații pentru secvență strict crescătoare (+1/-1)
- https://codeforces.com/blog/entry/47094?#comment-315068
- https://codeforces.com/blog/entry/77298 Slope trick
https://codeforces.com/problemset/problem/884/D 2300 Reconstrucție din rezultat (similar Codare Huffman)
https://codeforces.com/problemset/problem/1251/E2 2400
- Sortează după (mi,pi), apoi desenează (i,mi) în sistem de coordonate cartezian
- Inițial, punctele sub dreapta y=x pot fi considerate "gratuite", dacă există puncte care nu pot fi gratuite, consideră cel mai mic pi din segmentul de la ultimul punct non-gratuit până la final, apoi ridică y=x la y=x+1 și continuă comparația
- Menținerea celui mai mic pi se poate face cu Min Heap
https://codeforces.com/problemset/problem/505/E 2900
https://atcoder.jp/contests/agc057/tasks/agc057_b
https://ac.nowcoder.com/acm/contest/65157/C
https://www.luogu.com.cn/problem/P7840
- https://atcoder.jp/contests/abc359/tasks/abc359_f
https://atcoder.jp/contests/arc051/tasks/arc051_c 1898=CF2147

A k-a cea mai mică sumă de subsecvență https://codeforces.com/gym/101234/problem/G https://leetcode.cn/problems/find-the-k-sum-of-an-array/
- Idee în soluția mea https://leetcode.cn/problems/find-the-k-sum-of-an-array/solution/zhuan-huan-dui-by-endlesscheng-8yiq/

Săli de Ședințe
https://codeforces.com/problemset/problem/845/C
https://leetcode.cn/problems/meeting-rooms-ii/
https://leetcode.cn/problems/meeting-rooms-iii/
https://leetcode.cn/problems/t3fKg1/
https://leetcode.cn/problems/minimum-time-to-complete-all-tasks/

Greedy cu Regret bazat pe Heap (Heap de Regret)
- [630. Orar de Cursuri III](https://leetcode.cn/problems/course-schedule-iii/)
   - JSOI07 Reparație Urgentă Clădiri https://www.luogu.com.cn/problem/P4053
- [2463. Distanță Totală Minimă de Deplasare](https://leetcode.cn/problems/minimum-total-distance-traveled/) Realizează O((n+m)log(n+m)) Simulare flux de cost
   - https://codeforces.com/problemset/problem/797/F 2600
   - https://www.cnblogs.com/Scarab/p/17672813.html
Lista de Probleme https://www.luogu.com.cn/training/8793
https://www.luogu.com.cn/problem/P2949 Problemă Clasică
https://www.luogu.com.cn/problem/P3045
https://www.luogu.com.cn/problem/P11457
https://codeforces.com/problemset/problem/1526/C2 1600
https://codeforces.com/problemset/problem/1779/C 1600 Sumă Prefix Recomandat
https://codeforces.com/problemset/problem/730/I 2000
- Versiune Întărită https://atcoder.jp/contests/agc018/tasks/agc018_c
https://codeforces.com/problemset/problem/1974/G 2000
https://atcoder.jp/contests/abc249/tasks/abc249_f 1786=CF2062
https://codeforces.com/problemset/problem/1428/E 2200 Folosește heap pentru a corecta continuu decizia optimă
https://atcoder.jp/contests/aising2020/tasks/aising2020_e 2133=CF2324 Versiunea Întărită a Luogu P2949
https://codeforces.com/problemset/problem/767/E 2400 Fără rest
https://codeforces.com/problemset/problem/865/D 2400 Tranzacționare Acțiuni
https://codeforces.com/problemset/problem/1852/C 2400 Idee Diferențe
https://codeforces.com/problemset/problem/3/D 2600 Dificultate Artificială
https://codeforces.com/problemset/problem/436/E 2600
https://www.cnblogs.com/nth-element/p/11768155.html
Vezi și slopeTrick în dp.go

Simulare Flux de Cost
https://www.luogu.com/article/wn7c3auk 模拟费用流小记 by command_block
https://www.cnblogs.com/Call-me-Eric/p/17878027.html
https://blog.csdn.net/wyy603/article/details/105038432
https://www.luogu.com.cn/problem/P4694
https://uoj.ac/problem/455
https://www.luogu.com.cn/problem/P1484
https://codeforces.com/problemset/problem/730/I 2000
https://www.luogu.com.cn/problem/P6122

Probleme Greedy pe Intervale
Număr Minim de Partiții în Intervale Disjuncte
- https://www.acwing.com/problem/content/113/
- https://www.acwing.com/problem/content/908/
- https://codeforces.com/problemset/problem/845/C
https://codeforces.com/problemset/problem/555/B
Intersecție Maximă de Intervale https://codeforces.com/problemset/problem/754/D
https://codeforces.com/problemset/problem/1701/D
Plasare Bile în Intervale https://atcoder.jp/contests/abc214/tasks/abc214_e

[Întrebare] Pentru toate permutările de la 1~n, câte permutări devin array-uri sortate după heapify?

*/

// Toate acestea sunt Min Heap-uri

type hp struct{ sort.IntSlice } // Moștenește Len Less Swap de la sort.IntSlice, astfel trebuie implementate doar Push și Pop

//func (h hp) Less(i, j int) bool { return h.IntSlice[i] > h.IntSlice[j] } // Adaugă această linie pentru Max Heap
func (h *hp) Push(v any) { h.IntSlice = append(h.IntSlice, v.(int)) }
func (h *hp) Pop() any   { a := h.IntSlice; v := a[len(a)-1]; h.IntSlice = a[:len(a)-1]; return v }
func (h *hp) push(v int) { heap.Push(h, v) }
func (h *hp) pop() int   { return heap.Pop(h).(int) } // Ușor încapsulat pentru utilizare ușoară

// EXTRA: Inspirat din Python, introducem următoarele două metode mai eficiente (comparativ cu apeluri push + pop separate)
// replace scoate și returnează vârful heap-ului, în același timp inserează v în heap
// Necesită ca h să fie non-vid
func (h *hp) replace(v int) int {
	top := h.IntSlice[0]
	h.IntSlice[0] = v
	heap.Fix(h, 0)
	return top
}

// pushPop inserează mai întâi v în heap, apoi scoate și returnează vârful
// Utilizare: vezi dynamicMedians mai jos
func (h *hp) pushPop(v int) int {
	if h.Len() > 0 && v > h.IntSlice[0] { // Pentru Max Heap schimbă în v < h.IntSlice[0]
		v, h.IntSlice[0] = h.IntSlice[0], v
		heap.Fix(h, 0)
	}
	return v
}

// Heap-uri în Vârf Opus: Mediane Prefix
// Returnează array-ul medians, unde medians[i] este mediana prefixului a[:i+1]
// Dacă lungimea prefixului este pară, ia pe cel mai mare ca mediană
// LC295 https://leetcode.cn/problems/find-median-from-data-stream/
// - https://www.luogu.com.cn/problem/P1168
func dynamicMedians(a []int) []int {
	medians := make([]int, len(a))
	l := hp{} // Max Heap, elemente negate
	r := hp{} // Min Heap
	for i, v := range a {
		if l.Len() == r.Len() {
			r.push(-l.pushPop(-v))
		} else {
			l.push(-r.pushPop(v))
		}
		// Dacă i este impar, cealaltă mediană este -l.IntSlice[0]
		medians[i] = r.IntSlice[0]
	}
	return medians
}

////

// Tip Personalizat (int32 poate fi înlocuit cu alte tipuri)
type hp32 []int32

func (h hp32) Len() int           { return len(h) }
func (h hp32) Less(i, j int) bool { return h[i] < h[j] } // > pentru Max Heap
func (h hp32) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *hp32) Push(v any)        { *h = append(*h, v.(int32)) }
func (h *hp32) Pop() any          { a := *h; v := a[len(a)-1]; *h = a[:len(a)-1]; return v }
func (h *hp32) push(v int32)      { heap.Push(h, v) }
func (h *hp32) pop() int32        { return heap.Pop(h).(int32) } // Ușor încapsulat pentru utilizare ușoară

////

// Heap cu suport pentru modificare și ștergere de elemente specifice
// Utilizare: apelarea push returnează un pointer *viPair, notat p
// Stochează p altundeva (precum slice sau map), poți modifica direct p.v în exterior apoi apela fix(p.hi), astfel modificând elementul specific din heap
// Apelarea remove(p.hi) poate șterge p din heap
// Exemplu https://atcoder.jp/contests/abc170/tasks/abc170_e
// Simulează multiset https://codeforces.com/problemset/problem/1106/E
type viPair struct {
	v  int
	hi int // Indicele lui *viPair în mh, se schimbă automat cu operațiile Push Pop etc.
}
type mh []*viPair // mh înseamnă modifiable heap (heap modificabil)

func (h mh) Len() int              { return len(h) }
func (h mh) Less(i, j int) bool    { return h[i].v < h[j].v } // > pentru Max Heap
func (h mh) Swap(i, j int)         { h[i], h[j] = h[j], h[i]; h[i].hi = i; h[j].hi = j }
func (h *mh) Push(v any)           { *h = append(*h, v.(*viPair)) }
func (h *mh) Pop() any             { a := *h; v := a[len(a)-1]; *h = a[:len(a)-1]; return v }
func (h *mh) push(v int) *viPair   { p := &viPair{v, len(*h)}; heap.Push(h, p); return p }
func (h *mh) pop() *viPair         { return heap.Pop(h).(*viPair) }
func (h *mh) fix(i int)            { heap.Fix(h, i) }
func (h *mh) remove(i int) *viPair { return heap.Remove(h, i).(*viPair) }

////

// Heap cu Ștergere Leneșă (Lazy Deletion)
// LC716 https://leetcode.cn/problems/max-stack/
// LC3092 https://leetcode.cn/problems/most-frequent-ids/
// https://codeforces.com/problemset/problem/1883/D 1500
// https://codeforces.com/problemset/problem/796/C 1900
// https://codeforces.com/problemset/problem/2009/G2 2200
// https://codeforces.com/problemset/problem/1732/D2 2400 Versiune Simplificată de Heap cu Ștergere Leneșă
func newLazyHeap() *lazyHeap {
	return &lazyHeap{removeCnt: map[int]int{}}
}

type lazyHeap struct {
	sort.IntSlice
	removeCnt map[int]int
	size      int // Dimensiune reală
	sum       int // Suma reală a elementelor (opțional)
}

//func (h lazyHeap) Less(i, j int) bool { return h.IntSlice[i] < h.IntSlice[j] }
func (h *lazyHeap) Push(v any)   { h.IntSlice = append(h.IntSlice, v.(int)) }
func (h *lazyHeap) Pop() any     { a := h.IntSlice; v := a[len(a)-1]; h.IntSlice = a[:len(a)-1]; return v }
func (h *lazyHeap) empty() bool  { return h.size == 0 }
func (h *lazyHeap) remove(v int) { h.removeCnt[v]++; h.size--; h.sum -= v } // Ștergere leneșă
func (h *lazyHeap) pop() int     { h.applyRemove(); h.size--; v := heap.Pop(h).(int); h.sum -= v; return v }
func (h *lazyHeap) top() int     { h.applyRemove(); return h.IntSlice[0] }
func (h *lazyHeap) push(v int) {
	if h.removeCnt[v] > 0 {
		h.removeCnt[v]--
	} else {
		heap.Push(h, v)
	}
	h.size++
	h.sum += v
}
func (h *lazyHeap) applyRemove() {
	for h.Len() > 0 && h.removeCnt[h.IntSlice[0]] > 0 {
		h.removeCnt[h.IntSlice[0]]--
		heap.Pop(h)
	}
}
func (h *lazyHeap) pushPop(v int) int {
	if h.size > 0 && v > h.top() { // Min Heap, dacă v este mai mare decât vârful, înlocuiește vârful
		h.sum += v - h.IntSlice[0]
		v, h.IntSlice[0] = h.IntSlice[0], v
		heap.Fix(h, 0)
	}
	return v
}

// Mediana / Suma Distanțelor în Fereastră Glisantă
// LC480 https://leetcode.cn/problems/sliding-window-median/
// LC3505 https://leetcode.cn/problems/minimum-operations-to-make-elements-within-k-subarrays-equal/
func medianSlidingWindow(nums []int, k int) []float64 {
	ans := make([]float64, len(nums)-k+1)
	left := newLazyHeap()  // Max Heap (elemente negate)
	right := newLazyHeap() // Min Heap

	for i, in := range nums {
		// 1. Intră în fereastră
		if left.size == right.size {
			left.push(-right.pushPop(in))
		} else {
			right.push(-left.pushPop(-in))
		}

		l := i + 1 - k
		if l < 0 { // Dimensiunea ferestrei este insuficientă pentru k
			continue
		}

		// 2. Calculează răspunsul (mediana)
		if k%2 > 0 {
			ans[l] = float64(-left.top())
		} else {
			ans[l] = float64(right.top()-left.top()) / 2
		}

		// 2. Calculează răspunsul (suma distanțelor elementelor din fereastră față de mediană)
		median := -left.top()
		s1 := median*left.size + left.sum // sum negat
		s2 := right.sum - median*right.size
		_ = s1 + s2 // Suma distanțelor

		// 3. Părăsește fereastra
		out := nums[l]
		if out <= -left.top() {
			left.remove(-out)
			if left.size < right.size {
				left.push(-right.pop()) // Balansează dimensiunile celor două heap-uri
			}
		} else {
			right.remove(out)
			if left.size > right.size+1 {
				right.push(-left.pop()) // Balansează dimensiunile celor două heap-uri
			}
		}
	}

	return ans
}

// Heap-uri în Vârf Opus: Suma celor k cele mai mici elemente în Fereastră Glisantă
// Garantează 1 <= k <= windowSize <= n
// Returnează array-ul kthSum, unde kthSum[i] este suma celor k cele mai mici elemente din a[i:i+windowSize]
// - [3013. Împarte Array-ul în Subarray-uri cu Cost Total Minim II](https://leetcode.cn/problems/divide-an-array-into-subarrays-with-minimum-cost-ii/) 2540
// - https://leetcode.cn/problems/find-x-sum-of-all-k-long-subarrays-ii/
// Vezi și treap_kthsum.go
func slidingWindowKthSum(a []int, windowSize, k int) []int {
	h := newKthHeap()
	// Notă: se poate de asemenea copia a[:k] apoi heapify
	for _, v := range a[:k] {
		h.l.push(v)
	}
	for _, v := range a[k:windowSize] {
		h.add(v)
	}
	kthSum := make([]int, len(a)-windowSize+1)
	kthSum[0] = h.l.sum
	for r := windowSize; r < len(a); r++ {
		l := r - windowSize // Capătul stâng al ferestrei anterioare
		h.add(a[r])
		h.del(a[l]) // Adaugă întâi apoi șterge (atenție la cazul windowSize=1)
		kthSum[l+1] = h.l.sum
	}
	return kthSum
}

type kthHeap struct {
	l *lazyHeap // Max Heap
	r *lazyHeap // Min Heap, toate elementele negate
}

func newKthHeap() *kthHeap {
	return &kthHeap{
		&lazyHeap{removeCnt: map[int]int{}},
		&lazyHeap{removeCnt: map[int]int{}},
	}
}

func (h *kthHeap) empty() bool {
	return h.l.size == 0 && h.r.size == 0
}

func (h *kthHeap) size() int {
	return h.l.size + h.r.size
}

func (h *kthHeap) l2r() {
	if h.l.size == 0 {
		panic("h.l is empty")
	}
	h.r.push(-h.l.pop())
}

func (h *kthHeap) r2l() {
	if h.r.size == 0 {
		panic("h.r is empty")
	}
	h.l.push(-h.r.pop())
}

// Garantează că dimensiunea h.l rămâne neschimbată
func (h *kthHeap) add(v int) {
	h.r.push(-h.l.pushPop(v))
}

// Garantează că dimensiunea h.l rămâne neschimbată
func (h *kthHeap) del(v int) {
	if v <= h.l.top() {
		h.l.remove(v)
		h.r2l()
	} else {
		h.r.remove(-v)
	}
}

// Ajustează dimensiunea h.l la k
func (h *kthHeap) balance(k int) {
	for h.l.size > k {
		h.l2r()
	}
	for h.l.size < k {
		h.r2l()
	}
}

// Alte Probleme
// Suma celor mai mici k elemente din prefix/sufix (k fix) https://www.luogu.com.cn/problem/P4952 https://www.luogu.com.cn/problem/P3963
// - https://www.codechef.com/problems/OKLAMA
// https://codeforces.com/contest/1374/problem/E2 Cod https://codeforces.com/contest/1374/submission/193671570

// Dacă domeniul de valori este mic, se poate folosi metoda buckets pentru a obține O(n+U)
// În special, dacă U<=n, atunci complexitatea de timp este O(n)
// https://leetcode.cn/problems/smallest-substring-with-identical-characters-ii/solutions/3027031/er-fen-da-an-tan-xin-gou-zao-pythonjavac-3i4f/
