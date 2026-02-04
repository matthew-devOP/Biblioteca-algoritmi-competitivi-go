package main

// https://space.bilibili.com/206214
func taskSchedulerII(tasks []int, space int) int64 {
	ans := 0
	last := map[int]int{}
	for _, t := range tasks {
		ans++ // completează task-ul, numărul de zile +1
		if last[t] > 0 {
			ans = max(ans, last[t]+space+1) // verifică dacă trebuie să aștepte space zile
		}
		last[t] = ans // înregistrează timpul ultimei completări
	}
	return int64(ans)
}

func max(a, b int) int { if b > a { return b }; return a }
