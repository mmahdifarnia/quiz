package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadMongoDbConfig() (string, string) {
	// Look for .env file in the database directory
	err := godotenv.Load("./shared/database/.env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	MongoDBURI := os.Getenv("MONGODB_URI")
	MongoDBName := os.Getenv("MONGODB_NAME")

	// Validate required environment variables
	if MongoDBURI == "" {
		log.Fatal("Missing required MongoDB environment variables")
	}

	return MongoDBURI, MongoDBName
}
