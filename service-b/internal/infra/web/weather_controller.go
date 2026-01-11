package web

import (
	"encoding/json"
	"net/http"

	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/dto"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/usecase"
)

// WeatherController is an HTTP controller for GET /weather
type WeatherController struct {
    UseCase *usecase.GetWeatherUseCase
}

// NewWeatherController creates a new WeatherController.
func NewWeatherController(uc *usecase.GetWeatherUseCase) *WeatherController {
    return &WeatherController{UseCase: uc}
}

// ServeHTTP implements http.Handler and handles GET /weather
func (c *WeatherController) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    zipcode := r.URL.Query().Get("zipcode")

    output, err := c.UseCase.Execute(r.Context(), zipcode)

    w.Header().Set("Content-Type", "application/json")

    if err != nil {
        code := 500
        if err.Error() == "invalid zipcode" {
            code = http.StatusUnprocessableEntity
        }
        if err.Error() == "can not find zipcode" {
            code = http.StatusNotFound
        }
        w.WriteHeader(code)
        _ = json.NewEncoder(w).Encode(dto.ErrorResponse{Message: err.Error()})
        return
    }

    _ = json.NewEncoder(w).Encode(output)
}
