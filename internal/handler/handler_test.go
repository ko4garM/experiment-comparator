package handler

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ko4garM/experiment-comparator/internal/model"
)

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	return NewRouter()
}

func performRequest(
	router *gin.Engine,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	request := httptest.NewRequest(
		method,
		path,
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	return response
}

func TestHealthHandler(t *testing.T) {
	router := newTestRouter()

	response := performRequest(
		router,
		http.MethodGet,
		"/health",
		"",
	)

	if response.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", response.Code)
	}

	var result model.HealthResponse

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}

	if result.Status != "ok" {
		t.Errorf("unexpected health status: %s", result.Status)
	}
}

func TestStatisticsHandler(t *testing.T) {
	router := newTestRouter()

	body := `{
		"name": "Algorithm A",
		"values": [10, 20, 30, 40, 50]
	}`

	response := performRequest(
		router,
		http.MethodPost,
		"/api/v1/statistics",
		body,
	)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"unexpected status: %d, body: %s",
			response.Code,
			response.Body.String(),
		)
	}

	var result model.StatisticsResponse

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}

	if result.Name != "Algorithm A" {
		t.Errorf("unexpected name: %s", result.Name)
	}

	if result.Statistics.Count != 5 {
		t.Errorf("unexpected count: %d", result.Statistics.Count)
	}

	assertNumber(t, result.Statistics.Mean, 30)
	assertNumber(t, result.Statistics.Median, 30)
	assertNumber(t, result.Statistics.Min, 10)
	assertNumber(t, result.Statistics.Max, 50)
	assertNumber(t, result.Statistics.Range, 40)
	assertNumber(t, result.Statistics.Variance, 200)
	assertNumber(t, result.Statistics.StdDev, math.Sqrt(200))
}

func TestCompareHandler(t *testing.T) {
	router := newTestRouter()

	body := `{
		"experiment_a": {
			"name": "Algorithm A",
			"values": [100, 110, 120]
		},
		"experiment_b": {
			"name": "Algorithm B",
			"values": [80, 90, 100]
		},
		"criterion": "lower_is_better"
	}`

	response := performRequest(
		router,
		http.MethodPost,
		"/api/v1/compare",
		body,
	)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"unexpected status: %d, body: %s",
			response.Code,
			response.Body.String(),
		)
	}

	var result model.CompareResponse

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}

	assertNumber(t, result.ExperimentA.Statistics.Mean, 110)
	assertNumber(t, result.ExperimentB.Statistics.Mean, 90)
	assertNumber(t, result.Comparison.MeanDifference, -20)
	assertNumber(t, result.Comparison.AbsoluteDifference, 20)
	assertNumber(t, result.Comparison.MedianDifference, -20)
	assertNumber(t, result.Comparison.StdDevDifference, 0)

	if result.Comparison.RelativeChange == nil {
		t.Fatal("relative change must not be nil")
	}

	assertNumber(
		t,
		*result.Comparison.RelativeChange,
		-18.181818181818183,
	)

	if result.Comparison.Winner != model.WinnerB {
		t.Errorf("unexpected winner: %s", result.Comparison.Winner)
	}

	if result.Comparison.Criterion != model.LowerIsBetter {
		t.Errorf("unexpected criterion: %s", result.Comparison.Criterion)
	}
}

func TestCompareHandlerZeroBaseline(t *testing.T) {
	router := newTestRouter()

	body := `{
		"experiment_a": {
			"name": "A",
			"values": [-10, 0, 10]
		},
		"experiment_b": {
			"name": "B",
			"values": [10, 20, 30]
		},
		"criterion": "higher_is_better"
	}`

	response := performRequest(
		router,
		http.MethodPost,
		"/api/v1/compare",
		body,
	)

	if response.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", response.Code)
	}

	var result model.CompareResponse

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}

	if result.Comparison.RelativeChange != nil {
		t.Error("relative change must be nil")
	}

	if !strings.Contains(
		response.Body.String(),
		`"relative_change":null`,
	) {
		t.Error("response must contain relative_change: null")
	}

	if result.Comparison.Winner != model.WinnerB {
		t.Errorf("unexpected winner: %s", result.Comparison.Winner)
	}
}

