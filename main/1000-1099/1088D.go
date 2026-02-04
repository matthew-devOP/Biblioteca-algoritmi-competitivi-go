package main

import . "fmt"

func cf1088D() {
	q := func(c, d int) (x int) {
		Println("?", c, d)
		Scan(&x)
		return
	}
	ans := [2]int{}
	cmp := q(0, 0)
	for b := 1 << 29; b > 0; b >>= 1 {
		t := q(ans[0]|b, ans[1]|b)
		if t != 0 && t != cmp { // Cei doi biti sunt sigur diferiti
			ans[(t+1)/2] |= b
			cmp = q(ans[0], ans[1])
		} else if q(ans[0]|b, ans[1]) < 0 { // Cei doi biti sunt sigur identici, fie 0 0 fie 1 1, aici < 0 inseamna ca sunt 1 1
			ans[0] |= b
			ans[1] |= b
			// cmp ramane neschimbat
		}
	}
	Println("!", ans[0], ans[1])
}

//func main() { cf1088D() }
