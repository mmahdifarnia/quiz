package archetype_objectstorage

import (
	"os"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MinioConfig holds configuration for MinIO client
type MinioConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	UseSSL          bool
}

// NewMinioClient initializes and returns a MinIO client using config from environment variables
func NewMinioClient() (*minio.Client, error) {
	config := MinioConfig{
		Endpoint:        os.Getenv("./ObjectStorage/MINIO_ENDPOINT"),
		AccessKeyID:     os.Getenv("./ObjectStorage/MINIO_ACCESS_KEY"),
		SecretAccessKey: os.Getenv("./ObjectStorage/MINIO_SECRET_KEY"),
		UseSSL:          os.Getenv("./ObjectStorage/MINIO_USE_SSL") == "true",
	}
	return minio.New(config.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.AccessKeyID, config.SecretAccessKey, ""),
		Secure: config.UseSSL,
	})
} 