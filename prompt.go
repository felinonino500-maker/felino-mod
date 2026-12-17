package neon

import (
	"context"
	"fmt"
	"strings"
)

// CRUDPrompt berisi prompt AI dan metadata yang dipakai untuk membangunnya.
type CRUDPrompt struct {
	Schema string `json:"schema"`
	Prompt string `json:"prompt"`
}

type promptColumn struct {
	Table        string
	Name         string
	DataType     string
	Nullable     string
	DefaultValue *string
	Position     int
}

type promptKey struct {
	Table          string
	Column         string
	ConstraintName string
}

type promptRelation struct {
	ConstraintName string
	FromTable      string
	FromColumn     string
	ToSchema       string
	ToTable        string
	ToColumn       string
}

// GenerateCRUDPrompt membuat prompt AI berdasarkan metadata database.
// Jika schema kosong, digunakan schema public.
// Operasi ini hanya membaca information_schema.
func (c *Client) GenerateCRUDPrompt(ctx context.Context, schema string) (CRUDPrompt, error) {
	schema = strings.TrimSpace(schema)
	if schema == "" {
		schema = "public"
	}

	tables, err := c.ListTables(ctx, schema)
	if err != nil {
		return CRUDPrompt{}, err
	}
	columns, err := c.promptColumns(ctx, schema)
	if err != nil {
		return CRUDPrompt{}, err
	}
	primaryKeys, err := c.promptPrimaryKeys(ctx, schema)
	if err != nil {
		return CRUDPrompt{}, err
	}
	relations, err := c.promptRelations(ctx, schema)
	if err != nil {
		return CRUDPrompt{}, err
	}

	prompt := buildCRUDPrompt(schema, tables, columns, primaryKeys, relations)
	return CRUDPrompt{Schema: schema, Prompt: prompt}, nil
}

