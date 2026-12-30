package schema

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/lib/pq"
)

// Postgres inspects a database selected through standard PG* environment
// variables. Schema optionally limits the catalog to one exact schema name.
type Postgres struct {
	Schema string
}

func (p Postgres) Inspect(ctx context.Context) (Database, error) {
	db, err := sql.Open("postgres", "application_name=schemalens connect_timeout=10")
	if err != nil {
		return Database{}, fmt.Errorf("configure PostgreSQL connection: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	return InspectPostgres(ctx, db, p.Schema)
}

// InspectPostgres takes one consistent, server-enforced read-only snapshot.
// All queries target pg_catalog; application tables are never queried.
func InspectPostgres(ctx context.Context, db *sql.DB, namespace string) (Database, error) {
	result := Database{Engine: "PostgreSQL", Tables: []Table{}}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	})
	if err != nil {
		return result, fmt.Errorf("open PostgreSQL read-only transaction: %w", err)
	}
	defer tx.Rollback()
	// Make catalog name resolution independent of the login's search_path.
	if _, err := tx.ExecContext(ctx, "SET LOCAL search_path TO pg_catalog"); err != nil {
		return result, err
	}
	if err := tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&result.Name); err != nil {
		return result, err
	}
	var oids []int64
	err = collect(ctx, tx, `
SELECT c.oid::bigint, n.nspname,
       quote_ident(n.nspname)||'.'||quote_ident(c.relname),
       CASE c.relkind WHEN 'v' THEN 'view' WHEN 'm' THEN 'materialized view'
            WHEN 'p' THEN 'partitioned table' WHEN 'f' THEN 'foreign table'
            ELSE 'table' END,
       CASE WHEN c.relkind IN ('v','m') THEN pg_get_viewdef(c.oid,true)
            ELSE '' END
FROM pg_class c
JOIN pg_namespace n ON n.oid=c.relnamespace
WHERE c.relkind IN ('r','p','v','m','f')
  AND n.nspname <> 'information_schema'
  AND left(n.nspname,3) <> 'pg_'
  AND ($1 = '' OR n.nspname = $1)
  AND has_schema_privilege(n.oid,'USAGE')
ORDER BY n.nspname,c.relname`, []any{namespace}, func(r *sql.Rows) error {
		var oid int64
		t := Table{Columns: []Column{}, ForeignKeys: []ForeignKey{}, Indexes: []Index{}}
		if err := r.Scan(&oid, &t.Schema, &t.Name, &t.Kind, &t.DDL); err != nil {
			return err
		}
		oids = append(oids, oid)
		result.Tables = append(result.Tables, t)
		return nil
	})
	if err != nil {
		return result, fmt.Errorf("read PostgreSQL catalog (PostgreSQL 12+ required): %w", err)
	}
	for i := range result.Tables {
		if err := inspectPostgresTable(ctx, tx, oids[i], &result.Tables[i]); err != nil {
			return result, fmt.Errorf("inspect %q: %w", result.Tables[i].Name, err)
		}
	}
	return result, tx.Commit()
}

