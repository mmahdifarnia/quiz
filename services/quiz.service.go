package services

import (
	"context"

	"github.com/visakm/archetype/config"
	"github.com/visakm/archetype/models"
	"github.com/visakm/minio"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type QuizService struct {
	QuizColl        *mongo.Collection
	TakeQuizService *TakeQuizService
	ScoreService    *ScoreService
	MinioService    *minio.MinioService
}

func NewQuizService(db *mongo.Database, minioService *minio.MinioService) *QuizService {
	paramsService := NewQuizParamsService(db)
	scoreService := NewScoreService(paramsService)
	resultService := NewResultService(db, scoreService)
	takeQuizService := NewTakeQuizService(db, resultService, minioService)

	return &QuizService{
		QuizColl:        db.Collection(config.APP_CONFIG.MONGO_QUIZ_COLL),
		TakeQuizService: takeQuizService,
		ScoreService:    scoreService,
		MinioService:    minioService,
	}
}

func (s *QuizService) GetActiveQuiz(ctx context.Context) (*models.QuizBS, error) {
	quiz := &models.QuizBS{}
	err := s.QuizColl.FindOne(ctx, bson.M{"active": true}).Decode(quiz)

	if err != nil {
		return nil, err
	}
	return quiz, nil
}
