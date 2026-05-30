package utils

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

func ParseDate(dateStr string) *time.Time {
	if dateStr == "" {
		return nil
	}
	formats := []string{
		"2006-01-02",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05-07:00",
	}
	for _, f := range formats {
		t, err := time.Parse(f, dateStr)
		if err == nil {
			return &t
		}
	}
	return nil
}

func SaveUploadedFile(file *multipart.FileHeader, dir string) (string, error) {
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}

	dirPath := filepath.Join(uploadDir, dir)
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return "", err
	}

	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%s%s", time.Now().Format("20060102150405"), ext)
	fullPath := filepath.Join(dirPath, filename)

	if err := saveFile(file, fullPath); err != nil {
		return "", err
	}

	return fmt.Sprintf("/uploads/%s/%s", dir, filename), nil
}

func saveFile(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	buf := make([]byte, 1024*1024)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			dstFile.Write(buf[:n])
		}
		if err != nil {
			break
		}
	}
	return nil
}