func (c *Client) promptColumns(ctx context.Context, schema string) ([]promptColumn, error) {
	rows, err := c.pool.Query(ctx, `
		select table_name, column_name, data_type, is_nullable,
		       column_default, ordinal_position
		from information_schema.columns
		where table_schema = $1
		order by table_name, ordinal_position
	`, schema)
	if err != nil {
		return nil, fmt.Errorf("read columns for schema %q: %w", schema, err)
	}
	defer rows.Close()

	var result []promptColumn
	for rows.Next() {
		var item promptColumn
		if err := rows.Scan(&item.Table, &item.Name, &item.DataType, &item.Nullable, &item.DefaultValue, &item.Position); err != nil {
			return nil, fmt.Errorf("scan column metadata: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read column metadata: %w", err)
	}
	return result, nil
}

func (c *Client) promptPrimaryKeys(ctx context.Context, schema string) ([]promptKey, error) {
	rows, err := c.pool.Query(ctx, `
		select tc.table_name, kcu.column_name, tc.constraint_name
		from information_schema.table_constraints tc
		join information_schema.key_column_usage kcu
		  on kcu.constraint_schema = tc.constraint_schema
		 and kcu.constraint_name = tc.constraint_name
		 and kcu.table_name = tc.table_name
		where tc.constraint_schema = $1
		  and tc.constraint_type = 'PRIMARY KEY'
		order by tc.table_name, kcu.ordinal_position
	`, schema)
	if err != nil {
		return nil, fmt.Errorf("read primary keys for schema %q: %w", schema, err)
	}
	defer rows.Close()

	var result []promptKey
	for rows.Next() {
		var item promptKey
		if err := rows.Scan(&item.Table, &item.Column, &item.ConstraintName); err != nil {
			return nil, fmt.Errorf("scan primary key metadata: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read primary key metadata: %w", err)
	}
	return result, nil
}

func (c *Client) promptRelations(ctx context.Context, schema string) ([]promptRelation, error) {
	rows, err := c.pool.Query(ctx, `
		select con.conname,
		       src.relname, src_att.attname,
		       ns_target.nspname, target.relname, target_att.attname
		from pg_constraint con
		join pg_class src on src.oid = con.conrelid
		join pg_namespace ns_source on ns_source.oid = src.relnamespace
		join pg_class target on target.oid = con.confrelid
		join pg_namespace ns_target on ns_target.oid = target.relnamespace
		cross join lateral unnest(con.conkey) with ordinality as src_keys(attnum, position)
		cross join lateral unnest(con.confkey) with ordinality as target_keys(attnum, position)
		join pg_attribute src_att
		  on src_att.attrelid = src.oid and src_att.attnum = src_keys.attnum
		join pg_attribute target_att
		  on target_att.attrelid = target.oid and target_att.attnum = target_keys.attnum
		where ns_source.nspname = $1
		  and con.contype = 'f'
		  and src_keys.position = target_keys.position
		order by src.relname, con.conname, src_keys.position
	`, schema)
	if err != nil {
		return nil, fmt.Errorf("read foreign-key relations for schema %q: %w", schema, err)
	}
	defer rows.Close()

	var result []promptRelation
	for rows.Next() {
		var item promptRelation
		if err := rows.Scan(
			&item.ConstraintName,
			&item.FromTable, &item.FromColumn,
			&item.ToSchema, &item.ToTable, &item.ToColumn,
		); err != nil {
			return nil, fmt.Errorf("scan relation metadata: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read relation metadata: %w", err)
	}
	return result, nil
}

func buildCRUDPrompt(schema string, tables []Table, columns []promptColumn, keys []promptKey, relations []promptRelation) string {
	columnsByTable := make(map[string][]promptColumn)
	for _, column := range columns {
		columnsByTable[column.Table] = append(columnsByTable[column.Table], column)
	}
	keysByTable := make(map[string][]promptKey)
	for _, key := range keys {
		keysByTable[key.Table] = append(keysByTable[key.Table], key)
	}

	var builder strings.Builder
	builder.WriteString("Anda adalah software engineer Go berpengalaman. ")
	builder.WriteString("Buat rancangan dan implementasi CRUD berdasarkan metadata PostgreSQL berikut.\n\n")
	builder.WriteString("ATURAN IMPLEMENTASI:\n")
	builder.WriteString("1. Gunakan schema PostgreSQL ")
	builder.WriteString(schema)
	builder.WriteString(" dan jangan mengarang tabel, kolom, tipe data, atau relasi.\n")
	builder.WriteString("2. Pisahkan tanggung jawab secara logis: domain, repository, service, handler, dan routing.\n")
	builder.WriteString("3. Gunakan query parameterized dan validasi input di boundary.\n")
	builder.WriteString("4. Untuk operasi header-detail, simpan parent dan child dalam satu transaksi.\n")
	builder.WriteString("5. Sertakan endpoint atau command untuk list, get detail, create, update, dan delete/archive sesuai metadata.\n")
	builder.WriteString("6. Sertakan DTO request/response, validasi, error terstruktur, migration hanya jika diminta, dan test.\n\n")

	builder.WriteString("TABLES DAN KOLOM:\n")
	if len(tables) == 0 {
		builder.WriteString("(Tidak ada tabel atau view pada schema ini.)\n")
	}
	for _, table := range tables {
		fmt.Fprintf(&builder, "- %s.%s [%s]\n", table.Schema, table.Name, table.Kind)
		for _, column := range columnsByTable[table.Name] {
			defaultValue := "none"
			if column.DefaultValue != nil {
				defaultValue = *column.DefaultValue
			}
			fmt.Fprintf(&builder, "  - %s: %s, nullable=%s, default=%s\n", column.Name, column.DataType, column.Nullable, defaultValue)
		}
		if tableKeys := keysByTable[table.Name]; len(tableKeys) > 0 {
			keyNames := make([]string, 0, len(tableKeys))
			for _, key := range tableKeys {
				keyNames = append(keyNames, key.Column)
			}
			fmt.Fprintf(&builder, "  - primary_key: (%s)\n", strings.Join(keyNames, ", "))
		} else {
			builder.WriteString("  - primary_key: none detected\n")
		}
	}

	builder.WriteString("\nSEMUA RELASI FOREIGN KEY:\n")
	if len(relations) == 0 {
		builder.WriteString("(Tidak ada foreign key yang terdeteksi pada schema ini.)\n")
	}
	for _, relation := range relations {
		fmt.Fprintf(&builder, "- %s: %s.%s -> %s.%s.%s\n",
			relation.ConstraintName,
			schema, relation.FromTable, relation.FromColumn,
			relation.ToSchema, relation.ToTable, relation.ToColumn)
	}

	builder.WriteString("\nHASIL YANG DIMINTA:\n")
	builder.WriteString("- Jelaskan entity dan relasi yang terdeteksi.\n")
	builder.WriteString("- Usulkan kontrak API CRUD dan contoh payload JSON.\n")
	builder.WriteString("- Tulis source code Go yang dapat dikompilasi, dengan context timeout dan transaction boundary yang benar.\n")
	builder.WriteString("- Sertakan strategi pagination, filtering, sorting, dan error handling jika relevan.\n")
	builder.WriteString("- Nyatakan asumsi atau metadata yang kurang sebelum mengimplementasikan bagian yang ambigu.\n")

	return builder.String()
}
