package main

import (
	"bufio"
	"bytes"
	. "fmt"
	"io"
	"os"
)

// github.com/EndlessCheng/codeforces-go
func run(in io.Reader, out io.Writer) {
	var s string
	Fscan(bufio.NewReader(in), &s)
	t := []byte(s)
	x := 0
	for i, c := range s {
		if c == '(' {
			x++
		} else if x > 0 {
			x--
		} else {
			t[i] = ' ' // Scanează de la stânga la dreapta, marchează cu spațiu parantezele drepte care nu pot fi potrivite cu paranteze stângi
		}
	}

	x = 0
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == ')' {
			x++
		} else if x > 0 {
			x--
		} else {
			t[i] = ' ' // Scanează de la dreapta la stânga, marchează cu spațiu parantezele stângi care nu pot fi potrivite cu paranteze drepte
		}
	}

	// Împarte șirul după spații, numără cel mai lung subșir și de câte ori apare subșirul de această lungime
	maxL, cnt := 0, 1
	for _, s := range bytes.Fields(t) {
		if len(s) > maxL {
			maxL, cnt = len(s), 1
		} else if len(s) == maxL {
			cnt++
		}
	}
	Fprint(out, maxL, cnt)
}

func main() { run(os.Stdin, os.Stdout) }
