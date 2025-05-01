package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	mongodb "github.com/visakm/database"
)

// ... existing code ...

// Define a basic type for demonstration
	type Todo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

var todos []Todo

func main() {
	// Initialize Fiber app
	app := fiber.New()

	// Add CORS middleware
	app.Use(cors.New())

	mongodb.Connect()
	// GraphQL endpoint
	// app.Post("/graphql", func(c *fiber.Ctx) error {


	// })

	// Start server
	log.Fatal(app.Listen(":3000"))
}