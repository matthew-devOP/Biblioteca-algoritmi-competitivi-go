package main

// https://space.bilibili.com/206214

// 974. Subarray-uri cu sumă divizibilă cu K
// Deoarece nums nu conține numere negative în această problemă, nu este necesară ajustarea
func subarraysDivByK(nums []int, k int) (ans int64) {
	cnt := make(map[int]int, len(nums)) // Prealoc spațiu
	s := 0
	for _, x := range nums {
		cnt[s]++
		s = (s + x) % k
		ans += int64(cnt[s])
	}
	return
}

func numGoodSubarrays(nums []int, k int) int64 {
	ans := subarraysDivByK(nums, k)
	start := 0
	for i, x := range nums {
		if i < len(nums)-1 && x == nums[i+1] {
			continue
		}
		// Am ajuns la sfârșitul unui segment de elemente consecutive identice
		size := i - start + 1 // Lungimea acestui segment
		for sz := 1; sz <= size; sz++ {
			if x*sz%k == 0 {
				// Suma elementelor subarray-ului de lungime sz poate fi divizibilă cu k
				// Există în total size-sz+1 subarray-uri de lungime sz, dintre care size-sz sunt duplicate
				ans -= int64(size - sz)
			}
		}
		start = i + 1
	}
	return ans
}

func numGoodSubarrays2(nums []int, k int) (ans int64) {
	cnt := map[int]int{0: 1}
	sum := 0       // Sumă prefix
	lastStart := 0 // Indexul de start al ultimului segment consecutiv identic
	for i, x := range nums {
		if i > 0 && x != nums[i-1] {
			// Ultimul segment consecutiv identic s-a terminat, putem adăuga suma prefix corespunzătoare segmentului anterior la cnt
			s := sum
			for range i - lastStart {
				cnt[s%k]++
				s -= nums[i-1]
			}
			lastStart = i
		}
		sum += x
		ans += int64(cnt[sum%k])
	}
	return
}

func numGoodSubarrays1(nums []int, k int) (ans int64) {
	n := len(nums)
	cnt := map[int]int{0: 1}
	s := 0
	for i := 0; i < n; {
		start := i
		x := nums[start]
		s0 := s
		for ; i < n && nums[i] == x; i++ {
			s += x
			ans += int64(cnt[s%k])
		}
		for range i - start {
			s0 += x
			cnt[s0%k]++
		}
	}
	return
}
