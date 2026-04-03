package render

import (
	"fmt"
	"strings"

	"github.com/tingfengyinyue/db2doc/internal/model"
)

// RenderMermaidER generates a Mermaid erDiagram string from database foreign key relationships.
func RenderMermaidER(db *model.Database) string {
	var b strings.Builder
	b.WriteString("erDiagram\n")

	hasRelations := false

	// Render relationships from foreign keys
	for _, t := range db.Tables {
		for _, fk := range t.ForeignKeys {
			hasRelations = true
			b.WriteString(fmt.Sprintf("    %s }o--|| %s : \"%s\"\n",
				t.Name, fk.RefTable, fk.Name))
		}
	}

	// Render table entities with their columns
	for _, t := range db.Tables {
		b.WriteString(fmt.Sprintf("    %s {\n", t.Name))
		for _, c := range t.Columns {
			colType := sanitizeMermaidType(c.Type)
			marker := ""
			if c.IsPrimaryKey {
				marker = " PK"
			}
			comment := ""
			if c.Comment != "" {
				comment = fmt.Sprintf(" \"%s\"", sanitizeMermaidComment(c.Comment))
			}
			b.WriteString(fmt.Sprintf("        %s %s%s%s\n", colType, c.Name, marker, comment))
		}
		b.WriteString("    }\n")
	}

	if !hasRelations && len(db.Tables) <= 1 {
		return ""
	}

	return b.String()
}

func sanitizeMermaidType(t string) string {
	// Mermaid doesn't support parentheses or spaces in type names
	t = strings.ReplaceAll(t, " ", "_")
	t = strings.ReplaceAll(t, "(", "_")
	t = strings.ReplaceAll(t, ")", "")
	t = strings.ReplaceAll(t, ",", "_")
	return t
}

func sanitizeMermaidComment(s string) string {
	s = strings.ReplaceAll(s, "\"", "'")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}
