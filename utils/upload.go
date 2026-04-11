package utils

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/gabriel-vasile/mimetype"
	"github.com/google/uuid"
)

var allowedMIMETypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

const (
	MaxAvatarSize = 2 << 20
	MaxCoverSize  = 5 << 20
)

func ValidateImageContent(file *multipart.FileHeader) error {
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("cannot open file")
	}
	defer src.Close()

	buffer := make([]byte, 512)
	if _, err := src.Read(buffer); err != nil {
		return fmt.Errorf("cannot read file")
	}

	mtype := mimetype.Detect(buffer)
	if !allowedMIMETypes[mtype.String()] {
		return fmt.Errorf("invalid file type: %s", mtype.String())
	}

	return nil
}

func ValidateFileSize(file *multipart.FileHeader, maxSize int64) error {
	if file.Size > maxSize {
		return fmt.Errorf("file size %d exceeds limit of %d bytes", file.Size, maxSize)
	}
	return nil
}

func SaveUploadedFile(file *multipart.FileHeader, folder string) (string, error) {
	dir := fmt.Sprintf("uploads/%s", folder)

	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return "", err
	}

	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	savePath := fmt.Sprintf("%s/%s", dir, filename)

	return savePath, nil
}

func AllowedImageType(filename string) bool {
	ext := filepath.Ext(filename)
	allowed := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
	}
	return allowed[ext]
}
