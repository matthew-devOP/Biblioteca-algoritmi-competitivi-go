package main

// https://space.bilibili.com/206214
func findWinningPlayer(skills []int, k int) (mxI int) {
	win := 0
	for i := 1; i < len(skills) && win < k; i++ {
		if skills[i] > skills[mxI] { // noul maxim
			mxI = i
			win = 0
		}
		win++ // rundă câștigată +1
	}
	return
}
