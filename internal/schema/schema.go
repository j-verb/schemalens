// Package schema describes database metadata independently of any database engine.
package schema

import "context"

type Column struct {
	Name       string  `json:"name"`
	Type       string  `json:"type"`
	NotNull    bool    `json:"not_null"`
	Default    *string `json:"default,omitempty"`
	Identity   string  `json:"identity,omitempty"`
	Generated  string  `json:"generated,omitempty"`
	PrimaryKey int     `json:"primary_key_position,omitempty"`
	Hidden     int     `json:"hidden,omitempty"`
}

type ForeignKey struct {
	ID       int64   `json:"id"`
	Sequence int     `json:"sequence"`
	Table    string  `json:"referenced_table"`
	From     string  `json:"from"`
	To       *string `json:"to,omitempty"`
	OnUpdate string  `json:"on_update"`
	OnDelete string  `json:"on_delete"`
	Match    string  `json:"match"`
}

type IndexColumn struct {
	Name       *string `json:"name,omitempty"`
	Position   int     `json:"position"`
	CID        int     `json:"cid"`
	Descending bool    `json:"descending"`
	Expression string  `json:"expression,omitempty"`
}

type Index struct {
	Name    string        `json:"name"`
	Unique  bool          `json:"unique"`
	Origin  string        `json:"origin"`
	Partial bool          `json:"partial"`
	Invalid bool          `json:"invalid,omitempty"`
	Method  string        `json:"method,omitempty"`
	Columns []IndexColumn `json:"columns"`
	DDL     string        `json:"ddl,omitempty"`
}

type Table struct {
	Schema      string       `json:"schema,omitempty"`
	Name        string       `json:"name"`
	Kind        string       `json:"kind"`
	DDL         string       `json:"ddl"`
	Columns     []Column     `json:"columns"`
	ForeignKeys []ForeignKey `json:"foreign_keys"`
	Indexes     []Index      `json:"indexes"`
}

type Database struct {
	Name   string  `json:"name"`
	Engine string  `json:"engine"`
	Tables []Table `json:"tables"`
}

// Inspector is the adapter boundary for future database engines.
type Inspector interface {
	Inspect(context.Context) (Database, error)
}
