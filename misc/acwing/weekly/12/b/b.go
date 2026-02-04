package main

import (
	"bufio"
	. "bytes"
	. "fmt"
	"io"
	"os"
)

// github.com/EndlessCheng/codeforces-go
func run(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var T, n, k int
	var s []byte
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &k, &s)
		has := [26]bool{}
		for _, b := range s {
			has[b-'a'] = true
		}
		set := []byte{} // Set de litere
		for i, b := range has {
			if b {
				set = append(set, 'a'+byte(i))
			}
		}

		if k > n { // t este mai lung decât s, deci adaugă direct după s cea mai mică literă din set
			Fprintf(out, "%s", s)
			Fprintf(out, "%s\n", Repeat([]byte{set[0]}, k-n))
			continue
		}

		// Caută poziția unde se poate schimba litera, adică cea mai din dreapta poziție care este mai mică decât cea mai mare literă din set
		for i := k - 1; ; i-- {
			if s[i] < set[len(set)-1] {
				j := IndexByte(set, s[i]) + 1
				s[i] = set[j] // Schimbă s[i] cu următoarea literă din set
				Fprintf(out, "%s", s[:i+1])
				Fprintf(out, "%s\n", Repeat([]byte{set[0]}, k-i-1)) // Partea din dreapta lui s[i] folosește cea mai mică literă din set
				break
			}
		}
	}
}

func main() { run(os.Stdin, os.Stdout) }
