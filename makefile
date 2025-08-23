.PHONY: seed deps format  run dev  dev-tools 

run:
	go run .

dev:
	$(shell go env GOPATH)/bin/air -c .air.toml || $(MAKE) dev-tools

# Run air directly through go run, using it as a module dependency
dev-tools:
	go run -mod=mod github.com/air-verse/air@latest -c .air.toml


seed:
	# Create a temporary file and run it
	@echo 'package main; import "gitlab.testiny.ir/mirror-map/backend/archetype_ms/seeds"; func main() { seeds.Seed() }' > /tmp/seed_runner.go
	go run /tmp/seed_runner.go
	@rm /tmp/seed_runner.go

deps:
	go mod tidy

format:
	golangci-lint fmt

lint:
	golangci-lint run --fix
