package petri

import (
	"math"
	"testing"
)

const tol = 1e-9

func unitRates() []float64 { return []float64{1, 1, 1, 1} }

func analyze(t *testing.T, id string) Analysis {
	t.Helper()
	a, err := NewPetriService().Analyze(AnalyzeRequest{NetID: id, Rates: unitRates()})
	if err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	return a
}

func TestNets(t *testing.T) {
	list := NewPetriService().Nets()
	if len(list) != 2 {
		t.Fatalf("сетей %d, ожидалось 2", len(list))
	}

	want := []struct {
		id                        string
		places, transitions, arcs int
	}{
		{"fig1a", 5, 4, 10},
		{"fig1b", 6, 4, 12},
	}
	for i, w := range want {
		n := list[i]
		if n.ID != w.id {
			t.Errorf("сеть %d: id %q, ожидалось %q", i, n.ID, w.id)
		}
		if len(n.Places) != w.places || len(n.Transitions) != w.transitions || len(n.Arcs) != w.arcs {
			t.Errorf("%s: мест %d, переходов %d, дуг %d", n.ID,
				len(n.Places), len(n.Transitions), len(n.Arcs))
		}
		for _, p := range n.Places {
			if p.X <= 0 || p.X >= n.Width || p.Y <= 0 || p.Y >= n.Height {
				t.Errorf("%s: позиция %s вне холста (%v, %v)", n.ID, p.ID, p.X, p.Y)
			}
		}
		for _, tr := range n.Transitions {
			if tr.X <= 0 || tr.X >= n.Width || tr.Y <= 0 || tr.Y >= n.Height {
				t.Errorf("%s: переход %s вне холста (%v, %v)", n.ID, tr.ID, tr.X, tr.Y)
			}
		}
	}
}

func TestNetOne(t *testing.T) {
	a := analyze(t, "fig1a")

	if len(a.Markings) != 6 {
		t.Fatalf("маркировок %d, ожидалось 6", len(a.Markings))
	}
	if len(a.Edges) != 8 {
		t.Errorf("дуг %d, ожидалось 8", len(a.Edges))
	}
	checkMarkingLayout(t, a)

	var terminals [][]int
	for _, m := range a.Markings {
		if m.Terminal {
			terminals = append(terminals, m.Tokens)
		}
		for _, v := range m.Tokens {
			if v > 1 {
				t.Errorf("маркировка %v не безопасна", m.Tokens)
				break
			}
		}
	}
	if len(terminals) != 1 || !equalInts(terminals[0], []int{0, 1, 0, 0, 1}) {
		t.Errorf("тупиковые маркировки %v, ожидалась [0 1 0 0 1]", terminals)
	}

	checkProperties(t, a.Class, map[string]bool{
		"Ординарная": true,
		"Чистая":     true,
		"Свободная от конфликтов":        false,
		"Свободная сеть (free-choice)":   true,
		"S-система":                      false,
		"T-система (маркированный граф)": false,
	})
	checkProperties(t, a.Properties, map[string]bool{
		"Ограниченная": true,
		"Безопасная":   true,
		"Живая":        false,
		"Без тупиков":  false,
	})

	checkInvariants(t, a, map[string]string{
		"p1 + p4 + p5 = 1": "P",
		"p2 + p3 = 1":      "P",
		"a + b + c":        "T",
	})

	th := a.Theory
	if !th.Absorbing {
		t.Error("цепь должна быть поглощающей")
	}
	if math.Abs(th.AbsorptionProb-1) > tol {
		t.Errorf("вероятность поглощения %v", th.AbsorptionProb)
	}
	if math.Abs(th.ExpectedSteps-5) > tol {
		t.Errorf("среднее число шагов %v, ожидалось 5", th.ExpectedSteps)
	}
	if !equalStrings(th.Transitions, []string{"a", "b", "c", "d"}) {
		t.Errorf("переходы %v", th.Transitions)
	}
	checkFloats(t, "ExpectedFirings", th.ExpectedFirings, []float64{1, 2, 1, 1}, tol)
	sum := 0.0
	for _, v := range th.ExpectedFirings {
		sum += v
	}
	if math.Abs(sum-th.ExpectedSteps) > tol {
		t.Errorf("сумма средних срабатываний %v не совпала со средним числом шагов %v", sum, th.ExpectedSteps)
	}

	mass := 0.0
	for i, m := range a.Markings {
		if m.Terminal {
			mass += th.MarkingProb[i]
		}
	}
	if math.Abs(mass-1) > tol {
		t.Errorf("в тупике сосредоточено %v вероятности", mass)
	}
}

