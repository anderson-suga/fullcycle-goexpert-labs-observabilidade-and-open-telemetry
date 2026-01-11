package usecase

import (
	"context"

	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/entity"
)

// ServiceBClientInterface defines the interface for the Service B client.
type ServiceBClientInterface interface {
    GetWeather(ctx context.Context, zipcode *entity.Zipcode) (string, int, error)
}

// ProcessZipcodeUseCase handles the processing of zipcodes.
type ProcessZipcodeUseCase struct {
	ServiceBClient ServiceBClientInterface
}

// NewProcessZipcodeUseCase creates a new instance of ProcessZipcodeUseCase.
func NewProcessZipcodeUseCase(client ServiceBClientInterface) *ProcessZipcodeUseCase {
    return &ProcessZipcodeUseCase{ServiceBClient: client}
}

// Execute processes the given zipcode and returns the weather information.
func (u *ProcessZipcodeUseCase) Execute(ctx context.Context, inputZip string) (string, int, error) {
	// validate and create zipcode entity
    zipcode, err := entity.NewZipcode(inputZip)

	// handle invalid zipcode
	if err != nil {
		return "", 422, err
	}

	// call Service B client to get weather
	return u.ServiceBClient.GetWeather(ctx, zipcode)
}