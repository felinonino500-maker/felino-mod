// Package chatbot menyediakan client chatbot untuk OpenRouter dan Google Gemini.
package chatbot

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
	"strings"
	"time"
)

// Provider adalah provider model chatbot.
type Provider string

const (
	ProviderOpenRouter Provider = "openrouter"
	ProviderGemini     Provider = "gemini"
)

// Message adalah pesan percakapan yang kompatibel dengan kedua provider.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Options mengatur parameter generasi.
type Options struct {
	Temperature *float64
	MaxTokens   int
}

// Response adalah hasil chatbot yang sudah dinormalisasi.
type Response struct {
	Provider Provider
	Model    string
	Text     string
}

// Config adalah konfigurasi client chatbot.
type Config struct {
	Provider     Provider
	APIKey       string
	Model        string
	BaseURL      string
	SystemPrompt string
	SiteURL      string
	AppName      string
	Timeout      time.Duration
}

// Client mengirim percakapan ke provider chatbot.
type Client struct {
	config     Config
	httpClient *http.Client
}

// New membuat client berdasarkan konfigurasi eksplisit.
func New(config Config) (*Client, error) {
	config.Provider = Provider(strings.ToLower(strings.TrimSpace(string(config.Provider))))
	config.APIKey = strings.TrimSpace(config.APIKey)
	config.Model = strings.TrimSpace(config.Model)
	if config.Provider != ProviderOpenRouter && config.Provider != ProviderGemini {
		return nil, errors.New("provider harus openrouter atau gemini")
	}
	if config.APIKey == "" {
		return nil, errors.New("API key chatbot kosong")
	}
	if config.Model == "" {
		if config.Provider == ProviderOpenRouter {
			config.Model = "openai/gpt-4o-mini"
		} else {
			config.Model = "gemini-2.0-flash"
		}
	}
	if config.Timeout <= 0 {
		config.Timeout = 60 * time.Second
	}
	if config.BaseURL == "" {
		if config.Provider == ProviderOpenRouter {
			config.BaseURL = "https://openrouter.ai/api/v1"
		} else {
			config.BaseURL = "https://generativelanguage.googleapis.com/v1beta"
		}
	}
	return &Client{config: config, httpClient: &http.Client{Timeout: config.Timeout}}, nil
}

// NewFromEnv membuat client dari variable environment.
// AI_PROVIDER bernilai openrouter atau gemini. Jika kosong, provider diinfer dari API key.
func NewFromEnv() (*Client, error) {
	provider := Provider(strings.ToLower(strings.TrimSpace(os.Getenv("AI_PROVIDER"))))
	openRouterKey := os.Getenv("OPENROUTER_API_KEY")
	geminiKey := os.Getenv("GEMINI_API_KEY")
	apiKey := os.Getenv("AI_API_KEY")
	if provider == "" {
		switch {
		case openRouterKey != "":
			provider = ProviderOpenRouter
		case geminiKey != "":
			provider = ProviderGemini
		}
	}
	if apiKey == "" {
		if provider == ProviderOpenRouter {
			apiKey = openRouterKey
		} else if provider == ProviderGemini {
			apiKey = geminiKey
		}
	}
	model := os.Getenv("AI_MODEL")
	if model == "" {
		if provider == ProviderOpenRouter {
			model = os.Getenv("OPENROUTER_MODEL")
		} else {
			model = os.Getenv("GEMINI_MODEL")
		}
	}
	return New(Config{
		Provider:     provider,
		APIKey:       apiKey,
		Model:        model,
		BaseURL:      os.Getenv("AI_BASE_URL"),
		SystemPrompt: os.Getenv("AI_SYSTEM_PROMPT"),
		SiteURL:      os.Getenv("OPENROUTER_SITE_URL"),
		AppName:      os.Getenv("OPENROUTER_APP_NAME"),
	})
}

// Chat mengirim percakapan dan mengembalikan text response.
func (c *Client) Chat(ctx context.Context, messages []Message, options Options) (Response, error) {
	if len(messages) == 0 {
		return Response{}, errors.New("messages chatbot tidak boleh kosong")
	}
	for _, message := range messages {
		if strings.TrimSpace(message.Content) == "" {
			return Response{}, errors.New("content message chatbot tidak boleh kosong")
		}
	}
	if c.config.Provider == ProviderOpenRouter {
		return c.chatOpenRouter(ctx, messages, options)
	}
	return c.chatGemini(ctx, messages, options)
}

