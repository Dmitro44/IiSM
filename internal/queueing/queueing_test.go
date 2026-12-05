package queueing

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"
)

func TestSimulationMatchesAnalytic(t *testing.T) {
	req := QueueingRequest{Lambda1: 1, Lambda2: 2, Mu: 1, Duration: 20000}

	pi, theory, err := stationary(req)
	if err != nil {
		t.Fatal(err)
	}
	sim := simulate(req, rand.New(rand.NewPCG(1, 2)))
	got := sim.metrics(req.Duration)

	for i := range pi {
		p := sim.stateTime[i] / req.Duration
		if diff := math.Abs(p - pi[i]); diff > 0.02 {
			t.Errorf("state (%d,%d): simulated %v, theoretical %v, diff %v",
				states[i].First, states[i].Second, p, pi[i], diff)
		}
	}

	if diff := math.Abs(got.RejectFirst - theory.RejectFirst); diff > 0.02 {
		t.Errorf("rejectFirst: simulated %v, theoretical %v", got.RejectFirst, theory.RejectFirst)
	}
	if diff := math.Abs(got.RejectSecond - theory.RejectSecond); diff > 0.02 {
		t.Errorf("rejectSecond: simulated %v, theoretical %v", got.RejectSecond, theory.RejectSecond)
	}

	rates := []struct {
		name string
		got  float64
		want float64
	}{
		{"servedFirst", got.ServedFirst, theory.ServedFirst},
		{"servedSecond", got.ServedSecond, theory.ServedSecond},
		{"busyChannels", got.BusyChannels, theory.BusyChannels},
	}
	for _, r := range rates {
		if diff := math.Abs(r.got - r.want); diff > 0.05 {
			t.Errorf("%s: simulated %v, theoretical %v, diff %v", r.name, r.got, r.want, diff)
		}
	}
}

func TestAnalyticInvariants(t *testing.T) {
	cases := []QueueingRequest{
		{Lambda1: 1, Lambda2: 2, Mu: 1, Duration: 10},
		{Lambda1: 1, Lambda2: 1, Mu: 1, Duration: 10},
		{Lambda1: 0.5, Lambda2: 1, Mu: 1, Duration: 10},
		{Lambda1: 2, Lambda2: 1, Mu: 1, Duration: 10},
	}

	for _, req := range cases {
		pi, m, err := stationary(req)
		if err != nil {
			t.Fatalf("%+v: %v", req, err)
		}

		sum := 0.0
		for i, p := range pi {
			sum += p
			if p <= 0 {
				t.Errorf("%+v state (%d,%d): probability %v", req, states[i].First, states[i].Second, p)
			}
		}
		if math.Abs(sum-1) > 1e-9 {
			t.Errorf("%+v: sum of probabilities = %v", req, sum)
		}

		busy := 0.0
		for i, p := range pi {
			busy += float64(states[i].First+states[i].Second) * p
		}
		if diff := math.Abs(busy - (m.ServedFirst+m.ServedSecond)/req.Mu); diff > 1e-9 {
			t.Errorf("%+v: K = %v, (A1+A2)/mu = %v", req, busy, (m.ServedFirst+m.ServedSecond)/req.Mu)
		}
		if m.BusyChannels != busy {
			t.Errorf("%+v: BusyChannels = %v, want %v", req, m.BusyChannels, busy)
		}
		if diff := math.Abs(m.ServedFirst - req.Lambda1*(1-m.RejectFirst)); diff > 1e-9 {
			t.Errorf("%+v: A1 = %v, lambda1*(1-Prej1) = %v", req, m.ServedFirst, req.Lambda1*(1-m.RejectFirst))
		}
		wantSecond := req.Lambda2*(1-m.RejectSecond) - req.Lambda1*(pi[state11]+pi[state02])
		if diff := math.Abs(m.ServedSecond - wantSecond); diff > 1e-9 {
			t.Errorf("%+v: A2 = %v, want %v", req, m.ServedSecond, wantSecond)
		}
		if m.ServedFirst > req.Lambda1 {
			t.Errorf("%+v: A1 = %v > lambda1", req, m.ServedFirst)
		}
		if m.ServedSecond > req.Lambda2 {
			t.Errorf("%+v: A2 = %v > lambda2", req, m.ServedSecond)
		}
		if busy >= channelCount {
			t.Errorf("%+v: K = %v, want < 2", req, busy)
		}
	}
}

