package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
)

// ViaCepResponse represents the response structure from the ViaCep API.
type ViaCepResponse struct {
	Localidade string `json:"localidade"`
	Erro       string `json:"erro"`
}

// ViaCepRepository handles communication with the ViaCep API.
type ViaCepRepository struct {
	httpClient *http.Client
}

// NewViaCepRepository creates a new ViaCepRepository with default HTTP client instrumented with OpenTelemetry.
func NewViaCepRepository() *ViaCepRepository {
	return NewViaCepRepositoryWithHTTP(&http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)})
}

// NewViaCepRepositoryWithHTTP allows injecting a custom HTTP client (useful for tests).
func NewViaCepRepositoryWithHTTP(client *http.Client) *ViaCepRepository {
	// if no client provided, use default instrumented client
	if client == nil {
		client = &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}
	}

	return &ViaCepRepository{httpClient: client}
}

// GetLocation fetches the location (city) for the given zipcode from the ViaCep API.
func (r *ViaCepRepository) GetLocation(ctx context.Context, zipcode string) (string, error) {
	// start OpenTelemetry span
	_, span := otel.Tracer("service-b").Start(ctx, "ViaCepRepository.GetLocation")
	defer span.End()

	// ensure context has a deadline
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
	}

	// create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("https://viacep.com.br/ws/%s/json/", zipcode), nil)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	// perform the HTTP request
	resp, err := r.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	// handle non-200 responses
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("viacep error: status=%d body=%s", resp.StatusCode, string(body))
	}

	// decode the response
	var data ViaCepResponse
	
	// read and decode response body
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", fmt.Errorf("decode error: %w", err)
	}

	// check if the API returned an error for the given zipcode
	if data.Erro == "true" {
		return "", fmt.Errorf("not found")
	}

	return data.Localidade, nil
}