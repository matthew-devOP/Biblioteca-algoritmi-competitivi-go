package copypasta

/* Coadă Monotonă (Monotone Queue)

Explicație video
https://www.bilibili.com/video/BV1bM411X72E/

Înțelegerea rapidă a cozii monotone cu două imagini
https://leetcode.cn/problems/shortest-subarray-with-sum-at-least-k/solution/liang-zhang-tu-miao-dong-dan-diao-dui-li-9fvh/

Trebuie să menținem în permanență monotonia cozii, garantând mereu că elementele cozii sunt de la mare la mic sau de la mic la mare
Coadă Monotonă = Fereastră Glisantă + Stivă Monotonă
Exemplu cu valoarea maximă pe interval de dimensiune fixă (în acest caz menținem o coadă monotonă de la mare la mic):
La fiecare mutare a pointerului stâng cu o poziție spre dreapta, înainte de mutare, dacă elementul către care pointează pointerul stâng este în stânga capului cozii, înseamnă că elementul către care pointează pointerul stâng este mai mic decât capul cozii, mutarea pointerului stâng nu va schimba valoarea maximă a intervalului, putem muta direct pointerul stâng;
Dacă pointerul stâng pointează exact la capul cozii, atunci mutarea pointerului stâng va micșora valoarea maximă a intervalului (devenind elementul după capul cozii monotone), trebuie să scoatem capul cozii.
Astfel, indiferent de situație, după mutarea pointerului stâng, capul cozii monotone rămâne mereu valoarea maximă a intervalului curent.
https://oi-wiki.org/ds/monotonous-queue/
https://oi-wiki.org/dp/opt/monotonous-queue-stack/
https://cp-algorithms.com/data_structures/stack_queue_modification.html
https://blog.csdn.net/weixin_43914593/article/details/105791217 Analiza temelor de competiție algoritmică (13): Optimizare DP(3) -- Optimizare cu Coadă Monotonă
TODO: https://xyzl.blog.luogu.org/DQ-OP-DP

Notă: Dacă dorim să menținem cea de-a doua cea mai mică valoare (sau a doua cea mai mare valoare) pe interval, putem folosi last pentru a înregistra ultimul element scos prin pop, apoi discutăm pe cazuri:
- Dacă coada conține cel puțin două elemente, luăm elementul de după capul cozii ca a doua cea mai mică valoare
- Altfel, a doua cea mai mică valoare este last
- Atenție că poziția lui last este în stânga capului cozii, trebuie să verificăm dacă este mai mic decât limita stângă (sau să garantăm că lungimea intervalului este cel puțin 2)

- [375. Ghicește Numărul II](https://leetcode.cn/problems/guess-number-higher-or-lower-ii/) Poate fi optimizat la O(n^2) cu coadă monotonă
      https://leetcode.cn/problems/guess-number-higher-or-lower-ii/solution/cong-ji-yi-hua-sou-suo-on3-dao-dong-tai-q13g9/
- [2945. Găsește Lungimea Maximă a Array-ului Necrescător](https://leetcode.cn/problems/find-maximum-non-decreasing-array-length/) 2943
      https://www.luogu.com.cn/problem/P4954 https://www.luogu.com.cn/problem/P2300
      https://iai.sh.cn/problem/565
   - Invers https://codeforces.com/problemset/problem/1898/B 1500
https://codeforces.com/problemset/problem/1736/C1 1300
https://codeforces.com/problemset/problem/1918/D 1900
https://codeforces.com/problemset/problem/487/B 2000
https://codeforces.com/problemset/problem/940/E 2000
https://codeforces.com/problemset/problem/1237/D 2000
https://codeforces.com/problemset/problem/1077/F2 2100
https://codeforces.com/problemset/problem/1216/F 2100
https://codeforces.com/problemset/problem/939/F 2400 Proiectare stări
https://codeforces.com/problemset/problem/1107/G 2400
https://codeforces.com/problemset/problem/1132/G 2400
https://codeforces.com/problemset/problem/1304/F2 2400
https://codeforces.com/problemset/problem/797/F 2600
https://codeforces.com/problemset/problem/377/E 2800
https://www.luogu.com.cn/problem/P3572
- În cazul în care există mai multe surse de tranziție f[j] identice, garantăm că cel cu a[j] maxim este în capul cozii
- După această procesare, putem garanta că capul cozii este sursa optimă de tranziție, restul surselor de tranziție nu vor calcula un f[j] + (a[j] <= a[i]) mai mic decât capul cozii
https://www.luogu.com.cn/problem/P3800
https://www.luogu.com.cn/problem/P2627 DP de tip partiție
https://www.luogu.com.cn/problem/P1725
- https://www.luogu.com.cn/problem/P3957 + Căutare Binară
https://www.luogu.com.cn/problem/P3594
https://www.luogu.com.cn/problem/P1419
http://judge.u-aizu.ac.jp/onlinejudge/description.jsp?id=1070
Șoarecii intră în vizuină https://codeforces.com/problemset/problem/797/F

Găsirea valorilor extreme cu Coadă Monotonă
https://www.luogu.com.cn/problem/P1714
https://www.luogu.com.cn/problem/P3522
https://codeforces.com/problemset/problem/6/E 1900

Alte Cozi Monotone
https://codeforces.com/problemset/problem/1584/E 2300
https://codeforces.com/problemset/problem/1175/F 2500

*/
type MqData struct {
	Val int
	Del int // Marcaj pentru ștergere leneșă
}

