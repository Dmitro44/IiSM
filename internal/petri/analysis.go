package petri

import (
	"fmt"
	"strings"
)

// check — проверка одного свойства сети.
type check struct {
	name string
	run  func() (bool, string)
}

// classOf — структурные свойства, по которым определяют класс сети.
func classOf(n *petriNet) []Property {
	return properties([]check{
		{"Ординарная", n.ordinary},
		{"Чистая", n.pure},
		{"Свободная от конфликтов", n.conflictFree},
		{"Свободная сеть (free-choice)", n.freeChoice},
		{"S-система", n.sSystem},
		{"T-система (маркированный граф)", n.tSystem},
	})
}

// dynamicsOf — свойства, которые видны только по достижимым маркировкам.
func dynamicsOf(g *markingGraph) []Property {
	return properties([]check{
		{"Ограниченная", g.bounded},
		{"Безопасная", g.safe},
		{"Живая", g.live},
		{"Без тупиков", g.deadlockFree},
	})
}

func properties(checks []check) []Property {
	out := make([]Property, len(checks))
	for i, c := range checks {
		holds, text := c.run()
		prefix := "нет: "
		if holds {
			prefix = "да: "
		}
		out[i] = Property{Name: c.name, Value: prefix + text, Holds: holds}
	}
	return out
}

// ordinary — все дуги весят 1.
func (n *petriNet) ordinary() (bool, string) {
	for _, arc := range n.Arcs {
		if arc.Weight != 1 {
			return false, fmt.Sprintf("дуга %s→%s весит %d", arc.From, arc.To, arc.Weight)
		}
	}
	return true, "все дуги весят 1"
}

// pure — ни одна позиция не служит и входом, и выходом одного перехода.
func (n *petriNet) pure() (bool, string) {
	for t := range n.Transitions {
		outputs := n.outputPlaces(t)
		for _, place := range n.inputPlaces(t) {
			if containsPlace(outputs, place) {
				return false, fmt.Sprintf("место %s сразу вход и выход перехода %s",
					n.Places[place].ID, n.Transitions[t].ID)
			}
		}
	}
	return true, "нет позиций, которые были бы входом и выходом одного перехода"
}

// conflictFree — из каждого места выходит не больше одного перехода.
func (n *petriNet) conflictFree() (bool, string) {
	for p := range n.Places {
		if out := n.consumers(p); len(out) > 1 {
			return false, fmt.Sprintf("из места %s выходят переходы %s",
				n.Places[p].ID, strings.Join(n.transitionNames(out), ", "))
		}
	}
	return true, "из любого места выходит не больше одного перехода"
}

// freeChoice — у переходов с общим входным местом одинаковые входные места.
func (n *petriNet) freeChoice() (bool, string) {
	for t1 := 0; t1 < len(n.Transitions); t1++ {
		for t2 := t1 + 1; t2 < len(n.Transitions); t2++ {
			if commonInput(n, t1, t2) < 0 {
				continue
			}
			if !samePlaces(n.inputPlaces(t1), n.inputPlaces(t2)) {
				return false, fmt.Sprintf("переходы %s и %s делят входное место, но остальные входы у них разные",
					n.Transitions[t1].ID, n.Transitions[t2].ID)
			}
		}
	}
	return true, "у конфликтующих переходов совпадают наборы входных мест"
}

// sSystem — у каждого перехода одно входное и одно выходное место.
func (n *petriNet) sSystem() (bool, string) {
	for t := range n.Transitions {
		if len(n.in[t]) != 1 || len(n.out[t]) != 1 {
			return false, fmt.Sprintf("у перехода %s входных мест %d, выходных %d",
				n.Transitions[t].ID, len(n.in[t]), len(n.out[t]))
		}
	}
	return true, "у каждого перехода одно входное и одно выходное место"
}

// tSystem — у каждого места один входной и один выходной переход.
func (n *petriNet) tSystem() (bool, string) {
	for p := range n.Places {
		in, out := n.producers(p), n.consumers(p)
		if len(in) != 1 || len(out) != 1 {
			return false, fmt.Sprintf("у места %s входных переходов %d, выходных %d",
				n.Places[p].ID, len(in), len(out))
		}
	}
	return true, "у каждого места один входной и один выходной переход"
}

