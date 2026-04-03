package model

// Database represents a MySQL database with all its tables.
type Database struct {
	Name   string
	Tables []Table
}

// Table represents a single database table.
type Table struct {
	Name        string
	Comment     string
	Columns     []Column
	Indexes     []Index
	ForeignKeys []ForeignKey
	CreateDDL   string
	RowCount    int64
}

// Column represents a single column in a table.
type Column struct {
	Name         string
	Type         string
	Nullable     bool
	Default      *string
	Comment      string
	IsPrimaryKey bool
	Extra        string
}

// Index represents a table index.
type Index struct {
	Name     string
	Columns  []string
	IsUnique bool
}

// ForeignKey represents a foreign key constraint.
type ForeignKey struct {
	Name       string
	Columns    []string
	RefTable   string
	RefColumns []string
}
