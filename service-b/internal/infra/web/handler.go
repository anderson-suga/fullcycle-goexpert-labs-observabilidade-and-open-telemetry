package web

import (
	"encoding/json"
	"net/http"

	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/dto"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/usecase"
)

// WebHandler handles HTTP requests for weather information.
type WebHandler struct {
	UseCase *usecase.GetWeatherUseCase
}

// NewWebHandler creates a new WebHandler.
func NewWebHandler(uc *usecase.GetWeatherUseCase) *WebHandler {
	return &WebHandler{UseCase: uc}
}

// Handle processes the /weather HTTP requests.
func (h *WebHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// execute use case with the provided zipcode
    output, err := h.UseCase.Execute(r.Context(), r.URL.Query().Get("zipcode"))

	// write JSON response
	w.Header().Set("Content-Type", "application/json")

	// handle errors
	if err != nil {
        code := 500
        
		// map specific errors to HTTP status codes
		if err.Error() == "invalid zipcode" {
			code = 422
		}
        
		// not found error
		if err.Error() == "can not find zipcode" {
			code = 404
		}
        
		w.WriteHeader(code)

        json.NewEncoder(w).Encode(dto.ErrorResponse{Message: err.Error()})
        
		return
    }

    json.NewEncoder(w).Encode(output)
}