package main

import (
	"bufio"
	. "fmt"
	"io"
	"math"
	"sort"
)

// github.com/EndlessCheng/codeforces-go
func Sol220B(reader io.Reader, writer io.Writer) {
	in := bufio.NewReader(reader)
	out := bufio.NewWriter(writer)
	defer out.Flush()

	var n, q int
	Fscan(in, &n, &q)
	a := make([]int, n+1)
	for i := 1; i <= n; i++ {
		Fscan(in, &a[i])
	}
	qs := make([][4]int, q)
	blockSize := int(math.Round(math.Sqrt(float64(n))))
	for i := range qs {
		var ql, qr int
		Fscan(in, &ql, &qr)
		// Împărțire pe blocuri; pentru fiecare bloc, capătul stâng este alocat într-un interval mic, și sortăm după capătul drept crescător,
		// astfel pentru fiecare bloc, numărul de mișcări ale pointerului este O(√n*√n+n) = O(n)
		// În plus, înregistrăm [l,r), ceea ce simplifică ușor codul ulterior
		qs[i] = [4]int{ql / blockSize, qr + 1, ql, i}
	}
	sort.Slice(qs, func(i, j int) bool {
		for k := range qs[i] {
			if qs[i][k] != qs[j][k] {
				return qs[i][k] < qs[j][k]
			}
		}
		return true
	})

	cnt := make([]int, n+1)
	nowCnt := 0
	update := func(val, delta int) {
		if val > n {
			return
		}
		if cnt[val] == val {
			nowCnt--
		}
		cnt[val] += delta
		if cnt[val] == val {
			nowCnt++
		}
	}
	ans := make([]int, q)
	l, r := 1, 1
	for _, tuple := range qs {
		ql, qr, i := tuple[2], tuple[1], tuple[3]
		for ; l < ql; l++ {
			update(a[l], -1)
		}
		for ; r < qr; r++ {
			update(a[r], 1)
		}
		for l > ql {
			l--
			update(a[l], 1)
		}
		for r > qr {
			r--
			update(a[r], -1)
		}
		ans[i] = nowCnt
	}
	for _, v := range ans {
		Fprintln(out, v)
	}
}

//func main() {
//	Sol220B(os.Stdin, os.Stdout)
//}
