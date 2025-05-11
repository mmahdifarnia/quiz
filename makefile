.PHONY: seed tidy format format-check gqlgen run

run:
	go run .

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