func TestNetOnePairs(t *testing.T) {
	a := analyze(t, "fig1a")

	if len(a.Conflicts) != 1 {
		t.Fatalf("конфликтов %d, ожидался 1: %v", len(a.Conflicts), a.Conflicts)
	}
	conflict := a.Conflicts[0]
	if !equalStrings(conflict.Transitions, []string{"a", "d"}) || conflict.Place != "p4" {
		t.Errorf("конфликт %v на месте %q, ожидались a и d на p4", conflict.Transitions, conflict.Place)
	}
	if !equalInts(conflict.Marking, []int{0, 0, 1, 1, 0}) {
		t.Errorf("маркировка конфликта %v", conflict.Marking)
	}

	want := [][]string{{"a", "b"}, {"b", "d"}}
	if len(a.Parallel) != len(want) {
		t.Fatalf("параллельных пар %d, ожидалось %d: %v", len(a.Parallel), len(want), a.Parallel)
	}
	for i, pair := range a.Parallel {
		if !equalStrings(pair.Transitions, want[i]) {
			t.Errorf("пара %d: %v, ожидалась %v", i, pair.Transitions, want[i])
		}
		if !equalInts(pair.Marking, []int{0, 0, 1, 1, 0}) {
			t.Errorf("пара %d: маркировка %v", i, pair.Marking)
		}
		if pair.Place != "" {
			t.Errorf("пара %d: место %q, ожидалась пустая строка", i, pair.Place)
		}
	}
}

func TestNetTwo(t *testing.T) {
	a := analyze(t, "fig1b")

	order := [][]int{
		{1, 0, 0, 0, 0, 1},
		{0, 1, 1, 0, 0, 2},
		{0, 0, 1, 1, 0, 2},
		{0, 1, 0, 0, 1, 2},
		{0, 0, 0, 1, 1, 2},
	}
	if len(a.Markings) != len(order) {
		t.Fatalf("маркировок %d, ожидалось %d", len(a.Markings), len(order))
	}
	if len(a.Edges) != 6 {
		t.Errorf("дуг %d, ожидалось 6", len(a.Edges))
	}
	checkMarkingLayout(t, a)
	for i, want := range order {
		if !equalInts(a.Markings[i].Tokens, want) {
			t.Errorf("маркировка %d: %v, ожидалась %v", i, a.Markings[i].Tokens, want)
		}
		if a.Markings[i].Terminal {
			t.Errorf("маркировка %v не должна быть тупиковой", want)
		}
	}

	checkProperties(t, a.Class, map[string]bool{
		"Ординарная": true,
		"Чистая":     true,
		"Свободная от конфликтов":        true,
		"Свободная сеть (free-choice)":   true,
		"S-система":                      false,
		"T-система (маркированный граф)": true,
	})
	checkProperties(t, a.Properties, map[string]bool{
		"Ограниченная": true,
		"Безопасная":   false,
		"Живая":        true,
		"Без тупиков":  true,
	})

	checkInvariants(t, a, map[string]string{
		"p1 + p2 + p4 = 1":  "P",
		"p1 + p3 + p5 = 1":  "P",
		"p1 + p6 = 2":       "P",
		"t1 + t2 + t3 + t4": "T",
	})

	th := a.Theory
	if th.Absorbing {
		t.Error("цепь не должна быть поглощающей")
	}
	seventh := 1.0 / 7
	checkFloats(t, "MarkingProb", th.MarkingProb,
		[]float64{2 * seventh, seventh, seventh, seventh, 2 * seventh}, tol)
	checkFloats(t, "Throughput", th.Throughput,
		[]float64{2 * seventh, 2 * seventh, 2 * seventh, 2 * seventh}, tol)
	checkFloats(t, "PlaceMeans", th.PlaceMeans,
		[]float64{2 * seventh, 2 * seventh, 2 * seventh, 3 * seventh, 3 * seventh, 12 * seventh}, tol)

	if len(a.Conflicts) != 0 {
		t.Errorf("конфликтов быть не должно: %v", a.Conflicts)
	}
	if len(a.Parallel) != 1 || !equalStrings(a.Parallel[0].Transitions, []string{"t2", "t3"}) {
		t.Errorf("параллельные пары %v, ожидалась (t2, t3)", a.Parallel)
	}
}

