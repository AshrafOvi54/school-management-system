package utils

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
)

const MaxUploadSizeBytes = 3 << 20 // Maximum 3MB upload size

var allowedImageExt = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
}

var allowedImageMIME = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// ValidateImageUpload checks the file extension, size, and contents before accepting an image.
func ValidateImageUpload(filename string, size int64, headerBytes []byte) (string, error) {
	if size <= 0 {
		return "", errors.New("uploaded file is empty")
	}
	if size > MaxUploadSizeBytes {
		return "", errors.New("image size must be 3MB or less")
	}

	ext := strings.ToLower(filepath.Ext(filename))
	if !allowedImageExt[ext] {
		return "", errors.New("only .jpg, .jpeg, .png, and .webp images are allowed")
	}

	detectedMIME := http.DetectContentType(headerBytes)
	if !allowedImageMIME[detectedMIME] {
		return "", errors.New("file content is not a valid image")
	}

	return ext, nil
}

// GenerateSafeUploadFilename gives an uploaded image a unique, safe filename.
func GenerateSafeUploadFilename(ext string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf) + ext, nil
}
