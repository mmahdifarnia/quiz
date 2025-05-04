package service

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	database "github.com/visakm/archetype_database"
)

// Archetype represents the archetype entity
type Archetype struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name        string             `bson:"name" json:"name"`
	Description string             `bson:"description" json:"description"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}

// ArchetypeService provides CRUD operations for Archetype
type ArchetypeService struct {
	collection *mongo.Collection
}

// NewArchetypeService creates a new ArchetypeService
func NewArchetypeService() *ArchetypeService {
	// Use a collection named "archetypes"
	coll := database.Client.Database("test").Collection("archetypes")
	return &ArchetypeService{collection: coll}
}

// CreateArchetype inserts a new archetype into the database
func (s *ArchetypeService) CreateArchetype(ctx context.Context, archetype *Archetype) (*Archetype, error) {
	now := time.Now()
	archetype.ID = primitive.NewObjectID()
	archetype.CreatedAt = now
	archetype.UpdatedAt = now

	_, err := s.collection.InsertOne(ctx, archetype)
	if err != nil {
		return nil, err
	}
	return archetype, nil
}

// GetArchetypeByID finds an archetype by its ID
func (s *ArchetypeService) GetArchetypeByID(ctx context.Context, id string) (*Archetype, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	var archetype Archetype
	err = s.collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&archetype)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &archetype, nil
}

// UpdateArchetype updates an existing archetype
// func (s *ArchetypeService) UpdateArchetype(ctx context.Context, id string, updateData map[string]interface{}) (*Archetype, error) {
// 	objID, err := primitive.ObjectIDFromHex(id)
// 	if err != nil {
// 		return nil, err
// 	}
// 	updateData["updated_at"] = time.Now()
// 	update := bson.M{"$set": updateData}
// 	res := s.collection.FindOneAndUpdate(ctx, bson.M{"_id": objID}, update, 
// 		&mongo.FindOneAndUpdateOptions{ReturnDocument: mongo.ReturnDocument(1)})
// 	var updated Archetype
// 	err = res.Decode(&updated)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return nil, nil
// 		}
// 		return nil, err
// 	}
// 	return &updated, nil
// }

// DeleteArchetype deletes an archetype by its ID
func (s *ArchetypeService) DeleteArchetype(ctx context.Context, id string) (bool, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return false, err
	}
	res, err := s.collection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return false, err
	}
	if res.DeletedCount == 0 {
		return false, nil
	}
	return true, nil
}

// ListArchetypes returns all archetypes
func (s *ArchetypeService) ListArchetypes(ctx context.Context) ([]*Archetype, error) {
	cursor, err := s.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var archetypes []*Archetype
	for cursor.Next(ctx) {
		var archetype Archetype
		if err := cursor.Decode(&archetype); err != nil {
			return nil, err
		}
		archetypes = append(archetypes, &archetype)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return archetypes, nil
}
