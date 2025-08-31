package seeds

import (
	"context"
	"fmt"
	"log"
	"sync"

	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"
	mongoClient "gitlab.testiny.ir/mirror-map/backend/mongo"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ArchetypeNameToIDMap is a type that maps archetype names to their corresponding ObjectIDs
type ArchetypeNameToIDMap map[models.ArchetypeNameBS]primitive.ObjectID

func init() {
	config.InitializeEnviroment()
}

func Seed() {
	// Load configuration
	client := mongoClient.Connect(config.APP_CONFIG.MONGODB_URI)

	defer client.Disconnect(context.Background())
	db := client.Database(config.APP_CONFIG.MONGODB_ARCHETYPE_DB)

	// Run seed functions
	// Create a channel to collect errors from goroutines
	errChan := make(chan error, 3)

	// Create a WaitGroup to wait for all goroutines to complete
	var wg sync.WaitGroup
	wg.Add(4)

	archetypeNameToIDMap := make(chan ArchetypeNameToIDMap, 7)

	// Seed archetypes in a goroutine
	go func() {
		defer wg.Done()
		defer close(archetypeNameToIDMap)
		fmt.Println("Seeding archetypes...")
		if err := seedArchetypes(db, archetypeNameToIDMap); err != nil {
			errChan <- fmt.Errorf("failed to seed archetypes: %v", err)
			return
		}
		fmt.Println("Archetypes seeded successfully!")
	}()

	// Seed quiz in a goroutine
	go func() {
		defer wg.Done()
		fmt.Println("Seeding quiz...")
		if err := seedQuiz(db); err != nil {
			errChan <- fmt.Errorf("failed to seed quiz: %v", err)
			return
		}
		fmt.Println("Quiz seeded successfully!")
	}()

	// Seed mode in a goroutine
	go func() {
		defer wg.Done()
		fmt.Println("Seeding modes...")
		if err := seedModes(db, archetypeNameToIDMap); err != nil {
			errChan <- fmt.Errorf("failed to seed modes: %v", err)
			return
		}
		fmt.Println("Modes seeded successfully!")
	}()

	go func() {
		defer wg.Done()
		fmt.Println("Seeding params...")
		if err := seedParams(db); err != nil {
			errChan <- fmt.Errorf("failed to seed params: %v", err)
			return
		}
		fmt.Println("Params seeded successfully!")
	}()

	// Wait for all goroutines to complete
	go func() {
		wg.Wait()
		close(errChan)
	}()

	// Check for any errors
	for err := range errChan {
		log.Fatalf("%v", err)
	}
}
