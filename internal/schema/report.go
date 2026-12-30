package schema

import (
	"fmt"
	"strings"
	"unicode"
)

// SafeText prevents catalog strings from injecting terminal control sequences.
func SafeText(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return '�'
		}
		return r
	}, s)
}

func OneLine(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(SafeText(s), "\n", " "), "\t", " ")
}

func Summary(d Database) string {
	tables, views, keys, indexes := 0, 0, 0, 0
	for _, t := range d.Tables {
		if t.Kind == "view" || t.Kind == "materialized view" {
			views++
		} else {
			tables++
		}
		for _, fk := range t.ForeignKeys {
			if fk.Sequence == 0 {
				keys++
			}
		}
		indexes += len(t.Indexes)
	}
	return fmt.Sprintf("%d tables  ·  %d views  ·  %d foreign keys  ·  %d indexes", tables, views, keys, indexes)
}

func Columns(t Table) string {
	var b strings.Builder
	for _, c := range t.Columns {
		flags := []string{}
		if c.PrimaryKey > 0 {
			flags = append(flags, fmt.Sprintf("PK[%d]", c.PrimaryKey))
		}
		for _, fk := range t.ForeignKeys {
			if fk.From == c.Name {
				flags = append(flags, "FK")
				break
			}
		}
		if c.NotNull {
			flags = append(flags, "NOT NULL")
		}
		if c.Identity == "a" {
			flags = append(flags, "IDENTITY ALWAYS")
		}
		if c.Identity == "d" {
			flags = append(flags, "IDENTITY BY DEFAULT")
		}
		if c.Generated != "" {
			generated := "GENERATED"
			if c.Generated == "s" {
				generated += " STORED"
			}
			if c.Generated == "v" {
				generated += " VIRTUAL"
			}
			if c.Default != nil {
				generated += " AS " + OneLine(*c.Default)
			}
			flags = append(flags, generated)
		} else if c.Default != nil {
			flags = append(flags, "DEFAULT "+OneLine(*c.Default))
		}
		switch c.Hidden {
		case 1:
			flags = append(flags, "HIDDEN")
		case 2:
			flags = append(flags, "GENERATED VIRTUAL")
		case 3:
			flags = append(flags, "GENERATED STORED")
		}
		typ := OneLine(c.Type)
		if typ == "" {
			typ = "(untyped)"
		}
		fmt.Fprintf(&b, "%s  %s", OneLine(c.Name), typ)
		if len(flags) > 0 {
			fmt.Fprintf(&b, "  [%s]", strings.Join(flags, ", "))
		}
		b.WriteByte('\n')
	}
	if b.Len() == 0 {
		return "No columns."
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func Relationships(d Database, selected string) string {
	var b strings.Builder
	for _, t := range d.Tables {
		for _, fk := range t.ForeignKeys {
			if selected != "" {
				matches := func(a string) bool {
					if d.Engine == "PostgreSQL" {
						return a == selected
					}
					return strings.EqualFold(a, selected)
				}
				if !matches(t.Name) && !matches(fk.Table) {
					continue
				}
			}
			to := "(primary key)"
			if fk.To != nil {
				to = OneLine(*fk.To)
			}
			fmt.Fprintf(&b, "%s.%s → %s.%s\n  FK #%d · column %d · delete %s · update %s\n\n", OneLine(t.Name), OneLine(fk.From), OneLine(fk.Table), to, fk.ID, fk.Sequence+1, OneLine(fk.OnDelete), OneLine(fk.OnUpdate))
		}
	}
	if b.Len() == 0 {
		return "No declared foreign keys."
	}
	return strings.TrimSpace(b.String())
}

func Indexes(t Table) string {
	var b strings.Builder
	for _, idx := range t.Indexes {
		flags := []string{idx.Origin}
		if idx.Unique {
			flags = append(flags, "unique")
		}
		if idx.Partial {
			flags = append(flags, "partial")
		}
		if idx.Invalid {
			flags = append(flags, "invalid")
		}
		if idx.Method != "" {
			flags = append(flags, OneLine(idx.Method))
		}
		fmt.Fprintf(&b, "%s [%s]\n", OneLine(idx.Name), strings.Join(flags, ", "))
		for _, c := range idx.Columns {
			name := "(expression)"
			if c.CID == -1 {
				name = "(rowid)"
			}
			if c.Name != nil {
				name = OneLine(*c.Name)
			}
			if c.Expression != "" {
				name = OneLine(c.Expression)
			}
			order := "ASC"
			if c.Descending {
				order = "DESC"
			}
			if idx.Method != "" && idx.Method != "btree" {
				order = ""
			}
			fmt.Fprintf(&b, "  %s %s\n", name, order)
		}
		if idx.DDL != "" {
			fmt.Fprintf(&b, "  %s\n", SafeText(idx.DDL))
		}
		b.WriteByte('\n')
	}
	if b.Len() == 0 {
		return "No indexes."
	}
	return strings.TrimSpace(b.String())
}
