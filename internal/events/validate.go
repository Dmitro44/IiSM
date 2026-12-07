package events

import "fmt"

func validate(n int, probabilities ...float32) error {
	if n < MinTrials || n > MaxTrials {
		return fmt.Errorf("%w: получено %d", ErrTrials, n)
	}
	if len(probabilities) == 0 {
		return ErrNoEvents
	}
	for _, p := range probabilities {
		if p < 0 || p > 1 {
			return fmt.Errorf("%w: получено %v", ErrProbability, p)
		}
	}
	return nil
}
