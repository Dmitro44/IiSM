package petri

import "fmt"

// markingGraph — достижимые маркировки в порядке обхода в ширину.
type markingGraph struct {
	net     *petriNet
	tokens  [][]int
	depth   []int
	parent  []int
	entered []int
	enabled [][]int
	firings []firing
	adj     [][]int
	index   map[string]int
}

// firing — срабатывание перехода: дуга графа маркировок.
type firing struct {
	from, to, transition int
}

// buildGraph обходит все маркировки, достижимые от начальной.
func buildGraph(n *petriNet) (*markingGraph, error) {
	start := n.initial()
	g := &markingGraph{
		net:     n,
		tokens:  [][]int{start},
		depth:   []int{0},
		parent:  []int{0},
		entered: []int{0},
		adj:     [][]int{nil},
		index:   map[string]int{markingKey(start): 0},
	}

	for head := 0; head < len(g.tokens); head++ {
		m := g.tokens[head]
		for t := range n.Transitions {
			if !n.enabled(m, t) {
				continue
			}
			next := n.fire(m, t)
			for p, v := range next {
				if v > maxTokens {
					return nil, fmt.Errorf("%w: в месте %s больше %d фишек",
						ErrUnbounded, n.Places[p].ID, maxTokens)
				}
			}
			key := markingKey(next)
			to, known := g.index[key]
			if !known {
				to = len(g.tokens)
				g.index[key] = to
				g.tokens = append(g.tokens, next)
				g.depth = append(g.depth, g.depth[head]+1)
				g.parent = append(g.parent, head)
				g.entered = append(g.entered, t)
				g.adj = append(g.adj, nil)
			}
			g.firings = append(g.firings, firing{from: head, to: to, transition: t})
			g.adj[head] = append(g.adj[head], len(g.firings)-1)
		}
	}

	g.enabled = make([][]int, len(g.tokens))
	for i, m := range g.tokens {
		for t := range n.Transitions {
			if n.enabled(m, t) {
				g.enabled[i] = append(g.enabled[i], t)
			}
		}
	}
	return g, nil
}

// markingKey — ключ маркировки для поиска повторов.
func markingKey(tokens []int) string {
	b := make([]byte, len(tokens))
	for i, v := range tokens {
		b[i] = byte(v)
	}
	return string(b)
}

// terminal сообщает, что в маркировке нет разрешённых переходов.
func (g *markingGraph) terminal(i int) bool {
	return len(g.enabled[i]) == 0
}

// Размер холста графа маркировок: он свой, не совпадает с холстом сети.
const (
	markingCanvasWidth  = 680
	markingCanvasHeight = 360
	markingMarginX      = 60
	markingMarginY      = 50
)

// layout раскладывает маркировки по уровням обхода в ширину.
func (g *markingGraph) layout() (xs, ys []float64) {
	width, height := float64(markingCanvasWidth), float64(markingCanvasHeight)
	marginX, marginY := float64(markingMarginX), float64(markingMarginY)

	deepest := 0
	for _, d := range g.depth {
		if d > deepest {
			deepest = d
		}
	}
	levelSize := make([]int, deepest+1)
	for _, d := range g.depth {
		levelSize[d]++
	}
	slot := make([]int, deepest+1)

	stepX, firstX := 0.0, width/2
	if deepest > 0 {
		stepX = (width - 2*marginX) / float64(deepest)
		firstX = marginX
	}

	xs = make([]float64, len(g.tokens))
	ys = make([]float64, len(g.tokens))
	for i, d := range g.depth {
		xs[i] = firstX + stepX*float64(d)
		row := (height - 2*marginY) / float64(levelSize[d]+1)
		ys[i] = marginY + row*float64(slot[d]+1)
		slot[d]++
	}
	return xs, ys
}

// step возвращает маркировку после срабатывания перехода.
func (g *markingGraph) step(from, transition int) int {
	for _, f := range g.adj[from] {
		if g.firings[f].transition == transition {
			return g.firings[f].to
		}
	}
	return from
}

// pathTo восстанавливает путь от начальной маркировки к заданной.
func (g *markingGraph) pathTo(goal int) []PathStep {
	chain := make([]int, 0, 8)
	for i := goal; ; i = g.parent[i] {
		chain = append(chain, i)
		if i == 0 {
			break
		}
	}

	path := make([]PathStep, 0, len(chain))
	for i := len(chain) - 1; i >= 0; i-- {
		step := PathStep{Marking: g.tokens[chain[i]]}
		if chain[i] != 0 {
			step.Transition = g.net.Transitions[g.entered[chain[i]]].ID
		}
		path = append(path, step)
	}
	return path
}

// reachableFrom помечает маркировки, достижимые из заданной.
func (g *markingGraph) reachableFrom(from int) []bool {
	seen := make([]bool, len(g.tokens))
	seen[from] = true
	queue := []int{from}
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		for _, f := range g.adj[i] {
			to := g.firings[f].to
			if !seen[to] {
				seen[to] = true
				queue = append(queue, to)
			}
		}
	}
	return seen
}

// enabledIn сообщает, разрешён ли переход в одной из помеченных маркировок.
func (g *markingGraph) enabledIn(seen []bool, t int) bool {
	for i, ok := range seen {
		if ok && containsInt(g.enabled[i], t) {
			return true
		}
	}
	return false
}

// maxTokens — наибольшее число фишек в одном месте и это место.
func (g *markingGraph) maxTokens() (int, int) {
	most, place := 0, 0
	for _, m := range g.tokens {
		for p, v := range m {
			if v > most {
				most, place = v, p
			}
		}
	}
	return most, place
}
