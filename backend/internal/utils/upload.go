package utils

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
)

<<<<<<< HEAD
const MaxUploadSizeBytes = 3 << 20 // সর্বোচ্চ ৩ মেগাবাইট (3MB)
=======
const MaxUploadSizeBytes = 3 << 20 // Maximum 3MB upload size
>>>>>>> origin/main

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

<<<<<<< HEAD
// ValidateImageUpload ফাইলের এক্সটেনশন, সাইজ এবং আসল MIME বাইটস যাচাই করে (স্পুফড ফাইল ঠেকাতে)
=======
// ValidateImageUpload checks the file extension, size, and contents before accepting an image.
>>>>>>> origin/main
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

<<<<<<< HEAD
// GenerateSafeUploadFilename আপলোড করা ছবির জন্য র‍্যান্ডম ও নিরাপদ ফাইলনেম তৈরি করে
=======
// GenerateSafeUploadFilename gives an uploaded image a unique, safe filename.
>>>>>>> origin/main
func GenerateSafeUploadFilename(ext string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf) + ext, nil
}
