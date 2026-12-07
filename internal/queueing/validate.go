package queueing

import (
	"fmt"
	"math"
)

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
