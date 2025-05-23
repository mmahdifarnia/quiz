package object

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MinioConfig holds configuration for MinIO client
type MinioConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	UseSSL          bool
	Region          string
}

func initMinio(ctx context.Context, client *minio.Client, bucketNames []string) error {
	for _, bucketName := range bucketNames {
		exists, err := client.BucketExists(ctx, bucketName)
		if err != nil {
			return err
		}
		if !exists {
			err = client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{
				Region: "",
			})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// NewMinioClient initializes and returns a MinIO client using config from environment variables
func NewMinioClient(bucketNames []string) (*minio.Client, error) {
	err := godotenv.Load("./shared/object/.env")

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	config := MinioConfig{
		Endpoint:        os.Getenv("MINIO_ENDPOINT"),
		AccessKeyID:     os.Getenv("MINIO_ROOT_USER"),
		SecretAccessKey: os.Getenv("MINIO_ROOT_PASSWORD"),
		UseSSL:          os.Getenv("MINIO_USE_SSL") == "true",
		Region:          os.Getenv("MINIO_REGION"),
	}

	minioClient, err := minio.New(config.Endpoint, &minio.Options{
		Creds:      credentials.NewStaticV4(config.AccessKeyID, config.SecretAccessKey, ""),
		Secure:     config.UseSSL,
		Region:     config.Region,
	})

	if err != nil {
		return nil, err
	}

	
	err = initMinio(context.Background(), minioClient, bucketNames)
	if err != nil {
		return nil, err
	}

	return minioClient, nil
}
