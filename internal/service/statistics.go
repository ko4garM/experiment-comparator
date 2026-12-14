package service

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/ko4garM/experiment-comparator/internal/model"
)

const (
	MinValuesCount = 1
	MaxValuesCount = 10000
	MaxNameLength  = 100
)

func CalculateStatistics(values []float64) (model.Statistics, error) {
	n := len(values)

	if n < MinValuesCount || n > MaxValuesCount {
		return model.Statistics{}, ErrInvalidValues
	}

	min := values[0]
	max := values[0]
	scale := 0.0

	for _, value := range values {
		if !isFinite(value) {
			return model.Statistics{}, ErrNonFiniteValue
		}

		if value < min {
			min = value
		}

		if value > max {
			max = value
		}

		scale = math.Max(scale, math.Abs(value))
	}

	// Calculate mean using normalized values.
	mean := 0.0

	if scale != 0 {
		for _, value := range values {
			mean += value / scale
		}

		mean = (mean / float64(n)) * scale
	}

	// Copy the input slice before sorting.
	sorted := append([]float64(nil), values...)

	sort.Float64s(sorted)

	median := calculateMedian(sorted)

	// Calculate population variance.
	variance := 0.0
	sqrtN := math.Sqrt(float64(n))

	for _, value := range values {
		diff := (value - mean) / sqrtN
		variance += diff * diff
	}

	result := model.Statistics{
		Count:    n,
		Mean:     mean,
		Median:   median,
		Min:      min,
		Max:      max,
		Range:    max - min,
		Variance: variance,
		StdDev:   math.Sqrt(variance),
	}

	if !allFinite(
		result.Mean,
		result.Median,
		result.Min,
		result.Max,
		result.Range,
		result.Variance,
		result.StdDev,
	) {
		return model.Statistics{}, ErrNumericOverflow
	}

	return result, nil
}

func AnalyzeExperiment(
	experiment model.Experiment,
) (model.StatisticsResponse, error) {
	name := strings.TrimSpace(experiment.Name)

	if name == "" || utf8.RuneCountInString(name) > MaxNameLength {
		return model.StatisticsResponse{}, ErrInvalidName
	}

	statistics, err := CalculateStatistics(experiment.Values)
	if err != nil {
		return model.StatisticsResponse{}, err
	}

	return model.StatisticsResponse{
		Name:       name,
		Statistics: statistics,
	}, nil
}

func calculateMedian(sorted []float64) float64 {
	n := len(sorted)
	middle := n / 2

	if n%2 != 0 {
		return sorted[middle]
	}

	a := sorted[middle-1]
	b := sorted[middle]

	if math.Signbit(a) == math.Signbit(b) {
		return a + (b-a)/2
	}

	return (a + b) / 2
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func allFinite(values ...float64) bool {
	for _, value := range values {
		if !isFinite(value) {
			return false
		}
	}

	return true
}
