package services

import (
	"context"

	"github.com/visakm/archetype/graph/models"
	"github.com/visakm/archetype/types"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type QuizService struct {
	QuizColl        *mongo.Collection
	TakeQuizService *TakeQuizService
	ScoreService    *ScoreService
}

func NewQuizService(db *mongo.Database) *QuizService {
	paramsService := NewQuizParamsService(db)
	scoreService := NewScoreService(paramsService)
	resultService := NewResultService(db, scoreService)
	takeQuizService := NewTakeQuizService(db, resultService)

	return &QuizService{
		QuizColl:        db.Collection(types.QuizColl),
		TakeQuizService: takeQuizService,
		ScoreService:    scoreService,
	}
}

func (s *QuizService) GetActiveQuiz(ctx context.Context) (*models.Quiz, error) {
	quiz := &models.Quiz{}
	err := s.QuizColl.FindOne(ctx, bson.M{"active": true}).Decode(quiz)

	if err != nil {
		return nil, err
	}
	return quiz, nil
}
