# Full Cycle - Go Expert - Labs - Observability & Open Telemetry

This repository contains two example microservices (`service-a` and `service-b`) instrumented with OpenTelemetry, an OpenTelemetry Collector, and Zipkin for local trace visualization.

## Overview

- `service-a`: POST `/input` — accepts a CEP (zipcode) and calls `service-b`.
- `service-b`: GET `/?zipcode=...` — resolves location (ViaCEP) and fetches weather data.
- `service-b`: GET `/weather?zipcode=...` — resolves location (ViaCEP) and fetches weather data. Implemented by `service-b/internal/infra/web/WeatherController`.
- `otel-collector`: OpenTelemetry Collector that receives OTLP traces and forwards them to Zipkin (and a debug exporter).
- `zipkin`: Zipkin UI for trace inspection (http://localhost:9411).

## Project structure

```
service-a/
	Dockerfile
	go.mod
	cmd/server/main.go                    # service-a entrypoint
	internal/config/                      # configuration loader
	internal/pkg/telemetry/telemetry.go   # OpenTelemetry init (OTLP)
	internal/infra/web/                   # HTTP handlers/controllers
	internal/infra/client/                # HTTP client to call service-b
	internal/usecase/                     # business logic
	tests/                                # unit/handler tests

service-b/
	Dockerfile
	go.mod
	cmd/server/main.go                    # service-b entrypoint
	internal/config/                      # configuration loader
	internal/pkg/telemetry/telemetry.go   # OpenTelemetry init (OTLP)
	internal/infra/repository/            # external API repositories (ViaCEP, Weather API)
	internal/infra/web/                   # HTTP handlers
	internal/usecase/                     # business logic
	tests/                                # unit/handler tests

.docker/otel-collector-config.yaml        # Collector configuration
docker-compose.yml                        # Compose file to run Zipkin, collector and services
Makefile                                  # convenience targets (env-init, tests)
.env, service-a/.env, service-b/.env      # environment files
```

## Prerequisites

- Docker & Docker Compose
- Make (optional)
- Go (only to run tests locally)

## Environment variables

Only `WEATHER_API_KEY` is required. Other values have sensible defaults configured in `Makefile` and in the per-service `.env` files.

Files used for configuration:

- `.env` (root) — used by `docker-compose`
- `service-a/.env` — local variables for `service-a`
- `service-b/.env` — local variables for `service-b`

## Quickstart

1. Initialize environment files (recommended via Make):

```bash
make env-init WEATHER_API_KEY=your_api_key_here
```

Or run interactively:

```bash
make env-init
# you will be prompted for WEATHER_API_KEY
```

2. Start the stack:

```bash
docker compose up -d --build
```

3. Quick smoke test:

```bash
curl -X POST http://localhost:8080/input -H "Content-Type: application/json" -d '{"cep":"80250070"}'
```

4. Open Zipkin at http://localhost:9411 and search for `service-a` / `service-b`.

## Running tests

```bash
make test-service-a
make test-service-b
```

## Telemetry notes

- Traces are exported via OTLP gRPC to `otel-collector:4317` by default.
- The collector forwards traces to Zipkin for local inspection.

---

</br>

> This is a postgraduate degree challenge from [Full Cycle - Go Expert](https://goexpert.fullcycle.com.br/pos-goexpert/)