func TestReachability(t *testing.T) {
	svc := NewPetriService()

	target := []int{0, 1, 0, 0, 1}
	result, err := svc.Reachability(ReachabilityRequest{NetID: "fig1a", Target: target})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Reachable {
		t.Fatalf("маркировка %v недостижима: %s", target, result.Message)
	}

	n, err := lookup("fig1a")
	if err != nil {
		t.Fatal(err)
	}
	marking := n.initial()
	if !equalInts(result.Path[0].Marking, marking) {
		t.Fatalf("путь начинается с %v, а не с начальной маркировки", result.Path[0].Marking)
	}
	for i := 1; i < len(result.Path); i++ {
		transition := -1
		for j, tr := range n.Transitions {
			if tr.ID == result.Path[i].Transition {
				transition = j
			}
		}
		if transition < 0 || !n.enabled(marking, transition) {
			t.Fatalf("шаг %d: переход %q не разрешён в маркировке %v",
				i, result.Path[i].Transition, marking)
		}
		marking = n.fire(marking, transition)
		if !equalInts(marking, result.Path[i].Marking) {
			t.Fatalf("шаг %d: получено %v, в пути %v", i, marking, result.Path[i].Marking)
		}
	}
	if !equalInts(marking, target) {
		t.Errorf("путь заканчивается в %v, а не в %v", marking, target)
	}

	unreachable, err := svc.Reachability(ReachabilityRequest{NetID: "fig1a", Target: []int{1, 0, 0, 0, 1}})
	if err != nil {
		t.Fatal(err)
	}
	if unreachable.Reachable {
		t.Error("маркировка с фишками в p1 и p5 сразу недостижима")
	}

	for _, m := range analyze(t, "fig1b").Markings {
		got, err := svc.Reachability(ReachabilityRequest{NetID: "fig1b", Target: m.Tokens})
		if err != nil {
			t.Fatal(err)
		}
		if !got.Reachable {
			t.Errorf("маркировка %v недостижима", m.Tokens)
		}
	}
	deep, err := svc.Reachability(ReachabilityRequest{NetID: "fig1b", Target: []int{0, 0, 0, 0, 0, 3}})
	if err != nil {
		t.Fatal(err)
	}
	if deep.Reachable {
		t.Error("три фишки в p6 недостижимы")
	}
}

func TestSimulationMatchesTheory(t *testing.T) {
	svc := NewPetriService()
	a := analyze(t, "fig1b")
	sim, err := svc.Simulate(SimulateRequest{NetID: "fig1b", Rates: unitRates(), Firings: 200000, Seed: 7})
	if err != nil {
		t.Fatal(err)
	}
	if sim.Terminal {
		t.Error("сеть без тупиков не должна остановиться")
	}
	if sim.Steps != 200000 {
		t.Errorf("срабатываний %v, ожидалось 200000", sim.Steps)
	}

	for i := range a.Markings {
		share := sim.MarkingTime[i] / sim.ModelTime
		if math.Abs(share-a.Theory.MarkingProb[i]) > 0.01 {
			t.Errorf("маркировка %v: доля времени %v, теория %v",
				a.Markings[i].Tokens, share, a.Theory.MarkingProb[i])
		}
	}
	for i := range sim.Firings {
		flow := sim.Firings[i] / sim.ModelTime
		if math.Abs(flow-a.Theory.Throughput[i]) > 0.01 {
			t.Errorf("переход %s: интенсивность %v, теория %v",
				sim.Transitions[i], flow, a.Theory.Throughput[i])
		}
	}
	for p := range sim.PlaceMeans {
		if math.Abs(sim.PlaceMeans[p]-a.Theory.PlaceMeans[p]) > 0.01 {
			t.Errorf("место %s: среднее %v, теория %v",
				a.Net.Places[p].ID, sim.PlaceMeans[p], a.Theory.PlaceMeans[p])
		}
	}
}

