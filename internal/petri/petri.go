package petri

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
)

// AnalyzeRequest — какую сеть и с какими интенсивностями переходов считать.
type AnalyzeRequest struct {
	NetID string    `json:"netId"`
	Rates []float64 `json:"rates"`
}

// Marking — вершина графа маркировок с координатами для рисования.
type Marking struct {
	Index    int      `json:"index"`
	Tokens   []int    `json:"tokens"`
	X        float64  `json:"x"`
	Y        float64  `json:"y"`
	Enabled  []string `json:"enabled"`
	Terminal bool     `json:"terminal"`
}

// MarkingEdge — дуга графа маркировок: срабатывание перехода.
type MarkingEdge struct {
	From       int    `json:"from"`
	To         int    `json:"to"`
	Transition string `json:"transition"`
}

// Property — проверенное свойство сети с пояснением.
type Property struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Holds bool   `json:"holds"`
}

// Pair — пара переходов и маркировка, на которой она видна.
type Pair struct {
	Transitions []string `json:"transitions"`
	Marking     []int    `json:"marking"`
	Place       string   `json:"place"`
}

// Invariant — линейный инвариант сети в виде строки.
type Invariant struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// Theory — характеристики цепи Маркова, построенной по графу маркировок.
type Theory struct {
	Absorbing       bool      `json:"absorbing"`
	Transitions     []string  `json:"transitions"`
	MarkingProb     []float64 `json:"markingProb"`
	Throughput      []float64 `json:"throughput"`
	PlaceMeans      []float64 `json:"placeMeans"`
	AbsorptionProb  float64   `json:"absorptionProb"`
	ExpectedFirings []float64 `json:"expectedFirings"`
	ExpectedSteps   float64   `json:"expectedSteps"`
}

// Analysis — полный разбор сети.
type Analysis struct {
	Net         Net           `json:"net"`
	Rates       []float64     `json:"rates"`
	Markings    []Marking     `json:"markings"`
	GraphWidth  float64       `json:"graphWidth"`
	GraphHeight float64       `json:"graphHeight"`
	Edges       []MarkingEdge `json:"edges"`
	Class       []Property    `json:"class"`
	Properties  []Property    `json:"properties"`
	Conflicts   []Pair        `json:"conflicts"`
	Parallel    []Pair        `json:"parallel"`
	Invariants  []Invariant   `json:"invariants"`
	Theory      Theory        `json:"theory"`
	Summary     string        `json:"summary"`
}

// ReachabilityRequest — проверка достижимости маркировки.
type ReachabilityRequest struct {
	NetID  string `json:"netId"`
	Target []int  `json:"target"`
}

// PathStep — шаг пути: маркировка и переход, которым в неё попали.
type PathStep struct {
	Marking    []int  `json:"marking"`
	Transition string `json:"transition"`
}

// ReachabilityResult — ответ о достижимости с примером пути.
type ReachabilityResult struct {
	Reachable bool       `json:"reachable"`
	Path      []PathStep `json:"path"`
	Message   string     `json:"message"`
}

// SimulateRequest — параметры дискретно-событийной имитации. При Runs > 1
// имитация повторяется и результат усредняется: у поглощающей сети один
// прогон обрывается на первых шагах и ничего не показывает.
type SimulateRequest struct {
	NetID   string    `json:"netId"`
	Rates   []float64 `json:"rates"`
	Firings int       `json:"firings"`
	Runs    int       `json:"runs"`
	Seed    uint64    `json:"seed"`
}

// SimulationResult — итоги имитации, усреднённые по всем прогонам.
type SimulationResult struct {
	Transitions []string  `json:"transitions"`
	Firings     []float64 `json:"firings"`
	MarkingTime []float64 `json:"markingTime"`
	PlaceMeans  []float64 `json:"placeMeans"`
	Steps       float64   `json:"steps"`
	ModelTime   float64   `json:"modelTime"`
	Runs        int       `json:"runs"`
	Terminal    bool      `json:"terminal"`
}

// PetriService — сервис для фронтенда.
type PetriService struct{}

func NewPetriService() *PetriService {
	return &PetriService{}
}

var (
	ErrNet       = errors.New("неизвестная сеть")
	ErrRates     = errors.New("число интенсивностей должно совпадать с числом переходов")
	ErrRate      = errors.New("интенсивность перехода должна быть положительной")
	ErrTarget    = errors.New("длина целевой маркировки должна совпадать с числом мест")
	ErrFirings   = errors.New("число срабатываний должно быть не меньше 1")
	ErrRuns      = errors.New("число прогонов вне допустимого диапазона")
	ErrUnbounded = errors.New("сеть неограниченная")
	ErrSingular  = errors.New("система уравнений для вероятностей маркировок вырождена")
	ErrNumeric   = errors.New("результат содержит нечисловые значения")
)

