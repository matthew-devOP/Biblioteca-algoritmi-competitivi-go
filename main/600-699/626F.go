package main

import (
	"bufio"
	. "fmt"
	"io"
	"sort"
)

// https://space.bilibili.com/206214
func CF626F(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	const mod = 1_000_000_007
	var n, k int
	Fscan(in, &n, &k)
	a := make([]int, n, n+1)
	for i := range a {
		Fscan(in, &a[i])
	}
	sort.Ints(a)
	a = append(a, 0) // evita depasirea indexului

	memo := [200][101][1001]int{}
	for i := range memo {
		for j := range memo[i] {
			for k := range memo[i][j] {
				memo[i][j][k] = -1
			}
		}
	}
	var dfs func(int, int, int) int64
	dfs = func(i, groups, leftK int) (res int64) {
		if leftK < 0 || groups > i+1 { // groups > i+1 înseamnă că nu sunt destule numere rămase pentru a forma valoarea minimă
			return
		}
		if i < 0 {
			if groups == 0 {
				return 1
			}
			return
		}
		p := &memo[i][groups][leftK]
		if *p != -1 {
			return int64(*p)
		}
		leftK -= (a[i+1] - a[i]) * groups
		res = dfs(i-1, groups+1, leftK) // a[i] ca valoare maximă
		res += dfs(i-1, groups, leftK) * int64(groups+1) // nu participă la minim-maxim: alegem un grup din groups   aici +1 este numărul de moduri pentru grupul cu un singur număr
		if groups > 0 {
			res += dfs(i-1, groups-1, leftK) * int64(groups) // a[i] ca valoare minimă: alegem un grup din groups
		}
		res %= mod
		*p = int(res) // memorizare
		return
	}
	Fprint(out, dfs(n-1, 0, k))
}

//func main() { CF626F(os.Stdin, os.Stdout) }