type MonotoneQueue struct {
	Data []MqData
	Size int // Lungimea intervalului corespunzător cozii monotone
}

func (mq MonotoneQueue) Less(a, b MqData) bool {
	return a.Val >= b.Val // >= menține valoarea maximă pe interval; <= menține valoarea minimă pe interval
}

func (mq *MonotoneQueue) Push(v int) {
	mq.Size++
	d := MqData{v, 1}
	for len(mq.Data) > 0 && mq.Less(d, mq.Data[len(mq.Data)-1]) {
		d.Del += mq.Data[len(mq.Data)-1].Del
		mq.Data = mq.Data[:len(mq.Data)-1]
	}
	mq.Data = append(mq.Data, d)
}

func (mq *MonotoneQueue) Pop() {
	mq.Size--
	if mq.Data[0].Del > 1 {
		mq.Data[0].Del--
	} else {
		mq.Data = mq.Data[1:]
	}
}

// Returnează valoarea extremă pe interval
// Înainte de apel trebuie să garantăm că mq.Size > 0
func (mq MonotoneQueue) Top() int {
	return mq.Data[0].Val
}

// Valoare extremă pe Fereastră Glisantă (valoare extremă pe interval cu dimensiune fixă)
// Problemă șablon LC239 https://leetcode.cn/problems/sliding-window-maximum/ http://poj.org/problem?id=2823
//       https://www.luogu.com.cn/problem/P1886
//       https://www.luogu.com.cn/problem/P1440
// https://codeforces.com/problemset/problem/940/E
// https://codeforces.com/problemset/problem/372/C (O altă metodă este cu heap)
// Contribuție + Array de Diferențe https://codeforces.com/problemset/problem/1208/E
func fixedSizeMax(a []int, fixedSize int) []int {
	n := len(a)
	q := MonotoneQueue{} // Maxim/Minim controlat de Less
	ans := make([]int, 0, n-fixedSize+1)
	for i, v := range a {
		q.Push(v)
		if q.Size > fixedSize {
			q.Pop()
		}
		// După inserarea noului element și garantarea dimensiunii cozii monotone, obținem valoarea extremă pe interval
		if i+1 >= fixedSize {
			ans = append(ans, q.Top())
		}
	}
	return ans
}

