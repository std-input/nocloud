package handlers

import (
	"bytes"
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"

	"stdinput/upload_service/internal/crypto"
	"stdinput/upload_service/internal/database"
	"stdinput/upload_service/internal/models"
	"stdinput/upload_service/internal/storage"
)

func userID(c fiber.Ctx) string {
	token := jwtware.FromContext(c)
	if token == nil {
		return ""
	}
	sub, err := token.Claims.GetSubject()
	if err != nil {
		return ""
	}
	return sub
}

func chunkStorageKey(fileID string, chunkIndex int) string {
	return fmt.Sprintf("files/%s/chunks/%06d", fileID, chunkIndex)
}

func validatePath(p string) error {
	if p == "" {
		return fmt.Errorf("path is empty")
	}
	if strings.HasPrefix(p, "/") {
		return fmt.Errorf("path must not be absolute")
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." {
			return fmt.Errorf("path must not contain parent directory references")
		}
	}
	return nil
}

func InitUpload(c fiber.Ctx) error {
	uid := userID(c)
	if uid == "" {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	var body struct {
		Path     string `json:"path"`
		Size     int64  `json:"size"`
		MimeType string `json:"mime_type"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}
	if body.Path == "" || body.Size <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "path and size required"})
	}

	body.Path = strings.TrimPrefix(body.Path, "/")
	if err := validatePath(body.Path); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	filename := filepath.Base(body.Path)

	chunkSize := 4194304
	totalChunks := int(math.Ceil(float64(body.Size) / float64(chunkSize)))

	file := models.File{
		UserID:      uid,
		Path:        body.Path,
		Filename:    filename,
		Size:        body.Size,
		MimeType:    body.MimeType,
		Status:      "pending",
		ChunkSize:   chunkSize,
		TotalChunks: totalChunks,
	}

	if err := database.DB.Create(&file).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(fiber.Map{
		"file_id":      file.ID,
		"path":         body.Path,
		"total_chunks": totalChunks,
		"chunk_size":   chunkSize,
	})
}

func UploadChunk(c fiber.Ctx) error {
	uid := userID(c)
	if uid == "" {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	fileID := c.Params("id")
	chunkIndexStr := c.Params("index")
	chunkIndex, err := strconv.Atoi(chunkIndexStr)
	if err != nil || chunkIndex < 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid chunk index"})
	}

	var file models.File
	if err := database.DB.Where("id = ? AND user_id = ?", fileID, uid).First(&file).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "file not found"})
	}
	if file.Status != "pending" {
		return c.Status(400).JSON(fiber.Map{"error": "upload already " + file.Status})
	}

	raw := c.Body()
	if len(raw) == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "empty chunk"})
	}
	if len(raw) > file.ChunkSize {
		return c.Status(400).JSON(fiber.Map{"error": "chunk exceeds max size"})
	}

	compressed, err := crypto.Compress(raw)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "compress failed"})
	}

	encrypted, err := crypto.EncryptChunk(compressed, uid)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "encrypt failed"})
	}

	key := chunkStorageKey(fileID, chunkIndex)
	client := storage.NewClient()
	if err := client.UploadObject(uid, key, bytes.NewReader(encrypted)); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "storage upload failed: " + err.Error()})
	}

	chunk := models.Chunk{
		FileID:     fileID,
		ChunkIndex: chunkIndex,
		Size:       len(raw),
	}
	if err := database.DB.Create(&chunk).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"chunk_index": chunkIndex,
		"size":        len(raw),
	})
}

func GetStatus(c fiber.Ctx) error {
	uid := userID(c)
	if uid == "" {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	fileID := c.Params("id")

	var file models.File
	if err := database.DB.Where("id = ? AND user_id = ?", fileID, uid).First(&file).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "file not found"})
	}

	var chunks []models.Chunk
	database.DB.Where("file_id = ?", fileID).Order("chunk_index ASC").Find(&chunks)

	received := len(chunks)
	chunkInfo := make([]fiber.Map, received)
	for i, ch := range chunks {
		chunkInfo[i] = fiber.Map{
			"chunk_index": ch.ChunkIndex,
			"size":        ch.Size,
		}
	}

	return c.JSON(fiber.Map{
		"file_id":      file.ID,
		"filename":     file.Filename,
		"size":         file.Size,
		"status":       file.Status,
		"chunk_size":   file.ChunkSize,
		"total_chunks": file.TotalChunks,
		"received":     received,
		"chunks":       chunkInfo,
	})
}

func CompleteUpload(c fiber.Ctx) error {
	uid := userID(c)
	if uid == "" {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	fileID := c.Params("id")

	var file models.File
	if err := database.DB.Where("id = ? AND user_id = ?", fileID, uid).First(&file).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "file not found"})
	}
	if file.Status != "pending" {
		return c.Status(400).JSON(fiber.Map{"error": "upload already " + file.Status})
	}

	var count int64
	database.DB.Model(&models.Chunk{}).Where("file_id = ?", fileID).Count(&count)

	if int(count) != file.TotalChunks {
		return c.Status(400).JSON(fiber.Map{
			"error":        fmt.Sprintf("missing chunks: %d/%d received", count, file.TotalChunks),
			"received":     count,
			"total_chunks": file.TotalChunks,
		})
	}

	database.DB.Model(&file).Update("status", "complete")

	return c.JSON(fiber.Map{
		"file_id": file.ID,
		"status":  "complete",
		"size":    file.Size,
	})
}

func CancelUpload(c fiber.Ctx) error {
	uid := userID(c)
	if uid == "" {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	fileID := c.Params("id")

	var file models.File
	if err := database.DB.Where("id = ? AND user_id = ?", fileID, uid).First(&file).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "file not found"})
	}

	var chunks []models.Chunk
	database.DB.Where("file_id = ?", fileID).Find(&chunks)

	client := storage.NewClient()
	for _, ch := range chunks {
		key := chunkStorageKey(fileID, ch.ChunkIndex)
		client.DeleteObject(uid, key)
	}

	database.DB.Delete(&file)

	return c.SendStatus(204)
}

func ListFiles(c fiber.Ctx) error {
	uid := userID(c)
	if uid == "" {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	prefix := c.Query("prefix", "")

	var files []models.File
	query := database.DB.Where("user_id = ? AND status = ?", uid, "complete")
	if prefix != "" {
		query = query.Where("path LIKE ?", prefix+"%")
	}
	query.Order("path ASC").Find(&files)

	return c.JSON(fiber.Map{"files": files})
}

func DeleteDir(c fiber.Ctx) error {
	uid := userID(c)
	if uid == "" {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	prefix := strings.TrimPrefix(c.Query("prefix", ""), "/")
	if prefix == "" {
		return c.Status(400).JSON(fiber.Map{"error": "prefix required"})
	}
	if err := validatePath(prefix); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	likePattern := strings.TrimRight(prefix, "/") + "/%"

	var files []models.File
	database.DB.Where("user_id = ? AND path LIKE ?", uid, likePattern).Find(&files)

	client := storage.NewClient()
	for _, f := range files {
		var chunks []models.Chunk
		database.DB.Where("file_id = ?", f.ID).Find(&chunks)
		for _, ch := range chunks {
			key := chunkStorageKey(f.ID, ch.ChunkIndex)
			client.DeleteObject(uid, key)
		}
	}

	database.DB.Exec("DELETE FROM chunks WHERE file_id IN (SELECT id FROM files WHERE user_id = ? AND path LIKE ?)", uid, likePattern)
	result := database.DB.Exec("DELETE FROM files WHERE user_id = ? AND path LIKE ?", uid, likePattern)
	if result.RowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "no files found for this prefix"})
	}

	return c.SendStatus(204)
}
