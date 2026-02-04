package main

import (
	"bufio"
	. "fmt"
	"io"
	"math"
)

// Constante
const (
	eps586 = 1e-10

	maxAnts              = 6   // număr maxim de furnici
	antRadius            = 0.5 // raza furnicii
	pheromoneWithoutCake = 2   // feromon produs fără tort
	pheromoneWithCake    = 5   // feromon produs cu tort
)

// Punct
type vec586 struct {
	x, y int
}

// Segment
type line586 struct {
	p1, p2 vec586
}

// Operații vectoriale de bază
func (a vec586) add(b vec586) vec586 { return vec586{a.x + b.x, a.y + b.y} }
func (a vec586) sub(b vec586) vec586 { return vec586{a.x - b.x, a.y - b.y} }
func (a vec586) len() float64        { return math.Hypot(float64(a.x), float64(a.y)) }
func (a vec586) len2() int           { return a.x*a.x + a.y*a.y }
func (a vec586) dot(b vec586) int    { return a.x*b.x + a.y*b.y }
func (a vec586) det(b vec586) int { return a.x*b.y - a.y*b.x }
func (a line586) vec() vec586     { return a.p2.sub(a.p1) }

// Distanța de la punct la segment
func (a vec586) disToSeg(l line586) float64 {
	v, p1a, p2a := l.vec(), a.sub(l.p1), a.sub(l.p2)
	if v.dot(p1a) < 0 {
		return p1a.len()
	}
	if v.dot(p2a) > 0 {
		return p2a.len()
	}
	return math.Abs(float64(v.det(p1a))) / v.len()
}

// Celulă pe hartă
type grid struct {
	pheromone int  // feromon
	hasObj    bool // are furnică sau turn
}

// Furnică
type ant struct {
	age     int    // vârstă
	level   int    // nivel
	maxHP   int    // HP maxim
	curHP   int    // HP curent
	prevPos vec586 // poziția la secunda anterioară
	pos     vec586 // poziția curentă
	hasCake bool   // poartă tortul
}

// Turn (turn cu laser)
type tower struct {
	damage   int    // daune
	atkRange int    // rază de atac
	pos      vec586 // poziție
}

// Date despre joc
type game struct {
	height, width int      // lungime, lățime
	board         [][]grid // celule pe hartă
	antNest, cake vec586   // poziție mușuroi, poziție tort
	antWithCake   *ant     // furnica care poartă tortul
	antGenCounter int      // contor generare furnică
	ants          []*ant   // furniciț
	towers        []*tower // turnuri
}

// Joc nou
func newGame(height, width int) *game {
	g := &game{height: height, width: width, cake: vec586{height, width}}
	g.board = make([][]grid, height+1)
	for i := range g.board {
		g.board[i] = make([]grid, width+1)
	}
	return g
}

// Generează furnică
func (g *game) newAnt() {
	// Dacă sunt mai puțin de 6 furniciț pe hartă și la intrare nu e furnică, se naște o furnică
	if len(g.ants) >= maxAnts || g.board[0][0].hasObj {
		return
	}
	g.board[0][0].hasObj = true
	level := g.antGenCounter/6 + 1
	hp := int(4 * math.Pow(1.1, float64(level)))
	a := &ant{level: level, maxHP: hp, curHP: hp}
	g.ants = append(g.ants, a)
	g.antGenCounter++
}

// Înainte de mișcare, furnicile lasă feromon în punctul curent
func (g *game) beginSecond() {
	for _, a := range g.ants {
		if a.hasCake {
			g.board[a.pos.x][a.pos.y].pheromone += pheromoneWithCake
		} else {
			g.board[a.pos.x][a.pos.y].pheromone += pheromoneWithoutCake
		}
	}
}

// Dacă celula p este accesibilă
func (g *game) canReach(p vec586) bool {
	return 0 <= p.x && p.x <= g.height && 0 <= p.y && p.y <= g.width && !g.board[p.x][p.y].hasObj
}

// Actualizează starea furnicii care preia tortul
func (a *ant) getCake() {
	a.hasCake = true
	a.curHP += a.maxHP / 2
	if a.curHP > a.maxHP {
		a.curHP = a.maxHP
	}
}

// Est, Sud, Vest, Nord
var dir4 = [4]vec586{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}

// Mută toate furnicile
func (g *game) moveAnts() {
	// Furnicile se mișcă în ordinea nașterii, cele mai vechi prima
	for _, a := range g.ants {
		maxPheromone := -1
		var dirI int
		// Furnica se mișcă în direcțiile Est, Sud, Vest, Nord
		for i, d := range dir4 {
			// Furnica poate merge doar pe celule libere, nu unde a fost în secunda anterioară
			// Dacă sunt mai multe opțiuni, alege celula cu cel mai mult feromon
			// Dacă e egalitate, alege în ordinea Est, Sud, Vest, Nord
			if p := a.pos.add(d); p != a.prevPos && g.canReach(p) && g.board[p.x][p.y].pheromone > maxPheromone {
				maxPheromone = g.board[p.x][p.y].pheromone
				dirI = i
			}
		}
		// Dacă toate direcțiile sunt blocate, furnica stă pe loc. Poziția anterioară devine poziția curentă
		if maxPheromone == -1 {
			a.prevPos = a.pos
		} else {
			// Dacă vârsta furnicii e 5n+4, se rotește 90° anticlockwise până găsește o celulă accesibilă
			if a.age%5 == 4 {
				for dirI = (dirI + 3) % 4; ; dirI = (dirI + 3) % 4 {
					if p := a.pos.add(dir4[dirI]); p != a.prevPos && g.canReach(p) {
						break
					}
				}
			}
			// Actualizează poziția furnicii și starea hărții
			g.board[a.pos.x][a.pos.y].hasObj = false
			a.prevPos, a.pos = a.pos, a.pos.add(dir4[dirI])
			g.board[a.pos.x][a.pos.y].hasObj = true
		}
		// Dacă tortul nu e luat și furnica e pe poziția tortului, îl preia și crește HP
		if g.antWithCake == nil && a.pos == g.cake {
			a.getCake()
			g.antWithCake = a
		}
	}
}

