// Package queueing моделирует двухканальную систему с потерями и приоритетом
// заявок первого типа (лабораторная работа 4, вариант 21).
package queueing

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"

	"gonum.org/v1/gonum/mat"
)

// QueueingRequest — параметры модели.
type QueueingRequest struct {
	Lambda1  float64 `json:"lambda1"`
	Lambda2  float64 `json:"lambda2"`
	Mu       float64 `json:"mu"`
	Duration float64 `json:"duration"`
	Seed     int64   `json:"seed"`
}

// State — состояние (r, j): r заявок первого типа, j второго.
type State struct {
	First  int `json:"first"`
	Second int `json:"second"`
}

// Transition — переход цепи между состояниями.
type Transition struct {
	From int     `json:"from"`
	To   int     `json:"to"`
	Rate float64 `json:"rate"`
	Kind string  `json:"kind"`
}

// TracePoint — состояние системы в момент модельного времени.
type TracePoint struct {
	Time   float64 `json:"time"`
	First  int     `json:"first"`
	Second int     `json:"second"`
	// Slots — чем занят каждый канал: 0 свободен, 1 заявка I, 2 заявка II.
	Slots [channelCount]int `json:"slots"`
}

// StateProbability — стационарная и выборочная вероятность состояния.
type StateProbability struct {
	First       int     `json:"first"`
	Second      int     `json:"second"`
	Theoretical float64 `json:"theoretical"`
	Simulated   float64 `json:"simulated"`
}

// Metrics — показатели системы.
type Metrics struct {
	RejectFirst  float64 `json:"rejectFirst"`
	RejectSecond float64 `json:"rejectSecond"`
	ServedFirst  float64 `json:"servedFirst"`
	ServedSecond float64 `json:"servedSecond"`
	BusyChannels float64 `json:"busyChannels"`
}

// QueueingResult — результат расчёта аналитики и имитации.
type QueueingResult struct {
	States         []StateProbability `json:"states"`
	Transitions    []Transition       `json:"transitions"`
	Theoretical    Metrics            `json:"theoretical"`
	Simulated      Metrics            `json:"simulated"`
	ArrivalsFirst  int                `json:"arrivalsFirst"`
	ArrivalsSecond int                `json:"arrivalsSecond"`
	Preempted      int                `json:"preempted"`
	Duration       float64            `json:"duration"`
	Trace          []TracePoint       `json:"trace"`
}

// QueueingService — сервис для фронтенда.
type QueueingService struct{}

func NewQueueingService() *QueueingService {
	return &QueueingService{}
}

var (
	ErrLambda1  = errors.New("интенсивность lambda1 должна быть положительной")
	ErrLambda2  = errors.New("интенсивность lambda2 должна быть положительной")
	ErrMu       = errors.New("интенсивность обслуживания mu должна быть положительной")
	ErrDuration = errors.New("длительность моделирования должна быть в интервале (0, 1e6]")
	ErrEvents   = errors.New("слишком много событий: (lambda1+lambda2+2*mu)*duration не должно превышать 5e6")
	ErrSingular = errors.New("система уравнений для стационарных вероятностей вырождена")
	ErrNumeric  = errors.New("результат содержит нечисловые значения")
)

const (
	maxDuration = 1e6
	maxEvents   = 5e6
)

// Номера состояний в порядке перебора total = 0, 1, 2 и r = 0..total.
const (
	state00 = iota // (0,0)
	state10        // (1,0)
	state01        // (0,1)
	state20        // (2,0)
	state11        // (1,1)
	state02        // (0,2)
)

const stateCount = 6

var states = [stateCount]State{
	{First: 0, Second: 0},
	{First: 1, Second: 0},
	{First: 0, Second: 1},
	{First: 2, Second: 0},
	{First: 1, Second: 1},
	{First: 0, Second: 2},
}

const (
	kindArrivalFirst  = "arrivalFirst"
	kindArrivalSecond = "arrivalSecond"
	kindService       = "service"
	kindPreempt       = "preempt"
)

// SimulateQueueing считает стационарные вероятности и прогоняет имитацию.
func (s *QueueingService) SimulateQueueing(req QueueingRequest) (QueueingResult, error) {
	if err := validate(req); err != nil {
		return QueueingResult{}, err
	}

	pi, theory, err := stationary(req)
	if err != nil {
		return QueueingResult{}, err
	}

	sim := simulate(req, newRandom(req.Seed))
	result := QueueingResult{
		States:         make([]StateProbability, stateCount),
		Transitions:    transitions(req),
		Theoretical:    theory,
		Simulated:      sim.metrics(req.Duration),
		ArrivalsFirst:  sim.arrivalsFirst,
		ArrivalsSecond: sim.arrivalsSecond,
		Preempted:      sim.preempted,
		Duration:       req.Duration,
		Trace:          sim.trace,
	}
	for i := range result.States {
		result.States[i] = StateProbability{
			First:       states[i].First,
			Second:      states[i].Second,
			Theoretical: pi[i],
			Simulated:   sim.stateTime[i] / req.Duration,
		}
	}

	if err := numericCheck(result); err != nil {
		return QueueingResult{}, err
	}
	return result, nil
}