func (c *Client) chatOpenRouter(ctx context.Context, messages []Message, options Options) (Response, error) {
	allMessages := make([]Message, 0, len(messages)+1)
	if c.config.SystemPrompt != "" {
		allMessages = append(allMessages, Message{Role: "system", Content: c.config.SystemPrompt})
	}
	allMessages = append(allMessages, messages...)
	body := map[string]any{"model": c.config.Model, "messages": allMessages}
	if options.Temperature != nil {
		body["temperature"] = *options.Temperature
	}
	if options.MaxTokens > 0 {
		body["max_tokens"] = options.MaxTokens
	}
	var response struct {
		Model   string `json:"model"`
		Choices []struct {
			Message Message `json:"message"`
		} `json:"choices"`
	}
	if err := c.doJSON(ctx, http.MethodPost, strings.TrimRight(c.config.BaseURL, "/")+"/chat/completions", nil, body, &response, true); err != nil {
		return Response{}, err
	}
	if len(response.Choices) == 0 || response.Choices[0].Message.Content == "" {
		return Response{}, errors.New("response OpenRouter tidak berisi pilihan message")
	}
	model := response.Model
	if model == "" {
		model = c.config.Model
	}
	return Response{Provider: ProviderOpenRouter, Model: model, Text: response.Choices[0].Message.Content}, nil
}

func (c *Client) chatGemini(ctx context.Context, messages []Message, options Options) (Response, error) {
	type part struct {
		Text string `json:"text"`
	}
	type content struct {
		Role  string `json:"role,omitempty"`
		Parts []part `json:"parts"`
	}
	contents := make([]content, 0, len(messages))
	for _, message := range messages {
		role := message.Role
		if role == "assistant" {
			role = "model"
		}
		if role != "user" && role != "model" {
			role = "user"
		}
		contents = append(contents, content{Role: role, Parts: []part{{Text: message.Content}}})
	}
	body := map[string]any{"contents": contents}
	if c.config.SystemPrompt != "" {
		body["systemInstruction"] = content{Parts: []part{{Text: c.config.SystemPrompt}}}
	}
	generationConfig := map[string]any{}
	if options.Temperature != nil {
		generationConfig["temperature"] = *options.Temperature
	}
	if options.MaxTokens > 0 {
		generationConfig["maxOutputTokens"] = options.MaxTokens
	}
	if len(generationConfig) > 0 {
		body["generationConfig"] = generationConfig
	}
	query := url.Values{"key": []string{c.config.APIKey}}
	var response struct {
		Candidates []struct {
			Content content `json:"content"`
		} `json:"candidates"`
	}
	endpoint := strings.TrimRight(c.config.BaseURL, "/") + "/models/" + url.PathEscape(c.config.Model) + ":generateContent"
	if err := c.doJSON(ctx, http.MethodPost, endpoint, query, body, &response, false); err != nil {
		return Response{}, err
	}
	if len(response.Candidates) == 0 || len(response.Candidates[0].Content.Parts) == 0 {
		return Response{}, errors.New("response Gemini tidak berisi candidate")
	}
	return Response{Provider: ProviderGemini, Model: c.config.Model, Text: response.Candidates[0].Content.Parts[0].Text}, nil
}

func (c *Client) doJSON(ctx context.Context, method, endpoint string, query url.Values, body any, result any, openRouter bool) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode chatbot request: %w", err)
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return errors.New("chatbot endpoint tidak valid")
	}
	requestQuery := parsed.Query()
	for key, values := range query {
		for _, value := range values {
			requestQuery.Add(key, value)
		}
	}
	parsed.RawQuery = requestQuery.Encode()
	request, err := http.NewRequestWithContext(ctx, method, parsed.String(), bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create chatbot request: %w", err)
	}
	request.Header.Set("content-type", "application/json")
	request.Header.Set("accept", "application/json")
	request.Header.Set("user-agent", "felino-mod-chatbot/1.0")
	if openRouter {
		request.Header.Set("authorization", "Bearer "+c.config.APIKey)
		if c.config.SiteURL != "" {
			request.Header.Set("http-referer", c.config.SiteURL)
		}
		if c.config.AppName != "" {
			request.Header.Set("x-title", c.config.AppName)
		}
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("chatbot request: %w", err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 20<<20))
	if err != nil {
		return fmt.Errorf("read chatbot response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("provider chatbot mengembalikan HTTP %d", response.StatusCode)
	}
	if err := json.Unmarshal(responseBody, result); err != nil {
		return fmt.Errorf("decode chatbot response: %w", err)
	}
	return nil
}