func TestSimulationEndsInDeadlock(t *testing.T) {
	svc := NewPetriService()
	theory := analyze(t, "fig1a").Theory

	one, err := svc.Simulate(SimulateRequest{NetID: "fig1a", Rates: unitRates(), Firings: 1000, Seed: 11})
	if err != nil {
		t.Fatal(err)
	}
	if !one.Terminal {
		t.Error("прогон должен закончиться тупиком")
	}
	if one.Steps > 100 {
		t.Errorf("срабатываний %v: слишком много для этой сети", one.Steps)
	}

	sim, err := svc.Simulate(SimulateRequest{NetID: "fig1a", Rates: unitRates(), Firings: 1000, Runs: 2000, Seed: 11})
	if err != nil {
		t.Fatal(err)
	}
	if sim.Runs != 2000 {
		t.Errorf("прогонов %d, ожидалось 2000", sim.Runs)
	}
	if !sim.Terminal {
		t.Error("усреднённый прогон должен заканчиваться тупиком")
	}
	total := 0.0
	for _, f := range sim.Firings {
		total += f
	}
	if math.Abs(total-sim.Steps) > 1e-9 {
		t.Errorf("переходы насчитали %v срабатываний, шагов %v", total, sim.Steps)
	}
	if math.Abs(sim.Steps-theory.ExpectedSteps) > 0.15 {
		t.Errorf("среднее число шагов %v, теория %v", sim.Steps, theory.ExpectedSteps)
	}
	for i, f := range sim.Firings {
		if math.Abs(f-theory.ExpectedFirings[i]) > 0.15 {
			t.Errorf("переход %s: среднее %v, теория %v",
				theory.Transitions[i], f, theory.ExpectedFirings[i])
		}
	}
}

