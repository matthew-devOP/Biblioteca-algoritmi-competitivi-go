package main

// github.com/EndlessCheng/codeforces-go
const mx = 101

var divisors [mx][]int

func init() {
	// preprocesează divizorii fiecărui număr
	for i := 1; i < mx; i++ {
		for j := i; j < mx; j += i {
			divisors[j] = append(divisors[j], i)
		}
	}
}

func countPairs(nums []int, k int) (ans int) {
	type pair struct{ v, d int }
	cnt := map[pair]int{}
	for j, x := range nums { // enumerează j, calculează câte i din stânga satisfac cerința
		if j > 0 && x == nums[0] {
			ans++ // numără separat cazul i=0
		}
		k2 := k / gcd(k, j) // i trebuie să fie multiplu de k2
		ans += cnt[pair{x, k2}] // numără câte numere din stânga au valoarea x și indicele multiplu de k2
		for _, d := range divisors[j] {
			cnt[pair{x, d}]++ // j este multiplu de d
		}
	}
	return
}

func gcd(a, b int) int { for a != 0 { a, b = b%a, a }; return b }
