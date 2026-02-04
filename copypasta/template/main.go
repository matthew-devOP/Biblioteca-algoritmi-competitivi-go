package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
	"strings"
)

// https://github.com/EndlessCheng
func run(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()

	solve := func(curCase int) (_res bool) {
		var n int
		Fscan(in, &n)

		return
	}

	cases := 1
	Fscan(in, &cases)
	for curCase := range cases {
		ans := solve(curCase + 1)
		_ = ans
		
	}

	// Dacă sunt mai multe seturi de date, asigură-te că adaugi această asigurare - nu se poate număra câți competitori au pierdut puncte din cauza citirii incomplete a datelor (inclusiv eu)
	// În plus, dacă scrii din greșeală scan(v) în loc de scan(&v), deoarece nu se transmite un pointer, nu se vor citi date, astfel rularea locală va detecta imediat eroarea
	leftData, _ := io.ReadAll(in)
	if s := strings.TrimSpace(string(leftData)); s != "" {
		panic("există date necitite:\n" + s)
	}

}

func main() { run(bufio.NewReader(os.Stdin), os.Stdout) }
