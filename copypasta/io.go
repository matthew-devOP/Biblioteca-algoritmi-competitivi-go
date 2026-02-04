package copypasta

import (
	"bufio"
	"bytes"
	. "fmt"
	"math"
	"os"
	"strconv"
)

// Input/Output cu buffer IO, aplicabil pentru majoritatea problemelor
//
// bufio.NewReader(os.Stdin) comparativ cu fmt.Scan, pentru citirea a 1e5 int-uri poate accelera cu ~1300ms (Codeforces/AtCoder)
// Comparație: (3e4 int-uri)
// 623ms https://codeforces.com/problemset/submission/981/124239306
// 233ms https://codeforces.com/problemset/submission/981/124237530
//
// bufio.NewWriter(os.Stdout) comparativ cu fmt.Println, pentru fiecare reducere de 1e5 outputuri directe cu newline, poate accelera cu ~200ms (Codeforces/AtCoder)
// Cu alte cuvinte, pentru output <~1e4, cu sau fără buffer nu face diferență, poți folosi direct fmt.Println (majoritatea problemelor CF au T<~2e4)
// Comparație: (1e5 int-uri)
// 405ms https://codeforces.com/contest/1603/submission/135520593
// 187ms https://codeforces.com/contest/1603/submission/134450945
// NOTĂ: Apelarea Fprintln pentru afișarea int(0) de 1e6 ori durează 77ms https://codeforces.com/contest/1603/submission/169796327
// NOTĂ: Apelarea Fprintln pentru afișarea int(1e9) de 1e6 ori durează 155ms https://codeforces.com/contest/1603/submission/169796385
func bufferIO() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	Fscan(in, &n) // Dacă numărul de linii este necunoscut, poți decide bazat pe prima valoare returnată de Fscan dacă este pozitivă

	Fprintln(out, n)
}

// Citire rapidă, aplicabilă pentru probleme cu input foarte mare
// Comparativ cu bufferIO de mai sus, pentru citirea a 1e6 int-uri poate accelera cu ~400~450ms (Codeforces/AtCoder) Din perspectiva șirurilor este 1e7
// Implementare mai rapidă vezi fasterIO mai jos
func fastIO() {
	in := bufio.NewScanner(os.Stdin)
	in.Split(bufio.ScanWords)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	// Citește un întreg
	r := func() int {
		in.Scan()
		x, _ := strconv.Atoi(string(in.Bytes()))
		return x
	}
	// Implementare mai rapidă (numere nenegative)
	r = func() (x int) {
		in.Scan()
		for _, b := range in.Bytes() {
			x = x*10 + int(b&15)
		}
		return
	}
	// Implementare care suportă numere negative
	r = func() (x int) {
		in.Scan()
		data := in.Bytes()
		if data[0] == '-' {
			for _, b := range data[1:] {
				x = x*10 + int(b&15)
			}
			return -x
		}
		for _, b := range data {
			x = x*10 + int(b&15)
		}
		return
	}

	// Citește un număr cu virgulă mobilă
	rf := func() float64 {
		in.Scan()
		f, _ := strconv.ParseFloat(string(in.Bytes()), 64)
		return f
	}
	// Implementare mai rapidă
	rf = func() float64 {
		in.Scan()
		s := in.Bytes()
		neg := false
		if s[0] == '-' {
			neg = true
			s = s[1:]
		}
		dotPos := len(s) - 1
		f := 0
		for i, b := range s {
			if b == '.' {
				dotPos = i
			} else {
				f = f*10 + int(b&15)
			}
		}
		if neg {
			f = -f
		}
		return float64(f) / math.Pow10(len(s)-1-dotPos) // Nu-ți face griji, math.Pow10 consultă direct un tabel, foarte rapid
	}

	// NOTĂ: bufio.Scanner poate avea bug-uri ciudate când citește șiruri lungi, așa că folosește fasterIO de mai jos! (CF827A WA5)
	in.Buffer(nil, 1e9)
	rs := func() []byte { in.Scan(); return in.Bytes() }

	_ = []interface{}{r, rf, rs}
}

