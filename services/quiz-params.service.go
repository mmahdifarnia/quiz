package services

import (
	"context"

	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type QuizParamsService struct {
	ParamsColl *mongo.Collection
}

// NewQuizParamsService creates a new QuizParamsService with the given MongoDB database.
func NewQuizParamsService(db *mongo.Database) *QuizParamsService {
	return &QuizParamsService{
		ParamsColl: db.Collection(config.APP_CONFIG.MONGODB_QUIZ_PARAMS_COLL),
	}
}

func (s *QuizParamsService) GetActiveParams(ctx context.Context) (*models.QuizParamsBS, error) {
	paramsFilter := bson.M{"active": true}
	paramsOpts := options.FindOne().SetSort(bson.M{"created_at": -1}) // Get the most recent active params

	var params models.QuizParamsBS
	err := s.ParamsColl.FindOne(ctx, paramsFilter, paramsOpts).Decode(&params)
	if err != nil {
		return nil, err
	}
	return &params, nil
}
