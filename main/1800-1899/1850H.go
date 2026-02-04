package main

import (
	. "fmt"
	"io"
)

// Sursă template https://leetcode.cn/circle/discuss/mOr1u6/
type unionFind50 struct {
	fa  []int // Element reprezentativ
	dis []int // dis[x] reprezintă distanța de la x la elementul reprezentativ al mulțimii în care se află x
}

func newUnionFind50(n int) unionFind50 {
	// Inițial există n mulțimi {0}, {1}, ..., {n-1}
	// Elementul reprezentativ al mulțimii i este el însuși, distanța de la el la el însuși este 0
	fa := make([]int, n)
	dis := make([]int, n)
	for i := range fa {
		fa[i] = i
	}
	return unionFind50{fa, dis}
}

// Returnează elementul reprezentativ al mulțimii în care se află x
// Efectuează compresie de cale în același timp
func (u unionFind50) find(x int) int {
	if u.fa[x] != x {
		root := u.find(u.fa[x])
		u.dis[x] += u.dis[u.fa[x]] // Actualizează recursiv distanța de la x la elementul său reprezentativ
		u.fa[x] = root
	}
	return u.fa[x]
}

// Verifică dacă x și y sunt în aceeași mulțime (similar cu Union-Find obișnuit)
func (u unionFind50) same(x, y int) bool {
	return u.find(x) == u.find(y)
}

// Calculează distanța relativă de la from la to
// La apelare trebuie asigurat că from și to sunt în aceeași mulțime, altfel valoarea returnată nu are sens
func (u unionFind50) getRelativeDistance(from, to int) int {
	u.find(from)
	u.find(to)
	// to-from = (x-from) - (x-to) = dis[from] - dis[to]
	return u.dis[from] - u.dis[to]
}

// Unește from și to, adaugă informația to - from = value
// Aici to și from reprezintă necunoscute, x și y de mai jos reprezintă de asemenea necunoscute
// Dacă from și to nu sunt în aceeași mulțime, returnează true, altfel returnează dacă intră în contradicție cu informația cunoscută
func (u unionFind50) merge(from, to int, value int) bool {
	x, y := u.find(from), u.find(to)
	if x == y { // from și to sunt în aceeași mulțime, nu se face unire
		// to-from = (x-from) - (x-to) = dis[from] - dis[to] = value
		return u.dis[from]-u.dis[to] == value
	}
	//    x --------- y
	//   /           /
	// from ------- to
	// Cunoscut x-from = dis[from] și y-to = dis[to], acum unim from și to, adăugăm informația to-from = value
	// Deoarece y-from = (y-x) + (x-from) = (y-to) + (to-from)
	// Deci y-x = (to-from) + (y-to) - (x-from) = value + dis[to] - dis[from]
	u.dis[x] = value + u.dis[to] - u.dis[from] // Calculează distanța de la x la elementul său reprezentativ y
	u.fa[x] = y
	return true
}

func cf1850H(in io.Reader, out io.Writer) {
	var T, n, m, a, b, d int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &m)
		uf := newUnionFind50(n + 1)
		ok := true
		for range m {
			Fscan(in, &a, &b, &d)
			ok = ok && uf.merge(b, a, d)
		}
		if ok {
			Fprintln(out, "YES")
		} else {
			Fprintln(out, "NO")
		}
	}
}

//func main() { cf1850H(bufio.NewReader(os.Stdin), os.Stdout) }