func TestMarkingTimeIndices(t *testing.T) {
	svc := NewPetriService()
	a := analyze(t, "fig1b")
	sim, err := svc.Simulate(SimulateRequest{NetID: "fig1b", Rates: unitRates(), Firings: 50000, Seed: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(sim.MarkingTime) != len(a.Markings) {
		t.Fatalf("времён %d, маркировок %d", len(sim.MarkingTime), len(a.Markings))
	}

	means := make([]float64, len(a.Net.Places))
	for i, m := range a.Markings {
		for p, v := range m.Tokens {
			means[p] += sim.MarkingTime[i] * float64(v)
		}
	}
	for p := range means {
		means[p] /= sim.ModelTime
		if math.Abs(means[p]-sim.PlaceMeans[p]) > 1e-9 {
			t.Errorf("место %s: из времён %v, из имитации %v",
				a.Net.Places[p].ID, means[p], sim.PlaceMeans[p])
		}
		if math.Abs(means[p]-a.Theory.PlaceMeans[p]) > 0.01 {
			t.Errorf("место %s: порядок времён не совпал с маркировками разбора: %v и %v",
				a.Net.Places[p].ID, means[p], a.Theory.PlaceMeans[p])
		}
	}
}

func TestValidation(t *testing.T) {
	svc := NewPetriService()
	cases := []struct {
		name string
		call func() error
	}{
		{"неизвестная сеть", func() error {
			_, err := svc.Analyze(AnalyzeRequest{NetID: "нет", Rates: unitRates()})
			return err
		}},
		{"мало интенсивностей", func() error {
			_, err := svc.Analyze(AnalyzeRequest{NetID: "fig1a", Rates: []float64{1}})
			return err
		}},
		{"нулевая интенсивность", func() error {
			_, err := svc.Analyze(AnalyzeRequest{NetID: "fig1b", Rates: []float64{1, 0, 1, 1}})
			return err
		}},
		{"короткая цель", func() error {
			_, err := svc.Reachability(ReachabilityRequest{NetID: "fig1a", Target: []int{0, 1}})
			return err
		}},
		{"ноль срабатываний", func() error {
			_, err := svc.Simulate(SimulateRequest{NetID: "fig1b", Rates: unitRates(), Firings: 0})
			return err
		}},
	}
	for _, c := range cases {
		if err := c.call(); err == nil {
			t.Errorf("%s: ожидалась ошибка", c.name)
		}
	}
}

func TestNetLayout(t *testing.T) {
	for _, n := range nets() {
		centres := make(map[string][2]float64)
		for _, p := range n.Places {
			centres[p.ID] = [2]float64{p.X, p.Y}
			if p.X-18 < 0 || p.X+18 > n.Width || p.Y-18 < 0 || p.Y+18 > n.Height {
				t.Errorf("%s: позиция %s не помещается на холст", n.ID, p.ID)
			}
		}
		for _, tr := range n.Transitions {
			centres[tr.ID] = [2]float64{tr.X, tr.Y}
		}
		for _, arc := range n.Arcs {
			route := [][2]float64{centres[arc.From]}
			for _, p := range arc.Points {
				if p.X < 0 || p.X > n.Width || p.Y < 0 || p.Y > n.Height {
					t.Errorf("%s: излом дуги %s→%s вне холста", n.ID, arc.From, arc.To)
				}
				route = append(route, [2]float64{p.X, p.Y})
			}
			route = append(route, centres[arc.To])
			for i := 0; i+1 < len(route); i++ {
				for id, point := range centres {
					if id == arc.From || id == arc.To {
						continue
					}
					if onSegment(point, route[i], route[i+1]) {
						t.Errorf("%s: дуга %s→%s проходит через %s", n.ID, arc.From, arc.To, id)
					}
				}
			}
		}
	}
}

func onSegment(point, from, to [2]float64) bool {
	cross := (to[0]-from[0])*(point[1]-from[1]) - (to[1]-from[1])*(point[0]-from[0])
	if math.Abs(cross) > 1e-6 {
		return false
	}
	return point[0] >= math.Min(from[0], to[0]) && point[0] <= math.Max(from[0], to[0]) &&
		point[1] >= math.Min(from[1], to[1]) && point[1] <= math.Max(from[1], to[1])
}

func checkMarkingLayout(t *testing.T, a Analysis) {
	t.Helper()
	if a.GraphWidth != markingCanvasWidth || a.GraphHeight != markingCanvasHeight {
		t.Errorf("холст графа %v×%v", a.GraphWidth, a.GraphHeight)
	}
	const halfBoxWidth, halfBoxHeight = 45.0, 17.0
	for _, m := range a.Markings {
		if m.X-halfBoxWidth < 0 || m.X+halfBoxWidth > a.GraphWidth ||
			m.Y-halfBoxHeight < 0 || m.Y+halfBoxHeight > a.GraphHeight {
			t.Errorf("маркировка %d в точке (%v, %v) не помещается в холст %v×%v",
				m.Index, m.X, m.Y, a.GraphWidth, a.GraphHeight)
		}
	}
}

func checkProperties(t *testing.T, got []Property, want map[string]bool) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("свойств %d, ожидалось %d", len(got), len(want))
	}
	for _, p := range got {
		expect, ok := want[p.Name]
		if !ok {
			t.Errorf("лишнее свойство %q", p.Name)
			continue
		}
		if p.Holds != expect {
			t.Errorf("%s: получено %v (%s), ожидалось %v", p.Name, p.Holds, p.Value, expect)
		}
	}
}

func checkInvariants(t *testing.T, a Analysis, want map[string]string) {
	t.Helper()
	got := make(map[string]string, len(a.Invariants))
	for _, inv := range a.Invariants {
		got[inv.Text] = inv.Kind
	}
	for text, kind := range want {
		if got[text] != kind {
			t.Errorf("инвариант %q не найден, есть %v", text, a.Invariants)
		}
	}
	if len(got) != len(want) {
		t.Errorf("инвариантов %d, ожидалось %d: %v", len(got), len(want), a.Invariants)
	}
}

func checkFloats(t *testing.T, name string, got, want []float64, eps float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s: значений %d, ожидалось %d (%v)", name, len(got), len(want), got)
		return
	}
	for i := range want {
		if math.Abs(got[i]-want[i]) > eps {
			t.Errorf("%s[%d]: получено %v, ожидалось %v", name, i, got[i], want[i])
		}
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
