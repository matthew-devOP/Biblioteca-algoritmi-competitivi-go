package copypasta

import "slices"

/* Transformata Walsh rapidă fast Walsh–Hadamard transform, FWT, FWHT

Folosită pentru a rezolva probleme de【convoluție cu operații pe biți】pe indecși
Un scenariu comun de aplicare este calcularea FWT pe un array de frecvențe
De exemplu, se numără apariția tuturor elementelor din a într-un array cnt, cnt[x] reprezintă numărul de apariții ale lui x în a
Apoi calculează FWT(cnt, cnt), obținând numărul de apariții ale rezultatului【XOR/OR/AND】a oricăror două elemente din a (în special, se obține valoarea maximă a【XOR/OR/AND】a oricăror două numere)
https://leetcode.cn/problems/number-of-unique-xor-triplets-ii/

De asemenea, de exemplu, pentru a găsi suma XOR maximă a trei elemente dintr-un array, când domeniul de valori nu este prea mare,
se poate calcula mai întâi FWT al array-ului de frecvențe cu array-ul de frecvențe, obținând toate sumele XOR a două elemente (și numărul de perechi care formează acea sumă XOR),
apoi enumera suma XOR a două elemente, interogând suma XOR maximă în trie-ul XOR al array-ului original
Specific la denumire, FWT pe OR se mai numește fast zeta transform, FWT pe AND se mai numește fast mobius transform
https://en.wikipedia.org/wiki/Fast_Walsh%E2%80%93Hadamard_transform
https://oi-wiki.org/math/poly/fwt/
OR Convolution for Common People https://codeforces.com/blog/entry/115438
https://www.luogu.com.cn/blog/CJL/fwt-xue-xi-bi-ji
https://www.luogu.com.cn/blog/command-block/wei-yun-suan-juan-ji-yu-ji-kuo-zhan
Unele exerciții https://blog.csdn.net/weixin_38686780/article/details/81912853

Problemă șablon https://www.luogu.com.cn/problem/P4717
LC1803 https://leetcode.cn/problems/count-pairs-with-xor-in-a-range/
Combinat cu cactus https://codeforces.com/problemset/problem/1218/D
https://codeforces.com/problemset/problem/662/C 2600
 - https://atcoder.jp/contests/abc396/tasks/abc396_g
https://codeforces.com/problemset/problem/914/G 2600
https://atcoder.jp/contests/abc212/tasks/abc212_h

EXTRA: Convoluție de submulțimi
todo https://www.cnblogs.com/yijan/p/12387352.html
 https://www.luogu.com.cn/problem/P6097
*/

// Scriere cu modulo vezi https://www.luogu.com.cn/record/51397587
func fwtOR(a []int, op int) {
	n := len(a)
	for l, k := 2, 1; l <= n; l, k = l<<1, k<<1 {
		for i := 0; i < n; i += l {
			for j := 0; j < k; j++ {
				a[i+j+k] += a[i+j] * op // atenție la numere negative
			}
		}
	}
}

func fwtAND(a []int, op int) {
	n := len(a)
	for l, k := 2, 1; l <= n; l, k = l<<1, k<<1 {
		for i := 0; i < n; i += l {
			for j := 0; j < k; j++ {
				a[i+j] += a[i+j+k] * op // atenție la numere negative
			}
		}
	}
}

func fwtXOR(a []int, op int) {
	n := len(a)
	for l, k := 2, 1; l <= n; l, k = l<<1, k<<1 {
		for i := 0; i < n; i += l {
			for j := 0; j < k; j++ {
				// dacă problema nu are modulo, la IFWT schimbă *op în >>1
				a[i+j], a[i+j+k] = (a[i+j]+a[i+j+k])*op, (a[i+j]-a[i+j+k])*op // atenție la numere negative
			}
		}
	}
}

// Pentru OR și AND invOp = -1
// Pentru XOR invOp = inv(2), dacă nu există modulo, atunci >>0 și >>1
func fwt(a, b []int, fwtFunc func([]int, int), invOp int) []int {
	// nu modifica array-ul original
	a = slices.Clone(a)
	b = slices.Clone(b)
	fwtFunc(a, 1)
	fwtFunc(b, 1)
	for i, v := range b {
		a[i] *= v // mod
	}
	fwtFunc(a, invOp)
	return a
}

// Notă: dacă codul are un bottleneck de performanță la FWT, se pot elimina înmulțirea și modulo-ul mai lente prin următoarea metodă
// (CF versiunea veche folosea 386)
// Înainte de optimizare 1575ms https://codeforces.com/contest/1218/submission/118700754
// După optimizare  748ms https://codeforces.com/contest/1218/submission/118704484
// (După ce CF a fost actualizat la amd64)
// Înainte de optimizare 779ms https://codeforces.com/contest/1218/submission/225480738
// După optimizare 545ms https://codeforces.com/contest/1218/submission/225480844
func add(a, b int) int {
	a += b
	if a >= mod {
		a -= mod
	}
	return a
}

func sub_(a, b int) int {
	a -= b
	if a < 0 {
		a += mod
	}
	return a
}

func div2(a int) int {
	if a&1 > 0 {
		a += mod
	}
	return a >> 1
}

// Transformă a din intervalul (-mod,mod) în intervalul [0,mod)
// Principiul este că numerele negative la shift dreapta completează continuu cu 1, deci la final toate biții sunt 1, astfel valoarea returnată este echivalentă cu a+_mod
// Iar pentru numerele nenegative, după shift dreapta toți biții sunt 0, deci rezultatul returnat este tot a
func norm32(a int32) int32 {
	return a + a>>31&mod
}

func norm64(a int64) int64 {
	return a + a>>63&mod
}
