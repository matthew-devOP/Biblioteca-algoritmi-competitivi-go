package main

// https://space.bilibili.com/206214/dynamic
func peopleAwareOfSecret(n, delay, forget int) int {
	const mod = 1_000_000_007
	sum := make([]int, n+1) // Sumă prefix pentru array-ul known
	sum[1] = 1

	for j := 2; j <= n; j++ {
		known := sum[max(j-delay, 0)] - sum[max(j-forget, 0)]
		sum[j] = (sum[j-1] + known) % mod
	}

	ans := sum[n] - sum[max(n-forget, 0)]
	return (ans%mod + mod) % mod // Garantează răspuns non-negativ
}

func peopleAwareOfSecret1(n, delay, forget int) (ans int) {
	const mod = 1_000_000_007
	diff := make([]int, n+2)
	diff[1] = 1
	diff[2] = -1
	known := 0

	for i := 1; i <= n; i++ {
		// După adăugarea diff[i], known reprezintă numărul de persoane care au aflat secretul exact în ziua i
		known = (known + diff[i]) % mod
		// Numără persoanele care nu au uitat secretul în ziua n
		if i >= n-forget+1 {
			ans += known
		}
		// Persoanele care au aflat secretul exact în ziua i vor împărtăși secretul în zilele [i+delay, i+forget-1]
		diff[min(i+delay, n+1)] += known
		diff[min(i+forget, n+1)] -= known // Atenție: aici avem scădere, ceea ce poate face known negativ la acumularea diff[i] de mai sus
	}

	return (ans%mod + mod) % mod // Garantează răspuns non-negativ
}
