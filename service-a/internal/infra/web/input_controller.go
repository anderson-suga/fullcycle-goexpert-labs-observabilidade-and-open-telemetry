package web

import (
	"encoding/json"
	"log"
	"net/http"
	"regexp"

	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/dto"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/usecase"
	"go.opentelemetry.io/otel/trace"
)

var cepRegex = regexp.MustCompile(`^\d{8}$`)

// InputController is an HTTP controller for the POST /input route.
type InputController struct {
    UseCase *usecase.ProcessZipcodeUseCase
}

// NewInputController creates a new InputController.
func NewInputController(uc *usecase.ProcessZipcodeUseCase) *InputController {
    return &InputController{UseCase: uc}
}

// ServeHTTP implements http.Handler and handles POST /input requests.
func (c *InputController) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// only allow POST method
    if r.Method != http.MethodPost {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusMethodNotAllowed)
        _ = json.NewEncoder(w).Encode(dto.ErrorResponse{Message: "method not allowed"})
        return
    }

	// parse input JSON
    var input dto.InputDTO

	// decode JSON input
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		// log error with trace ID
        span := trace.SpanFromContext(r.Context())
        tid := span.SpanContext().TraceID().String()
        log.Printf("invalid request body: remote=%s trace=%s err=%v", r.RemoteAddr, tid, err)

		// respond with 400 Bad Request
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        _ = json.NewEncoder(w).Encode(dto.ErrorResponse{Message: "invalid request body"})
        return
    }

	// validate zipcode format
    if !cepRegex.MatchString(input.Cep) {
		// log invalid zipcode with trace ID
        span := trace.SpanFromContext(r.Context())
        tid := span.SpanContext().TraceID().String()
        log.Printf("invalid zipcode format: remote=%s trace=%s cep=%s", r.RemoteAddr, tid, input.Cep)

		// respond with 422 Unprocessable Entity
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusUnprocessableEntity)
        _ = json.NewEncoder(w).Encode(dto.ErrorResponse{Message: "invalid zipcode"})
        return
    }

	// execute use case
    response, statusCode, err := c.UseCase.Execute(r.Context(), input.Cep)

	// write response
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)

	// handle errors from use case
    if err != nil {
		// log error with trace ID
        span := trace.SpanFromContext(r.Context())
        tid := span.SpanContext().TraceID().String()
        log.Printf("usecase error: remote=%s trace=%s status=%d err=%v response=%s", r.RemoteAddr, tid, statusCode, err, response)

		// check if response is already a JSON error message
        var maybe dto.ErrorResponse
        if json.Unmarshal([]byte(response), &maybe) == nil && maybe.Message != "" {
            _, _ = w.Write([]byte(response))
            return
        }

		// otherwise, return generic error message
        _ = json.NewEncoder(w).Encode(dto.ErrorResponse{Message: response})
        return
    }

    _, _ = w.Write([]byte(response))
}
