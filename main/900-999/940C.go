package main

import (
	"bufio"
	"bytes"
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF940C(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	var n, k int
	var s []byte
	Fscan(in, &n, &k, &s)
	has := [26]bool{}
	for _, b := range s {
		has[b-'a'] = true
	}
	set := []byte{} // setul de litere
	for i, b := range has {
		if b {
			set = append(set, 'a'+byte(i))
		}
	}

	if k > n { // t este mai lung decât s, deci adăugăm direct k-n litere minime din set după s
		Fprintf(out, "%s", s)
		Fprintf(out, "%s\n", bytes.Repeat([]byte{set[0]}, k-n))
		return
	}

	// caută poziția unde putem schimba litera, adică poziția cea mai din dreapta care este mai mică decât litera maximă din set
	for i := k - 1; ; i-- { // problema garantează că există răspuns
		if s[i] < set[len(set)-1] {
			j := bytes.IndexByte(set, s[i])
			s[i] = set[j+1] // schimbă s[i] cu următoarea literă mai mare din set
			Fprintf(out, "%s", s[:i+1])
			Fprintf(out, "%s\n", bytes.Repeat([]byte{set[0]}, k-i-1)) // în dreapta lui s[i] folosim litera minimă din set
			return
		}
	}
}

//func main() { CF940C(os.Stdin, os.Stdout) }
