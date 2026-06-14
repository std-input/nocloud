package storage

import (
	"fmt"
	"io"
	"net/http"

	"stdinput/read_service/internal/config"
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

func (c *Client) DownloadObject(userId string, objectPath string) (io.ReadCloser, int64, error) {
	req, err := http.NewRequest(http.MethodGet, c.objectURL(userId, objectPath), nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header = c.authHeader()

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, 0, fmt.Errorf("storage service responded with status %d", resp.StatusCode)
	}

	return resp.Body, resp.ContentLength, nil
}
