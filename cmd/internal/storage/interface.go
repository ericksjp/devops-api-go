// Package storage define a interface e implementações para upload de arquivos.
package storage

import (
	"mime/multipart"
)

type StorageService interface {
	UploadFile(file multipart.File, filename string, filetype string) error
	GetPresignedURLs() ([]string, error)
}
