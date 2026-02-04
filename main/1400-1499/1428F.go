package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://space.bilibili.com/206214
func CF1428F(in io.Reader, out io.Writer) {
	var n, ones int
	var s string
	Fscan(bufio.NewReader(in), &n, &s)
	var ans, sum int64
	last := make([]int, n+1)
	for i := range last {
		last[i] = -1
	}
	for i, c := range s {
		if c == '1' {
			// 1111011
			// 11110111
			//  | Toate substringurile (cu i ca extremitate dreaptă) din intervalul semi-deschis stânga-închis dreapta de aici până la i au câte 1 în plus
			ones++
			sum += int64(i - last[ones])
		} else {
			// Actualizăm poziția de început a ultimei secvențe consecutive de ones de 1
			for ; ones > 0; ones-- {
				last[ones] = i - ones
			}
		}
		ans += sum
	}
	Fprint(out, ans)
}

//func main() { CF1428F(os.Stdin, os.Stdout) }
