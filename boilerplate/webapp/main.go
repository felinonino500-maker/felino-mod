package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/felinonino500-maker/felino-mod/discord"
)

//go:embed static/index.html
var staticFiles embed.FS

type server struct {
	startedAt time.Time
}

func main() {
	loadEnv()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	address := ":" + port

	startedAt := time.Now()
	app := &server{startedAt: startedAt}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", app.index)
	mux.HandleFunc("GET /api/health", app.health)

	if err := notifyDiscord(address); err != nil {
		log.Printf("discord notification skipped: %v", err)
	}

	log.Printf("boilerplate webapp berjalan di http://localhost%s", address)
	if err := http.ListenAndServe(address, logging(mux)); err != nil {
		log.Fatal(err)
	}
}

func loadEnv() {
	baseDir, err := os.Getwd()
	if err != nil {
		return
	}
	candidates := []string{
		filepath.Join(baseDir, "boilerplate", ".env"),
		filepath.Join(baseDir, ".env"),
	}
	for _, candidate := range candidates {
		if err := loadEnvFile(candidate); err == nil {
			return
		}
	}
}

func loadEnvFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			continue
		}
		if unquoted, err := strconv.Unquote(value); err == nil {
			value = unquoted
		} else {
			value = strings.Trim(value, "'")
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return nil
}

func notifyDiscord(address string) error {
	webhookURL := os.Getenv("DISCORD_WEBHOOK_URL")
	if webhookURL == "" {
		return fmt.Errorf("DISCORD_WEBHOOK_URL belum diatur")
	}
	client, err := discord.New(webhookURL)
	if err != nil {
		return err
	}
	message := os.Getenv("DISCORD_STARTUP_MESSAGE")
	if message == "" {
		message = "Boilerplate webapp felino-mod berhasil dijalankan di http://localhost" + address
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return client.SendMessage(ctx, message)
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := staticFiles.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "index tidak tersedia", http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	fmt.Fprintf(w, `{"status":"ok","startedAt":%q}`, s.startedAt.Format(time.RFC3339))
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}
