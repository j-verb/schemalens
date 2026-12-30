package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/j-verb/schemalens/internal/compare"
	"github.com/j-verb/schemalens/internal/schema"
	"github.com/j-verb/schemalens/internal/tui"
)

func runCompare(args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet("schemalens compare", flag.ContinueOnError)
	fs.SetOutput(errOut)
	demo := fs.Bool("demo", false, "compare built-in before and after schemas")
	snapshots := fs.Bool("snapshots", false, "read two SchemaLens --json snapshots instead of SQLite files")
	asJSON := fs.Bool("json", false, "export comparison as JSON")
	interactive := fs.Bool("tui", false, "open the interactive comparison screen")
	fs.Usage = func() {
		fmt.Fprintln(errOut, "Usage: schemalens compare [--json | --tui] before.sqlite after.sqlite\n       schemalens compare [--json | --tui] --snapshots before.json after.json\n       schemalens compare [--json | --tui] --demo")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if (*asJSON && *interactive) || (*demo && *snapshots) || (*demo && fs.NArg() != 0) || (!*demo && fs.NArg() != 2) {
		fs.Usage()
		return fmt.Errorf("invalid comparison arguments")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	var before, after schema.Database
	var err error
	if *demo {
		before, after, err = compare.Demo(ctx)
	} else if *snapshots {
		before, err = readSnapshot(fs.Arg(0))
		if err == nil {
			after, err = readSnapshot(fs.Arg(1))
		}
	} else {
		before, err = (schema.SQLite{Path: fs.Arg(0)}).Inspect(ctx)
		if err == nil {
			after, err = (schema.SQLite{Path: fs.Arg(1)}).Inspect(ctx)
		}
	}
	if err != nil {
		return err
	}
	report, err := compare.Compare(before, after)
	if err != nil {
		return err
	}
	if *asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	if *interactive {
		_, err = tea.NewProgram(tui.NewComparison(report), tea.WithAltScreen(), tea.WithOutput(out)).Run()
		return err
	}
	_, err = fmt.Fprint(out, compare.Text(report))
	return err
}

func readSnapshot(path string) (schema.Database, error) {
	var d schema.Database
	f, err := os.Open(path)
	if err != nil {
		return d, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	if err = dec.Decode(&d); err != nil {
		return d, fmt.Errorf("read %s: %w", path, err)
	}
	var extra any
	if err = dec.Decode(&extra); err != io.EOF {
		return d, fmt.Errorf("read %s: expected exactly one JSON document", path)
	}
	if err = compare.Validate(d); err != nil {
		return d, fmt.Errorf("read %s: %w", path, err)
	}
	return d, nil
}
