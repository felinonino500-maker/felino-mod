package neon

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Client menyediakan operasi inspeksi PostgreSQL yang tidak mengubah data.
type Client struct {
	pool *pgxpool.Pool
}

// Schema adalah schema PostgreSQL.
type Schema struct {
	Name string `json:"name"`
}

// Table adalah tabel atau view dalam sebuah schema.
type Table struct {
	Schema string `json:"schema"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
}

// New membuat client dengan koneksi PostgreSQL read-only.
func New(ctx context.Context, databaseURL string) (*Client, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return nil, errors.New("database URL kosong")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}
	config.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	config.ConnConfig.RuntimeParams["application_name"] = "felino-mod-neoninspect"

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Client{pool: pool}, nil
}

// Close menutup pool koneksi.
func (c *Client) Close() {
	if c != nil && c.pool != nil {
		c.pool.Close()
	}
}

// ListSchemas mengembalikan schema non-system dan schema informasi PostgreSQL.
func (c *Client) ListSchemas(ctx context.Context) ([]Schema, error) {
	rows, err := c.pool.Query(ctx, `
		select schema_name
		from information_schema.schemata
		where schema_name not like 'pg_%'
		  and schema_name <> 'information_schema'
		order by schema_name
	`)
	if err != nil {
		return nil, fmt.Errorf("list schemas: %w", err)
	}
	defer rows.Close()

	var result []Schema
	for rows.Next() {
		var item Schema
		if err := rows.Scan(&item.Name); err != nil {
			return nil, fmt.Errorf("scan schema: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read schemas: %w", err)
	}
	return result, nil
}

// ListTables mengembalikan tabel dan view pada schema yang diberikan.
func (c *Client) ListTables(ctx context.Context, schema string) ([]Table, error) {
	schema = strings.TrimSpace(schema)
	if schema == "" {
		schema = "public"
	}

	rows, err := c.pool.Query(ctx, `
		select table_schema, table_name,
		       case table_type
		         when 'BASE TABLE' then 'table'
		         when 'VIEW' then 'view'
		         when 'FOREIGN' then 'foreign table'
		         else lower(table_type)
		       end as kind
		from information_schema.tables
		where table_schema = $1
		order by table_name
	`, schema)
	if err != nil {
		return nil, fmt.Errorf("list tables for schema %q: %w", schema, err)
	}
	defer rows.Close()

	var result []Table
	for rows.Next() {
		var item Table
		if err := rows.Scan(&item.Schema, &item.Name, &item.Kind); err != nil {
			return nil, fmt.Errorf("scan table: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read tables: %w", err)
	}
	return result, nil
}

// QueryReadOnly menjalankan satu statement SQL yang hanya-baca.
// PostgreSQL read-only transaction menjadi lapisan perlindungan utama.
func (c *Client) QueryReadOnly(ctx context.Context, statement string) ([]string, [][]any, error) {
	statement = strings.TrimSpace(statement)
	if err := validateReadOnlySQL(statement); err != nil {
		return nil, nil, err
	}

	tx, err := c.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, nil, fmt.Errorf("begin read-only transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, statement)
	if err != nil {
		return nil, nil, fmt.Errorf("execute read-only SQL: %w", err)
	}
	defer rows.Close()

	fields := rows.FieldDescriptions()
	columns := make([]string, len(fields))
	for i, field := range fields {
		columns[i] = string(field.Name)
	}

	values := make([][]any, 0)
	for rows.Next() {
		row, err := rows.Values()
		if err != nil {
			return nil, nil, fmt.Errorf("read query result: %w", err)
		}
		values = append(values, row)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterate query result: %w", err)
	}
	return columns, values, nil
}

func validateReadOnlySQL(statement string) error {
	if statement == "" {
		return errors.New("SQL tidak boleh kosong")
	}
	if strings.Contains(statement, ";") {
		return errors.New("SQL hanya boleh berisi satu statement tanpa tanda titik koma")
	}

	keyword := strings.ToUpper(strings.Fields(statement)[0])
	switch keyword {
	case "SELECT", "WITH", "EXPLAIN", "SHOW", "VALUES":
		return nil
	default:
		return fmt.Errorf("statement %q ditolak: hanya SELECT, WITH, EXPLAIN, SHOW, atau VALUES yang diizinkan", keyword)
	}
}
