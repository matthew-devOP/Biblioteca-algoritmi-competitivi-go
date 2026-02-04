package main

// github.com/EndlessCheng/codeforces-go
func longestPalindrome(words []string) (ans int) {
	cnt := [26][26]int{}
	for _, w := range words {
		cnt[w[0]-'a'][w[1]-'a']++
	}

	odd := 0 // există cnt[i][i] care apare de un număr impar de ori
	for i := range cnt {
		c := cnt[i][i]
		ans += c - c%2 // garantează că rezultatul este par, se poate scrie și c &^ 1
		odd |= c % 2   // există cnt[i][i] care apare de un număr impar de ori
		for j := i + 1; j < 26; j++ {
			ans += min(cnt[i][j], cnt[j][i]) * 2
		}
	}
	return (ans + odd) * 2 // mai sus se numără numărul de string-uri, înmulțit cu 2 este lungimea 
}
