package bivariate

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// Матрица по умолчанию: строка — значение X, столбец — значение Y.
var defaultDiscreteProbabilities = [][]float64{
	{0.10, 0.20},
	{0.20, 0.10},
	{0.25, 0.15},
}

func resolveDiscreteMatrix(probabilities [][]float64) ([][]float64, error) {
	if len(probabilities) == 0 {
		return copyMatrix(defaultDiscreteProbabilities), nil
	}
	if err := validateDiscreteMatrix(probabilities); err != nil {
		return nil, err
	}
	return copyMatrix(probabilities), nil
}

func validateDiscreteMatrix(probabilities [][]float64) error {
	rows := len(probabilities)
	if rows < MinCategories || rows > MaxCategories {
		return fmt.Errorf("%w: получено %d строк", ErrMatrixSize, rows)
	}
	cols := len(probabilities[0])
	if cols < MinCategories || cols > MaxCategories {
		return fmt.Errorf("%w: получено %d столбцов", ErrMatrixSize, cols)
	}
	for i, row := range probabilities {
		if len(row) != cols {
			return fmt.Errorf("%w: строка %d содержит %d значений", ErrMatrixShape, i, len(row))
		}
	}

	total := 0.0
	for i, row := range probabilities {
		for j, p := range row {
			if !finite(p) || p < 0 {
				return fmt.Errorf("%w: элемент [%d][%d] = %v", ErrMatrixProbability, i, j, p)
			}
			total += p
		}
	}
	if math.Abs(total-1) > 1e-6 {
		return fmt.Errorf("сумма вероятностей матрицы равна %v, ожидалось 1", total)
	}

	for i := range rows {
		rowSum := 0.0
		for _, p := range probabilities[i] {
			rowSum += p
		}
		if rowSum <= 0 {
			return fmt.Errorf("%w: строка %d", ErrMatrixMarginal, i)
		}
	}
	for j := range cols {
		colSum := 0.0
		for i := range rows {
			colSum += probabilities[i][j]
		}
		if colSum <= 0 {
			return fmt.Errorf("%w: столбец %d", ErrMatrixMarginal, j)
		}
	}
	return nil
}

