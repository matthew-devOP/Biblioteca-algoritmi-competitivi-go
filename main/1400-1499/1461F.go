package main

import (
	"bufio"
	"bytes"
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF1461F(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()
	output := func(a []byte, op string) {
		Fprint(out, a[0])
		for _, v := range a[1:] {
			Fprint(out, op, v)
		}
	}

	var n, st int
	Fscan(in, &n)
	a := make([]byte, n)
	for i := range a {
		Fscan(in, &a[i])
	}
	var s string
	Fscan(in, &s)
	if s == "+-" || s == "-+" {
		s = "+"
	}

	if len(s) == 1 {
		output(a, s)
		return
	}

	if s == "*-" || s == "-*" {
		posZ := bytes.IndexByte(a, 0)
		if posZ <= 0 {
			output(a, "*")
		} else {
			output(a[:posZ], "*")
			Fprint(out, "-")
			output(a[posZ:], "*")
		}
		return
	}

	pos := []int{}   // Salvăm pozițiile numerelor mai mari decât 1
	a = append(a, 0) // Facilitează procesarea cazului fără 0
	// Împărțim în segmente după 0, procesând separat
	for i, v := range a {
		if v > 1 {
			pos = append(pos, i)
			continue
		}
		if v == 1 {
			if len(pos) == 0 { // Începutul unui segment
				if i > 0 {
					Fprint(out, "+")
				}
				Fprint(out, 1)
			}
			continue
		}
		if m := len(pos); m > 0 {
			addPos := 0
			// Comparație aproximativă: dacă valoarea minimă a produsului (considerând toate numerele >1 ca 2) este mai mare decât valoarea maximă a sumei, nu există șansă să folosim +, altfel enumerăm binar pentru a vedea unde plasăm + pentru valoare maximă
			if m < 20 && 1<<m <= 9*(i-st) {
				max := int64(0)
				for sub := 0; sub < 1<<(m-1); sub++ {
					sum, mul := int64(0), int64(a[pos[0]])
					for i := 1; i < m; i++ {
						if sub>>(i-1)&1 > 0 {
							sum += mul + int64(pos[i]-pos[i-1]-1)
							mul = int64(a[pos[i]])
						} else {
							mul *= int64(a[pos[i]])
						}
						if sum+mul > max {
							max, addPos = sum+mul, sub
						}
					}
				}
			}
			if pos[0] > 0 {
				Fprint(out, "+")
			}
			Fprint(out, a[pos[0]])
			for i := 1; i < m; i++ {
				op := "*"
				if addPos>>(i-1)&1 > 0 {
					op = "+"
				}
				for _, v := range a[pos[i-1]+1 : pos[i]+1] {
					Fprint(out, op, v)
				}
			}
			for _, v := range a[pos[m-1]+1 : i] {
				Fprint(out, "+", v)
			}
		}
		if i < n {
			if i > 0 {
				Fprint(out, "+")
			}
			Fprint(out, 0)
		}
		pos = nil
		st = i + 1
	}
}

//func main() { CF1461F(os.Stdin, os.Stdout) }
