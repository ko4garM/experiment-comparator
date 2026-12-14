package service

import (
	"errors"
	"math"
	"testing"

	"github.com/ko4garM/experiment-comparator/internal/model"
)

func TestCompareExperiments(t *testing.T) {
	request := model.CompareRequest{
		ExperimentA: model.Experiment{
			Name:   "Algorithm A",
			Values: []float64{100, 110, 120},
		},
		ExperimentB: model.Experiment{
			Name:   "Algorithm B",
			Values: []float64{80, 90, 100},
		},
		Criterion: model.LowerIsBetter,
	}

	got, err := CompareExperiments(request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.ExperimentA.Name != "Algorithm A" {
		t.Errorf("unexpected experiment A name")
	}

	if got.ExperimentB.Name != "Algorithm B" {
		t.Errorf("unexpected experiment B name")
	}

	assertFloat(t, "Mean A", got.ExperimentA.Statistics.Mean, 110)
	assertFloat(t, "Mean B", got.ExperimentB.Statistics.Mean, 90)

	comparison := got.Comparison

	assertFloat(t, "MeanDifference", comparison.MeanDifference, -20)
	assertFloat(t, "AbsoluteDifference", comparison.AbsoluteDifference, 20)
	assertFloat(t, "MedianDifference", comparison.MedianDifference, -20)
	assertFloat(t, "StdDevDifference", comparison.StdDevDifference, 0)

	if comparison.RelativeChange == nil {
		t.Fatal("RelativeChange must not be nil")
	}

	assertFloat(
		t,
		"RelativeChange",
		*comparison.RelativeChange,
		-18.181818181818183,
	)

	if comparison.Criterion != model.LowerIsBetter {
		t.Errorf("unexpected criterion: %v", comparison.Criterion)
	}

	if comparison.Winner != model.WinnerB {
		t.Errorf("unexpected winner: %v", comparison.Winner)
	}
}

func TestDetermineWinner(t *testing.T) {
	tests := []struct {
		name      string
		meanA     float64
		meanB     float64
		criterion model.Criterion
		want      model.Winner
	}{
		{
			name:      "lower is better A wins",
			meanA:     10,
			meanB:     20,
			criterion: model.LowerIsBetter,
			want:      model.WinnerA,
		},
		{
			name:      "lower is better B wins",
			meanA:     20,
			meanB:     10,
			criterion: model.LowerIsBetter,
			want:      model.WinnerB,
		},
		{
			name:      "higher is better A wins",
			meanA:     20,
			meanB:     10,
			criterion: model.HigherIsBetter,
			want:      model.WinnerA,
		},
		{
			name:      "higher is better B wins",
			meanA:     10,
			meanB:     20,
			criterion: model.HigherIsBetter,
			want:      model.WinnerB,
		},
		{
			name:      "lower is better tie",
			meanA:     10,
			meanB:     10,
			criterion: model.LowerIsBetter,
			want:      model.WinnerTie,
		},
		{
			name:      "higher is better tie",
			meanA:     10,
			meanB:     10,
			criterion: model.HigherIsBetter,
			want:      model.WinnerTie,
		},
		{
			name:      "negative values",
			meanA:     -20,
			meanB:     -10,
			criterion: model.LowerIsBetter,
			want:      model.WinnerA,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := determineWinner(
				tt.meanA,
				tt.meanB,
				tt.criterion,
			)

			if got != tt.want {
				t.Errorf("winner = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCalculateRelativeChange(t *testing.T) {
	tests := []struct {
		name  string
		meanA float64
		meanB float64
		want  float64
	}{
		{
			name:  "increase",
			meanA: 100,
			meanB: 120,
			want:  20,
		},
		{
			name:  "decrease",
			meanA: 100,
			meanB: 80,
			want:  -20,
		},
		{
			name:  "no change",
			meanA: 100,
			meanB: 100,
			want:  0,
		},
		{
			name:  "decrease to zero",
			meanA: 100,
			meanB: 0,
			want:  -100,
		},
		{
			name:  "negative baseline",
			meanA: -100,
			meanB: -50,
			want:  -50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calculateRelativeChange(
				tt.meanA,
				tt.meanB,
			)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got == nil {
				t.Fatal("relative change must not be nil")
			}

			assertFloat(t, "RelativeChange", *got, tt.want)
		})
	}
}

func TestCompareExperimentsZeroBaseline(t *testing.T) {
	request := model.CompareRequest{
		ExperimentA: model.Experiment{
			Name:   "Experiment A",
			Values: []float64{-10, 0, 10},
		},
		ExperimentB: model.Experiment{
			Name:   "Experiment B",
			Values: []float64{10, 20, 30},
		},
		Criterion: model.HigherIsBetter,
	}

	got, err := CompareExperiments(request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Comparison.RelativeChange != nil {
		t.Error("relative change must be nil")
	}

	if got.Comparison.Winner != model.WinnerB {
		t.Errorf("unexpected winner: %v", got.Comparison.Winner)
	}
}

func TestCompareExperimentsDifferentLengths(t *testing.T) {
	request := model.CompareRequest{
		ExperimentA: model.Experiment{
			Name:   "Experiment A",
			Values: []float64{10, 20},
		},
		ExperimentB: model.Experiment{
			Name:   "Experiment B",
			Values: []float64{10, 20, 30, 40},
		},
		Criterion: model.HigherIsBetter,
	}

	got, err := CompareExperiments(request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.ExperimentA.Statistics.Count != 2 {
		t.Error("unexpected experiment A count")
	}

	if got.ExperimentB.Statistics.Count != 4 {
		t.Error("unexpected experiment B count")
	}

	assertFloat(t, "MeanDifference", got.Comparison.MeanDifference, 10)
	assertFloat(t, "MedianDifference", got.Comparison.MedianDifference, 10)

	assertFloat(
		t,
		"StdDevDifference",
		got.Comparison.StdDevDifference,
		math.Sqrt(125)-5,
	)

	if got.Comparison.Winner != model.WinnerB {
		t.Errorf("unexpected winner: %v", got.Comparison.Winner)
	}
}

func TestCompareExperimentsErrors(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*model.CompareRequest)
		wantErr error
	}{
		{
			name: "invalid criterion",
			modify: func(r *model.CompareRequest) {
				r.Criterion = "invalid"
			},
			wantErr: ErrInvalidCriterion,
		},
		{
			name: "empty criterion",
			modify: func(r *model.CompareRequest) {
				r.Criterion = ""
			},
			wantErr: ErrInvalidCriterion,
		},
		{
			name: "invalid experiment A name",
			modify: func(r *model.CompareRequest) {
				r.ExperimentA.Name = ""
			},
			wantErr: ErrInvalidName,
		},
		{
			name: "invalid experiment B name",
			modify: func(r *model.CompareRequest) {
				r.ExperimentB.Name = ""
			},
			wantErr: ErrInvalidName,
		},
		{
			name: "empty experiment A values",
			modify: func(r *model.CompareRequest) {
				r.ExperimentA.Values = nil
			},
			wantErr: ErrInvalidValues,
		},
		{
			name: "empty experiment B values",
			modify: func(r *model.CompareRequest) {
				r.ExperimentB.Values = nil
			},
			wantErr: ErrInvalidValues,
		},
		{
			name: "non-finite value",
			modify: func(r *model.CompareRequest) {
				r.ExperimentA.Values = []float64{math.NaN()}
			},
			wantErr: ErrNonFiniteValue,
		},
		{
			name: "difference overflow",
			modify: func(r *model.CompareRequest) {
				r.ExperimentA.Values = []float64{-math.MaxFloat64}
				r.ExperimentB.Values = []float64{math.MaxFloat64}
			},
			wantErr: ErrNumericOverflow,
		},
		{
			name: "relative change overflow",
			modify: func(r *model.CompareRequest) {
				r.ExperimentA.Values = []float64{1e-300}
				r.ExperimentB.Values = []float64{1e300}
			},
			wantErr: ErrNumericOverflow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := model.CompareRequest{
				ExperimentA: model.Experiment{
					Name:   "Experiment A",
					Values: []float64{10, 20, 30},
				},
				ExperimentB: model.Experiment{
					Name:   "Experiment B",
					Values: []float64{20, 30, 40},
				},
				Criterion: model.HigherIsBetter,
			}

			tt.modify(&request)

			_, err := CompareExperiments(request)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