// bounded — число фишек в месте ограничено графом маркировок.
func (g *markingGraph) bounded() (bool, string) {
	most, _ := g.maxTokens()
	return true, fmt.Sprintf("максимум фишек в месте — %d", most)
}

// safe — в любом месте не больше одной фишки.
func (g *markingGraph) safe() (bool, string) {
	most, place := g.maxTokens()
	if most > 1 {
		return false, fmt.Sprintf("в месте %s может оказаться %s", g.net.Places[place].ID, tokensText(most))
	}
	return true, "в любом месте не больше одной фишки"
}

// live — из каждой достижимой маркировки каждый переход ещё может сработать.
func (g *markingGraph) live() (bool, string) {
	for from := range g.tokens {
		seen := g.reachableFrom(from)
		for t := range g.net.Transitions {
			if g.enabledIn(seen, t) {
				continue
			}
			return false, fmt.Sprintf("из маркировки %s переход %s уже не сработает",
				markingText(g.net, g.tokens[from]), g.net.Transitions[t].ID)
		}
	}
	return true, "из любой достижимой маркировки каждый переход может сработать"
}

// deadlockFree — среди достижимых маркировок нет тупиковых.
func (g *markingGraph) deadlockFree() (bool, string) {
	for i := range g.tokens {
		if g.terminal(i) {
			return false, fmt.Sprintf("маркировка %s тупиковая", markingText(g.net, g.tokens[i]))
		}
	}
	return true, "тупиковых маркировок нет"
}

// conflictsOf — пары переходов, которые делят входное место.
func conflictsOf(g *markingGraph) []Pair {
	seen := make(map[[2]int]bool)
	var pairs []Pair
	for i := range g.tokens {
		enabled := g.enabled[i]
		for a := 0; a < len(enabled); a++ {
			for b := a + 1; b < len(enabled); b++ {
				t1, t2 := enabled[a], enabled[b]
				place := commonInput(g.net, t1, t2)
				if place < 0 || seen[[2]int{t1, t2}] {
					continue
				}
				seen[[2]int{t1, t2}] = true
				pairs = append(pairs, Pair{
					Transitions: g.net.transitionNames([]int{t1, t2}),
					Marking:     g.tokens[i],
					Place:       g.net.Places[place].ID,
				})
			}
		}
	}
	return pairs
}

// parallelOf — пары переходов с непересекающимися входными местами.
func parallelOf(g *markingGraph) []Pair {
	seen := make(map[[2]int]bool)
	var pairs []Pair
	for i := range g.tokens {
		enabled := g.enabled[i]
		for a := 0; a < len(enabled); a++ {
			for b := a + 1; b < len(enabled); b++ {
				t1, t2 := enabled[a], enabled[b]
				if commonInput(g.net, t1, t2) >= 0 || seen[[2]int{t1, t2}] {
					continue
				}
				seen[[2]int{t1, t2}] = true
				pairs = append(pairs, Pair{
					Transitions: g.net.transitionNames([]int{t1, t2}),
					Marking:     g.tokens[i],
				})
			}
		}
	}
	return pairs
}

// commonInput — общее входное место двух переходов или -1.
func commonInput(n *petriNet, t1, t2 int) int {
	for _, place := range n.inputPlaces(t1) {
		if containsPlace(n.inputPlaces(t2), place) {
			return place
		}
	}
	return -1
}

func samePlaces(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for _, p := range a {
		if !containsPlace(b, p) {
			return false
		}
	}
	return true
}

// markingText — маркировка в виде «p2=1, p5=1».
func markingText(n *petriNet, tokens []int) string {
	var parts []string
	for i, v := range tokens {
		if v > 0 {
			parts = append(parts, fmt.Sprintf("%s=%d", n.Places[i].ID, v))
		}
	}
	if len(parts) == 0 {
		return "все позиции пусты"
	}
	return strings.Join(parts, ", ")
}
