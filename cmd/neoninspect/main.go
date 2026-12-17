package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/felinonino500-maker/felino-mod"
	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 {
		printUsage()
		return errors.New("command wajib diisi")
	}

	global := flag.NewFlagSet("neoninspect", flag.ContinueOnError)
	global.SetOutput(os.Stderr)
	envFile := global.String("env", ".env", "path file environment")
	jsonOutput := global.Bool("json", false, "output sebagai JSON")
	if err := global.Parse(os.Args[1:]); err != nil {
		return err
	}
	if err := godotenv.Overload(*envFile); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("load %s: %w", *envFile, err)
	}

	args := global.Args()
	if len(args) == 0 {
		printUsage()
		return errors.New("command wajib diisi")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	databaseURL := os.Getenv("NEON_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	client, err := neon.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer client.Close()

	switch args[0] {
	case "schemas":
		items, err := client.ListSchemas(ctx)
		if err != nil {
			return err
		}
		return printResult(*jsonOutput, items)
	case "tables":
		fs := flag.NewFlagSet("tables", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		schema := fs.String("schema", "public", "nama schema, default: public")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		items, err := client.ListTables(ctx, *schema)
		if err != nil {
			return err
		}
		return printResult(*jsonOutput, items)
	case "query":
		fs := flag.NewFlagSet("query", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		sqlText := fs.String("sql", "", "satu statement SQL read-only")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*sqlText) == "" {
			return errors.New("query membutuhkan --sql")
		}
		columns, rows, err := client.QueryReadOnly(ctx, *sqlText)
		if err != nil {
			return err
		}
		return printResult(*jsonOutput, map[string]any{"columns": columns, "rows": rows})
	case "prompt":
		fs := flag.NewFlagSet("prompt", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		schema := fs.String("schema", "public", "nama schema, default: public")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		result, err := client.GenerateCRUDPrompt(ctx, *schema)
		if err != nil {
			return err
		}
		if *jsonOutput {
			return printResult(true, result)
		}
		fmt.Println(result.Prompt)
		return nil
	default:
		printUsage()
		return fmt.Errorf("command tidak dikenal: %s", args[0])
	}
}

func printResult(asJSON bool, value any) error {
	if asJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(value)
	}

	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func printUsage() {
	fmt.Fprintln(os.Stderr, `Usage:
  go run ./cmd/neoninspect [global options] schemas
  go run ./cmd/neoninspect [global options] tables [--schema public]
  go run ./cmd/neoninspect [global options] query --sql "select ..."
  go run ./cmd/neoninspect [global options] prompt [--schema public]

Global options:
  --env .env     file environment, default .env
  --json         output JSON

Environment:
  NEON_DATABASE_URL  prioritas pertama
  DATABASE_URL       fallback

Semua operasi database berjalan read-only.`)
}
