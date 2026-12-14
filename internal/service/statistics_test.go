package service

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/ko4garM/experiment-comparator/internal/model"
)

func TestCalculateStatistics(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		want   model.Statistics
	}{
		{
			name:   "regular values",
			values: []float64{10, 20, 30, 40, 50},
			want: model.Statistics{
				Count:    5,
				Mean:     30,
				Median:   30,
				Min:      10,
				Max:      50,
				Range:    40,
				Variance: 200,
				StdDev:   math.Sqrt(200),
			},
		},
		{
			name:   "even number of values",
			values: []float64{1, 2, 3, 4},
			want: model.Statistics{
				Count:    4,
				Mean:     2.5,
				Median:   2.5,
				Min:      1,
				Max:      4,
				Range:    3,
				Variance: 1.25,
				StdDev:   math.Sqrt(1.25),
			},
		},
		{
			name:   "single value",
			values: []float64{42},
			want: model.Statistics{
				Count:  1,
				Mean:   42,
				Median: 42,
				Min:    42,
				Max:    42,
			},
		},
		{
			name:   "equal values",
			values: []float64{5, 5, 5},
			want: model.Statistics{
				Count:  3,
				Mean:   5,
				Median: 5,
				Min:    5,
				Max:    5,
			},
		},
		{
			name:   "negative values",
			values: []float64{-10, -20, -30},
			want: model.Statistics{
				Count:    3,
				Mean:     -20,
				Median:   -20,
				Min:      -30,
				Max:      -10,
				Range:    20,
				Variance: 200.0 / 3,
				StdDev:   math.Sqrt(200.0 / 3),
			},
		},
		{
			name:   "fractional values",
			values: []float64{0.5, 1.5, 2.5},
			want: model.Statistics{
				Count:    3,
				Mean:     1.5,
				Median:   1.5,
				Min:      0.5,
				Max:      2.5,
				Range:    2,
				Variance: 2.0 / 3,
				StdDev:   math.Sqrt(2.0 / 3),
			},
		},
		{
			name:   "zero values",
			values: []float64{0, 0, 0},
			want: model.Statistics{
				Count: 3,
			},
		},
		{
			name:   "large equal values",
			values: []float64{1e308, 1e308},
			want: model.Statistics{
				Count:  2,
				Mean:   1e308,
				Median: 1e308,
				Min:    1e308,
				Max:    1e308,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateStatistics(tt.values)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.Count != tt.want.Count {
				t.Errorf(
					"Count = %d, want %d",
					got.Count,
					tt.want.Count,
				)
			}

			assertFloat(t, "Mean", got.Mean, tt.want.Mean)
			assertFloat(t, "Median", got.Median, tt.want.Median)
			assertFloat(t, "Min", got.Min, tt.want.Min)
			assertFloat(t, "Max", got.Max, tt.want.Max)
			assertFloat(t, "Range", got.Range, tt.want.Range)
			assertFloat(t, "Variance", got.Variance, tt.want.Variance)
			assertFloat(t, "StdDev", got.StdDev, tt.want.StdDev)
		})
	}
}

func TestCalculateStatisticsInvalidValues(t *testing.T) {
	tests := []struct {
		name    string
		values  []float64
		wantErr error
	}{
		{
			name:    "empty slice",
			values:  []float64{},
			wantErr: ErrInvalidValues,
		},
		{
			name:    "nil slice",
			values:  nil,
			wantErr: ErrInvalidValues,
		},
		{
			name:    "too many values",
			values:  make([]float64, MaxValuesCount+1),
			wantErr: ErrInvalidValues,
		},
		{
			name:    "NaN",
			values:  []float64{math.NaN()},
			wantErr: ErrNonFiniteValue,
		},
		{
			name:    "positive infinity",
			values:  []float64{math.Inf(1)},
			wantErr: ErrNonFiniteValue,
		},
		{
			name:    "negative infinity",
			values:  []float64{math.Inf(-1)},
			wantErr: ErrNonFiniteValue,
		},
		{
			name: "numeric overflow",
			values: []float64{
				-math.MaxFloat64,
				math.MaxFloat64,
			},
			wantErr: ErrNumericOverflow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := CalculateStatistics(tt.values)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"error = %v, want %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}

func TestCalculateStatisticsDoesNotModifyInput(t *testing.T) {
	values := []float64{30, 10, 20}
	original := append([]float64(nil), values...)

	_, err := CalculateStatistics(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(values, original) {
		t.Errorf("input slice was modified")
	}
}

func TestAnalyzeExperiment(t *testing.T) {
	experiment := model.Experiment{
		Name:   "  Algorithm A  ",
		Values: []float64{10, 20, 30},
	}

	got, err := AnalyzeExperiment(experiment)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Name != "Algorithm A" {
		t.Errorf("unexpected experiment name: %q", got.Name)
	}

	assertFloat(t, "Mean", got.Statistics.Mean, 20)
}

func TestAnalyzeExperimentInvalidName(t *testing.T) {
	names := []string{
		"",
		"   ",
		strings.Repeat("a", MaxNameLength+1),
	}

	for _, name := range names {
		experiment := model.Experiment{
			Name:   name,
			Values: []float64{10},
		}

		_, err := AnalyzeExperiment(experiment)

		if !errors.Is(err, ErrInvalidName) {
			t.Errorf("expected ErrInvalidName, got %v", err)
		}
	}
}

func TestAnalyzeExperimentInvalidValues(t *testing.T) {
	experiment := model.Experiment{
		Name:   "Experiment A",
		Values: []float64{},
	}

	_, err := AnalyzeExperiment(experiment)

	if !errors.Is(err, ErrInvalidValues) {
		t.Errorf("expected ErrInvalidValues, got %v", err)
	}
}

func assertFloat(
	t *testing.T,
	field string,
	got float64,
	want float64,
) {
	t.Helper()

	const epsilon = 1e-9

	tolerance := epsilon * math.Max(1, math.Abs(want))

	if !isFinite(got) || math.Abs(got-want) > tolerance {
		t.Errorf("%s = %v, want %v", field, got, want)
	}
}
