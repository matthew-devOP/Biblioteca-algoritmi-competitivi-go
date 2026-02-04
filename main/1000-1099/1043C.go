package main

import (
	"bufio"
	. "fmt"
	"io"
)

// github.com/EndlessCheng/codeforces-go
func CF1043C(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var s []byte
	Fscan(in, &s)
	// O alta metoda este sa adaugam 'b' la sfarsitul lui s, astfel trebuie sa verificam doar caracterele adiacente
	for i, b := range s {
		if i < len(s)-1 && b != s[i+1] || i == len(s)-1 && b == 'a' {
			Fprint(out, 1, " ")
		} else {
			Fprint(out, 0, " ")
		}
	}
}

//func main() { CF1043C(os.Stdin, os.Stdout) }
