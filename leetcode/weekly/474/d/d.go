package main

import (
	"slices"
	"strings"
)

// https://space.bilibili.com/206214
func lexPalindromicPermutation1(s, target string) string {
	left := make([]int, 26)
	for _, b := range s {
		left[b-'a']++
	}
	valid := func() bool {
		for _, c := range left {
			if c < 0 {
				return false
			}
		}
		return true
	}

	midCh := ""
	for i, c := range left {
		if c%2 == 0 {
			continue
		}
		// s nu poate avea mai mult de o literă cu apariții impare
		if midCh != "" {
			return ""
		}
		// Înregistrăm litera care va fi pusă exact în mijloc
		midCh = string('a' + byte(i))
		left[i]--
	}

	n := len(s)
	// Mai întâi presupunem că jumătatea stângă a răspunsului este la fel cu jumătatea stângă a lui t (fără centrul exact)
	for _, b := range target[:n/2] {
		left[b-'a'] -= 2
	}

	if valid() {
		// Caz special: dacă răsturnăm jumătatea stângă a target în dreapta, poate fi mai mare decât target?
		leftS := target[:n/2]
		tmp := []byte(leftS)
		slices.Reverse(tmp)
		rightS := midCh + string(tmp)
		if rightS > target[n/2:] { // Deoarece jumătatea stângă este aceeași, trebuie doar să comparăm jumătatea dreaptă
			return leftS + rightS
		}
	}

	for i := n/2 - 1; i >= 0; i-- {
		b := target[i] - 'a'
		left[b] += 2  // Anulăm consumul
		if !valid() { // [0,i-1] nu pot fi toate la fel
			continue
		}

		// Mărim target[i] la j
		for j := b + 1; j < 26; j++ {
			if left[j] == 0 {
				continue
			}

			// Am găsit răspunsul (bucla de mai jos va rula o singură dată în întreg algoritmul)
			left[j] -= 2
			ans := []byte(target[:i+1])
			ans[i] = 'a' + j

			// Mijlocul poate fi completat oricum
			for k, c := range left {
				ch := string('a' + byte(k))
				ans = append(ans, strings.Repeat(ch, c/2)...)
			}

			// Răsturnare în oglindă
			rightS := slices.Clone(ans)
			slices.Reverse(rightS)
			ans = append(ans, midCh...)
			ans = append(ans, rightS...)

			return string(ans)
		}
		// Mărirea a eșuat, continuăm enumerarea
	}
	return ""
}

func lexPalindromicPermutation(s, target string) string {
	left := make([]int, 26)
	for _, b := range s {
		left[b-'a']++
	}

	midCh := ""
	for i, c := range left {
		if c%2 == 0 {
			continue
		}
		// s nu poate avea mai mult de o literă cu apariții impare
		if midCh != "" {
			return ""
		}
		// Înregistrăm litera care va fi pusă exact în mijloc
		midCh = string('a' + byte(i))
		left[i]--
	}

	n := len(s)
	// Mai întâi presupunem că jumătatea stângă a răspunsului este la fel cu jumătatea stângă a lui t (fără centrul exact)
	for _, b := range target[:n/2] {
		left[b-'a'] -= 2
	}

	neg, leftMax := 0, byte(0)
	for i, cnt := range left {
		if cnt < 0 {
			neg++ // Numărăm câte numere negative sunt în left
		} else if cnt > 0 {
			leftMax = max(leftMax, byte(i)) // Valoarea maximă a literelor rămase disponibile
		}
	}

	if neg == 0 {
		// Caz special: dacă răsturnăm jumătatea stângă a target în dreapta, poate fi mai mare decât target?
		leftS := target[:n/2]
		tmp := []byte(leftS)
		slices.Reverse(tmp)
		rightS := midCh + string(tmp)
		if rightS > target[n/2:] { // Deoarece jumătatea stângă este aceeași, trebuie doar să comparăm jumătatea dreaptă
			return leftS + rightS
		}
	}

	for i := n/2 - 1; i >= 0; i-- {
		b := target[i] - 'a'
		left[b] += 2 // Anulăm consumul

		if left[b] == 0 {
			neg--
		} else if left[b] == 2 {
			leftMax = max(leftMax, b)
		}

		// left conține numere negative sau nu există litere mai mari decât target[i]
		if neg > 0 || leftMax <= b {
			continue
		}

		// Am găsit răspunsul (bucla de mai jos va rula o singură dată în întreg algoritmul)
		j := b + 1
		for left[j] == 0 {
			j++
		}

		// Mărim target[i] și target[n-1-i] la j
		left[j] -= 2
		ans := []byte(target[:i+1])
		ans[i] = 'a' + j

		// Mijlocul poate fi completat oricum
		for k, c := range left {
			ch := string('a' + byte(k))
			ans = append(ans, strings.Repeat(ch, c/2)...)
		}

		// Răsturnare în oglindă
		rightS := slices.Clone(ans)
		slices.Reverse(rightS)
		ans = append(ans, midCh...)
		ans = append(ans, rightS...)

		return string(ans)
	}
	return ""
}
