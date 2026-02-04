package main

import (
	"bufio"
	. "fmt"
	"io"
)

func Sol1152C(reader io.Reader, writer io.Writer) {
	in := bufio.NewReader(reader)
	out := bufio.NewWriter(writer)
	defer out.Flush()

	var a, b int64
	Fscan(in, &a, &b)
	if a > b {
		a, b = b, a
	}

	delta := b - a
	minLCM := int64(1e18)
	var k int64
	calcK := func(x int64) {
		ak := (a + x - 1) / x * x
		if lcm := ak / x * (ak + delta); lcm <= minLCM {
			minLCM = lcm
			k = ak - a
		}
	}
	// Presupunem a<b, deoarece gcd(a+k, b+k) = gcd(a+k, b-a),
	// Daca a+k este multiplu al unui factor x al lui b-a, atunci conform definitiei gcd, gcd(a+k, b-a) este multiplu al lui x
	// Astfel, parcurgand toti factorii lui b-a, putem gasi cel mai mic k astfel incat gcd(a+k, b-a) sa fie cat mai mare, si astfel lcm sa fie cat mai mic
	for i := int64(1); i*i <= delta; i++ {
		if delta%i == 0 {
			calcK(i)
			calcK(delta / i)
		}
	}
	Fprint(out, k)
}

//func main() {
//	Sol1152C(os.Stdin, os.Stdout)
//}
