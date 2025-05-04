package archetype_database

import (
	"context"
	"log"
	"time"

	"github.com/visakm/archetype_database/config"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDB connection variables
var (
	Client     *mongo.Client
	TodosCollection *mongo.Collection
	ctx        context.Context
	cancel     context.CancelFunc
)

// Todo represents a todo item in MongoDB
type Todo struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Title       string             `bson:"title" json:"title"`
	Description string             `bson:"description" json:"description"`
	Completed   bool               `bson:"completed" json:"completed"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}

// Connect establishes a connection to MongoDB
func Connect() {

	// Use the SetServerAPIOptions() method to set the Stable API version to 1
	serverAPI := options.ServerAPI(options.ServerAPIVersion1).SetStrict(true).SetDeprecationErrors(true)

	MongoDBURI, _ := config.LoadMongoDbConfig()
	// Set client options
	clientOptions := options.Client().ApplyURI(MongoDBURI).SetServerAPIOptions(serverAPI)

	// Connect to MongoDB
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	var err error
	
	Client, err = mongo.Connect(ctx, clientOptions)

	if err != nil {
		log.Fatal(err)
	}
	// Check the connection
	err = Client.Ping(ctx, nil)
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
		err := Client.Disconnect(ctx)
		if err != nil {
			log.Fatal(err)
		}
		log.Println("Connection to MongoDB closed.")
	}
}