func inspectPostgresTable(ctx context.Context, tx *sql.Tx, oid int64, t *Table) error {
	args := []any{oid}
	err := collect(ctx, tx, `
SELECT a.attname, format_type(a.atttypid,a.atttypmod), a.attnotnull,
       pg_get_expr(d.adbin,d.adrelid),
       coalesce((SELECT array_position(k.conkey,a.attnum)
                 FROM pg_constraint k
                 WHERE k.conrelid=a.attrelid AND k.contype='p'),0),
       a.attidentity::text, a.attgenerated::text
FROM pg_attribute a
LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum
WHERE a.attrelid=$1::oid AND a.attnum>0 AND NOT a.attisdropped
ORDER BY a.attnum`, args, func(r *sql.Rows) error {
		var c Column
		if err := r.Scan(&c.Name, &c.Type, &c.NotNull, &c.Default, &c.PrimaryKey, &c.Identity, &c.Generated); err != nil {
			return err
		}
		t.Columns = append(t.Columns, c)
		return nil
	})
	if err != nil {
		return err
	}
	err = collect(ctx, tx, `
SELECT k.oid::bigint, (f.pos-1)::int,
       quote_ident(n.nspname)||'.'||quote_ident(c.relname), a.attname, b.attname,
       CASE k.confupdtype WHEN 'a' THEN 'NO ACTION' WHEN 'r' THEN 'RESTRICT'
            WHEN 'c' THEN 'CASCADE' WHEN 'n' THEN 'SET NULL' WHEN 'd' THEN 'SET DEFAULT' END,
       CASE k.confdeltype WHEN 'a' THEN 'NO ACTION' WHEN 'r' THEN 'RESTRICT'
            WHEN 'c' THEN 'CASCADE' WHEN 'n' THEN 'SET NULL' WHEN 'd' THEN 'SET DEFAULT' END,
       CASE k.confmatchtype WHEN 'f' THEN 'FULL' WHEN 'p' THEN 'PARTIAL' ELSE 'SIMPLE' END
FROM pg_constraint k
JOIN pg_class c ON c.oid=k.confrelid
JOIN pg_namespace n ON n.oid=c.relnamespace
CROSS JOIN LATERAL unnest(k.conkey,k.confkey) WITH ORDINALITY AS f(src,dst,pos)
JOIN pg_attribute a ON a.attrelid=k.conrelid AND a.attnum=f.src
JOIN pg_attribute b ON b.attrelid=k.confrelid AND b.attnum=f.dst
WHERE k.conrelid=$1::oid AND k.contype='f'
ORDER BY k.oid,f.pos`, args, func(r *sql.Rows) error {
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

	var indexOIDs []int64
	err = collect(ctx, tx, `
SELECT c.oid::bigint, c.relname, i.indisunique,
       CASE WHEN i.indisprimary THEN 'pk'
            WHEN EXISTS (SELECT 1 FROM pg_constraint k
                         WHERE k.conindid=i.indexrelid AND k.conrelid=i.indrelid
                         AND k.contype='u') THEN 'unique constraint' ELSE 'index' END,
       i.indpred IS NOT NULL, pg_get_indexdef(c.oid), NOT i.indisvalid,
       am.amname
FROM pg_index i
JOIN pg_class c ON c.oid=i.indexrelid
JOIN pg_am am ON am.oid=c.relam
WHERE i.indrelid=$1::oid
ORDER BY c.relname`, args, func(r *sql.Rows) error {
		idx := Index{Columns: []IndexColumn{}}
		var indexOID int64
		if err := r.Scan(&indexOID, &idx.Name, &idx.Unique, &idx.Origin, &idx.Partial, &idx.DDL, &idx.Invalid, &idx.Method); err != nil {
			return err
		}
		indexOIDs = append(indexOIDs, indexOID)
		t.Indexes = append(t.Indexes, idx)
		return nil
	})
	if err != nil {
		return err
	}
	for j := range t.Indexes {
		idx := &t.Indexes[j]
		err := collect(ctx, tx, `
SELECT a.attname, (k.pos-1)::int,
       CASE WHEN k.attnum=0 THEN -2 ELSE k.attnum END,
       coalesce((i.indoption[k.pos::int-1] & 1) <> 0,false),
       CASE WHEN k.attnum=0 THEN pg_get_indexdef(i.indexrelid,k.pos::int,true) ELSE '' END
FROM pg_index i
CROSS JOIN LATERAL unnest(i.indkey) WITH ORDINALITY AS k(attnum,pos)
LEFT JOIN pg_attribute a ON a.attrelid=i.indrelid AND a.attnum=k.attnum
WHERE i.indexrelid=$1::oid AND k.pos<=i.indnkeyatts
ORDER BY k.pos`, []any{indexOIDs[j]}, func(r *sql.Rows) error {
			var c IndexColumn
			if err := r.Scan(&c.Name, &c.Position, &c.CID, &c.Descending, &c.Expression); err != nil {
				return err
			}
			idx.Columns = append(idx.Columns, c)
			return nil
		})
		if err != nil {
			return err
		}
	}

	// PostgreSQL has no single stored CREATE TABLE statement; show server
	// deparsed constraints and view definitions, not invented full DDL.
	if t.Kind == "view" || t.Kind == "materialized view" {
		t.DDL = "-- View query\n" + t.DDL
		return nil
	}
	var definitions []string
	err = collect(ctx, tx, `
SELECT 'CONSTRAINT '||quote_ident(conname)||' '||pg_get_constraintdef(oid,true)
FROM pg_constraint WHERE conrelid=$1::oid ORDER BY conname`, args, func(r *sql.Rows) error {
		var definition string
		if err := r.Scan(&definition); err != nil {
			return err
		}
		definitions = append(definitions, definition)
		return nil
	})
	if err != nil {
		return err
	}
	t.DDL = "-- Catalog constraint definitions (not complete CREATE TABLE SQL)"
	if len(definitions) == 0 {
		t.DDL += "\n-- No table constraints found."
	} else {
		t.DDL += "\n" + strings.Join(definitions, "\n")
	}
	return nil
}
