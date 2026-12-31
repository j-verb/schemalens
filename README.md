<img width="1007" height="545" alt="schemalens" src="https://github.com/user-attachments/assets/e9c9dfff-5d9d-4339-847b-0fd4027a18cf" />
# SchemaLens

A read-only terminal explorer for relational database architecture. Inspect
SQLite files and PostgreSQL databases without querying their application rows
or changing their schemas.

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
<img width="1007" height="545" alt="schemalens" src="https://github.com/user-attachments/assets/d6d96262-10d5-4404-85fd-6de249f3678a" />

```

## Navigation

| Key | Action |
| --- | --- |
| Up / Down or k / j | Select a table/view |
| Tab / Shift-Tab | Cycle detail sections |
| / | Search/filter database objects by name |
| Enter / Esc (search) | Apply / clear the object filter |
| 1 / 2 / 3 / 4 / 5 / 6 | Columns / Relations / Indexes / SQL / Architecture / Analysis |
| a | Toggle current table / database-wide findings (Analysis) |
| n / p | Next / previous relationship (Architecture) |
| Enter | Navigate to the other table in the active relationship |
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
- Navigable foreign-key architecture diagrams and Mermaid / Graphviz exports.
- Metadata-only design and index review findings with optional candidate index SQL.
- Directional schema comparisons, text/JSON exports and interactive diff review.

Existing databases open with SQLite URI `mode=ro`. SchemaLens reads catalog
metadata, not application rows. A WAL-mode file may require access to its
associated WAL/SHM files; SQLite may create or update sidecar files as part of
read-only access depending on SQLite and filesystem conditions.

## Limitations

The report covers logical schema (the main database for SQLite),
not physical storage, query plans, trigger dependencies, view lineage, or
relationships without declared foreign keys. Nullability flags reflect the
declared NOT NULL metadata; SQLite can impose additional rules on primary
keys. CHECK constraints and index expressions are shown in SQL rather than
parsed into separate structured fields. Invalid view definitions may cause
inspection to fail. No credentials are collected or stored.

The catalog adapters are separate from the interface so other engines can be
added in later versions.

## Roadmap

- MySQL and SQL Server adapters

## PostgreSQL (v0.2.0)

PostgreSQL 12+ is supported alongside SQLite. The same TUI, text report and
JSON export work with PostgreSQL system catalogs. Connect using the standard
`PGHOST`, `PGPORT`, `PGDATABASE`, `PGUSER` and `PGSSLMODE` environment
variables. No connection string or password is accepted as a command-line
argument. Use a dedicated minimally privileged account and a protected
`~/.pgpass` (mode 0600), or enter the password into an environment variable
for a short-lived shell session without putting it in shell history.

For a local Ubuntu PostgreSQL instance using the Unix socket and peer
authentication, assuming your Linux user has a corresponding database role:

```sh
PGHOST=/var/run/postgresql PGDATABASE=mydb PGSSLMODE=disable ./build/schemalens --postgres
```

For a remote connection, configure a trusted CA certificate via
`PGSSLROOTCERT` and use certificate and hostname verification:

```sh
PGHOST=db.example.org PGPORT=5432 PGDATABASE=mydb PGUSER=reader PGSSLMODE=verify-full ./build/schemalens --postgres
```

Once the connection environment is configured:

```sh
./build/schemalens --postgres --schema public
./build/schemalens --postgres --text
./build/schemalens --postgres --json > schema.json
```

The default scans non-system schemas for which the role has USAGE; `--schema`
limits the results to one exact schema name. This is catalog visibility, not
a guarantee that the role can read application rows. Cross-schema foreign
key targets are shown even if they lie outside the selected schema. All
objects use schema-qualified names to avoid collisions.

PostgreSQL metadata includes ordinary, partitioned and foreign tables, views
and materialized views, identity/generated columns, declared nullability,
composite primary and foreign keys, constraint definitions, index methods,
expression and partial indexes, and index validity. The SQL tab displays
server-deparsed constraints or view queries, not complete CREATE TABLE
statements. Index definitions are available in the Indexes tab. Index INCLUDE
columns are visible in the original index definition, rather than the key
column list. Inherited/partition constraints may also appear on child tables.

Every inspection uses a repeatable-read, read-only transaction and catalog
queries. This is not a substitute for a least-privilege database login.
SchemaLens does not run application SQL or save credentials.

### PostgreSQL integration tests

Run against a disposable PostgreSQL database where the test role may create
schemas. Unlike normal SchemaLens inspection, the test creates and drops its
own uniquely named fixture schemas.

```sh
SCHEMALENS_PG_TEST=1 go test ./internal/schema -run TestPostgresIntegration -v
```

### Try a sample database

If PostgreSQL is installed and your local Linux user has a corresponding
PostgreSQL role allowed to create databases, run:

```sh
createdb schemalens_demo
psql -v ON_ERROR_STOP=1 -d schemalens_demo -f examples/postgres_demo.sql
PGHOST=/var/run/postgresql PGDATABASE=schemalens_demo PGSSLMODE=disable ./build/schemalens --postgres --schema shop
```

The fixture creates a new `shop` schema with four related tables, a view,
identity columns, keys, constraints and indexes. Use a fresh disposable
database; the script deliberately does not drop or overwrite existing objects.

## Architecture diagrams (v0.3.0)

Press **5** to open the Architecture tab. Each diagram shows the chosen
foreign-key relationship between two table cards, with PK and FK badges.
The arrow points from child (referencing table) to parent (referenced table).
Use `n` and `p` to examine the selected table's connections, and Enter to
focus the other table. Arrow keys still select tables; `u` and `d` scroll.
The view stacks its cards in smaller terminal panes. It also handles
self-references and shows targets outside the inspected schema as unavailable
for navigation. Long key names can be inspected in the Columns or Relations tab.

Export the complete inspected graph without opening the terminal UI:

```sh
./build/schemalens --demo --mermaid > architecture.mmd
./build/schemalens --demo --dot > architecture.dot
./build/schemalens --mermaid path/to/database.sqlite > architecture.mmd
./build/schemalens --postgres --dot > architecture.dot
```

Mermaid source is a flowchart-style entity-relationship diagram; paste it into
a Mermaid-enabled Markdown document or renderer. Graphviz is optional and
only needed to render DOT files, not to run SchemaLens:

```sh
dot -Tsvg architecture.dot -o architecture.svg
dot -Tpng architecture.dot -o architecture.png
```

Both formats include all inspected objects, badges for their declared PK/FK
columns and one directed edge per declared foreign-key constraint. Composite
foreign keys retain their column mappings in order. SQLite implicit target
columns are resolved from the inspected primary key when available. References
outside the inspected catalog are represented by placeholder nodes.
These are logical dependency diagrams: cardinality, view lineage, inferred
links and physical storage are not estimated. Exports can contain sensitive
schema names; keep them private when the database is confidential.

## Schema analysis (v0.4.0)

Press **6** for the Analysis tab and **a** to toggle between the selected
table and all inspected objects. Use Up/Down to select tables and u/d to
scroll. Findings are grouped into review and informational categories.

```sh
./build/schemalens --demo --analyze
./build/schemalens --analyze path/to/database.sqlite
./build/schemalens --postgres --analyze
./build/schemalens --demo --analyze-json > analysis.json
```

The demo flags the `order_items.product_id` foreign key as a candidate for
an index; the composite primary key already covers `order_id` as a leading
column. The analyzer also identifies:

- Ordinary or partitioned tables without a declared primary key.
- Foreign keys without a potential full, valid B-tree leading-key match
  (all composite referencing columns must form the leading set, in any order).
  SQLite's implicit INTEGER PRIMARY KEY rowid is also considered.
- Invalid PostgreSQL indexes.
- Possible overlapping nonunique index keys, including equal keys and ordered
  prefixes. This is informational, **not** a recommendation to drop an index.
- Referenced objects outside the inspected catalog.

Partial, invalid, expression-leading and non-B-tree indexes are not treated
as full foreign-key coverage. A matching index is only a potential match:
collations, operator classes, workloads and other properties can affect use.
The overlap rule compares simple non-partial key columns and directions,
not full semantic equivalence (for example INCLUDE columns may differ).

Reports are derived only from the read-only catalog snapshot. No rows,
query plans, workload statistics or table sizes are examined. The candidate
CREATE INDEX statements are suggestions for review and are never executed
by SchemaLens. Verify permissions, name collisions, query plans and the cost
of maintenance/locking before running any candidate manually. No findings
does not imply an optimal or healthy database design.

## Schema comparison (v0.5.0)

Compare an older schema (before) to a newer schema (after). The first argument
is the baseline. SQLite databases are opened read-only:

```sh
./build/schemalens compare old.sqlite new.sqlite
./build/schemalens compare --tui old.sqlite new.sqlite
./build/schemalens compare --json old.sqlite new.sqlite > changes.json
./build/schemalens compare --demo --tui
```

The comparison screen uses green additions, red removals and amber changes.
Use Up/Down to select differences, 1–4 to filter All/Added/Removed/Changed,
u/d to scroll and q to quit. The normal explorer also has bordered panels
in wide terminals, a structured column display and a / object filter.
Press Enter to keep the filter and Esc to clear it.

For PostgreSQL, export each environment's catalog with its own connection
settings and then compare the snapshots offline. SQLite catalog snapshots
also work. Do not compare different database engines or unrelated schema
filters.

```sh
# Configure PG* variables for the baseline database first.
./build/schemalens --postgres --schema public --json > before.json
# Configure PG* variables for the target database.
./build/schemalens --postgres --schema public --json > after.json
./build/schemalens compare --snapshots --tui before.json after.json
./build/schemalens compare --snapshots --json before.json after.json > changes.json
```

The report compares table/view additions and removals, named columns
(including declaration, order, nullability, default, identity and key
position), named indexes, grouped foreign-key definitions, and captured
SQL definitions (including available CHECK/UNIQUE and view definitions).
Internal PostgreSQL OIDs and physical index column IDs are ignored.
SQLite names are matched case-insensitively for ASCII; PostgreSQL names
are matched exactly. Entire added/removed tables are counted once; their
details include columns and captured DDL. Physical data and row counts are
not examined. SQL is compared textually, so equivalent formatting changes
can appear as differences, and structural changes may also change the SQL
definition. Renames appear as additions/removals; foreign keys sharing the
same referencing-column tuple are compared as a group. Only metadata
captured by the adapters is compared, not every possible database object
or property. No migration SQL is generated or executed. Keep snapshots
private if schema definitions are sensitive.

## Interface refresh (v0.5.1)

SchemaLens now uses the visual palette of its companion Codelex: emerald
section headings and active tabs, slate borders, blue selected rows, purple
SQL accents, amber primary-key/review indicators and shaded SQL code blocks.
The layout includes labeled panels, a search field and object position
counts. Wide terminals keep objects and details side by side; narrow panes
stack them and very small panes use a compact layout.

Press **?** to open contextual keyboard shortcuts in the explorer or compare
screen; press ? or Esc to close them. SQL blocks are visually wrapped in the
terminal—use the CLI's text/JSON output for copying long statements.
Changed comparison entries show Before and After side by side when the
detail pane is wide enough, and stack otherwise. Existing commands and
database adapters are unchanged.
