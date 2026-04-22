// internal/storage/local.go
package storage

import (
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// uploadsRoot — абсолютный путь к корню каталога uploads (непустой после InitUploadsRoot).
var uploadsRoot string

func InitUploadsRoot(absUploadsDir string) error {
	uploadsRoot = filepath.Clean(absUploadsDir)
	if err := os.MkdirAll(filepath.Join(uploadsRoot, "products"), 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(uploadsRoot, "categories"), 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(uploadsRoot, "brands"), 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(uploadsRoot, "articles"), 0755); err != nil {
		return err
	}
	return nil
}

// UploadsRoot возвращает абсолютный путь к каталогу uploads (для Static в Gin).
func UploadsRoot() string {
	return uploadsRoot
}

func SaveImage(r io.Reader, productID uint, filename string) (string, error) {
	dir := filepath.Join(uploadsRoot, "products", strconv.FormatUint(uint64(productID), 10))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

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

	return webRelPath("products", strconv.FormatUint(uint64(productID), 10), filepath.Base(dest)), nil
}

func SaveCategoryImage(r io.Reader, categoryID uint, filename string) (string, error) {
	dir := filepath.Join(uploadsRoot, "categories", strconv.FormatUint(uint64(categoryID), 10))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	timestamp := time.Now().Unix()
	ext := filepath.Ext(filename)
	dest := filepath.Join(dir, strconv.FormatInt(timestamp, 10)+ext)

	out, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	defer out.Close()

	if _, err := io.Copy(out, r); err != nil {
		return "", err
	}

	return webRelPath("categories", strconv.FormatUint(uint64(categoryID), 10), filepath.Base(dest)), nil
}

func SaveBrandImage(r io.Reader, brandID uint, filename string) (string, error) {
	dir := filepath.Join(uploadsRoot, "brands", strconv.FormatUint(uint64(brandID), 10))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	timestamp := time.Now().Unix()
	ext := filepath.Ext(filename)
	dest := filepath.Join(dir, strconv.FormatInt(timestamp, 10)+ext)

	out, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	defer out.Close()

	if _, err := io.Copy(out, r); err != nil {
		return "", err
	}

	return webRelPath("brands", strconv.FormatUint(uint64(brandID), 10), filepath.Base(dest)), nil
}

func SaveArticleImage(r io.Reader, articleID uint, filename string) (string, error) {
	dir := filepath.Join(uploadsRoot, "articles", strconv.FormatUint(uint64(articleID), 10))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	timestamp := time.Now().Unix()
	ext := filepath.Ext(filename)
	dest := filepath.Join(dir, strconv.FormatInt(timestamp, 10)+ext)

	out, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	defer out.Close()

	if _, err := io.Copy(out, r); err != nil {
		return "", err
	}

	return webRelPath("articles", strconv.FormatUint(uint64(articleID), 10), filepath.Base(dest)), nil
}

func webRelPath(parts ...string) string {
	return path.Join(append([]string{"uploads"}, parts...)...)
}

// DeleteUploadByRelativePath удаляет файл по пути из БД (например uploads/products/1/123.jpg).
func DeleteUploadByRelativePath(rel string) error {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return nil
	}
	rel = strings.ReplaceAll(rel, "\\", "/")
	rel = strings.TrimPrefix(rel, "uploads/")
	rel = strings.TrimPrefix(rel, "/")
	if uploadsRoot == "" || rel == "" {
		return os.Remove(filepath.Clean(rel))
	}
	full := filepath.Join(uploadsRoot, filepath.FromSlash(rel))
	return os.Remove(full)
}
