package rpc

import (
	"context"
	"log"

	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/services"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
	"gitlab.testiny.ir/mirror-map/backend/minio"
	"go.mongodb.org/mongo-driver/mongo"
)

type archetypeMicroServer struct {
	archetype_pb.UnimplementedArchetypeMicroServer
	ArchetypeService *services.ArchetypeService
	QuizService      *services.QuizService
}

func NewArchetypeMicroServer(client *mongo.Client) *archetypeMicroServer {
	db := client.Database(config.APP_CONFIG.MONGODB_ARCHETYPE_DB)
	ctx := context.Background()
	minioService, err := minio.NewMinioService(
		ctx,
		config.APP_CONFIG.MINIO_QUIZ_RESULT_BUCKET,
		config.APP_CONFIG.MINIO_ENDPOINT,
		config.APP_CONFIG.MINIO_ROOT_USER,
		config.APP_CONFIG.MINIO_ROOT_PASSWORD,
		config.APP_CONFIG.MINIO_USE_SSL,
		config.APP_CONFIG.MINIO_REGION,
	)
	if err != nil {
		log.Fatalf("Failed to create file service: %v", err)
	}
	return &archetypeMicroServer{
		ArchetypeService: services.NewArchetypeService(db),
		QuizService:      services.NewQuizService(db, minioService),
	}
}
