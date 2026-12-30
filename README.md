# SchemaLens

A read-only terminal explorer for relational database architecture. Inspect a
SQLite file without querying its application rows or changing its schema.

## Build

Go 1.23 or newer. Run from the directory containing `go.mod`:

```sh
go mod download
go test ./...
go vet ./...
mkdir -p build
go build -o build/schemalens ./cmd/schemalens
```

The first download requires internet access. The SQLite driver is pure Go;
no C compiler or SQLite command-line program is needed.

## Try it

```sh
./build/schemalens --demo
./build/schemalens path/to/database.sqlite
./build/schemalens --text path/to/database.sqlite
./build/schemalens --json path/to/database.sqlite > schema.json
./build/schemalens --version
```

The built-in demo contains four related tables, a view, primary and foreign
keys, a composite key, indexes, and CHECK and UNIQUE constraints. It runs
entirely in memory and does not create a database file.

Optional installation:

```sh
install -Dm755 build/schemalens ~/.local/bin/schemalens
```

## Navigation

| Key | Action |
| --- | --- |
| Up / Down or k / j | Select a table/view |
| Tab / Shift-Tab | Cycle detail sections |
| 1 / 2 / 3 / 4 | Columns / Relations / Indexes / SQL |
| Page Up / Page Down or u / d | Scroll details |
| Home / End | Top / bottom of details |
| q / Ctrl+C | Quit |

## What's included

- User tables, virtual tables and views (excludes internal and shadow tables).
- Column declarations, default values, declared NOT NULL, and primary key order.
- Declared foreign keys (including incoming and outgoing links and composite
  key column order). Implicit target columns appear as primary key.
- Indexes, uniqueness, origin, partial indexes, expression markers, and key order.
- Original CREATE statements, including CHECK constraints and view definitions.
- JSON output for automation, plain-text report, and interactive terminal UI.

Existing databases open with SQLite URI `mode=ro`. SchemaLens reads catalog
metadata, not application rows. A WAL-mode file may require access to its
associated WAL/SHM files; SQLite may create or update sidecar files as part of
read-only access depending on SQLite and filesystem conditions.

## Limitations

SQLite only for v0.1.0. The report covers logical schema in the main database,
not physical storage, query plans, trigger dependencies, view lineage, or
relationships without declared foreign keys. Nullability flags reflect the
declared NOT NULL metadata; SQLite can impose additional rules on primary
keys. CHECK constraints and index expressions are shown in SQL rather than
parsed into separate structured fields. Invalid view definitions may cause
inspection to fail. No credentials are collected or stored.

The catalog adapter is separate from the interface so PostgreSQL and other
engines can be added in later versions.

## Roadmap

- PostgreSQL adapter using system catalogs
- Mermaid and Graphviz entity-relationship diagrams
- Schema comparison and migration review
- Index and schema quality checks
- MySQL and SQL Server adapters