func TestValidation(t *testing.T) {
	valid := QueueingRequest{Lambda1: 1, Lambda2: 2, Mu: 1, Duration: 10}

	cases := []struct {
		name string
		req  QueueingRequest
		want error
	}{
		{"zero lambda1", with(valid, func(r *QueueingRequest) { r.Lambda1 = 0 }), ErrLambda1},
		{"nan lambda2", with(valid, func(r *QueueingRequest) { r.Lambda2 = math.NaN() }), ErrLambda2},
		{"negative mu", with(valid, func(r *QueueingRequest) { r.Mu = -1 }), ErrMu},
		{"zero duration", with(valid, func(r *QueueingRequest) { r.Duration = 0 }), ErrDuration},
		{"negative duration", with(valid, func(r *QueueingRequest) { r.Duration = -5 }), ErrDuration},
		{"too many events", with(valid, func(r *QueueingRequest) { r.Lambda1 = 1e6; r.Duration = 100 }), ErrEvents},
	}

	svc := NewQueueingService()
	for _, c := range cases {
		if _, err := svc.SimulateQueueing(c.req); !errors.Is(err, c.want) {
			t.Errorf("%s: error = %v, want %v", c.name, err, c.want)
		}
	}
}

func TestTraceAndSeed(t *testing.T) {
	req := QueueingRequest{Lambda1: 1, Lambda2: 2, Mu: 1, Duration: 500, Seed: 42}
	svc := NewQueueingService()

	first, err := svc.SimulateQueueing(req)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.SimulateQueueing(req)
	if err != nil {
		t.Fatal(err)
	}

	if len(first.Trace) == 0 {
		t.Fatal("trace is empty")
	}
	if first.Trace[0].Time != 0 {
		t.Errorf("trace starts at %v, want 0", first.Trace[0].Time)
	}
	if len(first.Trace) > traceLimit {
		t.Errorf("trace has %d points, limit %d", len(first.Trace), traceLimit)
	}
	for i, point := range first.Trace {
		if point.First+point.Second > channelCount {
			t.Errorf("trace point %d has %d requests in %d channels", i, point.First+point.Second, channelCount)
		}
		if i > 0 && point.Time < first.Trace[i-1].Time {
			t.Errorf("trace point %d goes back in time: %v after %v", i, point.Time, first.Trace[i-1].Time)
		}
		if i > 0 && point.First == first.Trace[i-1].First && point.Second == first.Trace[i-1].Second {
			t.Errorf("trace point %d repeats state (%d,%d)", i, point.First, point.Second)
		}
		firstSlots, secondSlots := 0, 0
		for _, slot := range point.Slots {
			switch slot {
			case 0:
			case 1:
				firstSlots++
			case 2:
				secondSlots++
			default:
				t.Errorf("trace point %d: unknown slot %d", i, slot)
			}
		}
		if firstSlots != point.First || secondSlots != point.Second {
			t.Errorf("trace point %d: slots %v disagree with (%d,%d)", i, point.Slots, point.First, point.Second)
		}
	}

	if first.Simulated != second.Simulated {
		t.Errorf("same seed gave different metrics: %+v vs %+v", first.Simulated, second.Simulated)
	}
	if first.ArrivalsFirst != second.ArrivalsFirst || first.Preempted != second.Preempted {
		t.Errorf("same seed gave different counts: %d/%d vs %d/%d", first.ArrivalsFirst, first.Preempted, second.ArrivalsFirst, second.Preempted)
	}
	if len(first.Trace) != len(second.Trace) {
		t.Fatalf("same seed gave traces of %d and %d points", len(first.Trace), len(second.Trace))
	}
	for i := range first.Trace {
		if first.Trace[i] != second.Trace[i] {
			t.Fatalf("trace point %d differs: %+v vs %+v", i, first.Trace[i], second.Trace[i])
		}
	}
}

func with(req QueueingRequest, change func(*QueueingRequest)) QueueingRequest {
	change(&req)
	return req
}
