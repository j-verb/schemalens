package schema

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type SQLite struct{ Path string }

// OpenSQLite does not create missing files and opens existing files read-only.
func OpenSQLite(path string) (*sql.DB, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular database file: %s", path)
	}
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(absolute)}
	uri.RawQuery = "mode=ro"
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func (s SQLite) Inspect(ctx context.Context) (Database, error) {
	db, err := OpenSQLite(s.Path)
	if err != nil {
		return Database{}, err
	}
	defer db.Close()
	return InspectSQLite(ctx, db, filepath.Base(s.Path))
}

// InspectSQLite reads catalog metadata only, inside one consistent transaction.
func InspectSQLite(ctx context.Context, db *sql.DB, name string) (Database, error) {
	result := Database{Name: name, Engine: "SQLite", Tables: []Table{}}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	err = collect(ctx, tx, `SELECT s.name, p.type, coalesce(s.sql,'')
FROM main.sqlite_schema AS s
JOIN pragma_table_list AS p ON p.name=s.name AND p.schema='main'
WHERE s.type IN ('table','view') AND p.type <> 'shadow'
AND substr(s.name,1,7) <> 'sqlite_'
ORDER BY s.name COLLATE NOCASE, s.name`, nil, func(r *sql.Rows) error {
		t := Table{Columns: []Column{}, ForeignKeys: []ForeignKey{}, Indexes: []Index{}}
		if err := r.Scan(&t.Name, &t.Kind, &t.DDL); err != nil {
			return err
		}
		result.Tables = append(result.Tables, t)
		return nil
	})
	if err != nil {
		return result, fmt.Errorf("read SQLite catalog: %w", err)
	}
	for i := range result.Tables {
		t := &result.Tables[i]
		if err := inspectTable(ctx, tx, t); err != nil {
			return result, fmt.Errorf("inspect %q: %w", t.Name, err)
		}
	}
	return result, tx.Commit()
}

func collect(ctx context.Context, tx *sql.Tx, query string, args []any, scan func(*sql.Rows) error) error {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

func inspectTable(ctx context.Context, tx *sql.Tx, t *Table) error {
	args := []any{t.Name}
	err := collect(ctx, tx, `SELECT name,type,"notnull",dflt_value,pk,hidden
FROM pragma_table_xinfo(?, 'main') ORDER BY cid`, args, func(r *sql.Rows) error {
		var c Column
		if err := r.Scan(&c.Name, &c.Type, &c.NotNull, &c.Default, &c.PrimaryKey, &c.Hidden); err != nil {
			return err
		}
		t.Columns = append(t.Columns, c)
		return nil
	})
	if err != nil {
		return err
	}
	if t.Kind == "view" {
		return nil
	}
	err = collect(ctx, tx, `SELECT id,seq,"table","from","to",on_update,on_delete,"match"
FROM pragma_foreign_key_list(?, 'main') ORDER BY id,seq`, args, func(r *sql.Rows) error {
		var f ForeignKey
		if err := r.Scan(&f.ID, &f.Sequence, &f.Table, &f.From, &f.To, &f.OnUpdate, &f.OnDelete, &f.Match); err != nil {
			return err
		}
		t.ForeignKeys = append(t.ForeignKeys, f)
		return nil
	})
	if err != nil {
		return err
	}
	err = collect(ctx, tx, `SELECT i.name,i."unique",i.origin,i.partial,coalesce(s.sql,'')
FROM pragma_index_list(?, 'main') AS i
LEFT JOIN main.sqlite_schema AS s ON s.type='index' AND s.name=i.name
ORDER BY i.name`, args, func(r *sql.Rows) error {
		idx := Index{Columns: []IndexColumn{}}
		if err := r.Scan(&idx.Name, &idx.Unique, &idx.Origin, &idx.Partial, &idx.DDL); err != nil {
			return err
		}
		t.Indexes = append(t.Indexes, idx)
		return nil
	})
	if err != nil {
		return err
	}
	for i := range t.Indexes {
		idx := &t.Indexes[i]
		err := collect(ctx, tx, `SELECT name,seqno,cid,"desc"
FROM pragma_index_xinfo(?, 'main') WHERE "key"=1 ORDER BY seqno`, []any{idx.Name}, func(r *sql.Rows) error {
			var c IndexColumn
			if err := r.Scan(&c.Name, &c.Position, &c.CID, &c.Descending); err != nil {
				return err
			}
			idx.Columns = append(idx.Columns, c)
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}
