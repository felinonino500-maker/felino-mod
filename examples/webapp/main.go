package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	neon "github.com/felinonino500-maker/felino-mod"
	"github.com/joho/godotenv"
)

//go:embed static/index.html
var staticFiles embed.FS

type server struct {
	client *neon.Client
}

func main() {
	_ = godotenv.Load(".env")

	databaseURL := os.Getenv("NEON_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		log.Fatal("NEON_DATABASE_URL atau DATABASE_URL wajib diisi")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := neon.New(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	app := &server{client: client}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", app.index)
	mux.HandleFunc("GET /api/health", app.health)
	mux.HandleFunc("GET /api/schemas", app.schemas)
	mux.HandleFunc("GET /api/tables", app.tables)
	mux.HandleFunc("GET /api/erd", app.erd)
	mux.HandleFunc("GET /api/query", app.query)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	address := ":" + strings.TrimPrefix(port, ":")
	log.Printf("webapp berjalan di http://localhost%s", address)
	if err := http.ListenAndServe(address, logging(mux)); err != nil {
		log.Fatal(err)
	}
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := staticFiles.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "static file tidak tersedia", http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) schemas(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := requestContext(r)
	defer cancel()
	items, err := s.client.ListSchemas(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (s *server) tables(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := requestContext(r)
	defer cancel()
	schema := r.URL.Query().Get("schema")
	if schema == "" {
		schema = "public"
	}
	items, err := s.client.ListTables(ctx, schema)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (s *server) erd(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := requestContext(r)
	defer cancel()
	schema := r.URL.Query().Get("schema")
	result, err := s.client.GetERD(ctx, schema)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *server) query(w http.ResponseWriter, r *http.Request) {
	statement := r.URL.Query().Get("sql")
	if strings.TrimSpace(statement) == "" {
		writeErrorStatus(w, http.StatusBadRequest, errors.New("parameter sql wajib diisi"))
		return
	}
	ctx, cancel := requestContext(r)
	defer cancel()
	columns, rows, err := s.client.QueryReadOnly(ctx, statement)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"columns": columns,
		"rows":    rows,
	})
}

func requestContext(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 30*time.Second)
}

func writeError(w http.ResponseWriter, err error) {
	writeErrorStatus(w, http.StatusInternalServerError, err)
}

func writeErrorStatus(w http.ResponseWriter, status int, err error) {
	log.Printf("request error: %v", err)
	writeJSON(w, status, map[string]any{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}
