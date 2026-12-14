package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/ko4garM/experiment-comparator/internal/model"
	"github.com/ko4garM/experiment-comparator/internal/service"
)

const MaxBodyBytes int64 = 1024 * 1024

type experimentInput struct {
	Name   string     `json:"name"`
	Values []*float64 `json:"values"`
}

type compareInput struct {
	ExperimentA experimentInput `json:"experiment_a"`
	ExperimentB experimentInput `json:"experiment_b"`
	Criterion   model.Criterion `json:"criterion"`
}

func NewRouter() *gin.Engine {
	router := gin.Default()

	router.SetTrustedProxies(nil)

	router.HandleMethodNotAllowed = true

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"https://ko4garm.github.io",
			"http://localhost:5173",
			"http://127.0.0.1:5173",
			"http://localhost:4173",
			"http://127.0.0.1:4173",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Content-Type",
		},
		AllowCredentials:    false,
		AllowPrivateNetwork: true,
	}))

	router.GET("/health", healthHandler)

	api := router.Group("/api/v1")
	{
		api.POST("/statistics", statisticsHandler)
		api.POST("/compare", compareHandler)
	}

	router.NoRoute(func(c *gin.Context) {
		writeError(
			c,
			http.StatusNotFound,
			"not_found",
			"endpoint not found",
		)
	})

	router.NoMethod(func(c *gin.Context) {
		writeError(
			c,
			http.StatusMethodNotAllowed,
			"method_not_allowed",
			"HTTP method is not allowed",
		)
	})

	return router
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, model.HealthResponse{
		Status: "ok",
	})
}

func statisticsHandler(c *gin.Context) {
	var input experimentInput

	if !decodeJSON(c, &input) {
		return
	}

	experiment, err := input.toModel()
	if err != nil {
		handleServiceError(c, err)
		return
	}

	result, err := service.AnalyzeExperiment(experiment)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func compareHandler(c *gin.Context) {
	var input compareInput

	if !decodeJSON(c, &input) {
		return
	}

	experimentA, err := input.ExperimentA.toModel()
	if err != nil {
		handleServiceError(c, err)
		return
	}

	experimentB, err := input.ExperimentB.toModel()
	if err != nil {
		handleServiceError(c, err)
		return
	}

	request := model.CompareRequest{
		ExperimentA: experimentA,
		ExperimentB: experimentB,
		Criterion:   input.Criterion,
	}

	result, err := service.CompareExperiments(request)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (input experimentInput) toModel() (model.Experiment, error) {
	values := make([]float64, len(input.Values))

	for i, value := range input.Values {
		if value == nil {
			return model.Experiment{}, service.ErrNonFiniteValue
		}

		values[i] = *value
	}

	return model.Experiment{
		Name:   input.Name,
		Values: values,
	}, nil
}

func decodeJSON(c *gin.Context, destination any) bool {
	body := http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		MaxBodyBytes,
	)
	defer body.Close()

	data, err := io.ReadAll(body)
	if err != nil {
		var maxBytesError *http.MaxBytesError

		if errors.As(err, &maxBytesError) {
			writeError(
				c,
				http.StatusRequestEntityTooLarge,
				"request_too_large",
				"request body must not exceed 1 MiB",
			)

			return false
		}

		writeError(
			c,
			http.StatusBadRequest,
			"invalid_request",
			"failed to read request body",
		)

		return false
	}

	if err := json.Unmarshal(data, destination); err != nil {
		writeError(
			c,
			http.StatusBadRequest,
			"invalid_json",
			"request body contains invalid JSON or field types",
		)

		return false
	}

	return true
}

func handleServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidName),
		errors.Is(err, service.ErrInvalidValues),
		errors.Is(err, service.ErrNonFiniteValue),
		errors.Is(err, service.ErrInvalidCriterion):

		writeError(
			c,
			http.StatusBadRequest,
			"validation_error",
			err.Error(),
		)

	case errors.Is(err, service.ErrNumericOverflow):
		writeError(
			c,
			http.StatusUnprocessableEntity,
			"numeric_overflow",
			err.Error(),
		)

	default:
		_ = c.Error(err)

		writeError(
			c,
			http.StatusInternalServerError,
			"internal_error",
			"internal server error",
		)
	}
}

func writeError(
	c *gin.Context,
	status int,
	code string,
	message string,
) {
	c.AbortWithStatusJSON(status, model.ErrorResponse{
		Error:   code,
		Message: message,
	})
}
