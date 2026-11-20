package petri

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

// theoryOf строит цепь Маркова по графу маркировок и решает уравнения.
func theoryOf(g *markingGraph, rates []float64) (Theory, error) {
	pi, err := stationary(generator(g, rates))
	if err != nil {
		return Theory{}, err
	}

	th := Theory{
		Transitions: g.net.transitionNames(allTransitions(g.net)),
		MarkingProb: pi,
		Throughput:  make([]float64, len(rates)),
		PlaceMeans:  make([]float64, len(g.net.Places)),
	}
	for i, m := range g.tokens {
		for _, t := range g.enabled[i] {
			th.Throughput[t] += pi[i] * rates[t]
		}
		for p, v := range m {
			th.PlaceMeans[p] += pi[i] * float64(v)
		}
	}

	var terminal []int
	for i := range g.tokens {
		if g.terminal(i) {
			terminal = append(terminal, i)
		}
	}
	if len(terminal) > 0 {
		th.Absorbing = true
		if err := absorption(g, rates, terminal, &th); err != nil {
			return Theory{}, err
		}
	}
	return th, nil
}

// generator — матрица интенсивностей: ставки переходов и минус их сумма на диагонали.
func generator(g *markingGraph, rates []float64) [][]float64 {
	q := make([][]float64, len(g.tokens))
	for i := range q {
		q[i] = make([]float64, len(g.tokens))
	}
	for _, f := range g.firings {
		q[f.from][f.to] += rates[f.transition]
	}
	for i := range q {
		sum := 0.0
		for _, v := range q[i] {
			sum += v
		}
		q[i][i] = -sum
	}
	return q
}

// stationary решает pi*Q = 0 с нормировкой sum(pi) = 1.
func stationary(q [][]float64) ([]float64, error) {
	n := len(q)
	a := mat.NewDense(n, n, nil)
	for row := 0; row < n; row++ {
		for col := 0; col < n; col++ {
			a.Set(row, col, q[col][row])
		}
	}
	for col := 0; col < n; col++ {
		a.Set(n-1, col, 1)
	}
	b := mat.NewVecDense(n, make([]float64, n))
	b.SetVec(n-1, 1)

	var lu mat.LU
	lu.Factorize(a)
	var x mat.Dense
	if err := lu.SolveTo(&x, false, b); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSingular, err)
	}

	pi := make([]float64, n)
	for i := range pi {
		pi[i] = x.At(i, 0)
		if math.Abs(pi[i]) < 1e-12 {
			pi[i] = 0
		}
	}
	return pi, nil
}

// absorption считает вероятности и средние по фундаментальной матрице вложенной цепи.
func absorption(g *markingGraph, rates []float64, terminal []int, th *Theory) error {
	isTerminal := make([]bool, len(g.tokens))
	for _, i := range terminal {
		isTerminal[i] = true
	}
	position := make([]int, len(g.tokens))
	var transient []int
	for i := range g.tokens {
		position[i] = -1
		if !isTerminal[i] {
			position[i] = len(transient)
			transient = append(transient, i)
		}
	}

	th.ExpectedFirings = make([]float64, len(rates))
	start := position[0]
	if start < 0 {
		th.AbsorptionProb = 1
		return nil
	}

	prob := make([][]float64, len(transient))
	escape := make([]float64, len(transient))
	flow := make([]float64, len(transient))
	for j, from := range transient {
		prob[j] = make([]float64, len(transient))
		total := 0.0
		for _, f := range g.adj[from] {
			total += rates[g.firings[f].transition]
		}
		flow[j] = total
		for _, f := range g.adj[from] {
			share := rates[g.firings[f].transition] / total
			if to := position[g.firings[f].to]; to >= 0 {
				prob[j][to] += share
			} else {
				escape[j] += share
			}
		}
	}

	k := len(transient)
	transientPart := mat.NewDense(k, k, nil)
	for i := 0; i < k; i++ {
		for j := 0; j < k; j++ {
			transientPart.Set(i, j, -prob[i][j])
		}
		transientPart.Set(i, i, 1-prob[i][i])
	}
	var lu mat.LU
	lu.Factorize(transientPart)
	var fund mat.Dense
	if err := lu.SolveTo(&fund, false, identity(k)); err != nil {
		return fmt.Errorf("%w: поглощение не гарантировано: %v", ErrSingular, err)
	}

	for j, marking := range transient {
		visits := fund.At(start, j)
		th.ExpectedSteps += visits
		th.AbsorptionProb += visits * escape[j]
		// Число срабатываний перехода — число заходов в маркировку, где он
		// разрешён, умноженное на его долю среди разрешённых переходов.
		for _, f := range g.adj[marking] {
			th.ExpectedFirings[g.firings[f].transition] += visits * rates[g.firings[f].transition] / flow[j]
		}
	}
	return nil
}

func identity(n int) *mat.Dense {
	eye := mat.NewDense(n, n, nil)
	for i := 0; i < n; i++ {
		eye.Set(i, i, 1)
	}
	return eye
}
