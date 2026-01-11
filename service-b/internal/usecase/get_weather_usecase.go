package usecase

import (
	"context"
	"errors"

	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/dto"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/entity"
	"go.opentelemetry.io/otel"
)

// GetWeatherUseCase handles the business logic for retrieving weather information.
type LocRepo interface {
	GetLocation(ctx context.Context, zipcode string) (string, error)
}

// WeatherRepo defines the interface for fetching weather data.
type WeatherRepo interface {
	GetTempCelsius(ctx context.Context, city string) (float64, error)
}

// GetWeatherUseCase encapsulates the use case for retrieving weather information.
type GetWeatherUseCase struct {
	L LocRepo
	W WeatherRepo
}

// NewGetWeatherUseCase creates a new instance of GetWeatherUseCase.
func NewGetWeatherUseCase(l LocRepo, w WeatherRepo) *GetWeatherUseCase {
	return &GetWeatherUseCase{L: l, W: w}
}

// Execute performs the use case logic to get weather information for a given zipcode.
func (u *GetWeatherUseCase) Execute(ctx context.Context, zipcode string) (*dto.WeatherOutput, error) {
    // start a new span for tracing
	ctx, span := otel.Tracer("service-b").Start(ctx, "GetWeatherUseCase.Execute")
    defer span.End()
    
	// validate zipcode length
	if len(zipcode) != 8 {
		return nil, errors.New("invalid zipcode")
	}
    
	// fetch location (city) from LocRepo
	city, err := u.L.GetLocation(ctx, zipcode)
    if err != nil {
		return nil, errors.New("can not find zipcode")
	}
    
	// fetch temperature in Celsius from WeatherRepo
	tempC, err := u.W.GetTempCelsius(ctx, city)
    if err != nil {
		return nil, err
	}
    
	// create Weather entity and prepare output DTO
	w := entity.Weather{City: city, TempC: tempC}
    
	return &dto.WeatherOutput{City: w.City, TempC: w.TempC, TempF: w.CalculateF(), TempK: w.CalculateK()}, nil
}