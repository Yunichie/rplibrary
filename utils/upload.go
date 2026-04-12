package utils

import (
	"fmt"
	"mime/multipart"
	"os"

	"github.com/gabriel-vasile/mimetype"
	"github.com/google/uuid"
)

var allowedMIMETypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

const (
	MaxAvatarSize = 2 << 20
	MaxCoverSize  = 5 << 20
)

func ValidateImageContent(file *multipart.FileHeader) (detectedMIME string, err error) {
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("cannot open file")
	}
	defer src.Close()

	buffer := make([]byte, 4096)
	if _, err := src.Read(buffer); err != nil {
		return "", fmt.Errorf("cannot read file")
	}

	mtype := mimetype.Detect(buffer)

	if _, ok := allowedMIMETypes[mtype.String()]; !ok {
		return "", fmt.Errorf("invalid file type: %s (only JPEG, PNG, WebP allowed)", mtype.String())
	}

	return mtype.String(), nil
}

func ValidateFileSize(file *multipart.FileHeader, maxSize int64) error {
	if file.Size > maxSize {
		return fmt.Errorf("file size %d bytes exceeds the limit of %d bytes", file.Size, maxSize)
	}
	return nil
}

func SaveUploadedFile(file *multipart.FileHeader, folder string, detectedMIME string) (string, error) {
	ext, ok := allowedMIMETypes[detectedMIME]
	if !ok {
		return "", fmt.Errorf("unsupported MIME type: %s", detectedMIME)
	}

	dir := fmt.Sprintf("uploads/%s", folder)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return "", err
	}

	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	savePath := fmt.Sprintf("%s/%s", dir, filename)

	return savePath, nil
}
