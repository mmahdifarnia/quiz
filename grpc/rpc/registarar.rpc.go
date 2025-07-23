package rpc

import (
	"log"

	"github.com/visakm/archetype/config"
	"github.com/visakm/archetype/services"
	"github.com/visakm/grpc/protobuf/archetype_pb"
	"github.com/visakm/minio"
	"go.mongodb.org/mongo-driver/mongo"
)

type archetypeMicroServer struct {
	archetype_pb.UnimplementedArchetypeMicroServer
	ArchetypeService *services.ArchetypeService
	QuizService      *services.QuizService
}

func NewArchetypeMicroServer(client *mongo.Client) *archetypeMicroServer {
	db := client.Database(config.APP_CONFIG.MONGO_MIRROR_MAP_DB)
	minioService, err := minio.NewMinioService(config.APP_CONFIG.MINIO_QUIZ_RESULT_BUCKET)
	if err != nil {
		log.Fatalf("Failed to create file service: %v", err)
	}
	return &archetypeMicroServer{
		ArchetypeService: services.NewArchetypeService(db),
		QuizService:      services.NewQuizService(db, minioService),
	}
}
