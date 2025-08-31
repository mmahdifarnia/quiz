package seeds

import (
	"context"
	"time"

	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"

	"go.mongodb.org/mongo-driver/mongo"
)

func getParamsData() interface{} {
	now := time.Now()

	return models.QuizParamsBS{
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
	collection := db.Collection(config.APP_CONFIG.MONGODB_QUIZ_PARAMS_COLL)

	params := getParamsData()
	_, err := collection.InsertOne(context.TODO(), params)

	if err != nil {
		return err
	}

	return nil
}
