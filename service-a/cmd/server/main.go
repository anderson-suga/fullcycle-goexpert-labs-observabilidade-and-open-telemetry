package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/config"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/infra/client"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/infra/web"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/pkg/telemetry"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/usecase"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	// load environment (local .env will be loaded by LoadConfig)
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("error loading config: %v", err)
	}

	log.Printf("Starting service-a on port %s", cfg.HTTPPort)
    
	// initialize telemetry
	shutdown, err := telemetry.InitTracer("service-a", cfg.OTLPEndpoint)
	if err != nil {
		log.Printf("warning: telemetry init failed: %v", err)
		shutdown = func(context.Context) error { return nil }
	}

	// setup HTTP server and routes
	controller := web.NewInputController(usecase.NewProcessZipcodeUseCase(client.NewServiceBClient(cfg)))
	http.Handle("/input", otelhttp.NewHandler(controller, "POST /input"))

	// create HTTP server with timeouts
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
	
	log.Println("shutting down server...")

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

	log.Println("server exited properly")
}