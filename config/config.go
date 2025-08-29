package config

import (
	"fmt"
	"log"
	"net/url"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	APP_ENV                    string `envconfig:"APP_ENV" default:"development"`
	APP_NAME                   string `envconfig:"APP_NAME" default:"api-gateway"`
	GRPC_TLS                   bool   `envconfig:"GRPC_TLS" default:"false"`
	GRPC_ARCHETYPE_SERVER_ADDR string `envconfig:"GRPC_ARCHETYPE_SERVER_ADDR" default:"localhost:50052"`
	GRPC_AAA_SERVER_ADDR       string `envconfig:"GRPC_AAA_SERVER_ADDR" default:"localhost:50051"`
	GRPC_SERVER_CERT_FILE      string `envconfig:"GRPC_SERVER_CERT_FILE" default:"/home/mahdi/Projects/Mirror-Map/Backend/certs/server_cert.pem"`
	GRPC_SERVER_KEY_FILE       string `envconfig:"GRPC_SERVER_KEY_FILE" default:"/home/mahdi/Projects/Mirror-Map/Backend/certs/server_key.pem"`
	GRPC_CA_FILE               string `envconfig:"GRPC_CA_FILE" default:"/home/mahdi/Projects/Mirror-Map/Backend/certs/ca_cert.pem"`
	MINIO_ENDPOINT             string `envconfig:"MINIO_ENDPOINT" default:"localhost:9000"`
	MINIO_ROOT_USER            string `envconfig:"MINIO_ROOT_USER" default:"minioadmin"`
	MINIO_ROOT_PASSWORD        string `envconfig:"MINIO_ROOT_PASSWORD" default:"minioadmin"`
	MINIO_USE_SSL              bool   `envconfig:"MINIO_USE_SSL" default:"false"`
	MINIO_REGION               string `envconfig:"MINIO_REGION" default:"us-east-1"`
	MINIO_QUIZ_RESULT_BUCKET   string `envconfig:"MINIO_QUIZ_RESULT_BUCKET" default:"quiz-result"`
	MINIO_PUBLIC_URL           string `envconfig:"MINIO_PUBLIC_URL" default:"https://archetype_ms.visakm.com"`
	MONGODB_ARCHETYPE_COLL     string `envconfig:"MONGODB_ARCHETYPE_COLL" default:"archetypes"`
	MONGODB_QUIZ_COLL          string `envconfig:"MONGODB_QUIZ_COLL" default:"quizzes"`
	MONGODB_QUIZ_PARAMS_COLL   string `envconfig:"MONGODB_QUIZ_PARAMS_COLL" default:"quiz_params"`
	MONGODB_TAKE_QUIZ_COLL     string `envconfig:"MONGODB_TAKE_QUIZ_COLL" default:"take_quizzes"`
	MONGODB_MODE_COLL          string `envconfig:"MONGODB_MODE_COLL" default:"modes"`
	MONGODB_ARCHETYPE_DB       string `envconfig:"MONGODB_ARCHETYPE_DB" default:"archetype_db"`
	MONGODB_URI                string `envconfig:"MONGODB_URI" default:"mongodb://localhost:27017"`
	RABBITMQ_URL               string `envconfig:"RABBITMQ_URL" default:"amqp://guest:guest@localhost:5672/"`
	RABBITMQ_USER              string `envconfig:"RABBITMQ_USER" default:"guest"`
	RABBITMQ_PASSWORD          string `envconfig:"RABBITMQ_PASSWORD" default:"guest"`
	RABBITMQ_HOST              string `envconfig:"RABBITMQ_HOST" default:"localhost"`
	RABBITMQ_PORT              string `envconfig:"RABBITMQ_PORT" default:"5672"`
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

	// If RABBITMQ_URL is not set but individual components are, construct the URL
	if APP_CONFIG.RABBITMQ_URL == "amqp://guest:guest@localhost:5672/" &&
		(APP_CONFIG.RABBITMQ_USER != "guest" || APP_CONFIG.RABBITMQ_PASSWORD != "guest" ||
			APP_CONFIG.RABBITMQ_HOST != "localhost" || APP_CONFIG.RABBITMQ_PORT != "5672") {

		// URL encode the password to handle special characters
		encodedPassword := url.QueryEscape(APP_CONFIG.RABBITMQ_PASSWORD)

		APP_CONFIG.RABBITMQ_URL = fmt.Sprintf("amqp://%s:%s@%s:%s/",
			APP_CONFIG.RABBITMQ_USER,
			encodedPassword,
			APP_CONFIG.RABBITMQ_HOST,
			APP_CONFIG.RABBITMQ_PORT,
		)
	}
}
