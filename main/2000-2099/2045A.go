package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf2045A(in io.Reader, out io.Writer) {
	var s string
	Fscan(in, &s)
	n := len(s)
	cnt := ['Z' + 1]int{}
	for _, b := range s {
		cnt[b]++
	}

	a := cnt['A'] + cnt['E'] + cnt['I'] + cnt['O'] + cnt['U']
	y := cnt['Y']
	b := n - a - y
	ng := min(cnt['N'], cnt['G'])

	if (a+y)*2 <= ng { // vocale puține, chiar mai puține decât NG
		Fprint(out, (a+y)*5) // folosește doar consoane NG
	} else if (a+y)*2 <= b-ng { // vocale puține, chiar și combinând NG (reducând numărul de consoane) tot sunt puține
		Fprint(out, (a+y)*3+ng) // folosește toate NG
	} else if (b+y)/2 <= a { // consoane puține
		res := (b + y) / 2 * 3
		if (b+y)%2 > 0 && ng > 0 {
			res++ // consoana rămasă poate fi N sau G, combinată în NG
		}
		Fprint(out, res)
	} else {
		// dacă nu există NG, atunci răspunsul este sigur multiplu de 3
		// dacă există doar un NG, atunci când n este 3k+2, va rămâne sigur o literă, de exemplu AYNGG
		// în celelalte cazuri se pot ajusta flexibil cu NG și Y, răspunsul este n
		Fprint(out, n-max(n%3-ng, 0))
	}
}

//func main() { cf2045A(bufio.NewReader(os.Stdin), os.Stdout) }