// Citire super rapidă
// Folosind CF1276B (1e6 date) ca exemplu, rezultatele testelor sunt următoarele:
// bufferIO  670 ms
// fastIO    296 ms
// fasterIO  202 ms
// fasterIO  202 ms (use syscall.Read(syscall.Stdin, buf))
// NOTE: fasterIO 下的纯读入耗时为 61ms https://codeforces.com/contest/1276/submission/142793894
// Motivul pentru alegerea dimensiunii de 4KB pentru blocul de cache https://stackoverflow.com/questions/6578394/whats-so-special-about-4kb-for-a-buffer-length
// NOTĂ: Dacă sunt doar cifre, trebuie doar să verifici relația caracterului cu '0'; dacă sunt litere mici, comparația cu 'z' poate fi omisă (fără impact asupra timpului de rulare)
// NOTĂ: Beneficiul suplimentar este că această implementare care evită Fscan poate economisi memorie (aproximativ 10M pentru 1e6)
// Pentru concurenții C++ vezi https://codeforces.com/contest/1826/submission/204581714
func fasterIO() {
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	const eof = 0
	buf := make([]byte, 4096) // 4KB buffer
	_i, _n := 0, 0

	// Citește un caracter
	rc := func() byte {
		if _i == _n {
			_n, _ = os.Stdin.Read(buf)
			// EOF trebuie verificat obligatoriu! Dacă nu verifici, vei primi RE: https://codeforces.com/problemset/submission/323/250522741
			if _n == 0 { // EOF (End Of File)
				return eof
			}
			_i = 0
		}
		b := buf[_i]
		_i++
		return b
	}

	// Citește un întreg nenegativ
	rd := func() (x int) {
		b := rc()
		for ; '0' > b || b > '9'; b = rc() {
			// Pentru unele probleme cu mai multe seturi de date, care nu spun câte seturi sunt, trebuie verificat dacă s-a ajuns la EOF
			if b == eof {
				return
			}
		}
		for ; '0' <= b && b <= '9'; b = rc() {
			x = x*10 + int(b&15)
		}
		return
	}

	// Citește un întreg, suportă numere negative
	rd = func() (x int) {
		neg := false
		b := rc()
		for ; '0' > b || b > '9'; b = rc() {
			// Pentru unele probleme cu mai multe seturi de date, care nu spun câte seturi sunt, trebuie verificat dacă s-a ajuns la EOF
			if b == eof {
				return
			}
			if b == '-' {
				neg = true
			}
		}
		for ; '0' <= b && b <= '9'; b = rc() {
			x = x*10 + int(b&15)
		}
		if neg {
			return -x
		}
		return
	}

	// Citește o cifră sau literă
	r1 := func() byte {
		b := rc()
		for ; '0' > b; b = rc() {
		}
		return b
	}

	// Citește un șir care conține doar litere mici
	rs := func() (s []byte) {
		b := rc()
		for ; 'a' > b || b > 'z'; b = rc() { // 'A' 'Z'
		}
		for ; 'a' <= b && b <= 'z'; b = rc() { // 'A' 'Z'
			s = append(s, b)
		}
		return
	}

	// Citește un șir de lungime n care conține doar litere mici
	rsn := func(n int) []byte {
		b := rc()
		for ; 'a' > b || b > 'z'; b = rc() { // 'A' 'Z'
		}
		s := make([]byte, 0, n)
		s = append(s, b)
		for i := 1; i < n; i++ {
			s = append(s, rc())
		}
		return s
	}

	// Dacă mai există doar un șir cu lungime necunoscută (conține doar litere mici)
	readStringUntilEOF := func() (s []byte) {
		// Dacă s-a făcut Read anterior...
		for _i < len(buf) && buf[_i] < 'a' { // 'A'
			_i++
		}
		s = append(s, buf[_i:]...)

		// Partea esențială este această secțiune
		for {
			n, _ := os.Stdin.Read(buf)
			if n == 0 {
				break
			}
			s = append(s, buf[:n]...)
		}

		// Atenție la situațiile cu \r \n la final
		for ; s[len(s)-1] < 'a'; s = s[:len(s)-1] { // 'A'
		}
		return
	}

	// Output scris manual, poate accelera cu câteva zeci de ms
	// Înainte: 202ms https://codeforces.com/contest/1208/submission/176961129 (versiune nouă) https://codeforces.com/contest/1208/submission/269050123 218ms
	// După: 139ms https://codeforces.com/contest/1208/submission/176963572 (versiune nouă) https://codeforces.com/contest/1208/submission/269052669 171ms
	// Notă: Se poate inițializa tot cu spații/newline, astfel încât să poți scrie invers (necesită OJ să suporte verificare specială pentru output cu mai multe spații/newline), dar în teste nu face diferență, iar tratarea semnului minus necesită mai multă logică
	// Notă: Se poate crea un array global _o, apoi outS := _o[:0], dar eficiența este aproape aceeași

	const outputN int = 1e6                       // Numărul maxim de int-uri de output
	const intWidth = 20                           // Lungimea zecimală maximă a valorii absolute a int-ului de output
	outS := make([]byte, 0, outputN*(intWidth+2)) // Dacă nu există numere negative, schimbă +2 în +1
	tmpS := [intWidth]byte{}                      // Salvează temporar conținutul output-ului (deoarece traversarea cifrelor este de la dreapta la stânga)
	wInt := func(x int) {
		if x == 0 { // Dacă x != 0 este garantat, elimină acest bloc
			outS = append(outS, '0')
			outS = append(outS, ' ') // Spațiu sau newline
			return
		}
		if x < 0 { // Dacă x >= 0 este garantat, elimină acest bloc
			x = -x
			outS = append(outS, '-')
		}
		p := len(tmpS)
		for ; x > 0; x /= 10 {
			p--
			tmpS[p] = '0' | byte(x%10)
		}
		outS = append(outS, tmpS[p:]...)
		outS = append(outS, ' ') // Spațiu sau newline
	}

	// La final, folosește direct os.Stdout pentru output (out-ul de la început nu trebuie creat)
	defer func() { os.Stdout.Write(outS) }()

	_ = []interface{}{rd, r1, rs, rsn, readStringUntilEOF, wInt}
}

// Dacă este mai convenabil să citești input linie cu linie...
// Număr necunoscut de date https://www.luogu.com.cn/problem/P2762
// Doar pentru accelerare https://codeforces.com/problemset/problem/375/B
// Atenție: din cauza buffer-ului, nu amesteca bufio.Scanner cu bufio.Reader
// Dacă fiecare linie are doar câteva numere, poți folosi fmt.Fscanln pentru citire
func lineIO() {
	in := bufio.NewScanner(os.Stdin) // Buffer inițial implicit de 4KB
	in.Buffer(nil, math.MaxInt)      // Dacă dimensiunea unui singur token depășește 65536, adaugă această linie, altfel va da eroare
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	for in.Scan() {
		rd := bytes.NewReader(in.Bytes())
		for {
			var v int
			n, _ := Fscan(rd, &v)
			if n == 0 {
				break
			}

		}
	}
}
