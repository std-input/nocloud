package storage

import (
	"fmt"
	"io"
	"net/http"

	"stdinput/upload_service/internal/config"
)

type Client struct {
	baseURL string
	apiKey  string
	bucket  string
	http    *http.Client
}

func NewClient() *Client {
	return &Client{
		baseURL: config.GetStorageURL(),
		apiKey:  config.GetStorageAPIKey(),
		bucket:  config.GetStorageBucket(),
		http:    &http.Client{},
	}
}

func (c *Client) objectURL(userId, objectPath string) string {
	return fmt.Sprintf("%s/api/storage/objects/%s/%s/%s", c.baseURL, c.bucket, userId, objectPath)
}

func (c *Client) authHeader() http.Header {
	h := http.Header{}
	h.Set("X-Internal-Key", c.apiKey)
	return h
}

func (c *Client) UploadObject(userId string, objectPath string, reader io.Reader) error {
	req, err := http.NewRequest(http.MethodPut, c.objectURL(userId, objectPath), reader)
	if err != nil {
		return err
	}
	req.Header = c.authHeader()

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("storage service responded with status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) DeleteObject(userId string, objectPath string) error {
	req, err := http.NewRequest(http.MethodDelete, c.objectURL(userId, objectPath), nil)
	if err != nil {
		return err
	}
	req.Header = c.authHeader()

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("storage service responded with status %d", resp.StatusCode)
	}
	return nil
}
