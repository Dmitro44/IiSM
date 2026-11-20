// Package petri анализирует сети Петри: строит граф маркировок, определяет
// класс сети и считает характеристики цепи Маркова (лабораторная работа 5).
package petri

import "fmt"

// Place — позиция: кружок, в котором лежат фишки.
type Place struct {
	ID      string  `json:"id"`
	Label   string  `json:"label"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Initial int     `json:"initial"`
}

// Transition — переход: короткая планка.
type Transition struct {
	ID    string  `json:"id"`
	Label string  `json:"label"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
}

// Point — точка излома дуги.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Arc — дуга между позицией и переходом. Точки излома нужны, чтобы провести
// дугу в обход остальных вершин (у сети 2 так возвращается фишка из t4 в p1).
type Arc struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Weight int     `json:"weight"`
	Points []Point `json:"points"`
}

// Net — сеть Петри с координатами для рисования.
type Net struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Note        string       `json:"note"`
	Width       float64      `json:"width"`
	Height      float64      `json:"height"`
	Places      []Place      `json:"places"`
	Transitions []Transition `json:"transitions"`
	Arcs        []Arc        `json:"arcs"`
}

// maxTokens — предел фишек в одном месте: выше него сеть считается неограниченной.
const maxTokens = 32

// arcRef — дуга перехода в терминах номеров позиций.
type arcRef struct {
	place  int
	weight int
}

// petriNet — сеть, в которой позиции и переходы заменены номерами.
type petriNet struct {
	Net
	in  [][]arcRef
	out [][]arcRef
}

// nets — обе сети варианта. Каждый вызов возвращает новые срезы.
func nets() []Net {
	return []Net{netLeft(), netRight()}
}

// netLeft — сеть 1: ветвление в месте p4 и синхронизация в переходе c.
func netLeft() Net {
	return Net{
		ID:     "fig1a",
		Title:  "Сеть 1",
		Note:   "Переход c срабатывает только при фишках в p1 и p2, из p4 фишку делят a и d.",
		Width:  560,
		Height: 300,
		Places: []Place{
			{ID: "p1", Label: "p1", X: 170, Y: 70},
			{ID: "p2", Label: "p2", X: 330, Y: 70},
			{ID: "p3", Label: "p3", X: 330, Y: 250, Initial: 1},
			{ID: "p4", Label: "p4", X: 170, Y: 250, Initial: 1},
			{ID: "p5", Label: "p5", X: 35, Y: 250},
		},
		Transitions: []Transition{
			{ID: "a", Label: "a", X: 80, Y: 160},
			{ID: "b", Label: "b", X: 390, Y: 160},
			{ID: "c", Label: "c", X: 255, Y: 160},
			{ID: "d", Label: "d", X: 110, Y: 250},
		},
		Arcs: []Arc{
			{From: "p4", To: "a", Weight: 1},
			{From: "a", To: "p1", Weight: 1},
			{From: "p3", To: "b", Weight: 1},
			{From: "b", To: "p2", Weight: 1},
			{From: "p1", To: "c", Weight: 1},
			{From: "p2", To: "c", Weight: 1},
			{From: "c", To: "p3", Weight: 1},
			{From: "c", To: "p4", Weight: 1},
			{From: "p4", To: "d", Weight: 1},
			{From: "d", To: "p5", Weight: 1},
		},
	}
}

// netRight — сеть 2: маркированный граф с тремя параллельными ветками.
func netRight() Net {
	return Net{
		ID:     "fig1b",
		Title:  "Сеть 2",
		Note:   "Маркированный граф: у каждой позиции один вход и один выход, ветки t2 и t3 работают параллельно.",
		Width:  560,
		Height: 300,
		Places: []Place{
			{ID: "p1", Label: "p1", X: 60, Y: 150, Initial: 1},
			{ID: "p2", Label: "p2", X: 230, Y: 60},
			{ID: "p3", Label: "p3", X: 230, Y: 230},
			{ID: "p4", Label: "p4", X: 430, Y: 60},
			{ID: "p5", Label: "p5", X: 430, Y: 230},
			{ID: "p6", Label: "p6", X: 330, Y: 150, Initial: 1},
		},
		Transitions: []Transition{
			{ID: "t1", Label: "t1", X: 140, Y: 150},
			{ID: "t2", Label: "t2", X: 330, Y: 60},
			{ID: "t3", Label: "t3", X: 330, Y: 230},
			{ID: "t4", Label: "t4", X: 510, Y: 150},
		},
		Arcs: []Arc{
			{From: "p1", To: "t1", Weight: 1},
			{From: "t1", To: "p2", Weight: 1},
			{From: "t1", To: "p6", Weight: 1},
			{From: "t1", To: "p3", Weight: 1},
			{From: "p2", To: "t2", Weight: 1},
			{From: "t2", To: "p4", Weight: 1},
			{From: "p3", To: "t3", Weight: 1},
			{From: "t3", To: "p5", Weight: 1},
			{From: "p4", To: "t4", Weight: 1},
			{From: "p5", To: "t4", Weight: 1},
			{From: "p6", To: "t4", Weight: 1},
			{From: "t4", To: "p1", Weight: 1, Points: []Point{{X: 510, Y: 282}, {X: 60, Y: 282}}},
		},
	}
}

