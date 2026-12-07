package petri

import (
	"fmt"
	"math"
)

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
