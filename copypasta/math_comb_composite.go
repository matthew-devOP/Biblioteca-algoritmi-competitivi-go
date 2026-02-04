package copypasta

// Prima metodă de scriere, descompune mod + Teorema lui Euler
// https://leetcode.cn/problems/check-if-digits-are-equal-in-string-after-operations-ii/
type combMod struct {
	mod    int     // dacă mod este o constantă, se poate schimba în const, pentru a accelera eficiența
	fac    []int   // fac[i] = i! cu toți factorii primes eliminați
	invF   []int   // invF[i] = fac[i]^-1
	primes []int   // descompunerea în factori primi a lui mod
	preE   [][]int // preE[j][i] = numărul de factori primi primes[j] din i!
	// Notă: dacă preE consumă prea multă memorie, se poate folosi Teorema lui Legendre, calculând direct în comb numărul de factori primi primes[j] din n!, k! și (n-k)!
}

func (cm *combMod) pow(x, n int) int {
	mod := cm.mod
	res := 1
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			res = res * x % mod
		}
		x = x * x % mod
	}
	return res
}

func newCombMod(mx, mod int) *combMod {
	// descompunere în factori primi & calculează funcția Euler phi(mod)
	n := mod
	primes := []int{}
	phi := n
	for i := 2; i*i <= n; i++ {
		if n%i > 0 {
			continue
		}
		for n /= i; n%i == 0; n /= i {
		}
		primes = append(primes, i)
		phi = phi / i * (i - 1)
	}
	if n > 1 {
		primes = append(primes, n)
		phi = phi / n * (n - 1)
	}

	preE := make([][]int, len(primes))
	for i := range preE {
		preE[i] = make([]int, mx+1)
	}
	invF := make([]int, mx+1)
	fac := make([]int, mx+1)
	fac[0] = 1
	for i := 1; i <= mx; i++ {
		x := i
		for j, p := range primes {
			e := 0
			for x%p == 0 {
				e++
				x /= p
			}
			preE[j][i] = preE[j][i-1] + e
		}
		fac[i] = fac[i-1] * x % mod
		// truc mic: salvează rezultatul rămas x după eliminarea lui p din i în invF[i-1], astfel nu este nevoie să recalculăm x mai jos
		invF[i-1] = x
	}

	cm := &combMod{mod: mod}
	invF[mx] = cm.pow(fac[mx], phi-1) // Teorema lui Euler
	for i := mx; i > 0; i-- {
		invF[i-1] = invF[i-1] * invF[i] % mod
	}

	cm.fac = fac
	cm.invF = invF
	cm.primes = primes
	cm.preE = preE
	return cm
}

func (cm *combMod) comb(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	mod := cm.mod
	res := cm.fac[n] * cm.invF[k] % mod * cm.invF[n-k] % mod
	for i, pp := range cm.preE {
		res = res * cm.pow(cm.primes[i], pp[n]-pp[k]-pp[n-k]) % mod
	}
	return res
}

// A doua metodă de scriere, Teorema Lucas + Teorema Chineză a Resturilor todo
// intervalul lui n și k în comb(n, k) poate fi mai mare
