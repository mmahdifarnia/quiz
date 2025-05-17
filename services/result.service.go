package services

import (
	"context"

	"github.com/visakm/archetype/graph/models"
	"github.com/visakm/archetype/types"
	"go.mongodb.org/mongo-driver/mongo"
)

type ResultService struct {
	TakeQuizColl  *mongo.Collection
	ArchetypeColl *mongo.Collection
	ModeColl      *mongo.Collection
	ScoreService  *ScoreService
}

func NewResultService(db *mongo.Database, scoreService *ScoreService) *ResultService {
	return &ResultService{
		TakeQuizColl:  db.Collection(types.TakeQuizColl),
		ArchetypeColl: db.Collection(types.ArchetypeColl),
		ModeColl:      db.Collection(types.ModeColl),
		ScoreService:  scoreService,
	}
}

func (s *ResultService) MakeResult(ctx context.Context, options ArchetypeIntensityMap) (*models.Result, error) {

	scores, err := s.ScoreService.ScoreArchetypes(ctx, options)

	if err != nil {
		return nil, err
	}
	//TODO add mode for results

	result := &models.Result{
		Scores: scores,
	}

	return result, nil
}