// Suma maximă a subarray-ului cu lungimea care nu depășește sizeLimit
// Folosim coada monotonă pentru a menține valoarea minimă a sumei prefixe, în buclă garantăm că lungimea intervalului corespunzător cozii monotone nu depășește sizeLimit
// https://www.acwing.com/problem/content/137/ https://ac.nowcoder.com/acm/contest/1006/D
func maxSubSumWithLimitSize(a []int, sizeLimit int) int {
	n := len(a)
	sum := make([]int, n+1)
	for i, v := range a {
		sum[i+1] = sum[i] + v
	}
	ans := int(-1e9)     // -1e18
	q := MonotoneQueue{} // Menține valoarea minimă pe interval
	q.Push(sum[0])
	for r := 1; r <= n; r++ {
		if q.Size > sizeLimit {
			q.Pop()
		}
		ans = max(ans, sum[r]-q.Top())
		q.Push(sum[r])
	}
	return ans
}

// Lungimea celui mai scurt subarray nevid cu suma cel puțin k
// Se transformă în diferența a două sume prefixe să fie cel puțin k
// Cheia acestei probleme este că, atunci când capătul drept se mișcă spre dreapta (prin enumerare), capătul stâng nu va merge niciodată spre stânga (pentru că mergând spre stânga ar fi sigur mai lung decât lungimea minimă găsită curent)
// Înțelegând acest punct putem folosi cu plăcere coada monotonă
// LC862 https://leetcode.cn/problems/shortest-subarray-with-sum-at-least-k/
func shortestSubSumAtLeastK(a []int, k int) int {
	n := len(a)
	ans := n + 1
	sum := make([]int, n+1)
	for i, v := range a {
		sum[i+1] = sum[i] + v
	}
	q := MonotoneQueue{} // Menține valoarea minimă pe interval
	q.Push(sum[0])
	for r := 1; r <= n; r++ {
		for q.Size > 0 && sum[r]-q.Top() >= k {
			ans = min(ans, q.Size)
			q.Pop()
		}
		q.Push(sum[r])
	}
	if ans > n {
		return -1
	}
	return ans
}

// Pentru fiecare capăt drept, găsește cel mai îndepărtat capăt stâng, astfel încât diferența dintre valoarea maximă și valoarea minimă din acest interval să nu depășească limit
// Calculând acest lucru, folosim simultan coada monotonă pentru a menține DP https://codeforces.com/problemset/problem/487/B
// Cod complet (varianta cu Less transmis ca parametru) https://codeforces.com/contest/487/submission/121388184
func leftPosInDiffLimit(a []int, limit int) []int {
	posL := make([]int, len(a))
	small := MonotoneQueue{} // Valoare Minimă
	big := MonotoneQueue{}   // Valoare Maximă
	for i, v := range a {
		small.Push(v)
		big.Push(v)
		for big.Top()-small.Top() > limit {
			small.Pop()
			big.Pop()
		}
		posL[i] = i + 1 - small.Size // Calculăm poziția capătului stâng prin Size
	}
	return posL
}

// Cazul în care enumerarea capătului stâng al intervalului este mai convenabilă - Cazul 1
// Numărarea intervalelor: valoarea maximă a intervalului >= 2*valoarea minimă a intervalului
// https://ac.nowcoder.com/acm/contest/6778/C
//
// Idee: Transformăm în găsirea numărului de intervale pentru care "valoarea maximă a intervalului < 2*valoarea minimă a intervalului"
// Pe măsură ce capătul stâng se mișcă spre dreapta, capătul drept nu va merge sigur spre stânga
func countSubarrayByMinMax(a []int) int {
	n := len(a)
	ans := n * (n + 1) / 2
	mx := MonotoneQueue{} // Menține valoarea maximă pe interval
	mn := MonotoneQueue{} // Menține valoarea minimă pe interval (trebuie să definim o nouă MonotoneQueue cu Less diferit)
	for i, j := 0, 0; i < n; i++ {
		// Asigurăm că sunt îndeplinite condițiile înainte de inserare
		for ; j < n && (mx.Size == 0 || mn.Size == 0 || max(mx.Top(), a[j]) < 2*min(mn.Top(), a[j])); j++ {
			mx.Push(a[j])
			mn.Push(a[j])
		}
		sz := j - i
		ans -= sz
		// Dacă capătul stâng al intervalului către care pointează coada monotonă este i, atunci elementul corespunzător nu va mai fi folosit în următoarea iterație. Așa că îl scoatem
		if mx.Size == sz {
			mx.Pop()
		}
		if mn.Size == sz {
			mn.Pop()
		}
	}
	return ans
}

