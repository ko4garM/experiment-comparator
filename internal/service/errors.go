package service

import "errors"

var (
	ErrInvalidName = errors.New(
		"experiment name must contain from 1 to 100 characters",
	)

	ErrInvalidValues = errors.New(
		"experiment must contain from 1 to 10000 values",
	)

	ErrNonFiniteValue = errors.New(
		"experiment values must be finite numbers",
	)

	ErrInvalidCriterion = errors.New(
		"invalid comparison criterion",
	)

	ErrNumericOverflow = errors.New(
		"calculation result exceeds float64 range",
	)
)
