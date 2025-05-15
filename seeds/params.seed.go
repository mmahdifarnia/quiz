package seeds

import (
	"context"
	"time"

	"github.com/visakm/archetype/graph/models"
	"github.com/visakm/archetype/types"
	"go.mongodb.org/mongo-driver/mongo"
)

func getParamsData() interface{} {
	now := time.Now()

	return models.QuizParams{
		IntensityMax:    10,
		IntensityWeight: 1.2,
		CountWeight:     1.1,
		Exponent:        1.8,
		Jitter:          0.02,
		NoiseScale:      1e-3,
		Active:          true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

func seedParams(db *mongo.Database) error {
	collection := db.Collection(types.QuizParamsColl)

	params := getParamsData()
	_, err := collection.InsertOne(context.TODO(), params)

	if err != nil {
		return err
	}

	return nil
}
