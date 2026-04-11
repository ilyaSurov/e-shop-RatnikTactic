// internal/storage/local.go
package storage

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Local storage for images under "./uploads"
const uploadsDir = "uploads/products"

func InitUploadsDir() error {
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		return err
	}
	return nil
}

func SaveImage(r io.Reader, productID uint, filename string) (string, error) {
	// Папка /uploads/products/PRODUCT_ID/
	dir := filepath.Join(uploadsDir, strconv.FormatUint(uint64(productID), 10))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	// Генерим имя файла
	timestamp := time.Now().Unix()
	ext := filepath.Ext(filename)
	dest := filepath.Join(dir, strconv.FormatInt(timestamp, 10)+ext)

	out, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	defer out.Close()

	_, err = io.Copy(out, r)
	if err != nil {
		return "", err
	}

	// Возвращаем относительный путь, который пойдёт в Image.Src
	return filepath.Join("uploads", "products", strconv.FormatUint(uint64(productID), 10), filepath.Base(dest)), nil
}
