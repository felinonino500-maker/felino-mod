package rtdb

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Set mengganti nilai pada path RTDB dengan value.
func (c *Client) Set(ctx context.Context, path string, value any) error {
	return c.write(ctx, http.MethodPut, path, value, nil)
}

// Update memperbarui child properties pada path RTDB tanpa mengganti seluruh parent.
// value sebaiknya berupa map atau struct yang memiliki field JSON.
func (c *Client) Update(ctx context.Context, path string, value any) error {
	return c.write(ctx, http.MethodPatch, path, value, nil)
}

// Push menambahkan child baru dan mengembalikan key yang dibuat Firebase.
func (c *Client) Push(ctx context.Context, path string, value any) (string, error) {
	var response struct {
		Name string `json:"name"`
	}
	if err := c.write(ctx, http.MethodPost, path, value, &response); err != nil {
		return "", err
	}
	if response.Name == "" {
		return "", errors.New("response push RTDB tidak berisi key name")
	}
	return response.Name, nil
}

func (c *Client) write(ctx context.Context, method, path string, value any, result any) error {
	if c == nil || c.httpClient == nil {
		return errors.New("RTDB client belum diinisialisasi")
	}
	requestURL, err := c.pathURL(path)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode RTDB payload: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, method, requestURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create RTDB request: %w", err)
	}
	request.Header.Set("content-type", "application/json")
	request.Header.Set("accept", "application/json")
	request.Header.Set("user-agent", "felino-mod-rtdb/1.0")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("write RTDB data: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read RTDB write response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("RTDB mengembalikan HTTP %d saat %s", response.StatusCode, method)
	}
	if result != nil && len(body) > 0 {
		if err := json.Unmarshal(body, result); err != nil {
			return fmt.Errorf("decode RTDB write response: %w", err)
		}
	}
	return nil
}