// Turnurile atacă furnicile
func (g *game) towerAttack() {
	// Toate turnurile atacă simultan
	for _, t := range g.towers {
		// Turnul poate ataca furnica doar dacă distanța e <= t.atkRange
		// Dacă o furnică poartă tortul, toate turnurile care o pot atinge o țintesc
		if g.antWithCake != nil && t.pos.sub(g.antWithCake.pos).len2() <= t.atkRange*t.atkRange {
			// Toate furnicile pe linia turn-furnică-țintă primesc t.damage daune (laserul lovește cerc)
			towerToAntSeg := line586{t.pos, g.antWithCake.pos}
			for _, a := range g.ants {
				if a.pos.disToSeg(towerToAntSeg)-eps586 < antRadius {
					a.curHP -= t.damage
				}
			}
		} else {
			// Altfel, turnul atacă furnica cea mai apropiată; la egalitate, pe cea mai veche
			// Fiind cea mai apropiată, turnul nu lovește alte furniciț
			var targetAnt *ant
			minDis2 := int(1e9)
			for _, a := range g.ants {
				if dis2 := t.pos.sub(a.pos).len2(); dis2 < minDis2 && dis2 <= t.atkRange*t.atkRange {
					minDis2 = dis2
					targetAnt = a
				}
			}
			if targetAnt != nil {
				targetAnt.curHP -= t.damage
			}
		}
	}

	// Eliminăm furnicile moarte
	newAnts := []*ant{}
	for _, a := range g.ants {
		if a.curHP >= 0 {
			newAnts = append(newAnts, a)
		} else {
			// Furnica moare când HP < 0
			if a.hasCake {
				// Dacă furnica cu tortul moare, tortul se întoarce la poziția inițială
				g.antWithCake = nil
			}
			// IMPORTANT: Poziția furnicii moarte devine liberă
			g.board[a.pos.x][a.pos.y].hasObj = false
		}
	}
	g.ants = newAnts
}

// Jocul se termină dacă furnica cu tortul ajunge la mușuroi
func (g *game) isGameOver() bool {
	for _, a := range g.ants {
		if a.hasCake && a.pos == g.antNest {
			return true
		}
	}
	return false
}

// Feromonul scade cu 1 în toate celulele, vârsta furnicilor crește cu 1
func (g *game) endSecond() {
	for i, gi := range g.board {
		for j, gij := range gi {
			if gij.pheromone > 0 {
				g.board[i][j].pheromone--
			}
		}
	}
	for _, a := range g.ants {
		a.age++
	}
}

// Simulează primele t secunde ale jocului
func (g *game) runSeconds(t int) (gameOverAt int, isGameOver bool) {
	for s := 1; s <= t; s++ {
		g.newAnt()          // Generează furnică
		g.beginSecond()     // Furnicile lasă feromon
		g.moveAnts()        // Mută furnicile, preia tortul
		g.towerAttack()     // Turnurile atacă furnicile
		if g.isGameOver() { // Verifică dacă jocul s-a terminat
			// La game over, această rundă nu contribuie la vârsta furnicilor, returnăm direct
			return s, true
		}
		g.endSecond() // Actualizează feromonul și vârsta furnicilor
	}
	return
}

func p2586(_r io.Reader, _w io.Writer) {
	in := bufio.NewReader(_r)
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var height, width, numTower, damage, atkRange int
	Fscan(in, &height, &width, &numTower, &damage, &atkRange)

	// Creează joc nou
	g := newGame(height, width)

	// Plasează turnuri
	g.towers = make([]*tower, numTower)
	for i := range g.towers {
		var x, y int
		Fscan(in, &x, &y)
		g.towers[i] = &tower{damage, atkRange, vec586{x, y}}
		g.board[x][y].hasObj = true
	}

	// Simulează primele t secunde ale jocului
	var time int
	Fscan(in, &time)
	if gameOverAt, isGameOver := g.runSeconds(time); isGameOver {
		Fprintf(out, "Game over after %d seconds\n", gameOverAt)
	} else {
		Fprintln(out, "The game is going on")
	}
	Fprintln(out, len(g.ants))
	for _, a := range g.ants {
		Fprintln(out, a.age, a.level, a.curHP, a.pos.x, a.pos.y)
	}
}

//func main() { p2586(os.Stdin, os.Stdout) }
