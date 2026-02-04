// Package infra fornece infraestrutura para interações com AWS S3 e MinIO
package infra

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	appconfig "hello-aws/cmd/internal/config"
)

// NewS3Client cria um cliente S3 configurado para AWS ou MinIO baseado na variável de ambiente APP_ENV
func NewS3Client(envs *appconfig.EnvValues) (*s3.Client, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(os.Getenv("AWS_REGION")),
	)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar config base: %w", err)
	}

	if envs.AppEnv == "local" {
		return createMinioClient(cfg)
	}

	return s3.NewFromConfig(cfg), nil
}

func createMinioClient(cfg aws.Config) (*s3.Client, error) {
	appKey := os.Getenv("MINIO_ACCESS_KEY")
	appSecret := os.Getenv("MINIO_SECRET_KEY")
	minioEndpoint := os.Getenv("MINIO_ENDPOINT")

	creds := credentials.NewStaticCredentialsProvider(appKey, appSecret, "")
	cfg.Credentials = aws.NewCredentialsCache(creds)

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(minioEndpoint)
		o.UsePathStyle = true
	})

	return client, nil
}
