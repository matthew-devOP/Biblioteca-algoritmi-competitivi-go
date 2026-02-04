package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://space.bilibili.com/206214
func CF1788F(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var n, q, v, w, d, xorA int
	Fscan(in, &n, &q)
	es := make([]struct{ x, y int }, n-1)
	deg := make([]byte, n)
	for i := range es {
		Fscan(in, &es[i].x, &es[i].y)
		es[i].x--
		es[i].y--
		deg[es[i].x] ^= 1
		deg[es[i].y] ^= 1
	}

	fa := make([]int, n)
	for i := range fa {
		fa[i] = i
	}
	dis := make([]int, n)
	var find func(int) int
	find = func(x int) int {
		if fa[x] != x {
			ffx := find(fa[x])
			dis[x] ^= dis[fa[x]]
			fa[x] = ffx
		}
		return fa[x]
	}
	merge := func(from, to, d int) bool {
		if fFrom, fTo := find(from), find(to); fFrom != fTo {
			dis[fFrom] = d ^ dis[to] ^ dis[from]
			fa[fFrom] = fTo
			return true
		}
		return dis[to]^dis[from] == d
	}
	for ; q > 0; q-- {
		Fscan(in, &v, &w, &d)
		if !merge(v-1, w-1, d) { // pondere muchie devine pondere nod
			Fprint(out, "No")
			return
		}
	}

	ccOddDegCnt := make([]byte, n)
	for i, d := range deg {
		find(i)
		if d != 0 { // numarul de calcule pentru fiecare pondere nod este gradul sau in graful original, pentru a afecta valoarea xor a tuturor ponderilor nodurilor, gradul trebuie sa fie impar
			ccOddDegCnt[fa[i]] ^= 1 // numarul de noduri cu grad impar din componenta conexa
			xorA ^= dis[i]
		}
	}

	for rt, c := range ccOddDegCnt {
		if c != 0 { // componenta conexa are un numar impar de noduri cu grad impar, xorA va afecta raspunsul de un numar impar de ori, pentru a afecta cu adevarat raspunsul
			for i, f := range fa {
				if f == rt {
					dis[i] ^= xorA
				}
			}
			break
		}
	}

	Fprintln(out, "Yes")
	for _, e := range es {
		Fprint(out, dis[e.x]^dis[e.y], " ")
	}
}

//func main() { CF1788F(os.Stdin, os.Stdout) }
