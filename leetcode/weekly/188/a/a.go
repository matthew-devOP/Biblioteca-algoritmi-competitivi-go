package main

func buildArray(target []int, _ int) (ans []string) {
	mx := target[len(target)-1]
	i := 0
	for x := 1; x <= mx; x++ {
		ans = append(ans, "Push") // mai întâi introducem x în stivă
		if target[i] == x { // x este numărul pe care îl vrem
			i++
		} else { // x nu este numărul pe care îl vrem, îl scoatem din stivă
			ans = append(ans, "Pop")
		}
	}
	return
}
