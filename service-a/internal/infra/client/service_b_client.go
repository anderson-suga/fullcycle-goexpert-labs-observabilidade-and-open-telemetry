package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/config"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/entity"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type ServiceBClient struct {
	BaseURL string
	HTTPClient *http.Client
}

// NewServiceBClient creates a new ServiceBClient with default HTTP client instrumented with OpenTelemetry.
func NewServiceBClient(cfg *config.Config) *ServiceBClient {
	return NewServiceBClientWithHTTP(cfg, &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)})
}

// NewServiceBClientWithHTTP allows injecting a custom HTTP client (useful for tests).
func NewServiceBClientWithHTTP(cfg *config.Config, httpClient *http.Client) *ServiceBClient {
	if httpClient == nil {
		httpClient = &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}
	}
	return &ServiceBClient{
		BaseURL:    cfg.BaseURL,
		HTTPClient: httpClient,
	}
}

// GetWeather calls Service B to get weather information for the given zipcode.
func (c *ServiceBClient) GetWeather(ctx context.Context, zipcode *entity.Zipcode) (string, int, error) {
	url := fmt.Sprintf("%s/weather?zipcode=%s", c.BaseURL, zipcode.Value)

	// respect caller deadline; if none present, apply a sensible timeout
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
	}

	// create request with context
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)

	// perform the HTTP request
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", 500, err
	}
	defer resp.Body.Close()

	// read response body
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		// include body in error for richer diagnostics
		return string(body), resp.StatusCode, fmt.Errorf("service B error: %s", string(body))
	}

	return string(body), http.StatusOK, nil
}