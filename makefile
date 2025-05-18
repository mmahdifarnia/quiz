.PHONY: seed tidy format format-check gqlgen run dev install-tools watch dev-tools mod-tidy

run:
	go run .

dev:
	$(shell go env GOPATH)/bin/air -c .air.toml || $(MAKE) dev-tools

# Run air directly through go run, using it as a module dependency
dev-tools:
	go run -mod=mod github.com/air-verse/air@latest -c .air.toml

# Fallback watch command that doesn't rely on Air
watch:
	@echo "Starting application in watch mode..."
	@echo "Press Ctrl+C to stop."
	@while true; do \
		go build -o ./tmp/main . && ./tmp/main & \
		PID=$$!; \
		echo "App running with PID: $$PID"; \
		inotifywait -r -e modify -e create -e delete -e move --exclude '(\.git|tmp|node_modules|\.air\.toml)' .; \
		echo "Change detected, rebuilding..."; \
		kill -9 $$PID 2>/dev/null || true; \
		sleep 1; \
	done

gqlgen:
	go run github.com/99designs/gqlgen generate

seed:
	# Create a temporary file and run it
	@echo 'package main; import "github.com/visakm/archetype/seeds"; func main() { seeds.Seed() }' > /tmp/seed_runner.go
	go run /tmp/seed_runner.go
	@rm /tmp/seed_runner.go

tidy:
	find . -name 'go.mod' -execdir go mod tidy \;

format:
	npx prettier --write '**/*.{json,yml,yaml,md}'
	gofmt -w .

format-check:
	npx prettier --check '**/*.{json,yml,yaml,md}'
	gofmt -l .