func TestInvalidRequests(t *testing.T) {
	router := newTestRouter()

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantError  string
	}{
		{
			name:       "invalid JSON",
			method:     http.MethodPost,
			path:       "/api/v1/statistics",
			body:       `{"name":`,
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid_json",
		},
		{
			name:       "empty body",
			method:     http.MethodPost,
			path:       "/api/v1/statistics",
			body:       "",
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid_json",
		},
		{
			name:       "multiple JSON objects",
			method:     http.MethodPost,
			path:       "/api/v1/statistics",
			body:       `{} {}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid_json",
		},
		{
			name:       "missing name",
			method:     http.MethodPost,
			path:       "/api/v1/statistics",
			body:       `{"values":[10,20]}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "validation_error",
		},
		{
			name:       "empty values",
			method:     http.MethodPost,
			path:       "/api/v1/statistics",
			body:       `{"name":"A","values":[]}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "validation_error",
		},
		{
			name:       "missing values",
			method:     http.MethodPost,
			path:       "/api/v1/statistics",
			body:       `{"name":"A"}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "validation_error",
		},
		{
			name:       "null measurement",
			method:     http.MethodPost,
			path:       "/api/v1/statistics",
			body:       `{"name":"A","values":[10,null,30]}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "validation_error",
		},
		{
			name:       "invalid measurement type",
			method:     http.MethodPost,
			path:       "/api/v1/statistics",
			body:       `{"name":"A","values":["invalid"]}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid_json",
		},
		{
			name:   "invalid criterion",
			method: http.MethodPost,
			path:   "/api/v1/compare",
			body: `{
				"experiment_a":{"name":"A","values":[10]},
				"experiment_b":{"name":"B","values":[20]},
				"criterion":"invalid"
			}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "validation_error",
		},
		{
			name:   "missing criterion",
			method: http.MethodPost,
			path:   "/api/v1/compare",
			body: `{
				"experiment_a":{"name":"A","values":[10]},
				"experiment_b":{"name":"B","values":[20]}
			}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "validation_error",
		},
		{
			name:   "missing experiment B",
			method: http.MethodPost,
			path:   "/api/v1/compare",
			body: `{
				"experiment_a":{"name":"A","values":[10]},
				"criterion":"lower_is_better"
			}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "validation_error",
		},
		{
			name:       "numeric overflow",
			method:     http.MethodPost,
			path:       "/api/v1/statistics",
			body:       `{"name":"A","values":[-1e308,1e308]}`,
			wantStatus: http.StatusUnprocessableEntity,
			wantError:  "numeric_overflow",
		},
		{
			name:       "oversized request body",
			method:     http.MethodPost,
			path:       "/api/v1/statistics",
			body:       strings.Repeat(" ", int(MaxBodyBytes)+1),
			wantStatus: http.StatusRequestEntityTooLarge,
			wantError:  "request_too_large",
		},
		{
			name:       "unknown endpoint",
			method:     http.MethodGet,
			path:       "/unknown",
			wantStatus: http.StatusNotFound,
			wantError:  "not_found",
		},
		{
			name:       "invalid method",
			method:     http.MethodGet,
			path:       "/api/v1/statistics",
			wantStatus: http.StatusMethodNotAllowed,
			wantError:  "method_not_allowed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := performRequest(
				router,
				tt.method,
				tt.path,
				tt.body,
			)

			if response.Code != tt.wantStatus {
				t.Fatalf(
					"status = %d, want %d, body: %s",
					response.Code,
					tt.wantStatus,
					response.Body.String(),
				)
			}

			contentType := response.Header().Get("Content-Type")

			if !strings.HasPrefix(contentType, "application/json") {
				t.Errorf("unexpected content type: %s", contentType)
			}

			var result model.ErrorResponse

			if err := json.Unmarshal(
				response.Body.Bytes(),
				&result,
			); err != nil {
				t.Fatalf("invalid error response: %v", err)
			}

			if result.Error != tt.wantError {
				t.Errorf(
					"error = %s, want %s",
					result.Error,
					tt.wantError,
				)
			}

			if result.Message == "" {
				t.Error("error message must not be empty")
			}
		})
	}
}

func assertNumber(t *testing.T, got, want float64) {
	t.Helper()

	const epsilon = 1e-9

	tolerance := epsilon * math.Max(1, math.Abs(want))

	if math.IsNaN(got) ||
		math.IsInf(got, 0) ||
		math.Abs(got-want) > tolerance {

		t.Errorf("value = %v, want %v", got, want)
	}
}

func TestCORSAllowedOrigins(t *testing.T) {
	router := newTestRouter()

	origins := []string{
		"https://ko4garm.github.io",
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:4173",
		"http://127.0.0.1:4173",
	}

	for _, origin := range origins {
		t.Run(origin, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodGet,
				"/health",
				nil,
			)

			request.Header.Set("Origin", origin)

			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("unexpected status: %d", response.Code)
			}

			got := response.Header().Get(
				"Access-Control-Allow-Origin",
			)

			if got != origin {
				t.Errorf("origin = %q, want %q", got, origin)
			}
		})
	}
}
func TestCORSPreflight(t *testing.T) {
	router := newTestRouter()

	request := httptest.NewRequest(
		http.MethodOptions,
		"/api/v1/compare",
		nil,
	)

	request.Header.Set(
		"Origin",
		"https://ko4garm.github.io",
	)

	request.Header.Set(
		"Access-Control-Request-Method",
		"POST",
	)

	request.Header.Set(
		"Access-Control-Request-Headers",
		"Content-Type",
	)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("unexpected status: %d", response.Code)
	}

	headers := response.Header()

	if headers.Get("Access-Control-Allow-Origin") !=
		"https://ko4garm.github.io" {
		t.Error("unexpected allowed origin")
	}

	if !strings.Contains(
		headers.Get("Access-Control-Allow-Methods"),
		"POST",
	) {
		t.Error("POST method must be allowed")
	}

	if !strings.Contains(
		strings.ToLower(
			headers.Get("Access-Control-Allow-Headers"),
		),
		"content-type",
	) {
		t.Error("Content-Type header must be allowed")
	}

	if headers.Get("Access-Control-Allow-Private-Network") != "true" {
		t.Error("private network header must be enabled")
	}
}

func TestCORSForbiddenOrigin(t *testing.T) {
	router := newTestRouter()

	request := httptest.NewRequest(
		http.MethodGet,
		"http://localhost:8080/health",
		nil,
	)

	request.Header.Set(
		"Origin",
		"https://example.com",
	)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Errorf("unexpected status: %d", response.Code)
	}

	if response.Header().Get(
		"Access-Control-Allow-Origin",
	) != "" {
		t.Error("forbidden origin must not be allowed")
	}
}

func TestCORSPostRequest(t *testing.T) {
	router := newTestRouter()

	body := `{
		"name": "Experiment A",
		"values": [10, 20, 30]
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/statistics",
		strings.NewReader(body),
	)

	request.Header.Set(
		"Origin",
		"https://ko4garm.github.io",
	)

	request.Header.Set(
		"Content-Type",
		"application/json",
	)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", response.Code)
	}

	if response.Header().Get("Access-Control-Allow-Origin") !=
		"https://ko4garm.github.io" {
		t.Error("missing CORS header")
	}

	var result model.StatisticsResponse

	if err := json.Unmarshal(
		response.Body.Bytes(),
		&result,
	); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}

	assertNumber(t, result.Statistics.Mean, 20)
}
