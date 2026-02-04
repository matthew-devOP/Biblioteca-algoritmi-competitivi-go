package main

func countTriplets(a []int) (ans int) {
	// se poate și numărarea a[i]&a[j], astfel putem sări peste cazurile cu cnt[i]==0, eficiență mai mare
	cnt := [1 << 16]int{}
	for _, v := range a {
		for i := range cnt {
			if i&v == 0 {
				cnt[i]++
			}
		}
	}
	for _, v := range a {
		for _, w := range a {
			ans += cnt[v&w]
		}
	}
	return
}
