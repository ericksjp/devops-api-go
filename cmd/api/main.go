// Package api do something
package main

import (
	"encoding/json"
	"log"
	"net/http"

	"hello-aws/cmd/internal/config"
	"hello-aws/cmd/internal/handlers"
	"hello-aws/cmd/internal/infra"
	"hello-aws/cmd/internal/storage"
)

func main() {
	envs, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	client, err := infra.NewS3Client(envs)
	if err != nil {
		log.Fatalf("failed to create S3 client: %v", err)
	}

	handler := handlers.NewStorageHandler(&storage.S3StorageHandler{
		Client:     client,
		BucketName: envs.S3BucketName,
		Endpoint:   envs.S3PublicEndpoint,
	})

	// --- rota de health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	http.HandleFunc("/upload", handler.HandleUpload)
	http.HandleFunc("/images", handler.HandleList)

	port := ":" + envs.ServerPort

	log.Println("Server running on: ", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Printf("Error starting server: %s\n", err)
	}
}
