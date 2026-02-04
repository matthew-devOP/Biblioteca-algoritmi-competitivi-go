package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
)

// github.com/EndlessCheng/codeforces-go
func run(_r io.Reader, out io.Writer) {
	in := bufio.NewReader(_r)
	var n, k, v, ans int
	min, max := int(2e5), 0
	cnt := [2e5 + 1]int{}
	for Fscan(in, &n, &k); n > 0; n-- {
		Fscan(in, &v)
		cnt[v]++
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}

	if min == max { // Nu necesită operații
		Fprint(out, 0)
		return
	}

	// Începe să iei pietre de la nivelul max în jos
	for i, c := max, 0; i > min; i-- {
		if c+cnt[i] > k { // Greedy: efectuează o rundă de operații doar când numărul cumulat de pietre depășește k, scoate pietrele rămase cu înălțimea mai mare decât i
			ans++
			c = cnt[i]
		} else {
			c += cnt[i]
		}
		cnt[i-1] += cnt[i] // Adaugă la numărul de grămezi de pietre de la nivelul inferior
	}
	Fprint(out, ans+1) // Efectuează încă o rundă de operații pentru cele c pietre rămase la final
}

func main() { run(os.Stdin, os.Stdout) }
