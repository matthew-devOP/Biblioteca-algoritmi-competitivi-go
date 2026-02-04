package main

type BrowserHistory struct {
	history []string
	cur     int // pagina curentă este history[cur]
}

func Constructor(homepage string) BrowserHistory {
	return BrowserHistory{[]string{homepage}, 0}
}

func (bh *BrowserHistory) Visit(url string) {
	bh.cur++
	bh.history = bh.history[:bh.cur]     // ștergem toate înregistrările de înainte din istoricul de navigare
	bh.history = append(bh.history, url) // de la pagina curentă sărim la pagina corespunzătoare url-ului
}

func (bh *BrowserHistory) Back(steps int) string {
	bh.cur = max(bh.cur-steps, 0) // mergem înapoi steps pași
	return bh.history[bh.cur]
}

func (bh *BrowserHistory) Forward(steps int) string {
	bh.cur = min(bh.cur+steps, len(bh.history)-1) // mergem înainte steps pași
	return bh.history[bh.cur]
}
