package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/dto"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/entity"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/infra/web"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/usecase"
)

// mockServiceBClient is a mock implementation of ServiceBClientInterface for testing.
type mockServiceBClient struct {
    resp string
    status int
    err error
}

// GetWeather mocks the GetWeather method.
func (m *mockServiceBClient) GetWeather(ctx context.Context, zipcode *entity.Zipcode) (string, int, error) {
    return m.resp, m.status, m.err
}

// TestInputController_ServeHTTP_Success tests the successful handling of a valid zipcode.
func TestInputController_ServeHTTP_Success(t *testing.T) {
    mock := &mockServiceBClient{resp: "ok response", status: 200, err: nil}
    uc := usecase.NewProcessZipcodeUseCase(mock)
    controller := web.NewInputController(uc)

    body, _ := json.Marshal(dto.InputDTO{Cep: "12345678"})
    req := httptest.NewRequest(http.MethodPost, "/input", bytes.NewReader(body))
    rec := httptest.NewRecorder()

    controller.ServeHTTP(rec, req)

    if rec.Code != http.StatusOK {
        t.Fatalf("expected status 200, got %d", rec.Code)
    }

    if rec.Body.String() != "ok response" {
        t.Fatalf("unexpected body: %s", rec.Body.String())
    }
}

// TestInputController_ServeHTTP_InvalidMethod tests handling of an invalid HTTP method.
func TestInputController_ServeHTTP_InvalidZipcode(t *testing.T) {
    mock := &mockServiceBClient{}
    uc := usecase.NewProcessZipcodeUseCase(mock)
    controller := web.NewInputController(uc)

    body, _ := json.Marshal(dto.InputDTO{Cep: "123"})
    req := httptest.NewRequest(http.MethodPost, "/input", bytes.NewReader(body))
    rec := httptest.NewRecorder()

    controller.ServeHTTP(rec, req)

    if rec.Code != http.StatusUnprocessableEntity {
        t.Fatalf("expected status 422, got %d", rec.Code)
    }

    var err dto.ErrorResponse
    _ = json.Unmarshal(rec.Body.Bytes(), &err)
    if err.Message != "invalid zipcode" {
        t.Fatalf("unexpected error message: %s", err.Message)
    }
}

// TestInputController_ServeHTTP_InvalidMethod tests handling of an invalid HTTP method.
func TestInputController_ServeHTTP_NotFoundFromUsecase(t *testing.T) {
    mock := &mockServiceBClient{resp: "cep not found", status: 404, err: errors.New("not found")}
    uc := usecase.NewProcessZipcodeUseCase(mock)
    controller := web.NewInputController(uc)

    body, _ := json.Marshal(dto.InputDTO{Cep: "12345678"})
    req := httptest.NewRequest(http.MethodPost, "/input", bytes.NewReader(body))
    rec := httptest.NewRecorder()

    controller.ServeHTTP(rec, req)

    if rec.Code != http.StatusNotFound {
        t.Fatalf("expected status 404, got %d", rec.Code)
    }

    var err dto.ErrorResponse
    _ = json.Unmarshal(rec.Body.Bytes(), &err)
    if err.Message != "cep not found" {
        t.Fatalf("unexpected error message: %s", err.Message)
    }
}

// TestInputController_ServeHTTP_NotFoundFromUsecase_JSONResponse tests handling of a JSON error response from use case.
func TestInputController_ServeHTTP_NotFoundFromUsecase_JSONResponse(t *testing.T) {
    mock := &mockServiceBClient{resp: `{"message":"can not find zipcode"}` , status: 404, err: errors.New("not found")}
    uc := usecase.NewProcessZipcodeUseCase(mock)
    controller := web.NewInputController(uc)

    body, _ := json.Marshal(dto.InputDTO{Cep: "12345678"})
    req := httptest.NewRequest(http.MethodPost, "/input", bytes.NewReader(body))
    rec := httptest.NewRecorder()

    controller.ServeHTTP(rec, req)

    if rec.Code != http.StatusNotFound {
        t.Fatalf("expected status 404, got %d", rec.Code)
    }

    if rec.Body.String() != "{\"message\":\"can not find zipcode\"}" {
        t.Fatalf("unexpected body: %s", rec.Body.String())
    }
}
