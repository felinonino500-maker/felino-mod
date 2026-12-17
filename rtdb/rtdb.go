// Package rtdb menyediakan client read-only untuk Firebase Realtime Database REST API.
package rtdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Client membaca data dari satu Firebase Realtime Database.
type Client struct {
	databaseURL string
	authToken   string
	httpClient  *http.Client
}

// New membuat client RTDB. authToken boleh kosong jika rules database mengizinkan akses publik.
func New(databaseURL, authToken string) (*Client, error) {
	databaseURL = strings.TrimRight(strings.TrimSpace(databaseURL), "/")
	parsed, err := url.Parse(databaseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, errors.New("FIREBASE_DATABASE_URL tidak valid")
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return nil, errors.New("FIREBASE_DATABASE_URL harus memakai http atau https")
	}
	return &Client{
		databaseURL: databaseURL,
		authToken:   strings.TrimSpace(authToken),
		httpClient:  &http.Client{Timeout: 15 * time.Second},
	}, nil
}

// NewFromEnv membuat client dari FIREBASE_DATABASE_URL dan FIREBASE_AUTH_TOKEN.
func NewFromEnv() (*Client, error) {
	return New(os.Getenv("FIREBASE_DATABASE_URL"), os.Getenv("FIREBASE_AUTH_TOKEN"))
}

// Get membaca path RTDB dan melakukan decode JSON ke target.
// target dapat berupa pointer struct, map, slice, atau nilai JSON lain.
func (c *Client) Get(ctx context.Context, path string, target any) error {
	body, err := c.GetRaw(ctx, path)
	if err != nil {
		return err
	}
	if target == nil {
		return errors.New("target decode tidak boleh nil")
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("decode RTDB data: %w", err)
	}
	return nil
}

// GetRaw membaca path RTDB dan mengembalikan JSON mentah.
func (c *Client) GetRaw(ctx context.Context, path string) (json.RawMessage, error) {
	if c == nil || c.httpClient == nil {
		return nil, errors.New("RTDB client belum diinisialisasi")
	}
	requestURL, err := c.pathURL(path)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create RTDB request: %w", err)
	}
	request.Header.Set("accept", "application/json")
	request.Header.Set("user-agent", "felino-mod-rtdb/1.0")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("read RTDB data: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 10<<20))
	if err != nil {
		return nil, fmt.Errorf("read RTDB response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("RTDB mengembalikan HTTP %d", response.StatusCode)
	}
	if len(body) == 0 {
		return json.RawMessage("null"), nil
	}
	if !json.Valid(body) {
		return nil, errors.New("response RTDB bukan JSON valid")
	}
	return json.RawMessage(body), nil
}

func (c *Client) pathURL(path string) (string, error) {
	path = strings.TrimSpace(path)
	path = strings.Trim(path, "/")
	if strings.ContainsAny(path, "?#\x00\r\n") {
		return "", errors.New("path RTDB tidak boleh mengandung query, fragment, atau karakter kontrol")
	}
	if path == "" {
		path = ""
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "." || segment == ".." {
			return "", errors.New("path RTDB tidak boleh mengandung segment . atau ..")
		}
	}

	encodedPath := ""
	if path != "" {
		parts := strings.Split(path, "/")
		for i, part := range parts {
			if i > 0 {
				encodedPath += "/"
			}
			encodedPath += url.PathEscape(part)
		}
	}
	requestURL := c.databaseURL
	if encodedPath != "" {
		requestURL += "/" + encodedPath
	}
	requestURL += ".json"
	if c.authToken != "" {
		parsed, err := url.Parse(requestURL)
		if err != nil {
			return "", errors.New("database URL tidak valid")
		}
		query := parsed.Query()
		query.Set("auth", c.authToken)
		parsed.RawQuery = query.Encode()
		requestURL = parsed.String()
	}
	return requestURL, nil
}
