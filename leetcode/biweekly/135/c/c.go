package main

// https://space.bilibili.com/206214
func minChanges(nums []int, k int) int {
	n := len(nums)
	d := make([]int, k+2)
	for i := 0; i < n/2; i++ {
		p, q := nums[i], nums[n-1-i]
		if p > q { // asigură că p <= q
			p, q = q, p
		}
		x := q - p
		mx := max(q, k-p)
		// [0, x-1] toate +1: pentru a schimba q-p într-o valoare mai mică decât x, trebuie să schimbăm doar p sau q
		d[0]++
		d[x]--
		// [x+1, mx] toate +1: pentru a schimba q-p într-o valoare mai mare decât x dar <= mx, trebuie să schimbăm doar p sau q
		d[x+1]++
		d[mx+1]--
		// [mx+1, k] toate +2: pentru a schimba q-p într-o valoare mai mare decât mx, trebuie să schimbăm atât p cât și q
		d[mx+1] += 2
	}

	ans := n
	minModify := 0
	for _, v := range d {
		minModify += v
		ans = min(ans, minModify)
	}
	return ans
}

func minChanges2(nums []int, k int) int {
	cnt := make([]int, k+1)
	cnt2 := make([]int, k+1)
	n := len(nums)
	for i := 0; i < n/2; i++ {
		p, q := nums[i], nums[n-1-i]
		if p > q { // asigură că p <= q
			p, q = q, p
		}
		cnt[q-p]++
		cnt2[max(q, k-p)]++
	}

	ans := n
	sum2 := 0 // numără câte perechi (p,q) trebuie să fie modificate complet
	for x, c := range cnt {
		// celelalte n/2-c perechi (p,q) trebuie să schimbe cel puțin un număr, iar sum2 perechi (p,q) trebuie să schimbe încă unul
		ans = min(ans, n/2-c+sum2)
		// pentru x-uri mai mari, cnt2[x] perechi (p,q) trebuie să fie modificate complet
		sum2 += cnt2[x]
	}
	return ans
}