// newRandom даёт воспроизводимый генератор при ненулевом seed и случайный при нуле.
func newRandom(seed int64) *rand.Rand {
	if seed == 0 {
		return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	return rand.New(rand.NewPCG(uint64(seed), uint64(seed)^0x9e3779b97f4a7c15))
}

func validate(req QueueingRequest) error {
	params := []struct {
		value float64
		err   error
	}{
		{req.Lambda1, ErrLambda1},
		{req.Lambda2, ErrLambda2},
		{req.Mu, ErrMu},
	}
	for _, p := range params {
		if !isFinite(p.value) || p.value <= 0 {
			return fmt.Errorf("%w: получено %v", p.err, p.value)
		}
	}

	if !isFinite(req.Duration) || req.Duration <= 0 || req.Duration > maxDuration {
		return fmt.Errorf("%w: получено %v", ErrDuration, req.Duration)
	}

	if events := (req.Lambda1 + req.Lambda2 + 2*req.Mu) * req.Duration; events > maxEvents {
		return fmt.Errorf("%w: получено %.0f", ErrEvents, events)
	}
	return nil
}

// transitions — полный список переходов модели; он же задаёт генератор.
func transitions(req QueueingRequest) []Transition {
	l1, l2, mu := req.Lambda1, req.Lambda2, req.Mu
	return []Transition{
		{From: state00, To: state10, Rate: l1, Kind: kindArrivalFirst},
		{From: state00, To: state01, Rate: l2, Kind: kindArrivalSecond},
		{From: state10, To: state20, Rate: l1, Kind: kindArrivalFirst},
		{From: state10, To: state11, Rate: l2, Kind: kindArrivalSecond},
		{From: state10, To: state00, Rate: mu, Kind: kindService},
		{From: state01, To: state11, Rate: l1, Kind: kindArrivalFirst},
		{From: state01, To: state02, Rate: l2, Kind: kindArrivalSecond},
		{From: state01, To: state00, Rate: mu, Kind: kindService},
		{From: state20, To: state10, Rate: 2 * mu, Kind: kindService},
		{From: state11, To: state20, Rate: l1, Kind: kindPreempt},
		{From: state11, To: state01, Rate: mu, Kind: kindService},
		{From: state11, To: state10, Rate: mu, Kind: kindService},
		{From: state02, To: state11, Rate: l1, Kind: kindPreempt},
		{From: state02, To: state01, Rate: 2 * mu, Kind: kindService},
	}
}

// generator строит матрицу интенсивностей Q: вне диагонали — ставки переходов,
// на диагонали — минус сумма ставок из состояния.
func generator(req QueueingRequest) [stateCount][stateCount]float64 {
	var q [stateCount][stateCount]float64
	for _, tr := range transitions(req) {
		q[tr.From][tr.To] += tr.Rate
	}
	for i := 0; i < stateCount; i++ {
		sum := 0.0
		for j := 0; j < stateCount; j++ {
			sum += q[i][j]
		}
		q[i][i] = -sum
	}
	return q
}

// stationary решает pi*Q = 0 с нормировкой sum(pi) = 1.
func stationary(req QueueingRequest) ([]float64, Metrics, error) {
	q := generator(req)

	// Уравнения pi*Q = 0 — это Q^T * pi^T = 0; последнее заменяем нормировкой.
	a := mat.NewDense(stateCount, stateCount, nil)
	for row := 0; row < stateCount; row++ {
		for col := 0; col < stateCount; col++ {
			a.Set(row, col, q[col][row])
		}
	}
	for col := 0; col < stateCount; col++ {
		a.Set(stateCount-1, col, 1)
	}
	b := mat.NewVecDense(stateCount, make([]float64, stateCount))
	b.SetVec(stateCount-1, 1)

	var lu mat.LU
	lu.Factorize(a)
	var x mat.Dense
	if err := lu.SolveTo(&x, false, b); err != nil {
		return nil, Metrics{}, fmt.Errorf("%w: %v", ErrSingular, err)
	}

	pi := make([]float64, stateCount)
	for i := range pi {
		pi[i] = x.At(i, 0)
	}
	return pi, analyticMetrics(pi, req.Mu), nil
}

func analyticMetrics(pi []float64, mu float64) Metrics {
	busy := 0.0
	for i, p := range pi {
		busy += float64(states[i].First+states[i].Second) * p
	}
	return Metrics{
		RejectFirst:  pi[state20],
		RejectSecond: pi[state20] + pi[state11] + pi[state02],
		ServedFirst:  mu*(pi[state10]+pi[state11]) + 2*mu*pi[state20],
		ServedSecond: mu*(pi[state01]+pi[state11]) + 2*mu*pi[state02],
		BusyChannels: busy,
	}
}

func numericCheck(result QueueingResult) error {
	values := []float64{
		result.Theoretical.RejectFirst, result.Theoretical.RejectSecond,
		result.Theoretical.ServedFirst, result.Theoretical.ServedSecond,
		result.Theoretical.BusyChannels,
		result.Simulated.RejectFirst, result.Simulated.RejectSecond,
		result.Simulated.ServedFirst, result.Simulated.ServedSecond,
		result.Simulated.BusyChannels,
		result.Duration,
	}
	for _, s := range result.States {
		values = append(values, s.Theoretical, s.Simulated)
	}
	for _, tr := range result.Transitions {
		values = append(values, tr.Rate)
	}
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
