// Package firestore menyediakan client CRUD untuk Google Cloud Firestore REST API.
package firestore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Value adalah representasi Firestore REST value, misalnya stringValue atau integerValue.
type Value map[string]any

// Document adalah dokumen Firestore dalam format REST API.
type Document struct {
	Name       string           `json:"name"`
	Fields     map[string]Value `json:"fields,omitempty"`
	CreateTime string           `json:"createTime,omitempty"`
	UpdateTime string           `json:"updateTime,omitempty"`
}

// Client mengakses satu database Firestore.
type Client struct {
	projectID    string
	databaseID   string
	accessToken  string
	apiKey       string
	httpClient   *http.Client
	endpointBase string
}

// New membuat client Firestore. accessToken digunakan sebagai Bearer token.
// apiKey bersifat optional dan hanya ditambahkan sebagai query parameter jika diisi.
func New(projectID, accessToken, databaseID, apiKey string) (*Client, error) {
	projectID = strings.TrimSpace(projectID)
	databaseID = strings.TrimSpace(databaseID)
	if projectID == "" {
		return nil, errors.New("FIRESTORE_PROJECT_ID kosong")
	}
	if databaseID == "" {
		databaseID = "(default)"
	}
	if accessToken == "" && apiKey == "" {
		return nil, errors.New("FIRESTORE_ACCESS_TOKEN atau FIRESTORE_API_KEY wajib diisi")
	}
	return &Client{
		projectID:    projectID,
		databaseID:   databaseID,
		accessToken:  strings.TrimSpace(accessToken),
		apiKey:       strings.TrimSpace(apiKey),
		httpClient:   &http.Client{Timeout: 15 * time.Second},
		endpointBase: "https://firestore.googleapis.com/v1/projects/" + url.PathEscape(projectID) + "/databases/" + url.PathEscape(databaseID) + "/documents",
	}, nil
}

// NewFromEnv membuat client dari FIRESTORE_PROJECT_ID, FIRESTORE_ACCESS_TOKEN,
// FIRESTORE_DATABASE_ID (default: (default)), dan FIRESTORE_API_KEY optional.
func NewFromEnv() (*Client, error) {
	return New(
		os.Getenv("FIRESTORE_PROJECT_ID"),
		os.Getenv("FIRESTORE_ACCESS_TOKEN"),
		os.Getenv("FIRESTORE_DATABASE_ID"),
		os.Getenv("FIRESTORE_API_KEY"),
	)
}

// Create membuat dokumen baru. documentID boleh kosong agar Firestore membuat ID.
func (c *Client) Create(ctx context.Context, collection, documentID string, data map[string]any) (Document, error) {
	path, err := c.collectionPath(collection)
	if err != nil {
		return Document{}, err
	}
	query := url.Values{}
	if documentID != "" {
		if err := validateID(documentID, "document ID"); err != nil {
			return Document{}, err
		}
		query.Set("documentId", documentID)
	}
	var result Document
	if err := c.doJSON(ctx, http.MethodPost, path, query, map[string]any{"fields": encodeFields(data)}, &result); err != nil {
		return Document{}, err
	}
	return result, nil
}

// Get membaca satu dokumen berdasarkan collection dan document ID.
func (c *Client) Get(ctx context.Context, collection, documentID string) (Document, error) {
	path, err := c.documentPath(collection, documentID)
	if err != nil {
		return Document{}, err
	}
	var result Document
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &result); err != nil {
		return Document{}, err
	}
	return result, nil
}

// List membaca dokumen dalam satu collection. Pagination belum diterapkan.
func (c *Client) List(ctx context.Context, collection string) ([]Document, error) {
	path, err := c.collectionPath(collection)
	if err != nil {
		return nil, err
	}
	var result struct {
		Documents []Document `json:"documents"`
	}
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &result); err != nil {
		return nil, err
	}
	return result.Documents, nil
}

// Update memperbarui field dokumen. Jika updateMask kosong, semua field pada data dikirim.
func (c *Client) Update(ctx context.Context, collection, documentID string, data map[string]any, updateMask []string) (Document, error) {
	path, err := c.documentPath(collection, documentID)
	if err != nil {
		return Document{}, err
	}
	query := url.Values{}
	for _, field := range updateMask {
		if strings.TrimSpace(field) == "" {
			continue
		}
		query.Add("updateMask.fieldPaths", field)
	}
	var result Document
	if err := c.doJSON(ctx, http.MethodPatch, path, query, map[string]any{"fields": encodeFields(data)}, &result); err != nil {
		return Document{}, err
	}
	return result, nil
}

