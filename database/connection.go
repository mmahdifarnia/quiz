package database

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"github.com/visakm/database/config"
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

// FindAllTodos retrieves all todos from the database
func FindAllTodos() ([]Todo, error) {
	var todos []Todo
	cursor, err := TodosCollection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	
	for cursor.Next(ctx) {
		var todo Todo
		cursor.Decode(&todo)
		todos = append(todos, todo)
	}
	
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	
	if todos == nil {
		todos = []Todo{}
	}
	
	return todos, nil
}

// FindTodoByID finds a todo by its ID
func FindTodoByID(id string) (Todo, error) {
	var todo Todo
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return todo, err
	}
	
	err = TodosCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&todo)
	return todo, err
}

// CreateTodo creates a new todo
func CreateTodo(todo Todo) (Todo, error) {
	todo.CreatedAt = time.Now()
	todo.UpdatedAt = time.Now()
	
	result, err := TodosCollection.InsertOne(ctx, todo)
	if err != nil {
		return todo, err
	}
	
	todo.ID = result.InsertedID.(primitive.ObjectID)
	return todo, nil
}

// UpdateTodo updates an existing todo
func UpdateTodo(id string, update bson.M) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	
	update["updated_at"] = time.Now()
	_, err = TodosCollection.UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{"$set": update},
	)
	return err
}

// DeleteTodo deletes a todo
func DeleteTodo(id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	
	_, err = TodosCollection.DeleteOne(ctx, bson.M{"_id": objID})
	return err
} 