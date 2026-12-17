// Package discord menyediakan client ringan untuk mengirim pesan ke Discord webhook.
package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

const maxMessageLength = 2000

// Client mengirim request ke satu Discord webhook.
type Client struct {
	webhookURL string
	httpClient *http.Client
}

// Message adalah payload dasar Discord webhook.
type Message struct {
	Content   string `json:"content,omitempty"`
	Username  string `json:"username,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
	TTS       bool   `json:"tts,omitempty"`
}

// New membuat client Discord dari webhook URL.
func New(webhookURL string) (*Client, error) {
	return newClient(webhookURL, &http.Client{Timeout: 15 * time.Second})
}

// NewFromEnv membuat client dari DISCORD_WEBHOOK_URL.
func NewFromEnv() (*Client, error) {
	return New(os.Getenv("DISCORD_WEBHOOK_URL"))
}

func newClient(webhookURL string, httpClient *http.Client) (*Client, error) {
	webhookURL = strings.TrimSpace(webhookURL)
	if webhookURL == "" {
		return nil, errors.New("DISCORD_WEBHOOK_URL kosong")
	}
	parsed, err := url.Parse(webhookURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return nil, errors.New("Discord webhook URL tidak valid")
	}
	hostname := strings.ToLower(parsed.Hostname())
	if hostname != "discord.com" && !strings.HasSuffix(hostname, ".discord.com") &&
		hostname != "discordapp.com" && !strings.HasSuffix(hostname, ".discordapp.com") {
		return nil, errors.New("Discord webhook URL harus berasal dari discord.com atau discordapp.com")
	}
	if !strings.HasPrefix(parsed.Path, "/api/webhooks/") {
		return nil, errors.New("path Discord webhook URL tidak valid")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{webhookURL: webhookURL, httpClient: httpClient}, nil
}

// SendMessage mengirim pesan teks ke Discord.
func (c *Client) SendMessage(ctx context.Context, content string) error {
	return c.Send(ctx, Message{Content: content})
}

// Send mengirim payload message ke Discord.
func (c *Client) Send(ctx context.Context, message Message) error {
	if c == nil || c.httpClient == nil {
		return errors.New("Discord client belum diinisialisasi")
	}
	if strings.TrimSpace(message.Content) == "" {
		return errors.New("isi pesan Discord tidak boleh kosong")
	}
	if utf8.RuneCountInString(message.Content) > maxMessageLength {
		return fmt.Errorf("isi pesan Discord melebihi %d karakter", maxMessageLength)
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode Discord message: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.webhookURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create Discord request: %w", err)
	}
	request.Header.Set("content-type", "application/json")
	request.Header.Set("user-agent", "felino-mod-discord/1.0")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("send Discord message: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("Discord webhook mengembalikan HTTP %d", response.StatusCode)
	}
	return nil
}
