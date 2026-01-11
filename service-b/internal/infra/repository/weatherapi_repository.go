package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"os"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
)

// WeatherAPIResponse represents the response structure from the WeatherAPI.
type WeatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

// WeatherAPIRepository handles communication with the WeatherAPI.
type WeatherAPIRepository struct {
	ApiKey     string
	httpClient *http.Client
}

// NewWeatherAPIRepository creates a new WeatherAPIRepository with default HTTP client instrumented with OpenTelemetry.
func NewWeatherAPIRepository() *WeatherAPIRepository {
	return NewWeatherAPIRepositoryWithHTTP(os.Getenv("WEATHER_API_KEY"), &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)})
}

// NewWeatherAPIRepositoryWithHTTP allows injecting a custom HTTP client (useful for tests).
func NewWeatherAPIRepositoryWithHTTP(apiKey string, httpClient *http.Client) *WeatherAPIRepository {
	if httpClient == nil {
		httpClient = &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}
	}
	return &WeatherAPIRepository{ApiKey: apiKey, httpClient: httpClient}
}

// GetTempCelsius fetches the current temperature in Celsius for the given city from the WeatherAPI.
func (r *WeatherAPIRepository) GetTempCelsius(ctx context.Context, city string) (float64, error) {
	// start OpenTelemetry span
	_, span := otel.Tracer("service-b").Start(ctx, "WeatherAPIRepository.GetTempCelsius")
	defer span.End()

	// ensure context has a deadline
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
	}

	// create request with context
	urlStr := fmt.Sprintf("http://api.weatherapi.com/v1/current.json?key=%s&q=%s", r.ApiKey, neturl.QueryEscape(city))

	// create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", urlStr, nil)
	if err != nil {
		return 0, fmt.Errorf("creating request: %w", err)
	}

	// perform the HTTP request
	resp, err := r.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	// handle non-200 responses
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("weatherapi error: status=%d body=%s", resp.StatusCode, string(body))
	}

	// decode the response
	var data WeatherAPIResponse

	// read and decode response body
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, fmt.Errorf("decode error: %w", err)
	}

	return data.Current.TempC, nil
}