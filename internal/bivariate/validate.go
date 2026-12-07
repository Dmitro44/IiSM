package bivariate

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

func validateBins(bins int) error {
	if bins < MinBins || bins > MaxBins {
		return fmt.Errorf("%w: получено %d", ErrBins, bins)
	}
	return nil
}

func validateAlpha(alpha float64) error {
	if !finite(alpha) || alpha < MinAlpha || alpha >= 0.5 {
		return fmt.Errorf("%w: получено %v", ErrAlpha, alpha)
	}
	return nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func finiteStats(stats SampleStats) bool {
	return finite(stats.MeanX) && finite(stats.MeanY) &&
		finite(stats.VarianceX) && finite(stats.VarianceY) &&
		finite(stats.StdDevX) && finite(stats.StdDevY) &&
		finite(stats.Covariance) && finite(stats.Correlation) &&
		finite(stats.MinX) && finite(stats.MaxX) &&
		finite(stats.MinY) && finite(stats.MaxY)
}

func finiteTheory(stats TheoreticalStats) bool {
	return finite(stats.MeanX) && finite(stats.MeanY) &&
		finite(stats.VarianceX) && finite(stats.VarianceY) &&
		finite(stats.Covariance) && finite(stats.Correlation)
}

func finiteInterval(interval Interval) bool {
	return finite(interval.Lower) && finite(interval.Upper) && finite(interval.Confidence)
}

func finiteIntervals(intervals Intervals) bool {
	return finiteInterval(intervals.MeanX) && finiteInterval(intervals.MeanY) &&
		finiteInterval(intervals.VarianceX) && finiteInterval(intervals.VarianceY) &&
		finiteInterval(intervals.Correlation)
}

func finiteTests(tests []Test) bool {
	for _, test := range tests {
		if !finite(test.Statistic) || !finite(test.PValue) || !finite(test.Alpha) {
			return false
		}
	}
	return true
}

func finiteContinuous(result ContinuousResult) bool {
	if !finite(result.Alpha) || !finiteStats(result.Stats) ||
		!finiteTheory(result.Theoretical) || !finiteIntervals(result.Intervals) ||
		!finiteTests(result.Tests) {
		return false
	}
	for _, point := range result.Preview {
		if !finite(point.X) || !finite(point.Y) {
			return false
		}
	}
	for _, bin := range append(append([]HistogramBin(nil), result.HistogramX...), result.HistogramY...) {
		if !finite(bin.Lower) || !finite(bin.Upper) || !finite(bin.Frequency) ||
			!finite(bin.Density) || !finite(bin.TheoreticalDensity) || !finite(bin.ExpectedCount) {
			return false
		}
	}
	for _, curve := range result.Conditional {
		if !finite(curve.FixedX) || !finite(curve.MarginalDensity) {
			return false
		}
		for _, point := range curve.Points {
			if !finite(point.Value) || !finite(point.Density) {
				return false
			}
		}
	}
	for _, cell := range result.Joint {
		if !finite(cell.CenterX) || !finite(cell.CenterY) || !finite(cell.ExpectedCount) {
			return false
		}
	}
	return true
}

func finiteDiscrete(result DiscreteResult) bool {
	if !finite(result.Alpha) || !finiteStats(result.Stats) ||
		!finiteTheory(result.Theoretical) || !finiteIntervals(result.Intervals) ||
		!finiteTests(result.Tests) {
		return false
	}
	for _, values := range [][]float64{result.ValuesX, result.ValuesY, result.MarginalsX, result.MarginalsY} {
		for _, value := range values {
			if !finite(value) {
				return false
			}
		}
	}
	for _, row := range result.Probabilities {
		for _, value := range row {
			if !finite(value) {
				return false
			}
		}
	}
	for _, row := range result.Expected {
		for _, value := range row {
			if !finite(value) {
				return false
			}
		}
	}
	for _, point := range result.Preview {
		if !finite(point.X) || !finite(point.Y) {
			return false
		}
	}
	for _, category := range append(append([]DiscreteCategory(nil), result.HistogramX...), result.HistogramY...) {
		if !finite(category.Value) || !finite(category.Frequency) ||
			!finite(category.Probability) || !finite(category.ExpectedCount) {
			return false
		}
	}
	for _, row := range append(append([]ConditionalRow(nil), result.ConditionalXGivenY...), result.ConditionalYGivenX...) {
		if !finite(row.Fixed) {
			return false
		}
		for _, values := range [][]float64{row.Values, row.Theoretical, row.Observed} {
			for _, value := range values {
				if !finite(value) {
					return false
				}
			}
		}
	}
	return true
}
