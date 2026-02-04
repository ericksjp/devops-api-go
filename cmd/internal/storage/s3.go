package storage

import (
	"context"
	"fmt"
	"log"
	"mime/multipart"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3StorageHandler struct {
	Client     *s3.Client
	BucketName string
	Endpoint   string
}

// UploadFile adiciona um arquivo ao bucket S3 especificado
func (s *S3StorageHandler) UploadFile(file multipart.File, filename string, filetype string) error {
	_, err := s.Client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket:      aws.String(s.BucketName),
		Key:         aws.String(filename),
		Body:        file,
		ContentType: &filetype,
	})
	if err != nil {
		return fmt.Errorf("failed to upload to S3: %w", err)
	}

	log.Printf("Successfully uploaded %s to bucket %s\n", filename, s.BucketName)
	return nil
}

// GetPresignedURLs retorna uma lista de URLs pré-assinadas para todos os objetos no bucket S3
func (s *S3StorageHandler) GetPresignedURLs() ([]string, error) {
	var urls []string

	// paginador para listar objetos no bucket
	paginator := s3.NewListObjectsV2Paginator(s.Client, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.BucketName),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(context.TODO())
		if err != nil {
			return nil, fmt.Errorf("failed to list objects: %w", err)
		}

		for _, obj := range page.Contents {
			url := fmt.Sprintf("%s/%s", s.Endpoint, *obj.Key)
			urls = append(urls, url)
		}
	}

	return urls, nil
}
