package main

import (
	. "fmt"
	"io"
)

// https://space.bilibili.com/206214
func cf1584F(in io.Reader, out io.Writer) {
	var T, n int
	var s string
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		pos := [123][10][]int{}
		for i := 0; i < n; i++ {
			pos[0][i] = []int{-1} // presupunem ca exista un caracter \0 inainte de LCS, cu indexul -1
			Fscan(in, &s)
			for j, b := range s {
				pos[b][i] = append(pos[b][i], j) // memoram pozitia j de aparitie a literei b in sirul s[i]
			}
		}

		memo := make([][123]int, 1<<n)
		for i := range memo {
			for j := range memo[i] {
				memo[i][j] = -1
			}
		}
		type pair struct{ mask int; c byte }
		from := make([][123]pair, 1<<n) // memoram sursa tranzitiei
		var dfs func(int, byte) int
		dfs = func(mask int, c byte) (res int) {
			p := &memo[mask][c]
			if *p != -1 {
				return *p
			}
			var frm pair
			// enumeram urmatoarea litera ch din LCS
			// cerinta: indexul lui ch in toate sirurile > indexul lui c in sirul corespunzator
			// daca exista doua ch care satisfac cerinta, prioritate pentru cel din stanga, corespunzand codului de mai jos p[0] > cur
			for ch := byte('A'); ch <= 'z'; {
				mask2 := 0
				for i, p := range pos[ch][:n] {
					if p == nil {
						goto nxt
					}
					cur := pos[c][i][mask>>i&1] // indexul literei curente c
					// p[0] sau p[1] este indexul urmatoarei litere ch
					if p[0] > cur {
						// 0
					} else if len(p) > 1 && p[1] > cur {
						mask2 |= 1 << i
					} else {
						goto nxt
					}
				}
				if r := dfs(mask2, ch); r > res {
					res = r
					frm.mask = mask2 // memoram sursa tranzitiei
					frm.c = ch
				}
			nxt:
				if ch == 'Z' {
					ch = 'a'
				} else {
					ch++
				}
			}
			from[mask][c] = frm
			res++
			*p = res
			return
		}
		Fprintln(out, dfs(0, 0)-1)

		lcs := []byte{}
		for p := from[0][0]; p.c > 0; p = from[p.mask][p.c] {
			lcs = append(lcs, p.c)
		}
		Fprintf(out, "%s\n", lcs)
	}
}

//func main() { cf1584F(bufio.NewReader(os.Stdin), os.Stdout) }