// compile нумерует позиции и переходы и раскладывает дуги по входам и выходам.
func compile(n Net) *petriNet {
	p := &petriNet{
		Net: n,
		in:  make([][]arcRef, len(n.Transitions)),
		out: make([][]arcRef, len(n.Transitions)),
	}
	places := make(map[string]int, len(n.Places))
	for i, pl := range n.Places {
		places[pl.ID] = i
	}
	transitions := make(map[string]int, len(n.Transitions))
	for i, tr := range n.Transitions {
		transitions[tr.ID] = i
	}
	for _, arc := range n.Arcs {
		if t, ok := transitions[arc.To]; ok {
			p.in[t] = append(p.in[t], arcRef{place: places[arc.From], weight: arc.Weight})
			continue
		}
		t := transitions[arc.From]
		p.out[t] = append(p.out[t], arcRef{place: places[arc.To], weight: arc.Weight})
	}
	return p
}

// lookup возвращает сеть по идентификатору.
func lookup(id string) (*petriNet, error) {
	for _, n := range nets() {
		if n.ID == id {
			return compile(n), nil
		}
	}
	return nil, fmt.Errorf("%w: %q", ErrNet, id)
}

// initial — начальная маркировка: фишки из описания позиций.
func (p *petriNet) initial() []int {
	m := make([]int, len(p.Places))
	for i, pl := range p.Places {
		m[i] = pl.Initial
	}
	return m
}

// enabled — во всех входных местах перехода хватает фишек.
func (p *petriNet) enabled(m []int, t int) bool {
	for _, arc := range p.in[t] {
		if m[arc.place] < arc.weight {
			return false
		}
	}
	return true
}

// fire снимает фишки со входных мест перехода и кладёт их в выходные.
func (p *petriNet) fire(m []int, t int) []int {
	next := make([]int, len(m))
	copy(next, m)
	for _, arc := range p.in[t] {
		next[arc.place] -= arc.weight
	}
	for _, arc := range p.out[t] {
		next[arc.place] += arc.weight
	}
	return next
}

// inputPlaces — номера входных мест перехода.
func (p *petriNet) inputPlaces(t int) []int {
	out := make([]int, 0, len(p.in[t]))
	for _, arc := range p.in[t] {
		out = append(out, arc.place)
	}
	return out
}

// outputPlaces — номера выходных мест перехода.
func (p *petriNet) outputPlaces(t int) []int {
	out := make([]int, 0, len(p.out[t]))
	for _, arc := range p.out[t] {
		out = append(out, arc.place)
	}
	return out
}

// producers — переходы, которые кладут фишки в место.
func (p *petriNet) producers(place int) []int {
	var list []int
	for t := range p.Transitions {
		if containsPlace(p.outputPlaces(t), place) {
			list = append(list, t)
		}
	}
	return list
}

// consumers — переходы, которые забирают фишки из места.
func (p *petriNet) consumers(place int) []int {
	var list []int
	for t := range p.Transitions {
		if containsPlace(p.inputPlaces(t), place) {
			list = append(list, t)
		}
	}
	return list
}

// transitionNames — идентификаторы переходов по их номерам.
func (p *petriNet) transitionNames(list []int) []string {
	out := make([]string, len(list))
	for i, t := range list {
		out[i] = p.Transitions[t].ID
	}
	return out
}

// placeNames — идентификаторы всех позиций.
func (p *petriNet) placeNames() []string {
	out := make([]string, len(p.Places))
	for i, pl := range p.Places {
		out[i] = pl.ID
	}
	return out
}

func containsPlace(list []int, place int) bool {
	for _, p := range list {
		if p == place {
			return true
		}
	}
	return false
}

func containsInt(list []int, value int) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}
