package main

import (
	"bufio"
	"bytes"
	. "fmt"
	"io"
	"sort"
	"strings"
)

/* Notite de gandire
- toate la fel, afiseaza direct
- daca exista o litera care apare o singura data, pune cea mai mica litera care apare o singura data la inceput, restul sortate dupa (astfel se poate construi raspuns 0)
- in acest caz raspunsul este sigur 1, incercam sa construim cel mai mic lexicografic: (presupunem a este cea mai mica, b este a doua, c este a treia)
  - daca numarul literei celei mai mici-2 nu depaseste numarul celorlalte litere: aa+restul literelor sortate, restul lui a inserat intre literele sortate
  - daca sunt doar doua tipuri de litere: abb..bbaa..aa
  - daca sunt trei sau mai multe tipuri de litere: abaa..aac+restul literelor sortate
*/

// github.com/EndlessCheng/codeforces-go
func CF1530E(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var T int
	var s []byte
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &s)
		n := len(s)
		cnt := [26]int{}
		for _, b := range s {
			cnt[b-'a']++
		}
		set := []int{}
		pc1 := -1
		for i, c := range cnt {
			if c > 0 {
				set = append(set, i)
				if c == 1 && pc1 < 0 {
					pc1 = i
				}
			}
		}
		if len(set) == 1 {
			Fprintf(out, "%s\n", s)
			continue
		}
		if pc1 >= 0 {
			sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
			b := 'a' + byte(pc1)
			i := bytes.IndexByte(s, b)
			Fprintf(out, "%c%s%s\n", b, s[:i], s[i+1:])
			continue
		}
		cnt0 := cnt[set[0]]
		b0 := 'a' + byte(set[0])
		if cnt0-2 <= n-cnt0 {
			Fprintf(out, "%c%c", b0, b0)
			cnt0 -= 2
			for _, i := range set[1:] {
				for c := cnt[i]; c > 0; c-- {
					Fprintf(out, "%c", 'a'+byte(i))
					if cnt0 > 0 {
						Fprintf(out, "%c", b0)
						cnt0--
					}
				}
			}
			Fprintln(out)
		} else if len(set) == 2 {
			Fprintf(out, "%c%s%s\n", b0, strings.Repeat(string('a'+byte(set[1])), cnt[set[1]]), strings.Repeat(string('a'+byte(set[0])), cnt[set[0]]-1))
		} else {
			Fprintf(out, "%c%c%s%c", b0, 'a'+byte(set[1]), strings.Repeat(string('a'+byte(set[0])), cnt[set[0]]-1), 'a'+byte(set[2]))
			cnt[set[1]]--
			cnt[set[2]]--
			for _, i := range set[1:] {
				Fprintf(out, "%s", strings.Repeat(string('a'+byte(i)), cnt[i]))
			}
			Fprintln(out)
		}
	}
}

//func main() { CF1530E(os.Stdin, os.Stdout) }
