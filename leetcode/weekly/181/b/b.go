package main

const mx = 100_001

var divisorNum, divisorSum [mx]int

func init() {
	for i := 1; i < mx; i++ {
		for j := i; j < mx; j += i { // enumerăm multiplii lui i: j
			divisorNum[j]++ // i este divizor al lui j
			divisorSum[j] += i
		}
	}
}

func sumFourDivisors(nums []int) (ans int) {
	for _, x := range nums {
		if divisorNum[x] == 4 {
			ans += divisorSum[x]
		}
	}
	return
}
