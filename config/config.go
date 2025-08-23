package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	APP_ENV                    string `envconfig:"APP_ENV" default:"development"`
	APP_NAME                   string `envconfig:"APP_NAME" default:"api-gateway"`
	GRPC_TLS                   bool   `envconfig:"GRPC_TLS" default:"false"`
	GRPC_ARCHETYPE_SERVER_ADDR string `envconfig:"GRPC_ARCHETYPE_SERVER_ADDR" default:"localhost:50052"`
	GRPC_AAA_SERVER_ADDR       string `envconfig:"GRPC_AAA_SERVER_ADDR" default:"localhost:50051"`
	MINIO_QUIZ_RESULT_BUCKET   string `envconfig:"MINIO_QUIZ_RESULT_BUCKET" default:"quiz-result"`
	MINIO_PUBLIC_URL           string `envconfig:"MINIO_PUBLIC_URL" default:"https://archetype_ms.visakm.com"`
	MONGO_ARCHETYPE_COLL       string `envconfig:"MONGO_ARCHETYPE_COLL" default:"archetypes"`
	MONGO_QUIZ_COLL            string `envconfig:"MONGO_QUIZ_COLL" default:"quizzes"`
	MONGO_QUIZ_PARAMS_COLL     string `envconfig:"MONGO_QUIZ_PARAMS_COLL" default:"quiz_params"`
	MONGO_TAKE_QUIZ_COLL       string `envconfig:"MONGO_TAKE_QUIZ_COLL" default:"take_quizzes"`
	MONGO_MODE_COLL            string `envconfig:"MONGO_MODE_COLL" default:"modes"`
	MONGO_MIRROR_MAP_DB        string `envconfig:"MONGO_MIRROR_MAP_DB" default:"mirror_map_db"`
	RABBITMQ_URL               string `envconfig:"RABBITMQ_URL" default:"amqp://guest:guest@localhost:5672/"`
}

var APP_CONFIG Config

func InitializeEnviroment() {
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatal("Error loading archetype .env file")
	}

	err = envconfig.Process("", &APP_CONFIG)
	if err != nil {
		log.Fatal("Error processing environment variables:", err)
	}
}
