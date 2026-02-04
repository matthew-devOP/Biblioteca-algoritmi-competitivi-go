package main

import (
	. "fmt"
	"sort"
)

// github.com/EndlessCheng/codeforces-go
func ioq14() {
	var T, n, sccID int
	var ok bool
	for Scan(&T); T > 0; T-- {
		Scan(&n)
		a := make([]int, n) // numarul nodului
		for i := range a {
			a[i] = i
		}
		sort.Slice(a, func(i, j int) (d bool) { Println(1, a[j], a[i]); Scan(&d); return })
		// SCC-urile unui graf de turneu, dupa contractare formeaza un lant, toate nodurile din fata se conecteaza la toate nodurile din spate
		// dupa sortare, a[0] pana la a[n-1] este ordinea de la coada lantului la capul lantului
		// traversam de la coada lantului la cap, etichetam fiecare SCC cu sccID
		// scanam fiecare SCC intern cu doi pointeri, daca pointerul stang poate accesa un nod din dreapta si nodurile dinaintea lui, atunci pointerul drept este in SCC
		g := make([]int, n)
		for i := 0; i < n; {
			j := i
			sccID++
			g[a[i]] = sccID
			i++
			for ; j < i; j++ {
				for i < n {
					Print(2, a[j], n-i)
					for _, v := range a[i:] {
						Print(" ", v)
					}
					Println()
					if Scan(&ok); !ok {
						break
					}
					g[a[i]] = sccID
					i++
				}
			}
		}
		Println(3)
		for _, v := range g {
			s := make([]byte, n)
			for j, w := range g {
				if v < w {
					s[j] = '0'
				} else {
					s[j] = '1'
				}
			}
			Println(string(s))
		}
		Scan(&n)
	}
}

//func main() { ioq14() }
