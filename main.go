package main

import (
	"log"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/visakm/archetype/graph/server"
	"github.com/visakm/database"
)

func main() {

	// Initialize Fiber app
	app := fiber.New()

	// Add CORS middleware
	app.Use(cors.New())

	database.Connect()

	srv, sndBox := server.Server()
	// GraphQL endpoint
	app.All("/graphql", adaptor.HTTPHandler(srv))
	// Playground endpoint
	app.All("/playground", adaptor.HTTPHandler(sndBox))

	// Start server
	log.Fatal(app.Listen(":3000"))
}
