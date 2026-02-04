package main

import "fmt"

// https://space.bilibili.com/206214
// gândire pentru limita superioară: dacă numărul de segmentări este i, cât de lung poate fi mesajul pe care îl poate „conține"?
// ideea principală: enumerează numărul de segmentări i, crește continuu capacitatea cap, până când cap >= len(message), atunci se poate segmenta
func splitMessage(message string, limit int) []string {
	for i, cap, tailLen := 1, 0, 0; ; i++ {
		if i < 10 {
			tailLen = 5 // lungimea sfârșitului
		} else if i < 100 {
			if i == 10 { cap -= 9 } // lungimea tuturor sfârșiturilor anterioare +1, atunci capacitatea trebuie redusă
			tailLen = 7
		} else if i < 1000 {
			if i == 100 { cap -= 99 }
			tailLen = 9
		} else {
			if i == 1000 { cap -= 999 }
			tailLen = 11
		}
		if tailLen >= limit { return nil } // cap nu poate fi mărit, imposibil
		cap += limit - tailLen
		if cap < len(message) { continue } // capacitatea nu este atinsă, continuă enumerarea

		ans := make([]string, i)
		for j := range ans {
			tail := fmt.Sprintf("<%d/%d>", j+1, i)
			if j == i-1 {
				ans[j] = message + tail
			} else {
				m := limit - len(tail)
				ans[j] = message[:m] + tail
				message = message[m:]
			}
		}
		return ans
	}
}