// Nets — описание обеих сетей варианта.
func (s *PetriService) Nets() []Net {
	return nets()
}

// Analyze строит граф маркировок, свойства сети и характеристики цепи Маркова.
func (s *PetriService) Analyze(req AnalyzeRequest) (Analysis, error) {
	n, err := lookup(req.NetID)
	if err != nil {
		return Analysis{}, err
	}
	if err := checkRates(n, req.Rates); err != nil {
		return Analysis{}, err
	}
	g, err := buildGraph(n)
	if err != nil {
		return Analysis{}, err
	}
	theory, err := theoryOf(g, req.Rates)
	if err != nil {
		return Analysis{}, err
	}

	xs, ys := g.layout()
	markings := make([]Marking, len(g.tokens))
	for i := range markings {
		markings[i] = Marking{
			Index:    i,
			Tokens:   g.tokens[i],
			X:        xs[i],
			Y:        ys[i],
			Enabled:  n.transitionNames(g.enabled[i]),
			Terminal: g.terminal(i),
		}
	}
	edges := make([]MarkingEdge, len(g.firings))
	for i, f := range g.firings {
		edges[i] = MarkingEdge{From: f.from, To: f.to, Transition: n.Transitions[f.transition].ID}
	}

	result := Analysis{
		Net:         n.Net,
		Rates:       req.Rates,
		Markings:    markings,
		GraphWidth:  markingCanvasWidth,
		GraphHeight: markingCanvasHeight,
		Edges:       edges,
		Class:       classOf(n),
		Properties:  dynamicsOf(g),
		Conflicts:   conflictsOf(g),
		Parallel:    parallelOf(g),
		Invariants:  invariantsOf(n),
		Theory:      theory,
		Summary:     summaryOf(g, theory),
	}

	values := append([]float64{}, theory.MarkingProb...)
	values = append(values, theory.Throughput...)
	values = append(values, theory.PlaceMeans...)
	values = append(values, theory.ExpectedFirings...)
	values = append(values, theory.AbsorptionProb, theory.ExpectedSteps)
	for _, m := range markings {
		values = append(values, m.X, m.Y)
	}
	if err := numericCheck(values...); err != nil {
		return Analysis{}, err
	}
	return result, nil
}

// Reachability ищет путь к целевой маркировке в графе маркировок.
func (s *PetriService) Reachability(req ReachabilityRequest) (ReachabilityResult, error) {
	n, err := lookup(req.NetID)
	if err != nil {
		return ReachabilityResult{}, err
	}
	if len(req.Target) != len(n.Places) {
		return ReachabilityResult{}, fmt.Errorf("%w: получено %d, мест %d",
			ErrTarget, len(req.Target), len(n.Places))
	}
	g, err := buildGraph(n)
	if err != nil {
		return ReachabilityResult{}, err
	}

	goal, ok := g.index[markingKey(req.Target)]
	if !ok {
		return ReachabilityResult{
			Message: fmt.Sprintf("маркировка %s недостижима: обход графа закончен", markingText(n, req.Target)),
		}, nil
	}
	if goal == 0 {
		return ReachabilityResult{
			Path:      g.pathTo(goal),
			Reachable: true,
			Message:   "целевая маркировка совпадает с начальной",
		}, nil
	}
	path := g.pathTo(goal)
	return ReachabilityResult{
		Path:      path,
		Reachable: true,
		Message: fmt.Sprintf("маркировка достижима за %d %s",
			len(path)-1, plural(len(path)-1, "срабатывание", "срабатывания", "срабатываний")),
	}, nil
}

// Simulate прогоняет дискретно-событийную имитацию сети.
func (s *PetriService) Simulate(req SimulateRequest) (SimulationResult, error) {
	n, err := lookup(req.NetID)
	if err != nil {
		return SimulationResult{}, err
	}
	if err := checkRates(n, req.Rates); err != nil {
		return SimulationResult{}, err
	}
	if req.Firings < 1 {
		return SimulationResult{}, fmt.Errorf("%w: получено %d", ErrFirings, req.Firings)
	}
	runs := req.Runs
	if runs < 1 {
		runs = 1
	}
	if runs > maxRuns {
		return SimulationResult{}, fmt.Errorf("%w: получено %d, допустимо до %d", ErrRuns, runs, maxRuns)
	}
	g, err := buildGraph(n)
	if err != nil {
		return SimulationResult{}, err
	}

	result := simulate(g, req, runs)
	values := append([]float64{}, result.MarkingTime...)
	values = append(values, result.PlaceMeans...)
	values = append(values, result.ModelTime)
	if err := numericCheck(values...); err != nil {
		return SimulationResult{}, err
	}
	return result, nil
}

