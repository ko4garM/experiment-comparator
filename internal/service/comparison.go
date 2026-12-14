package service

import (
	"math"

	"github.com/ko4garM/experiment-comparator/internal/model"
)

func CompareExperiments(
	request model.CompareRequest,
) (model.CompareResponse, error) {
	if !isValidCriterion(request.Criterion) {
		return model.CompareResponse{}, ErrInvalidCriterion
	}

	experimentA, err := AnalyzeExperiment(request.ExperimentA)
	if err != nil {
		return model.CompareResponse{}, err
	}

	experimentB, err := AnalyzeExperiment(request.ExperimentB)
	if err != nil {
		return model.CompareResponse{}, err
	}

	statsA := experimentA.Statistics
	statsB := experimentB.Statistics

	meanDifference := statsB.Mean - statsA.Mean
	absoluteDifference := math.Abs(meanDifference)
	medianDifference := statsB.Median - statsA.Median
	stdDevDifference := statsB.StdDev - statsA.StdDev

	if !allFinite(
		meanDifference,
		absoluteDifference,
		medianDifference,
		stdDevDifference,
	) {
		return model.CompareResponse{}, ErrNumericOverflow
	}

	relativeChange, err := calculateRelativeChange(
		statsA.Mean,
		statsB.Mean,
	)
	if err != nil {
		return model.CompareResponse{}, err
	}

	winner := determineWinner(
		statsA.Mean,
		statsB.Mean,
		request.Criterion,
	)

	return model.CompareResponse{
		ExperimentA: experimentA,
		ExperimentB: experimentB,
		Comparison: model.Comparison{
			Criterion:          request.Criterion,
			MeanDifference:     meanDifference,
			AbsoluteDifference: absoluteDifference,
			RelativeChange:     relativeChange,
			MedianDifference:   medianDifference,
			StdDevDifference:   stdDevDifference,
			Winner:             winner,
		},
	}, nil
}

func isValidCriterion(criterion model.Criterion) bool {
	return criterion == model.LowerIsBetter ||
		criterion == model.HigherIsBetter
}

func calculateRelativeChange(
	meanA float64,
	meanB float64,
) (*float64, error) {
	if meanA == 0 {
		return nil, nil
	}

	change := ((meanB - meanA) / meanA) * 100

	if !isFinite(change) {
		return nil, ErrNumericOverflow
	}

	return &change, nil
}

func determineWinner(
	meanA float64,
	meanB float64,
	criterion model.Criterion,
) model.Winner {
	if meanA == meanB {
		return model.WinnerTie
	}

	switch criterion {
	case model.LowerIsBetter:
		if meanA < meanB {
			return model.WinnerA
		}

		return model.WinnerB

	case model.HigherIsBetter:
		if meanA > meanB {
			return model.WinnerA
		}

		return model.WinnerB
	}

	return model.WinnerTie
}
