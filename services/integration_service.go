package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go-microservice/utils"
)

type IntegrationService struct {
	minioClient *minio.Client
	bucketName  string
}

func NewIntegrationService(endpoint, accessKey, secretKey, bucketName string, useSSL bool) (*IntegrationService, error) {
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	service := &IntegrationService{
		minioClient: minioClient,
		bucketName:  bucketName,
	}

	// Создаем bucket если его нет
	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
		utils.LogInfo(fmt.Sprintf("Bucket '%s' created successfully", bucketName))
	}

	return service, nil
}

// SaveToS3 сохраняет данные в S3-совместимое хранилище асинхронно
func (s *IntegrationService) SaveToS3(key string, data interface{}) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		jsonData, err := json.Marshal(data)
		if err != nil {
			utils.HandleError(err, fmt.Sprintf("SaveToS3: marshaling data for key %s", key))
			return
		}

		reader := bytes.NewReader(jsonData)
		_, err = s.minioClient.PutObject(ctx, s.bucketName, key, reader, int64(len(jsonData)), minio.PutObjectOptions{
			ContentType: "application/json",
		})
		if err != nil {
			utils.HandleError(err, fmt.Sprintf("SaveToS3: uploading to key %s", key))
			return
		}

		utils.LogInfo(fmt.Sprintf("Data saved to S3: %s/%s", s.bucketName, key))
	}()
}

// GetFromS3 получает данные из S3-совместимого хранилища
func (s *IntegrationService) GetFromS3(key string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	object, err := s.minioClient.GetObject(ctx, s.bucketName, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get object: %w", err)
	}
	defer object.Close()

	data, err := io.ReadAll(object)
	if err != nil {
		return nil, fmt.Errorf("failed to read object: %w", err)
	}

	return data, nil
}

