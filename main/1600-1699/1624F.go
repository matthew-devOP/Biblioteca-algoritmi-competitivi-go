package main

import (
	. "fmt"
	"sort"
)

// https://github.com/EndlessCheng
func cf1624F() {
	var n, resp int
	Scan(&n)
	add := 1
	ans := sort.Search(n-2, func(m int) bool {
		// procesul de cautare binara garanteaza ca m2 nu va fi congruent cu n-1
		m2 := m + add
		c := n - 1 - m2%n
		add += c
		Println("+", c)
		Scan(&resp)
		return resp == m2/n
	})
	Println("!", ans+add)
}

//func main() { cf1624F() }
