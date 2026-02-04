package main

// https://space.bilibili.com/206214
func maximumRobots(chargeTimes, runningCosts []int, budget int64) (ans int) {
	sum, left, q := int64(0), 0, []int{}
	// enumerează capătul drept al intervalului right, calculează valoarea minimă a capătului stâng left
	for right, t := range chargeTimes {
		// elimină la timp datele inutile din coadă, garantează monotonia cozii
		for len(q) > 0 && t >= chargeTimes[q[len(q)-1]] {
			q = q[:len(q)-1]
		}
		q = append(q, right)
		sum += int64(runningCosts[right])
		// dacă capătul stâng left nu satisface cerința, mută continuu left spre dreapta
		for len(q) > 0 && int64(chargeTimes[q[0]])+int64(right-left+1)*sum > budget {
			// elimină la timp datele inutile din coadă, garantează monotonia cozii
			if q[0] == left {
				q = q[1:]
			}
			sum -= int64(runningCosts[left])
			left++
		}
		ans = max(ans, right-left+1)
	}
	return
}

func max(a, b int) int { if b > a { return b }; return a }
