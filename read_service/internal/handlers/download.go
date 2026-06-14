package handlers

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"

	"stdinput/read_service/internal/crypto"
	"stdinput/read_service/internal/database"
	"stdinput/read_service/internal/models"
	"stdinput/read_service/internal/storage"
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

func DownloadByPath(c fiber.Ctx) error {
	uid := userID(c)
	if uid == "" {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	path := c.Params("*")
	if err := validatePath(path); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	var file models.File
	if err := database.DB.Where("path = ? AND user_id = ? AND status = ?", path, uid, "complete").First(&file).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "file not found"})
	}

	var chunks []models.Chunk
	database.DB.Where("file_id = ?", file.ID).Order("chunk_index ASC").Find(&chunks)
	if len(chunks) == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "no chunks found"})
	}

	client := storage.NewClient()
	c.Set("Content-Type", file.MimeType)
	c.Set("Content-Length", strconv.FormatInt(file.Size, 10))

	writer := c.Response().BodyWriter()

	for _, ch := range chunks {
		key := chunkStorageKey(file.ID, ch.ChunkIndex)
		reader, _, err := client.DownloadObject(uid, key)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to download chunk"})
		}

		encrypted, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to read chunk"})
		}

		decrypted, err := crypto.DecryptChunk(encrypted, uid)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "decrypt failed"})
		}

		decompressed, err := crypto.Decompress(decrypted)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "decompress failed"})
		}

		writer.Write(decompressed)
	}

	return nil
}

func ListDir(c fiber.Ctx) error {
	uid := userID(c)
	if uid == "" {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	prefix := c.Query("prefix", "")

	if prefix != "" {
		if err := validatePath(prefix); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
	}

	var files []models.File
	query := database.DB.Where("user_id = ? AND status = ?", uid, "complete")
	if prefix != "" {
		query = query.Where("path LIKE ?", prefix+"%")
	}
	query.Order("path ASC").Find(&files)

	return c.JSON(fiber.Map{"files": files})
}
