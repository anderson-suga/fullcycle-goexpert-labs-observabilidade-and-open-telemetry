.PHONY: test-service-a test-service-b

test-service-a:
	cd service-a && go test -v ./tests

test-service-b:
	cd service-b && go test -v ./tests

.PHONY: env-init env-show

env-init:
	@KEY="$(WEATHER_API_KEY)"; \
	if [ -z "$$KEY" ]; then printf "WEATHER_API_KEY: "; read KEY; fi; \
	if [ -z "$$KEY" ]; then echo "WEATHER_API_KEY is required"; exit 1; fi; \
	printf "WEATHER_API_KEY=%s\n" "$$KEY" > .env; \
	printf "WEATHER_API_KEY=%s\nPORT=8080\nSERVICE_B_URL=http://service-b:8081\nOTEL_EXPORTER_OTLP_ENDPOINT=otel-collector:4317\n" "$$KEY" > service-a/.env; \
	printf "WEATHER_API_KEY=%s\nPORT=8081\nSERVICE_A_URL=http://service-a:8080\nOTEL_EXPORTER_OTLP_ENDPOINT=otel-collector:4317\n" "$$KEY" > service-b/.env; \
	echo "Wrote .env files: .env, service-a/.env, service-b/.env"

env-show:
	@echo "---- .env ----"; cat .env || true; \
	echo "---- service-a/.env ----"; cat service-a/.env || true; \
	echo "---- service-b/.env ----"; cat service-b/.env || true;