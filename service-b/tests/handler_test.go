package test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/dto"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/infra/web"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/usecase"
)

// mockLocRepo is a mock implementation of LocRepo for testing.
type mockLocRepo struct {
    city string
    err error
}

// GetLocation mocks the GetLocation method.
func (m *mockLocRepo) GetLocation(ctx context.Context, zipcode string) (string, error) {
    return m.city, m.err
}

// mockWeatherRepo is a mock implementation of WeatherRepo for testing.
type mockWeatherRepo struct {
    temp float64
    err error
}

// GetTempCelsius mocks the GetTempCelsius method.
func (m *mockWeatherRepo) GetTempCelsius(ctx context.Context, city string) (float64, error) {
    return m.temp, m.err
}

// TestWebHandler_Handle_Success tests the successful handling of a valid zipcode.
func TestWebHandler_Handle_Success(t *testing.T) {
    loc := &mockLocRepo{city: "Gotham", err: nil}
    weather := &mockWeatherRepo{temp: 10.0, err: nil}

    uc := usecase.NewGetWeatherUseCase(loc, weather)
    handler := web.NewWebHandler(uc)

    req := httptest.NewRequest(http.MethodGet, "/?zipcode=12345678", nil)
    rec := httptest.NewRecorder()

    handler.Handle(rec, req)

    if rec.Code != http.StatusOK {
        t.Fatalf("expected status 200, got %d", rec.Code)
    }

    var out dto.WeatherOutput
    if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
        t.Fatalf("failed to unmarshal response: %v", err)
    }

    if out.City != "Gotham" {
        t.Fatalf("unexpected city: %s", out.City)
    }
    if out.TempC != 10.0 {
        t.Fatalf("unexpected tempC: %v", out.TempC)
    }
}

// TestWebHandler_Handle_InvalidZipcode tests handling of an invalid zipcode.
func TestWebHandler_Handle_InvalidZipcode(t *testing.T) {
    loc := &mockLocRepo{}
    weather := &mockWeatherRepo{}

    uc := usecase.NewGetWeatherUseCase(loc, weather)
    handler := web.NewWebHandler(uc)

    req := httptest.NewRequest(http.MethodGet, "/?zipcode=1234", nil)
    rec := httptest.NewRecorder()

    handler.Handle(rec, req)

    if rec.Code != 422 {
        t.Fatalf("expected status 422, got %d", rec.Code)
    }

    var err dto.ErrorResponse
    if e := json.Unmarshal(rec.Body.Bytes(), &err); e != nil {
        t.Fatalf("failed to unmarshal error: %v", e)
    }
    if err.Message != "invalid zipcode" {
        t.Fatalf("unexpected error message: %s", err.Message)
    }
}

// TestWebHandler_Handle_NotFound tests handling of a zipcode that cannot be found.
func TestWebHandler_Handle_NotFound(t *testing.T) {
    loc := &mockLocRepo{city: "", err: errors.New("not found")}
    weather := &mockWeatherRepo{}

    uc := usecase.NewGetWeatherUseCase(loc, weather)
    handler := web.NewWebHandler(uc)

    req := httptest.NewRequest(http.MethodGet, "/?zipcode=12345678", nil)
    rec := httptest.NewRecorder()

    handler.Handle(rec, req)

    if rec.Code != http.StatusNotFound {
        t.Fatalf("expected status 404, got %d", rec.Code)
    }

    var err dto.ErrorResponse
    if e := json.Unmarshal(rec.Body.Bytes(), &err); e != nil {
        t.Fatalf("failed to unmarshal error: %v", e)
    }
    if err.Message != "can not find zipcode" {
        t.Fatalf("unexpected error message: %s", err.Message)
    }
}

// TestWebHandler_Handle_WeatherRepoError tests handling of an error from WeatherRepo.
func TestWebHandler_Handle_WeatherRepoJSONError(t *testing.T) {
    loc := &mockLocRepo{city: "Gotham", err: nil}
    weather := &mockWeatherRepo{temp: 0, err: errors.New(`{"message":"external error"}`)}

    uc := usecase.NewGetWeatherUseCase(loc, weather)
    handler := web.NewWebHandler(uc)

    req := httptest.NewRequest(http.MethodGet, "/?zipcode=12345678", nil)
    rec := httptest.NewRecorder()

    handler.Handle(rec, req)

    if rec.Code != http.StatusInternalServerError {
        t.Fatalf("expected status 500, got %d", rec.Code)
    }

    var err dto.ErrorResponse
    if e := json.Unmarshal(rec.Body.Bytes(), &err); e != nil {
        t.Fatalf("failed to unmarshal error: %v", e)
    }
    if err.Message != `{"message":"external error"}` {
        t.Fatalf("unexpected error message: %s", err.Message)
    }
}
