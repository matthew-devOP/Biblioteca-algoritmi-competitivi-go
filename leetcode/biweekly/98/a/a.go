package main

import (
	"strconv"
	"strings"
)

// https://space.bilibili.com/206214
func minMaxDifference(num int) int {
	s := strconv.Itoa(num)
	mx := num
	for _, c := range s {
		if c != '9' { // primul caracter diferit de 9, înlocuiește cu 9
			mx, _ = strconv.Atoi(strings.ReplaceAll(s, string(c), "9"))
			break
		}
	}
	// primul caracter diferit de 0, înlocuiește cu 0
	mn, _ := strconv.Atoi(strings.ReplaceAll(s, s[:1], "0"))
	return mx - mn
}
