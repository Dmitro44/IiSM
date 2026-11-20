package petri

import (
	"math/big"
	"sort"
	"strconv"
	"strings"
)

// invariantsOf считает P- и T-инварианты матрицы инцидентности.
func invariantsOf(n *petriNet) []Invariant {
	c := incidence(n)
	return append(pInvariants(n, c), tInvariants(n, c)...)
}

// incidence — матрица C: строка — позиция, столбец — переход, значение — выходы минус входы.
func incidence(n *petriNet) [][]int {
	c := make([][]int, len(n.Places))
	for p := range c {
		c[p] = make([]int, len(n.Transitions))
	}
	for t := range n.Transitions {
		for _, arc := range n.in[t] {
			c[arc.place][t] -= arc.weight
		}
		for _, arc := range n.out[t] {
			c[arc.place][t] += arc.weight
		}
	}
	return c
}

// pInvariants — неотрицательные целые y, для которых y^T C = 0.
func pInvariants(n *petriNet, c [][]int) []Invariant {
	initial := n.initial()
	vectors := integerInvariants(nullspace(transpose(c), len(n.Places)))
	sortVectors(vectors)

	out := make([]Invariant, len(vectors))
	for i, coeffs := range vectors {
		out[i] = Invariant{
			Kind: "P",
			Text: sumText(n.placeNames(), coeffs) + " = " + strconv.Itoa(dot(coeffs, initial)),
		}
	}
	return out
}

// tInvariants — неотрицательные целые x, для которых C x = 0.
func tInvariants(n *petriNet, c [][]int) []Invariant {
	vectors := integerInvariants(nullspace(c, len(n.Transitions)))
	sortVectors(vectors)

	names := n.transitionNames(allTransitions(n))
	out := make([]Invariant, len(vectors))
	for i, coeffs := range vectors {
		out[i] = Invariant{Kind: "T", Text: sumText(names, coeffs)}
	}
	return out
}

// nullspace возвращает базис ядра матрицы a (m строк, n столбцов).
func nullspace(a [][]int, n int) [][]*big.Rat {
	m := len(a)
	r := make([][]*big.Rat, m)
	for i := range r {
		r[i] = make([]*big.Rat, n)
		for j := range r[i] {
			r[i][j] = new(big.Rat).SetInt64(int64(a[i][j]))
		}
	}

	var pivots []int
	row := 0
	for col := 0; col < n && row < m; col++ {
		pivot := -1
		for i := row; i < m; i++ {
			if r[i][col].Sign() != 0 {
				pivot = i
				break
			}
		}
		if pivot < 0 {
			continue
		}
		r[row], r[pivot] = r[pivot], r[row]

		scale := new(big.Rat).Inv(r[row][col])
		for j := col; j < n; j++ {
			r[row][j].Mul(r[row][j], scale)
		}
		for i := 0; i < m; i++ {
			if i == row || r[i][col].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Set(r[i][col])
			for j := col; j < n; j++ {
				r[i][j].Sub(r[i][j], new(big.Rat).Mul(factor, r[row][j]))
			}
		}
		pivots = append(pivots, col)
		row++
	}

	basis := make([][]*big.Rat, 0, n-row)
	for free := 0; free < n; free++ {
		if containsInt(pivots, free) {
			continue
		}
		v := make([]*big.Rat, n)
		for j := range v {
			v[j] = new(big.Rat)
		}
		v[free].SetInt64(1)
		for i, col := range pivots {
			v[col].Neg(r[i][free])
		}
		basis = append(basis, v)
	}
	return basis
}

// integerInvariants оставляет от базиса ядра целые неотрицательные векторы.
func integerInvariants(basis [][]*big.Rat) [][]int {
	var out [][]int
	for _, v := range basis {
		coeffs := integers(v)
		if nonNegative(coeffs) {
			out = append(out, coeffs)
		}
	}
	return out
}

// integers приводит рациональный вектор к целому: общий знаменатель, затем НОД.
func integers(v []*big.Rat) []int {
	den := big.NewInt(1)
	for _, r := range v {
		den = lcm(den, r.Denom())
	}

	out := make([]int, len(v))
	div := 0
	for i, r := range v {
		x := new(big.Rat).Mul(r, new(big.Rat).SetInt(den))
		out[i] = int(x.Num().Int64())
		div = gcdInt(div, absInt(out[i]))
	}
	if div > 1 {
		for i := range out {
			out[i] /= div
		}
	}
	return out
}

// sortVectors ставит первыми инварианты, где больше коэффициентов у первых мест.
func sortVectors(vectors [][]int) {
	sort.Slice(vectors, func(i, j int) bool {
		for k := range vectors[i] {
			if vectors[i][k] != vectors[j][k] {
				return vectors[i][k] > vectors[j][k]
			}
		}
		return false
	})
}

// sumText — «p1 + p4 + 5·p5».
func sumText(names []string, coeffs []int) string {
	var parts []string
	for i, c := range coeffs {
		switch {
		case c == 0:
		case c == 1:
			parts = append(parts, names[i])
		default:
			parts = append(parts, strconv.Itoa(c)+"·"+names[i])
		}
	}
	return strings.Join(parts, " + ")
}

func transpose(a [][]int) [][]int {
	if len(a) == 0 {
		return nil
	}
	out := make([][]int, len(a[0]))
	for j := range out {
		out[j] = make([]int, len(a))
		for i := range a {
			out[j][i] = a[i][j]
		}
	}
	return out
}

func nonNegative(v []int) bool {
	for _, x := range v {
		if x < 0 {
			return false
		}
	}
	return true
}

func dot(a, b []int) int {
	sum := 0
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func lcm(a, b *big.Int) *big.Int {
	divisor := new(big.Int).GCD(nil, nil, a, b)
	return new(big.Int).Div(new(big.Int).Mul(a, b), divisor)
}

func gcdInt(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
