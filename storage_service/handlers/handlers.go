package handlers

import (
	"bytes"
	"io"
	"os"
	"strconv"

	"stdinput/storage_servvice/repositories"

	"github.com/gofiber/fiber/v3"
)

func UploadObject(c fiber.Ctx) error {
	bucket := c.Params("bucket")
	path := c.Params("*")

	body := c.Body()

	if err := repositories.UploadObject(bucket, path, bytes.NewReader(body)); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"key":  path,
		"size": len(body),
	})
}

func ReadObject(c fiber.Ctx) error {
	bucket := c.Params("bucket")
	path := c.Params("*")

	reader, size, contentType, err := repositories.ReadObject(bucket, path)
	if err != nil {
		if os.IsNotExist(err) {
			return c.Status(404).JSON(fiber.Map{"error": "not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer reader.Close()

	c.Set("Content-Type", contentType)
	c.Set("Content-Length", strconv.FormatInt(size, 10))

	_, err = io.Copy(c.Response().BodyWriter(), reader)
	return err
}

func ListObjects(c fiber.Ctx) error {
	bucket := c.Params("bucket")
	prefix := c.Query("prefix", "")

	objects, err := repositories.ListObjects(bucket, prefix)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"objects": objects})
}

func GetMetadata(c fiber.Ctx) error {
	bucket := c.Params("bucket")
	path := c.Params("*")

	info, err := repositories.ObjectStats(bucket, path)
	if err != nil {
		return c.SendStatus(404)
	}

	c.Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	c.Set("Last-Modified", info.ModTime().Format("Mon, 02 Jan 2006 15:04:05 GMT"))
	c.Status(200)
	return nil
}

func DeleteObject(c fiber.Ctx) error {
	bucket := c.Params("bucket")
	path := c.Params("*")

	if err := repositories.DeleteObject(bucket, path); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(204)
}
