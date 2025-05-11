package database

import (
	"context"
	"log"
	"time"

	"github.com/visakm/database/config"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDB connection variables
var (
	Client *mongo.Client
	Ctx    context.Context
	cancel context.CancelFunc
)

var MongoDBURI, MongoDBName = config.LoadMongoDbConfig()

// Connect establishes a connection to MongoDB
func Connect() {

	// Use the SetServerAPIOptions() method to set the Stable API version to 1
	serverAPI := options.ServerAPI(options.ServerAPIVersion1).SetStrict(true).SetDeprecationErrors(true)

	// Set client options
	clientOptions := options.Client().ApplyURI(MongoDBURI).SetServerAPIOptions(serverAPI)

	// Connect to MongoDB
	Ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	var err error

	Client, err = mongo.Connect(Ctx, clientOptions)

	if err != nil {
		log.Fatal(err)
	}
	// Check the connection
	err = Client.Ping(Ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to MongoDB!")
}

// Disconnect closes the MongoDB connection
func Disconnect() {
	if cancel != nil {
		cancel()
	}
	if Client != nil {
		err := Client.Disconnect(Ctx)
		if err != nil {
			log.Fatal(err)
		}
		log.Println("Connection to MongoDB closed.")
	}
}

func GetMirrorMapDB() *mongo.Database {
	return Client.Database(MongoDBName)
}

func GenerateContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}
