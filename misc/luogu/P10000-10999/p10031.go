package main

import (
	. "fmt"
	"io"
)

/*
## Metoda 1: Proprietatea GCD

Deoarece gcd(n,i) = gcd(n,n-i) (algoritmul de scadere repetata), avem gcd(n,i) XOR gcd(n,n-i) = 0, se anuleaza reciproc.

Cand n este impar, ramane gcd(n,n) = n.
Cand n este par, raman gcd(n,n/2) si gcd(n,n), rezultatul XOR este n/2 XOR n.

## Metoda 2: Paritatea functiei Euler

Daca gcd(n,i) = d, atunci n si i sunt ambii multipli ai lui d.
Putem scrie gcd(n,k*d) = d, adica gcd(n/d,k) = 1, deci k este coprim cu n/d.
Exista φ(n/d) numere coprime cu n/d intre 1 si n/d.

Raspunsul poate fi reprezentat ca: calculam XOR-ul lui d, unde d este un divizor al lui n si φ(n/d) este impar. (Un numar par de d da XOR 0)
Substituind variabilele, fie m = n/d, raspunsul devine: calculam XOR-ul lui n/m, unde m este divizor al lui n si φ(m) este impar.

Care φ(m) sunt impare?
Daca m contine un prim impar p, atunci φ(m) contine p-1, deci φ(m) este par.
Daca m = 2^k si k >= 2, atunci φ(2^k) = 2^(k-1) este par.
Deci doar φ(1) si φ(2) sunt impare, ajungand la aceeasi concluzie ca metoda 1.
*/

// https://space.bilibili.com/206214
func p10031(in io.Reader, out io.Writer) {
	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		if n%2 == 0 {
			n ^= n / 2
		}
		Fprintln(out, n)
	}
}

//func main() { p10031(bufio.NewReader(os.Stdin), os.Stdout) }
