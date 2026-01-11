package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/config"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/infra/repository"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/infra/web"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/pkg/telemetry"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-b/internal/usecase"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	// load environment (local .env will be loaded by LoadConfig)
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("error loading config: %v", err)
	}

	// initialize telemetry
	shutdown, err := telemetry.InitTracer("service-b", cfg.OTLPEndpoint)
	if err != nil {
		log.Printf("warning: telemetry init failed: %v", err)
		shutdown = func(context.Context) error { return nil }
	}
	defer shutdown(context.Background())

	// setup HTTP server and routes
	httpClient := &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}

	// initialize repositories
	repoCep := repository.NewViaCepRepositoryWithHTTP(httpClient)

	// initialize weather repository with injected HTTP client
	repoWeather := repository.NewWeatherAPIRepositoryWithHTTP(os.Getenv("WEATHER_API_KEY"), httpClient)

	// initialize use case and handler
	uc := usecase.NewGetWeatherUseCase(repoCep, repoWeather)

	// register controller with OpenTelemetry instrumentation
	controller := web.NewWeatherController(uc)
	http.Handle("/weather", otelhttp.NewHandler(controller, "GET /weather"))

	srv := &http.Server{
		Addr: ":" + cfg.HTTPPort,
		Handler: nil,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// start server in a goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen error: %v", err)
		}
	}()

	// wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down service-b...")

	// create context with timeout for shutdown
	ctxShutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// shutdown HTTP server
	if err := srv.Shutdown(ctxShutdown); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	// shutdown telemetry
	if err := shutdown(ctxShutdown); err != nil {
		log.Printf("error shutting down telemetry: %v", err)
	}

	log.Println("service-b exited properly")
}