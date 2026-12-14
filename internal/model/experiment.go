package model

type Criterion string

const (
	LowerIsBetter  Criterion = "lower_is_better"
	HigherIsBetter Criterion = "higher_is_better"
)

type Winner string

const (
	WinnerA   Winner = "experiment_a"
	WinnerB   Winner = "experiment_b"
	WinnerTie Winner = "tie"
)

type Experiment struct {
	Name   string    `json:"name"`
	Values []float64 `json:"values"`
}

type Statistics struct {
	Count    int     `json:"count"`
	Mean     float64 `json:"mean"`
	Median   float64 `json:"median"`
	Min      float64 `json:"min"`
	Max      float64 `json:"max"`
	Range    float64 `json:"range"`
	Variance float64 `json:"variance"`
	StdDev   float64 `json:"std_dev"`
}

type StatisticsResponse struct {
	Name       string     `json:"name"`
	Statistics Statistics `json:"statistics"`
}

type CompareRequest struct {
	ExperimentA Experiment `json:"experiment_a"`
	ExperimentB Experiment `json:"experiment_b"`
	Criterion   Criterion  `json:"criterion"`
}

type Comparison struct {
	Criterion          Criterion `json:"criterion"`
	MeanDifference     float64   `json:"mean_difference"`
	AbsoluteDifference float64   `json:"absolute_difference"`
	RelativeChange     *float64  `json:"relative_change"`
	MedianDifference   float64   `json:"median_difference"`
	StdDevDifference   float64   `json:"std_dev_difference"`
	Winner             Winner    `json:"winner"`
}

type CompareResponse struct {
	ExperimentA StatisticsResponse `json:"experiment_a"`
	ExperimentB StatisticsResponse `json:"experiment_b"`
	Comparison  Comparison         `json:"comparison"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type HealthResponse struct {
	Status string `json:"status"`
}
