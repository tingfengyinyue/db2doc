package render

import (
	"fmt"
	"strings"

	"github.com/tingfengyinyue/db2doc/internal/model"
)

// RenderMarkdown generates the full Markdown document for a database.
func RenderMarkdown(db *model.Database, includeER bool) string {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("# Database: %s\n\n", db.Name))

	// ER diagram
	if includeER {
		er := RenderMermaidER(db)
		if er != "" {
			b.WriteString("## ER Diagram\n\n")
			b.WriteString("```mermaid\n")
			b.WriteString(er)
			b.WriteString("```\n\n")
		}
	}

	// Overview table
	b.WriteString("## Overview\n\n")
	b.WriteString("| # | Table | Comment | Rows |\n")
	b.WriteString("|---|-------|---------|------|\n")
	for i, t := range db.Tables {
		comment := escapeMarkdown(t.Comment)
		b.WriteString(fmt.Sprintf("| %d | [%s](#%s) | %s | %d |\n",
			i+1, t.Name, strings.ToLower(t.Name), comment, t.RowCount))
	}
	b.WriteString("\n---\n\n")

	// Each table
	for _, t := range db.Tables {
		renderTable(&b, &t)
	}

	return b.String()
}

func renderTable(b *strings.Builder, t *model.Table) {
	header := t.Name
	if t.Comment != "" {
		header += fmt.Sprintf(" (%s)", t.Comment)
	}
	b.WriteString(fmt.Sprintf("## %s\n\n", header))

	// Columns
	b.WriteString("### Columns\n\n")
	b.WriteString("| # | Column | Type | Nullable | Default | Comment |\n")
	b.WriteString("|---|--------|------|----------|---------|--------|\n")
	for i, c := range t.Columns {
		nullable := "NO"
		if c.Nullable {
			nullable = "YES"
		}
		def := ""
		if c.Default != nil {
			def = escapeMarkdown(*c.Default)
		}
		name := c.Name
		if c.IsPrimaryKey {
			name = "**" + name + "** (PK)"
		}
		extra := ""
		if c.Extra != "" {
			extra = " " + c.Extra
		}
		b.WriteString(fmt.Sprintf("| %d | %s | %s | %s | %s | %s%s |\n",
			i+1, name, escapeMarkdown(c.Type), nullable, def, escapeMarkdown(c.Comment), extra))
	}
	b.WriteString("\n")

	// Indexes
	if len(t.Indexes) > 0 {
		b.WriteString("### Indexes\n\n")
		b.WriteString("| Index Name | Columns | Unique |\n")
		b.WriteString("|------------|---------|--------|\n")
		for _, idx := range t.Indexes {
			unique := "NO"
			if idx.IsUnique {
				unique = "YES"
			}
			b.WriteString(fmt.Sprintf("| %s | %s | %s |\n",
				idx.Name, strings.Join(idx.Columns, ", "), unique))
		}
		b.WriteString("\n")
	}

	// Foreign Keys
	if len(t.ForeignKeys) > 0 {
		b.WriteString("### Foreign Keys\n\n")
		b.WriteString("| FK Name | Columns | Ref Table | Ref Columns |\n")
		b.WriteString("|---------|---------|-----------|-------------|\n")
		for _, fk := range t.ForeignKeys {
			b.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n",
				fk.Name,
				strings.Join(fk.Columns, ", "),
				fk.RefTable,
				strings.Join(fk.RefColumns, ", ")))
		}
		b.WriteString("\n")
	}

	// DDL
	if t.CreateDDL != "" {
		b.WriteString("### DDL\n\n")
		b.WriteString("```sql\n")
		b.WriteString(t.CreateDDL)
		b.WriteString("\n```\n\n")
	}

	b.WriteString("---\n\n")
}

func escapeMarkdown(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}
