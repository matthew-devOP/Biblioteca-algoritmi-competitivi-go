package main

import . "fmt"

func main() {
	var done bool
	search := func(l, r int, f func(int) bool) int {
		for !done && l < r {
			m := (l + r) >> 1
			if f(m) {
				r = m
			} else {
				l = m + 1
			}
		}
		return l
	}

	var s []byte
	io := func(x, y int) byte {
		Println(x, y)
		Scan(&s)
		if s[0] == 'C' {
			done = true
		}
		return s[0]
	}

	var t, a, b, x, y int
	for Scan(&t, &a, &b); t > 0; t-- {
		done = false

		// Enumeram 9 pozitii pentru a gasi un punct in interiorul cercului
	o:
		for i := -1; i <= 1; i++ {
			for j := -1; j <= 1; j++ {
				x, y = 1e9/2*i, 1e9/2*j
				if io(x, y) != 'M' {
					break o
				}
			}
		}

		// Cautare binara pentru coarda orizontala si verticala prin punctul (x,y)
		xl := search(-1e9, x, func(xx int) bool { return io(xx, y) == 'H' })
		xr := search(x, 1e9+1, func(xx int) bool { return io(xx, y) == 'M' })
		yl := search(-1e9, y, func(yy int) bool { return io(x, yy) == 'H' })
		yr := search(y, 1e9+1, func(yy int) bool { return io(x, yy) == 'M' })

		// Deoarece capetele coardelor nu sunt neaparat pe cerc, determinam aproximativ centrul cercului, apoi verificam brute force punctele din jur
		ox, oy := (xl+xr)/2, (yl+yr)/2
		for i := ox - 5; i <= ox+5; i++ {
			for j := oy - 5; j <= oy+5; j++ {
				if !done {
					io(i, j)
				}
			}
		}
	}
}
