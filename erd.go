package neon

import (
	"context"
)

// ERDColumn adalah kolom tabel yang ditampilkan pada diagram relasi.
type ERDColumn struct {
	Name       string `json:"name"`
	DataType   string `json:"data_type"`
	Nullable   string `json:"nullable"`
	PrimaryKey bool   `json:"primary_key"`
}

// ERDTable adalah node tabel atau view pada diagram.
type ERDTable struct {
	Schema  string      `json:"schema"`
	Name    string      `json:"name"`
	Kind    string      `json:"kind"`
	Columns []ERDColumn `json:"columns"`
}

// ERDRelation adalah garis foreign key antar node tabel.
type ERDRelation struct {
	Constraint string `json:"constraint"`
	FromTable  string `json:"from_table"`
	FromColumn string `json:"from_column"`
	ToSchema   string `json:"to_schema"`
	ToTable    string `json:"to_table"`
	ToColumn   string `json:"to_column"`
}

// ERD berisi metadata read-only untuk menggambar entity relationship diagram.
type ERD struct {
	Schema    string        `json:"schema"`
	Tables    []ERDTable    `json:"tables"`
	Relations []ERDRelation `json:"relations"`
}

// GetERD membaca tabel, kolom, primary key, dan foreign key pada schema.
// Jika schema kosong, digunakan public. Method ini tidak mengubah database.
func (c *Client) GetERD(ctx context.Context, schema string) (ERD, error) {
	schema = normalizeSchema(schema)
	tables, err := c.ListTables(ctx, schema)
	if err != nil {
		return ERD{}, err
	}
	columns, err := c.promptColumns(ctx, schema)
	if err != nil {
		return ERD{}, err
	}
	keys, err := c.promptPrimaryKeys(ctx, schema)
	if err != nil {
		return ERD{}, err
	}
	relations, err := c.promptRelations(ctx, schema)
	if err != nil {
		return ERD{}, err
	}

	keysByTable := make(map[string]map[string]bool)
	for _, key := range keys {
		if keysByTable[key.Table] == nil {
			keysByTable[key.Table] = make(map[string]bool)
		}
		keysByTable[key.Table][key.Column] = true
	}
	columnsByTable := make(map[string][]ERDColumn)
	for _, column := range columns {
		columnsByTable[column.Table] = append(columnsByTable[column.Table], ERDColumn{
			Name:       column.Name,
			DataType:   column.DataType,
			Nullable:   column.Nullable,
			PrimaryKey: keysByTable[column.Table][column.Name],
		})
	}

	result := ERD{Schema: schema, Tables: make([]ERDTable, 0, len(tables)), Relations: make([]ERDRelation, 0, len(relations))}
	for _, table := range tables {
		result.Tables = append(result.Tables, ERDTable{
			Schema:  table.Schema,
			Name:    table.Name,
			Kind:    table.Kind,
			Columns: columnsByTable[table.Name],
		})
	}
	for _, relation := range relations {
		result.Relations = append(result.Relations, ERDRelation{
			Constraint: relation.ConstraintName,
			FromTable:  relation.FromTable,
			FromColumn: relation.FromColumn,
			ToSchema:   relation.ToSchema,
			ToTable:    relation.ToTable,
			ToColumn:   relation.ToColumn,
		})
	}
	return result, nil
}

func normalizeSchema(schema string) string {
	if schema == "" {
		return "public"
	}
	return schema
}
