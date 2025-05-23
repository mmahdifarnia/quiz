package services

import (
	"context"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/visakm/archetype/types"
	"github.com/visakm/object"
)

type FileService struct {
	minioClient *minio.Client
}

func NewFileService() (*FileService, error) {
	minioClient, err := object.NewMinioClient([]string{types.MINIO_QUIZ_RESULT_BUCKET})
	if err != nil {
		log.Printf("Error creating minio client: %v", err)
		return nil, err
	}

	return &FileService{
		minioClient: minioClient,
	}, nil
}

func (s *FileService) FUploadFile(ctx context.Context, objectName string, filePath string, bucketName string, userMetadata map[string]string) error {
	_, err := s.minioClient.FPutObject(ctx, bucketName, objectName, filePath, minio.PutObjectOptions{
		UserMetadata:       userMetadata,
		ContentType:        "application/pdf",
		ContentLanguage:    "en",
		ContentEncoding:    "gzip",
		ContentDisposition: "inline",
		CacheControl:       "max-age=31536000, public",
		StorageClass:       "STANDARD",
	})
	if err != nil {
		log.Printf("Error uploading file: %v", err)
		return err
	}
	return nil
}

func (s *FileService) GetFileURL(ctx context.Context, objectName string, bucketName string) (string, error) {
	url, err := s.minioClient.PresignedGetObject(ctx, bucketName, objectName, time.Hour*24, nil)
	if err != nil {
		log.Printf("Error getting file URL: %v", err)
		return "", err
	}
	return url.String(), nil
}
