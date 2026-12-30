package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/j-verb/schemalens/internal/analysis"
	"github.com/j-verb/schemalens/internal/architecture"
	"github.com/j-verb/schemalens/internal/schema"
	"github.com/j-verb/schemalens/internal/tui"
)

const version = "0.5.1"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "schemalens:", schema.OneLine(err.Error()))
		os.Exit(1)
	}
}

func run(args []string, out, errOut io.Writer) error {
	if len(args) > 0 && args[0] == "compare" {
		return runCompare(args[1:], out, errOut)
	}
	fs := flag.NewFlagSet("schemalens", flag.ContinueOnError)
	fs.SetOutput(errOut)
	demo := fs.Bool("demo", false, "inspect a built-in in-memory example")
	postgres := fs.Bool("postgres", false, "inspect PostgreSQL using standard PG* environment variables")
	namespace := fs.String("schema", "", "limit PostgreSQL inspection to an exact schema name")
	jsonOutput := fs.Bool("json", false, "export catalog as JSON")
	textOutput := fs.Bool("text", false, "print a plain text architecture report")
	mermaidOutput := fs.Bool("mermaid", false, "export an entity relationship diagram as Mermaid source")
	dotOutput := fs.Bool("dot", false, "export an entity relationship diagram as Graphviz DOT")
	analyze := fs.Bool("analyze", false, "print metadata-only schema and index review findings")
	analyzeJSON := fs.Bool("analyze-json", false, "export analysis findings as JSON")
	showVersion := fs.Bool("version", false, "show version")
	fs.Usage = func() {
		fmt.Fprintln(errOut, "Usage: schemalens [--text | --json | --mermaid | --dot | --analyze | --analyze-json] <database.sqlite>\n       schemalens [--text | --json | --mermaid | --dot | --analyze | --analyze-json] --demo\n       schemalens [--text | --json | --mermaid | --dot | --analyze | --analyze-json] --postgres [--schema public]\n       schemalens --version\n       schemalens compare --help")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if *showVersion {
		_, err := fmt.Fprintln(out, "SchemaLens v"+version)
		return err
	}
	outputs := 0
	for _, on := range []bool{*textOutput, *jsonOutput, *mermaidOutput, *dotOutput, *analyze, *analyzeJSON} {
		if on {
			outputs++
		}
	}
	if outputs > 1 {
		return fmt.Errorf("choose one output mode: --text, --json, --mermaid, --dot, --analyze or --analyze-json")
	}
	if *namespace != "" && !*postgres {
		return fmt.Errorf("--schema requires --postgres")
	}
	if (*demo && *postgres) || ((*demo || *postgres) && fs.NArg() != 0) || (!*demo && !*postgres && fs.NArg() != 1) {
		fs.Usage()
		return fmt.Errorf("provide one SQLite file, --demo, or --postgres")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var db schema.Database
	var err error
	if *demo {
		db, err = schema.Demo(ctx)
	} else if *postgres {
		db, err = (schema.Postgres{Schema: *namespace}).Inspect(ctx)
	} else {
		db, err = (schema.SQLite{Path: fs.Arg(0)}).Inspect(ctx)
	}
	if err != nil {
		return err
	}
	if *analyze || *analyzeJSON {
		report := analysis.Inspect(db)
		if *analyzeJSON {
			enc := json.NewEncoder(out)
			enc.SetIndent("", "  ")
			return enc.Encode(report)
		}
		_, err = fmt.Fprint(out, analysis.Text(report))
		return err
	}
	if *mermaidOutput {
		_, err = fmt.Fprint(out, architecture.Mermaid(architecture.Build(db)))
		return err
	}
	if *dotOutput {
		_, err = fmt.Fprint(out, architecture.DOT(architecture.Build(db)))
		return err
	}
	if *jsonOutput {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(db)
	}
	if *textOutput {
		var b strings.Builder
		fmt.Fprintf(&b, "SchemaLens · %s (%s)\n%s\n", schema.OneLine(db.Name), db.Engine, schema.Summary(db))
		for _, t := range db.Tables {
			fmt.Fprintf(&b, "\n%s [%s]\n%s\nIndexes:\n%s\nSQL:\n%s\n", schema.OneLine(t.Name), t.Kind, schema.Columns(t), schema.Indexes(t), schema.SafeText(t.DDL))
		}
		fmt.Fprintf(&b, "\nRelationships\n%s\n", schema.Relationships(db, ""))
		_, err = fmt.Fprint(out, b.String())
		return err
	}
	_, err = tea.NewProgram(tui.New(db), tea.WithAltScreen(), tea.WithOutput(out)).Run()
	return err
}