// Delete menghapus satu dokumen.
func (c *Client) Delete(ctx context.Context, collection, documentID string) error {
	path, err := c.documentPath(collection, documentID)
	if err != nil {
		return err
	}
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, nil)
}

func (c *Client) collectionPath(collection string) (string, error) {
	if err := validateID(collection, "collection"); err != nil {
		return "", err
	}
	return c.endpointBase + "/" + url.PathEscape(collection), nil
}

func (c *Client) documentPath(collection, documentID string) (string, error) {
	path, err := c.collectionPath(collection)
	if err != nil {
		return "", err
	}
	if err := validateID(documentID, "document ID"); err != nil {
		return "", err
	}
	return path + "/" + url.PathEscape(documentID), nil
}

func validateID(value, label string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Errorf("%s kosong", label)
	}
	if strings.ContainsAny(value, "/?#\x00\r\n") {
		return fmt.Errorf("%s mengandung karakter yang tidak valid", label)
	}
	return nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, query url.Values, body any, result any) error {
	var requestBody io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode Firestore request: %w", err)
		}
		requestBody = bytes.NewReader(payload)
	}
	requestURL, err := url.Parse(path)
	if err != nil {
		return errors.New("Firestore endpoint tidak valid")
	}
	requestQuery := requestURL.Query()
	for key, values := range query {
		for _, value := range values {
			requestQuery.Add(key, value)
		}
	}
	if c.apiKey != "" {
		requestQuery.Set("key", c.apiKey)
	}
	requestURL.RawQuery = requestQuery.Encode()

	request, err := http.NewRequestWithContext(ctx, method, requestURL.String(), requestBody)
	if err != nil {
		return fmt.Errorf("create Firestore request: %w", err)
	}
	request.Header.Set("accept", "application/json")
	request.Header.Set("content-type", "application/json")
	request.Header.Set("user-agent", "felino-mod-firestore/1.0")
	if c.accessToken != "" {
		request.Header.Set("authorization", "Bearer "+c.accessToken)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("Firestore request: %w", err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 10<<20))
	if err != nil {
		return fmt.Errorf("read Firestore response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("Firestore mengembalikan HTTP %d saat %s", response.StatusCode, method)
	}
	if result != nil && len(responseBody) > 0 {
		if err := json.Unmarshal(responseBody, result); err != nil {
			return fmt.Errorf("decode Firestore response: %w", err)
		}
	}
	return nil
}

func encodeFields(data map[string]any) map[string]Value {
	fields := make(map[string]Value, len(data))
	for key, value := range data {
		fields[key] = encodeValue(value)
	}
	return fields
}

func encodeValue(value any) Value {
	switch typed := value.(type) {
	case nil:
		return Value{"nullValue": nil}
	case string:
		return Value{"stringValue": typed}
	case bool:
		return Value{"booleanValue": typed}
	case int:
		return Value{"integerValue": strconv.FormatInt(int64(typed), 10)}
	case int8:
		return Value{"integerValue": strconv.FormatInt(int64(typed), 10)}
	case int16:
		return Value{"integerValue": strconv.FormatInt(int64(typed), 10)}
	case int32:
		return Value{"integerValue": strconv.FormatInt(int64(typed), 10)}
	case int64:
		return Value{"integerValue": strconv.FormatInt(typed, 10)}
	case uint:
		return Value{"integerValue": strconv.FormatUint(uint64(typed), 10)}
	case uint8:
		return Value{"integerValue": strconv.FormatUint(uint64(typed), 10)}
	case uint16:
		return Value{"integerValue": strconv.FormatUint(uint64(typed), 10)}
	case uint32:
		return Value{"integerValue": strconv.FormatUint(uint64(typed), 10)}
	case uint64:
		return Value{"integerValue": strconv.FormatUint(typed, 10)}
	case float32:
		return Value{"doubleValue": float64(typed)}
	case float64:
		return Value{"doubleValue": typed}
	case time.Time:
		return Value{"timestampValue": typed.UTC().Format(time.RFC3339Nano)}
	case []string:
		values := make([]Value, len(typed))
		for i, item := range typed {
			values[i] = encodeValue(item)
		}
		return Value{"arrayValue": map[string]any{"values": values}}
	case []any:
		values := make([]Value, len(typed))
		for i, item := range typed {
			values[i] = encodeValue(item)
		}
		return Value{"arrayValue": map[string]any{"values": values}}
	case map[string]any:
		return Value{"mapValue": map[string]any{"fields": encodeFields(typed)}}
	default:
		return Value{"stringValue": fmt.Sprint(typed)}
	}
}