func simulateDiscrete(req DiscreteRequest, rng *rand.Rand) (DiscreteResult, error) {
	if err := validateSample(req.N); err != nil {
		return DiscreteResult{}, err
	}
	if err := validateAlpha(req.Alpha); err != nil {
		return DiscreteResult{}, err
	}
	probabilities, err := resolveDiscreteMatrix(req.Probabilities)
	if err != nil {
		return DiscreteResult{}, err
	}

	rows := len(probabilities)
	cols := len(probabilities[0])
	valuesX := make([]float64, rows)
	for i := range rows {
		valuesX[i] = float64(i + 1)
	}
	valuesY := make([]float64, cols)
	for j := range cols {
		valuesY[j] = float64(j + 1)
	}

	counts := make([][]int, rows)
	for i := range counts {
		counts[i] = make([]int, cols)
	}

	// Разворачиваем матрицу построчно и накапливаем вероятности.
	cumulative := make([]float64, 0, rows*cols)
	total := 0.0
	for i := range rows {
		for j := range cols {
			total += probabilities[i][j]
			cumulative = append(cumulative, total)
		}
	}
	cumulative[len(cumulative)-1] = 1

	xs := make([]float64, req.N)
	ys := make([]float64, req.N)
	for k := range req.N {
		u := rng.Float64()
		index := 0
		for index < len(cumulative)-1 && cumulative[index] <= u {
			index++
		}
		i := index / cols
		j := index % cols
		counts[i][j]++
		xs[k] = valuesX[i]
		ys[k] = valuesY[j]
	}

	theory, marginalsX, marginalsY := discreteTheory(probabilities)
	stats := summarize(xs, ys)
	intervals := confidenceIntervals(stats, req.N, req.Alpha)

	marginalCountsX := make([]int, rows)
	for i := range rows {
		for j := range cols {
			marginalCountsX[i] += counts[i][j]
		}
	}
	marginalCountsY := make([]int, cols)
	for j := range cols {
		for i := range rows {
			marginalCountsY[j] += counts[i][j]
		}
	}

	histogramX := make([]DiscreteCategory, rows)
	expectedX := make([]float64, rows)
	for i := range rows {
		histogramX[i] = DiscreteCategory{
			Value:         valuesX[i],
			Count:         marginalCountsX[i],
			Frequency:     float64(marginalCountsX[i]) / float64(req.N),
			Probability:   marginalsX[i],
			ExpectedCount: marginalsX[i] * float64(req.N),
		}
		expectedX[i] = histogramX[i].ExpectedCount
	}
	histogramY := make([]DiscreteCategory, cols)
	expectedY := make([]float64, cols)
	for j := range cols {
		histogramY[j] = DiscreteCategory{
			Value:         valuesY[j],
			Count:         marginalCountsY[j],
			Frequency:     float64(marginalCountsY[j]) / float64(req.N),
			Probability:   marginalsY[j],
			ExpectedCount: marginalsY[j] * float64(req.N),
		}
		expectedY[j] = histogramY[j].ExpectedCount
	}

	expected := make([][]float64, rows)
	for i := range rows {
		expected[i] = make([]float64, cols)
		for j := range cols {
			expected[i][j] = probabilities[i][j] * float64(req.N)
		}
	}

	conditionalXGivenY := make([]ConditionalRow, cols)
	for j := range cols {
		row := ConditionalRow{
			Fixed:       valuesY[j],
			Values:      append([]float64(nil), valuesX...),
			Theoretical: make([]float64, rows),
			Observed:    make([]float64, rows),
		}
		for i := range rows {
			row.Theoretical[i] = probabilities[i][j] / marginalsY[j]
			if marginalCountsY[j] > 0 {
				row.Observed[i] = float64(counts[i][j]) / float64(marginalCountsY[j])
			}
		}
		conditionalXGivenY[j] = row
	}

	conditionalYGivenX := make([]ConditionalRow, rows)
	for i := range rows {
		row := ConditionalRow{
			Fixed:       valuesX[i],
			Values:      append([]float64(nil), valuesY...),
			Theoretical: make([]float64, cols),
			Observed:    make([]float64, cols),
		}
		for j := range cols {
			row.Theoretical[j] = probabilities[i][j] / marginalsX[i]
			if marginalCountsX[i] > 0 {
				row.Observed[j] = float64(counts[i][j]) / float64(marginalCountsX[i])
			}
		}
		conditionalYGivenX[i] = row
	}

	result := DiscreteResult{
		SampleSize:         req.N,
		Alpha:              req.Alpha,
		ValuesX:            append([]float64(nil), valuesX...),
		ValuesY:            append([]float64(nil), valuesY...),
		Probabilities:      probabilities,
		MarginalsX:         marginalsX,
		MarginalsY:         marginalsY,
		Preview:            previewPoints(xs, ys),
		Stats:              stats,
		Theoretical:        theory,
		Intervals:          intervals,
		HistogramX:         histogramX,
		HistogramY:         histogramY,
		Observed:           counts,
		Expected:           expected,
		ConditionalXGivenY: conditionalXGivenY,
		ConditionalYGivenX: conditionalYGivenX,
		Tests: []Test{
			goodnessTest("Согласие X с теоретическим распределением", marginalCountsX, expectedX, req.Alpha),
			goodnessTest("Согласие Y с теоретическим распределением", marginalCountsY, expectedY, req.Alpha),
			contingencyTest("Независимость X и Y", counts, req.Alpha),
			meanTest("Математическое ожидание X", stats.MeanX, stats.StdDevX, req.N, theory.MeanX, req.Alpha),
			meanTest("Математическое ожидание Y", stats.MeanY, stats.StdDevY, req.N, theory.MeanY, req.Alpha),
			varianceTest("Дисперсия X", stats.VarianceX, req.N, theory.VarianceX, req.Alpha),
			varianceTest("Дисперсия Y", stats.VarianceY, req.N, theory.VarianceY, req.Alpha),
			correlationTest("Корреляция", stats.Correlation, req.N, theory.Correlation, req.Alpha),
		},
	}

	if !finiteDiscrete(result) {
		return DiscreteResult{}, ErrNumeric
	}
	return result, nil
}

func discreteTheory(probabilities [][]float64) (TheoreticalStats, []float64, []float64) {
	rows := len(probabilities)
	cols := len(probabilities[0])

	marginalsX := make([]float64, rows)
	marginalsY := make([]float64, cols)
	for i := range rows {
		for j := range cols {
			marginalsX[i] += probabilities[i][j]
			marginalsY[j] += probabilities[i][j]
		}
	}

	var theory TheoreticalStats
	for i := range rows {
		theory.MeanX += float64(i+1) * marginalsX[i]
	}
	for j := range cols {
		theory.MeanY += float64(j+1) * marginalsY[j]
	}
	for i := range rows {
		for j := range cols {
			dx := float64(i+1) - theory.MeanX
			dy := float64(j+1) - theory.MeanY
			p := probabilities[i][j]
			theory.VarianceX += p * dx * dx
			theory.VarianceY += p * dy * dy
			theory.Covariance += p * dx * dy
		}
	}
	if theory.VarianceX > 0 && theory.VarianceY > 0 {
		theory.Correlation = theory.Covariance / math.Sqrt(theory.VarianceX*theory.VarianceY)
	}
	return theory, marginalsX, marginalsY
}

func copyMatrix(matrix [][]float64) [][]float64 {
	copied := make([][]float64, len(matrix))
	for i, row := range matrix {
		copied[i] = append([]float64(nil), row...)
	}
	return copied
}
