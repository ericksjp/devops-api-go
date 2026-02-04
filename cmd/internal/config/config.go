// Package config handles loading and validating environment variables for the application.
package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type EnvValues struct {
	S3BucketName     string
	S3PublicEndpoint string
	ServerPort       string
	AppEnv           string
	AwsRegion        string
	MinioEndpoint    string
	MinioAccessKey   string
	MinioSecretKey   string
}

var prodEnvs = []string{
	"APP_ENV",
	"PORT",
	"AWS_REGION",
	"S3_BUCKET_NAME",
	"S3_PUBLIC_ENDPOINT",
}

var localEnvs = []string{
	"MINIO_ENDPOINT",
	"MINIO_ACCESS_KEY",
	"MINIO_SECRET_KEY",
}

func Load() (*EnvValues, error) {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, proceeding with system environment variables")
	}

	missing := validateEnvVars(prodEnvs...)
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required envs: %v", missing)
	}

	if os.Getenv("APP_ENV") == "local" {
		missing = validateEnvVars(localEnvs...)
		if len(missing) > 0 {
			return nil, fmt.Errorf("missing required envs for local: %v", missing)
		}
	}

	cfg := &EnvValues{
		S3BucketName:     os.Getenv("S3_BUCKET_NAME"),
		S3PublicEndpoint: os.Getenv("S3_PUBLIC_ENDPOINT"),
		ServerPort:       os.Getenv("PORT"),
		AppEnv:           os.Getenv("APP_ENV"),
		AwsRegion:        os.Getenv("AWS_REGION"),
		MinioEndpoint:    os.Getenv("MINIO_ENDPOINT"),
		MinioAccessKey:   os.Getenv("MINIO_ACCESS_KEY"),
		MinioSecretKey:   os.Getenv("MINIO_SECRET_KEY"),
	}

	return cfg, nil
}

func validateEnvVars(vars ...string) []string {
	var missing []string

	for _, v := range vars {
		if os.Getenv(v) == "" {
			missing = append(missing, v)
		}
	}

	return missing
}
