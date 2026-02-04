package main

import "slices"

// github.com/EndlessCheng/codeforces-go
func maximumWhiteTiles(tiles [][]int, carpetLen int) (ans int) {
	slices.SortFunc(tiles, func(a, b []int) int { return a[0] - b[0] })
	cover, left := 0, 0
	for _, tile := range tiles {
		tl, tr := tile[0], tile[1]
		cover += tr - tl + 1 // numără suma lungimilor intervalelor complete

		carpetLeft := tr - carpetLen + 1  // capătul stâng al covorului
		for tiles[left][1] < carpetLeft { // tiles[left] complet în afara ferestrei
			cover -= tiles[left][1] - tiles[left][0] + 1
			left++
		}

		// partea din tiles[left] mai mică decât carpetLeft nu este în fereastră
		uncover := max(carpetLeft-tiles[left][0], 0)
		ans = max(ans, cover-uncover) // observă că aici nu se modifică cover, cover este întotdeauna suma lungimilor intervalelor complete
	}
	return
}
