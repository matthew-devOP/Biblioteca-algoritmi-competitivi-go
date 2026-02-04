package main

// https://space.bilibili.com/206214
func lexSmallestAfterDeletion(s string) string {
	left := [26]int{}
	for _, ch := range s {
		left[ch-'a']++
	}

	st := []rune{}
	for _, ch := range s {
		// Dacă ch este mai mic decât vârful stivei, înlocuim vârful cu ch pentru a obține o ordine lexicografică mai mică
		for len(st) > 0 && ch < st[len(st)-1] && left[st[len(st)-1]-'a'] > 1 {
			left[st[len(st)-1]-'a']--
			st = st[:len(st)-1]
		}
		st = append(st, ch)
	}

	// La final, eliminăm elementele duplicate de la sfârșit
	for left[st[len(st)-1]-'a'] > 1 {
		left[st[len(st)-1]-'a']--
		st = st[:len(st)-1]
	}

	return string(st)
}
