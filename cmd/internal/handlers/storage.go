// Package handlers faz alguma coisa
package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"

	"hello-aws/cmd/internal/storage"
)

// estruturas de resposta

type ListResponse struct {
	Images []string `json:"images"`
}
type SimpleResponse struct {
	Message string `json:"message"`
}

// constantes para upload
const (
	MaxUploadSize = 10 << 20 // isso da 5 megabytes
	SniffLen      = 512      // numero necessario de bytes para ler o tipo do arquivo
)

// StorageHandler lida com upload e listagem de arquivos
type StorageHandler struct {
	Uploader      storage.StorageService
	AllowedTypes  map[string]bool
	FormFieldName string
}

// NewStorageHandler cria um novo StorageHandler
func NewStorageHandler(uploader storage.StorageService) *StorageHandler {
	return &StorageHandler{
		Uploader:      uploader,
		FormFieldName: "image",
		AllowedTypes: map[string]bool{
			"image/png":  true,
			"image/jpeg": true,
			"image/jpg":  true,
		},
	}
}

// HandleList lida com listagem de arquivos
func (h *StorageHandler) HandleList(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// obterm urls pré-assinadas
	files, err := h.Uploader.GetPresignedURLs()
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	// responde com a lista de urls
	response := ListResponse{
		Images: files,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// HandleUpload lida com upload de arquivos
func (h *StorageHandler) HandleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// limitar tamanho do body
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadSize)
	if err := r.ParseMultipartForm(MaxUploadSize); err != nil {
		http.Error(w, "File too big or invalid format", http.StatusBadRequest)
		return
	}
	// extrai arquivo
	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Error retrieving file", http.StatusBadRequest)
		return
	}
	// garante fechamento do arquivo
	defer func() {
		if err := file.Close(); err != nil {
			log.Printf("failed to close file: %v", err)
		}
	}()
	// valida tipo do arquivo
	ft, err := h.validateFileType(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// faz upload no bucket
	if err := h.Uploader.UploadFile(file, header.Filename, ft); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	// responde sucesso
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	response := SimpleResponse{
		Message: "File uploaded successfully",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// funcção para validar tipo do arquivo
func (h *StorageHandler) validateFileType(file multipart.File) (string, error) {
	buffer := make([]byte, SniffLen)
	// ler primeiros bytes do arquivo
	if _, err := file.Read(buffer); err != nil {
		return "", fmt.Errorf("failed to read file header")
	}
	// resetar ponteiro do arquivo
	if _, err := file.Seek(0, 0); err != nil {
		return "", fmt.Errorf("failed to reset file pointer")
	}
	// detectar tipo do arquivo
	contentType := http.DetectContentType(buffer)
	// verificar se tipo é permitido
	if !h.AllowedTypes[contentType] {
		return "", fmt.Errorf("file type '%s' not allowed", contentType)
	}

	return contentType, nil
}
