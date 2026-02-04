package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
)

// https://space.bilibili.com/206214
func run(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var n, q, op, x, y int
	Fscan(in, &n, &q)
	fa := make([]int, n+q+1)
	newBox := make([]int, n+q+1)
	originBox := make([]int, n+q+1)
	for i := range fa {
		fa[i] = i
		newBox[i] = i
		originBox[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if fa[x] != x {
			fa[x] = find(fa[x])
		}
		return fa[x]
	}

	ballNum := n
	emptyBox := n + q
	for ; q > 0; q-- {
		Fscan(in, &op, &x)
		if op == 1 {
			Fscan(in, &y)
			fa[newBox[y]] = newBox[x] // Nu e nevoie de find, deoarece fiecare cutie dupa folosire este inlocuita cu una noua
			newBox[y] = emptyBox      // Gasim un numar nou pentru a reprezenta cutia goala
			originBox[emptyBox] = y   // Pentru ca operatia 3 sa poata afisa raspunsul corect
			emptyBox--
		} else if op == 2 {
			ballNum++
			fa[ballNum] = newBox[x]
		} else {
			Fprintln(out, originBox[find(x)])
		}
	}
}

func main() { run(os.Stdin, os.Stdout) }
