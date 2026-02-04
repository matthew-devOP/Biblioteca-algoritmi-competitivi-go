package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf758E(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var n int
	Fscan(in, &n)
	type edge struct{ v, w, wt, p int }
	es := make([]edge, n-1)
	type nb struct{ to, i int }
	g := make([][]nb, n+1)
	for i := range es {
		var v, w, wt, p int
		Fscan(in, &v, &w, &wt, &p)
		es[i] = edge{v, w, wt, p}
		g[v] = append(g[v], nb{w, i})
	}

	// Primul DFS: preprocesare minSum pentru fiecare subarbore (suma minima de greutate a subarborelui) si extraDec (vezi comentariile de mai jos)
	a := make([]struct{ minSum, extraDec int }, n+1)
	var dfs func(int) (int, int)
	dfs = func(v int) (minSum, maxSum int) {
		for _, e := range g[v] {
			w := e.to
			// Calculeaza recursiv suma minima de greutate mn si suma maxima de greutate mx pentru subarborele w
			mn, mx := dfs(w)
			p := es[e.i].p
			// Rezistenta muchiei v-w nu poate fi mai mica decat suma minima de greutate a subarborelui w
			if mn < 0 || p < mn {
				return -1, 0
			}
			wt := es[e.i].wt
			// Rezistenta muchiei v-w poate fi redusa pana la suma minima de greutate a subarborelui w
			minSum += max(wt-(p-mn), 1) + mn
			// Suma maxima de greutate a subarborelui w nu poate depasi rezistenta muchiei v-w
			maxSum += wt + min(mx, p)
			// Daca rezistenta p a muchiei v-w < mx, atunci suma maxima de greutate mx a subarborelui w trebuie redusa suplimentar cu mx-p (reducere pana la p)
			// Spunem [suplimentar] pentru ca mx este deja suma maxima de greutate dupa reducerea din interiorul subarborelui w
			// Daca p < mx, atunci mx trebuie redus suplimentar in interior cu mx-p
			a[w].extraDec = max(mx-p, 0)
		}
		a[v].minSum = minSum
		// In final returneaza suma minima de greutate si suma maxima de greutate pentru subarborele v
		return
	}
	minSum, _ := dfs(1)
	if minSum < 0 {
		Fprint(out, -1)
		return
	}

	// Al doilea DFS: reducere greutate
	// Ideea principala: prioritizeaza reducerea muchiilor din partea de jos
	// Daca nu se face asa si se reduce mai intai partea de sus, atunci din cauza ca rezistenta muchiilor de sus devine mai mica, muchiile de jos trebuie si ele reduse, mai bine se reduc mai intai muchiile de jos
	dec := 0
	var modify func(int)
	modify = func(v int) {
		for _, ew := range g[v] {
			w := ew.to
			// Inainte de recursie, doar acumuleaza cantitatea care trebuie redusa, procesarea reducerii se face dupa recursie, astfel se garanteaza ca muchiile de jos sunt reduse mai intai
			dec += a[w].extraDec
			// Proceseaza reducerea in interiorul subarborelui w
			modify(w)
			// Proceseaza reducerea muchiei v-w
			e := &es[ew.i]
			// Pentru muchia v-w, greutatea poate fi redusa pana la 1, rezistenta poate fi redusa pana la suma minima de greutate a subarborelui w
			d := min(e.wt-1, e.p-a[w].minSum, dec)
			e.wt -= d
			e.p -= d
			dec -= d
		}
	}
	modify(1)

	Fprintln(out, n)
	for _, e := range es {
		Fprintln(out, e.v, e.w, e.wt, e.p)
	}
}

//func main() { cf758E(bufio.NewReader(os.Stdin), os.Stdout) }
