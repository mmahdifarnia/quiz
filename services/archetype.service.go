package services

import (
	"context"

	"github.com/visakm/archetype/graph/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const archetypeCollection = "archetypes"

// ArchetypeService provides methods to interact with the archetype collection.
type ArchetypeService struct {
	Coll *mongo.Collection
}

// NewArchetypeService creates a new ArchetypeService with the given MongoDB collection.
func NewArchetypeService(db *mongo.Database) *ArchetypeService {
	return &ArchetypeService{
		Coll: db.Collection(archetypeCollection),
	}
}

// GetArchetypeByID finds an archetype by its ID.
func (s *ArchetypeService) GetArchetypeByID(ctx context.Context, id primitive.ObjectID) (*models.Archetype, error) {
	var archetype models.Archetype
	filter := bson.M{"_id": id}
	err := s.Coll.FindOne(ctx, filter).Decode(&archetype)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &archetype, nil
}

// ListArchetypes returns all archetypes.
func (s *ArchetypeService) ListArchetypes(ctx context.Context) ([]*models.ShortArchetype, error) {
	project := bson.M{
		"id":       1,
		"name":     1,
		"mantra":   1,
		"signs":    1,
		"planets":  1,
		"houses":   1,
		"glyph":    1,
		"language": 1,
	}

	cursor, err := s.Coll.Find(ctx, bson.M{}, options.Find().SetProjection(project))
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	var archetypes []*models.ShortArchetype
	for cursor.Next(ctx) {
		var archetype models.ShortArchetype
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
