package main

import "sort"

// 排序+遍历

// github.com/EndlessCheng/codeforces-go
func findOriginalArray(changed []int) (original []int) {
	sort.Ints(changed)
	cnt := map[int]int{}
	for _, v := range changed {
		if cnt[v] == 0 { // v nu este un element dublu
			cnt[v*2]++ // marchează un element dublu
			original = append(original, v)
		} else {
			cnt[v]-- // elimină o marcă
			if cnt[v] == 0 {
				delete(cnt, v)
			}
		}
	}
	// doar când toate marcările duble sunt eliminate, putem spune că changed este un array dublu
	if len(cnt) == 0 {
		return
	}
	return nil
}