// Cazul în care enumerarea capătului stâng al intervalului este mai convenabilă - Cazul 2
// https://codeforces.com/problemset/problem/1237/D
// Atenție la diferența dintre această problemă și countSubarrayByMinMax: valoarea minimă care nu îndeplinește cerința trebuie să fie în dreapta valorii maxime
// De asemenea, putem enumera capătul drept, vezi https://www.luogu.com.cn/blog/qianshang/solution-cf1237d
func balancedPlaylist(a []int, n int) (ans []int) {
	a = append(append(a, a...), a...)
	q := MonotoneQueue{} // Menține valoarea maximă pe interval
	for i, j := 0, 0; i < n; i++ {
		// Extindem continuu capătul drept j al intervalului până când nu mai îndeplinește cerințele problemei
		for ; j < 3*n && (q.Size == 0 || q.Top() <= 2*a[j]); j++ {
			q.Push(a[j])
		}
		sz := j - i
		if sz > 2*n {
			sz = -1
		}
		ans = append(ans, sz)
		if q.Size == sz {
			q.Pop()
		}
	}
	return
}

// Coadă Monotonă Bidimensională
// Input: o matrice mat cu n rânduri și m coloane
// Input: dimensiunea ferestrei cu înălțimea h și lățimea w
// Returnează: o matrice areaMax cu n-h+1 rânduri și m-w+1 coloane, unde areaMax[i][j] reprezintă valoarea maximă a elementelor din fereastră când colțul stânga-sus al ferestrei este la poziția (i,j) din matrice
// https://www.luogu.com.cn/problem/P2216
// Ilustrație: https://cdn.acwing.com/media/article/image/2021/06/29/52559_7d7b27ced8-1.png
// https://codeforces.com/problemset/problem/1195/E 2100
// https://www.lanqiao.cn/problems/17002/learning/?contest_id=174
func fixedSizeAreaMax(mat [][]int, h, w int) [][]int {
	n, m := len(mat), len(mat[0])

	// Calculăm o dată valorile extreme pe fereastră glisantă pentru fiecare rând, dimensiunea ferestrei fiind w
	rowMax := make([][]int, n)
	for i := range rowMax {
		rowMax[i] = make([]int, m-w+1)
	}
	for i, row := range mat {
		q := MonotoneQueue{} // Menține valoarea maximă pe interval
		for j, v := range row {
			q.Push(v)
			if q.Size > w {
				q.Pop()
			}
			if j+1 >= w {
				rowMax[i][j+1-w] = q.Top()
			}
		}
	}

	// Calculăm încă o dată valorile extreme pe fereastră glisantă pentru rezultatul de mai sus, dimensiunea ferestrei fiind h
	areaMax := make([][]int, n-h+1)
	for i := range areaMax {
		areaMax[i] = make([]int, m-w+1)
	}
	for j := 0; j+w <= m; j++ {
		q := MonotoneQueue{} // Menține valoarea maximă pe interval
		for i, mx := range rowMax {
			q.Push(mx[j])
			if q.Size > h {
				q.Pop()
			}
			if i+1 >= h {
				areaMax[i+1-h][j] = q.Top()
			}
		}
	}
	return areaMax
}
