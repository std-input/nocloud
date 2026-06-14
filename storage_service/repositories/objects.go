package repositories

import (
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"

	"stdinput/storage_servvice/config"
)

type ObjectInfo struct {
	Key          string    `json:"key"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	ContentType  string    `json:"content_type,omitempty"`
}

func basePath() string {
	return config.GetStoragePath()
}

func UploadObject(bucket, path string, reader io.Reader) error {
	fullPath := filepath.Join(basePath(), bucket, path)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return err
	}
	file, err := os.Create(fullPath)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, reader)
	file.Close()
	return err
}

func ObjectStats(bucket string, path string) (os.FileInfo, error) {
	fullPath := filepath.Join(basePath(), bucket, path)
	fileInfo, err := os.Stat(fullPath)
	return fileInfo, err
}

func ListObjects(bucket, prefix string) ([]ObjectInfo, error) {
	if !(strings.HasSuffix(prefix, "\\") || strings.HasSuffix(prefix, "/")) {
		return nil, fmt.Errorf("El prefijo debe terminar con \\")
	}
	dir := filepath.Join(basePath(), bucket, prefix)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var objects []ObjectInfo
	for _, entry := range entries {
		info, _ := entry.Info()
		contentType := mime.TypeByExtension(filepath.Ext(entry.Name()))
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		objects = append(objects, ObjectInfo{
			Key:          filepath.Join(prefix, entry.Name()),
			Size:         info.Size(),
			LastModified: info.ModTime(),
			ContentType:  contentType,
		})
	}
	return objects, nil
}

func ReadObject(bucket, path string) (io.ReadCloser, int64, string, error) {
	fullPath := filepath.Join(basePath(), bucket, path)
	file, err := os.Open(fullPath)
	if err != nil {
		return nil, 0, "", err
	}
	stat, _ := file.Stat()
	contentType := mime.TypeByExtension(filepath.Ext(path))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return file, stat.Size(), contentType, nil
}

func DeleteObject(bucket, path string) error {
	fullPath := filepath.Join(basePath(), bucket, path)
	return os.RemoveAll(fullPath)
}


