package resolvers

import (
	"context"

	"github.com/visakm/archetype/graph/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// GetArchetypeByID resolver
func (r *queryResolver) Archetype(ctx context.Context, id primitive.ObjectID) (*models.Archetype, error) {
	return r.ArchetypeService.GetArchetypeByID(ctx, id)
}

// ListArchetypes resolver
func (r *queryResolver) Archetypes(ctx context.Context) ([]*models.ShortArchetype, error) {
	return r.ArchetypeService.ListArchetypes(ctx)
}
