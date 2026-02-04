package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
)

func run(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()
	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}
	sign := func(b bool) int {
		if b {
			return 1
		}
		return -1
	}
	xor := func(b1, b2 bool) bool { return b1 && !b2 || !b1 && b2 }

	solve := func(_case int) string {
		var xx, yy int
		Fscan(in, &xx, &yy)

		// Consideram mersul de la x,y la origine. In acest caz, directiile sunt opuse fata de mersul de la origine la x,y
		ds := [][2]int{}
		for x, y := abs(xx), abs(yy); x > 0 || y > 0; {
			// Nu putem ajunge la origine daca au aceeasi paritate
			if x%2 == y%2 {
				return "IMPOSSIBLE"
			}

			if x+y == 1 { // 1,0 sau 0,1
				ds = append(ds, [2]int{-x, -y})
				break
			}

			dx, dy := 0, 0
			if x%2 == 1 {
				// Alegem miscarea care duce la paritati diferite: daca x+1 duce la paritati diferite, atunci dx=1, altfel dx=-1
				dx = sign((x+1)/2%2 != y/2%2)
			} else {
				// La fel ca mai sus
				dy = sign((y+1)/2%2 != x/2%2)
			}
			x = (x + dx) / 2
			y = (y + dy) / 2
			ds = append(ds, [2]int{dx, dy})
		}

		ans := make([]byte, len(ds))
		for i, d := range ds {
			if d[0] != 0 {
				if xor(d[0] < 0, xx < 0) {
					ans[i] = 'E'
				} else {
					ans[i] = 'W'
				}
			} else {
				if xor(d[1] < 0, yy < 0) {
					ans[i] = 'N'
				} else {
					ans[i] = 'S'
				}
			}
		}
		return string(ans)
	}

	var t int
	Fscan(in, &t)
	for _case := 1; _case <= t; _case++ {
		Fprintf(out, "Case #%d: %s\n", _case, solve(_case))
	}
}

func main() { run(os.Stdin, os.Stdout) }