// checkRates проверяет, что интенсивности заданы для всех переходов.
func checkRates(n *petriNet, rates []float64) error {
	if len(rates) != len(n.Transitions) {
		return fmt.Errorf("%w: получено %d, переходов %d", ErrRates, len(rates), len(n.Transitions))
	}
	for i, r := range rates {
		if !isFinite(r) || r <= 0 {
			return fmt.Errorf("%w: переход %s получил %v", ErrRate, n.Transitions[i].ID, r)
		}
	}
	return nil
}

// summaryOf — одна строка с главным итогом разбора.
func summaryOf(g *markingGraph, th Theory) string {
	if th.Absorbing {
		return fmt.Sprintf("%d достижимых маркировок, %d дуг; цепь поглощающая, до тупика в среднем %.2f срабатывания.",
			len(g.tokens), len(g.firings), th.ExpectedSteps)
	}
	return fmt.Sprintf("%d достижимых маркировок, %d дуг; цепь эргодическая, вероятности маркировок найдены по уравнениям Колмогорова.",
		len(g.tokens), len(g.firings))
}

func numericCheck(values ...float64) error {
	for _, v := range values {
		if !isFinite(v) {
			return fmt.Errorf("%w: %v", ErrNumeric, v)
		}
	}
	return nil
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// maxRuns — предел повторов имитации.
const maxRuns = 5000

// simulate повторяет прогон runs раз и усредняет результаты.
func simulate(g *markingGraph, req SimulateRequest, runs int) SimulationResult {
	result := SimulationResult{
		Transitions: g.net.transitionNames(allTransitions(g.net)),
		Firings:     make([]float64, len(req.Rates)),
		MarkingTime: make([]float64, len(g.tokens)),
		PlaceMeans:  make([]float64, len(g.net.Places)),
		Runs:        runs,
	}
	for run := 0; run < runs; run++ {
		one := runOnce(g, req, req.Seed+uint64(run))
		for i, f := range one.firings {
			result.Firings[i] += float64(f)
		}
		for i, t := range one.markingTime {
			result.MarkingTime[i] += t
		}
		for i, v := range one.means {
			result.PlaceMeans[i] += v
		}
		result.Steps += float64(one.steps)
		result.ModelTime += one.time
		result.Terminal = result.Terminal || one.terminal
	}
	scale := 1 / float64(runs)
	for i := range result.Firings {
		result.Firings[i] *= scale
	}
	for i := range result.MarkingTime {
		result.MarkingTime[i] *= scale
	}
	for i := range result.PlaceMeans {
		result.PlaceMeans[i] *= scale
	}
	result.Steps *= scale
	result.ModelTime *= scale
	return result
}

type runResult struct {
	firings     []int
	markingTime []float64
	means       []float64
	steps       int
	time        float64
	terminal    bool
}

// runOnce прогоняет сеть до нужного числа срабатываний или до тупика.
func runOnce(g *markingGraph, req SimulateRequest, seed uint64) runResult {
	rng := rand.New(rand.NewPCG(seed, seed))
	out := runResult{
		firings:     make([]int, len(req.Rates)),
		markingTime: make([]float64, len(g.tokens)),
		means:       make([]float64, len(g.net.Places)),
	}

	current := 0
	for out.steps < req.Firings {
		enabled := g.enabled[current]
		if len(enabled) == 0 {
			out.terminal = true
			break
		}
		total := 0.0
		for _, t := range enabled {
			total += req.Rates[t]
		}
		dwell := -math.Log(1-rng.Float64()) / total
		out.markingTime[current] += dwell
		out.time += dwell

		t := pick(rng, enabled, req.Rates, total)
		out.firings[t]++
		out.steps++
		current = g.step(current, t)
	}

	if out.time > 0 {
		for i, m := range g.tokens {
			for p, v := range m {
				out.means[p] += out.markingTime[i] * float64(v)
			}
		}
		for p := range out.means {
			out.means[p] /= out.time
		}
	}
	return out
}

// pick выбирает переход пропорционально интенсивностям.
func pick(rng *rand.Rand, enabled []int, rates []float64, total float64) int {
	u := rng.Float64() * total
	for _, t := range enabled {
		u -= rates[t]
		if u < 0 {
			return t
		}
	}
	return enabled[len(enabled)-1]
}

func allTransitions(n *petriNet) []int {
	list := make([]int, len(n.Transitions))
	for i := range list {
		list[i] = i
	}
	return list
}

// tokensText — «1 фишка», «2 фишки», «5 фишек».
func tokensText(n int) string {
	return fmt.Sprintf("%d %s", n, plural(n, "фишка", "фишки", "фишек"))
}

// plural выбирает форму существительного по числу.
func plural(n int, one, few, many string) string {
	if n%100 < 11 || n%100 > 14 {
		switch n % 10 {
		case 1:
			return one
		case 2, 3, 4:
			return few
		}
	}
	return many
}
