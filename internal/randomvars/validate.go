package randomvars

import (
	"fmt"
	"math"
)

func validateSample(n int) error {
	if n < MinSamples || n > MaxSamples {
		return fmt.Errorf("%w: получено %d", ErrSampleSize, n)
	}
	return nil
}

func finiteStats(stats SampleStats) bool {
	return finite(stats.Mean) && finite(stats.Variance) &&
		finite(stats.StdDev) && finite(stats.Min) && finite(stats.Max)
}

func finiteInterval(interval Interval) bool {
	return finite(interval.Lower) && finite(interval.Upper) &&
		finite(interval.Confidence)
}

func validateAlpha(alpha float64) error {
	if !finite(alpha) || alpha < MinAlpha || alpha >= 0.5 {
		return fmt.Errorf("%w: получено %v", ErrAlpha, alpha)
	}
	return nil
}

func validateDiscrete(values, probabilities []float64) ([]float64, []float64, error) {
	if len(values) != len(probabilities) {
		return nil, nil, fmt.Errorf("%w: значений %d, вероятностей %d",
			ErrProbabilities, len(values), len(probabilities))
	}
	if len(values) < 2 {
		return nil, nil, ErrValues
	}
	if len(values) > MaxCategories {
		return nil, nil, fmt.Errorf("%w: максимум %d", ErrValues, MaxCategories)
	}

	seen := make([]float64, 0, len(values))
	sum := 0.0
	for i := range values {
		value := values[i]
		p := probabilities[i]
		if !finite(value) {
			return nil, nil, fmt.Errorf("%w: y_%d не является конечным числом", ErrValues, i+1)
		}
		for _, other := range seen {
			if math.Abs(value-other) <= 1e-12 {
				return nil, nil, fmt.Errorf("%w: значение %v повторяется", ErrValues, value)
			}
		}
		seen = append(seen, value)

		if !finite(p) || p <= 0 || p > 1 {
			return nil, nil, fmt.Errorf("%w: p_%d = %v", ErrProbabilities, i+1, p)
		}
		sum += p
	}

	if math.Abs(sum-1) > 1e-6 {
		return nil, nil, fmt.Errorf("%w: получено %v", ErrSum, sum)
	}

	// После проверки нормируем: это убирает накопленную ошибку сложения и
	// гарантирует, что последний отрезок действительно доходит до 1.
	normalized := make([]float64, len(probabilities))
	for i, p := range probabilities {
		normalized[i] = p / sum
	}

	return append([]float64(nil), values...), normalized, nil
}
