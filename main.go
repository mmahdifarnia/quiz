package main

import (
	"log"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	database "github.com/visakm/archetype_database"
	graphql "github.com/visakm/archetype_graphql"
)

func main() {

	// Initialize Fiber app
	app := fiber.New()

	// Add CORS middleware
	app.Use(cors.New())

	go database.Connect()

	srv,sndBox := graphql.Server()
	// GraphQL endpoint
	app.All("/graphql", adaptor.HTTPHandler(srv))
	// Playground endpoint
	app.All("/playground", adaptor.HTTPHandler(sndBox))

	// Start server
	log.Fatal(app.Listen(":3000"))
}