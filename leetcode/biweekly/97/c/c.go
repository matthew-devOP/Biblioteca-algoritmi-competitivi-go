package main

// https://space.bilibili.com/206214
func maximizeWin(prizePositions []int, k int) (ans int) {
	n := len(prizePositions)
	if k*2+1 >= prizePositions[n-1]-prizePositions[0] {
		return n
	}
	mx, left, right := 0, 0, 0
	for mid, p := range prizePositions {
		// consideră prizePositions[mid] ca capăt stâng al celui de-al doilea segment, calculează indicele maxim al premiului acoperit de al doilea segment
		for right < n && prizePositions[right]-p <= k {
			right++
		}
		// după terminarea buclei, right-1 este indicele maxim al premiului acoperit de al doilea segment
		ans = max(ans, mx+right-mid)
		// consideră prizePositions[mid] ca capăt drept al primului segment, calculează indicele minim al premiului acoperit de primul segment
		for p-prizePositions[left] > k {
			left++
		}
		// după terminarea buclei, left este indicele minim al premiului acoperit de primul segment
		mx = max(mx, mid-left+1)
	}
	return
}

func maximizeWin2(prizePositions []int, k int) (ans int) {
	n := len(prizePositions)
	if k*2+1 >= prizePositions[n-1]-prizePositions[0] {
		return n
	}
	pre := make([]int, n+1)
	left := 0
	for right, p := range prizePositions {
		for p-prizePositions[left] > k {
			left++
		}
		ans = max(ans, right-left+1+pre[left])
		pre[right+1] = max(pre[right], right-left+1)
	}
	return
}
