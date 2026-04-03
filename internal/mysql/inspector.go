package mysql

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"github.com/tingfengyinyue/db2doc/internal/model"
)

// Inspector connects to MySQL and reads schema information.
type Inspector struct {
	db *sql.DB
}

// NewInspector creates a new Inspector with the given DSN.
func NewInspector(dsn string) (*Inspector, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return &Inspector{db: db}, nil
}

// Close closes the database connection.
func (ins *Inspector) Close() error {
	return ins.db.Close()
}

// Inspect reads the full schema for the given database.
// If tableNames is empty, all tables are inspected.
func (ins *Inspector) Inspect(dbName string, tableNames []string) (*model.Database, error) {
	tables, err := ins.getTables(dbName, tableNames)
	if err != nil {
		return nil, err
	}

	for i := range tables {
		cols, err := ins.getColumns(dbName, tables[i].Name)
		if err != nil {
			return nil, fmt.Errorf("columns for %s: %w", tables[i].Name, err)
		}
		tables[i].Columns = cols

		idxs, err := ins.getIndexes(dbName, tables[i].Name)
		if err != nil {
			return nil, fmt.Errorf("indexes for %s: %w", tables[i].Name, err)
		}
		tables[i].Indexes = idxs

		fks, err := ins.getForeignKeys(dbName, tables[i].Name)
		if err != nil {
			return nil, fmt.Errorf("foreign keys for %s: %w", tables[i].Name, err)
		}
		tables[i].ForeignKeys = fks

		ddl, err := ins.getDDL(tables[i].Name)
		if err != nil {
			return nil, fmt.Errorf("DDL for %s: %w", tables[i].Name, err)
		}
		tables[i].CreateDDL = ddl
	}

	return &model.Database{Name: dbName, Tables: tables}, nil
}

func (ins *Inspector) getTables(dbName string, tableNames []string) ([]model.Table, error) {
	query := `SELECT TABLE_NAME, IFNULL(TABLE_COMMENT,''), IFNULL(TABLE_ROWS,0)
		FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = ? AND TABLE_TYPE = 'BASE TABLE'`

	args := []interface{}{dbName}

	if len(tableNames) > 0 {
		placeholders := make([]string, len(tableNames))
		for i, name := range tableNames {
			placeholders[i] = "?"
			args = append(args, name)
		}
		query += " AND TABLE_NAME IN (" + strings.Join(placeholders, ",") + ")"
	}

	query += " ORDER BY TABLE_NAME"

	rows, err := ins.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []model.Table
	for rows.Next() {
		var t model.Table
		if err := rows.Scan(&t.Name, &t.Comment, &t.RowCount); err != nil {
			return nil, err
		}
		tables = append(tables, t)
	}
	return tables, rows.Err()
}

func (ins *Inspector) getColumns(dbName, tableName string) ([]model.Column, error) {
	query := `SELECT
		COLUMN_NAME,
		COLUMN_TYPE,
		IS_NULLABLE,
		COLUMN_DEFAULT,
		IFNULL(COLUMN_COMMENT,''),
		COLUMN_KEY,
		IFNULL(EXTRA,'')
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
		ORDER BY ORDINAL_POSITION`

	rows, err := ins.db.Query(query, dbName, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []model.Column
	for rows.Next() {
		var c model.Column
		var nullable, columnKey string
		var colDefault sql.NullString

		if err := rows.Scan(&c.Name, &c.Type, &nullable, &colDefault, &c.Comment, &columnKey, &c.Extra); err != nil {
			return nil, err
		}
		c.Nullable = nullable == "YES"
		c.IsPrimaryKey = columnKey == "PRI"
		if colDefault.Valid {
			c.Default = &colDefault.String
		}
		columns = append(columns, c)
	}
	return columns, rows.Err()
}

func (ins *Inspector) getIndexes(dbName, tableName string) ([]model.Index, error) {
	query := `SELECT INDEX_NAME, COLUMN_NAME, NON_UNIQUE
		FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
		ORDER BY INDEX_NAME, SEQ_IN_INDEX`

	rows, err := ins.db.Query(query, dbName, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	indexMap := make(map[string]*model.Index)
	var indexOrder []string

	for rows.Next() {
		var idxName, colName string
		var nonUnique int

		if err := rows.Scan(&idxName, &colName, &nonUnique); err != nil {
			return nil, err
		}

		if _, ok := indexMap[idxName]; !ok {
			indexMap[idxName] = &model.Index{
				Name:     idxName,
				IsUnique: nonUnique == 0,
			}
			indexOrder = append(indexOrder, idxName)
		}
		indexMap[idxName].Columns = append(indexMap[idxName].Columns, colName)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	indexes := make([]model.Index, 0, len(indexOrder))
	for _, name := range indexOrder {
		indexes = append(indexes, *indexMap[name])
	}
	return indexes, nil
}

func (ins *Inspector) getForeignKeys(dbName, tableName string) ([]model.ForeignKey, error) {
	query := `SELECT
		kcu.CONSTRAINT_NAME,
		kcu.COLUMN_NAME,
		kcu.REFERENCED_TABLE_NAME,
		kcu.REFERENCED_COLUMN_NAME
		FROM information_schema.KEY_COLUMN_USAGE kcu
		JOIN information_schema.TABLE_CONSTRAINTS tc
			ON kcu.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
			AND kcu.TABLE_SCHEMA = tc.TABLE_SCHEMA
			AND kcu.TABLE_NAME = tc.TABLE_NAME
		WHERE kcu.TABLE_SCHEMA = ?
			AND kcu.TABLE_NAME = ?
			AND tc.CONSTRAINT_TYPE = 'FOREIGN KEY'
		ORDER BY kcu.CONSTRAINT_NAME, kcu.ORDINAL_POSITION`

	rows, err := ins.db.Query(query, dbName, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	fkMap := make(map[string]*model.ForeignKey)
	var fkOrder []string

	for rows.Next() {
		var fkName, colName, refTable, refCol string
		if err := rows.Scan(&fkName, &colName, &refTable, &refCol); err != nil {
			return nil, err
		}

		if _, ok := fkMap[fkName]; !ok {
			fkMap[fkName] = &model.ForeignKey{
				Name:     fkName,
				RefTable: refTable,
			}
			fkOrder = append(fkOrder, fkName)
		}
		fkMap[fkName].Columns = append(fkMap[fkName].Columns, colName)
		fkMap[fkName].RefColumns = append(fkMap[fkName].RefColumns, refCol)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	fks := make([]model.ForeignKey, 0, len(fkOrder))
	for _, name := range fkOrder {
		fks = append(fks, *fkMap[name])
	}
	return fks, nil
}

func (ins *Inspector) getDDL(tableName string) (string, error) {
	var name, ddl string
	err := ins.db.QueryRow("SHOW CREATE TABLE `"+tableName+"`").Scan(&name, &ddl)
	if err != nil {
		return "", err
	}
	return ddl, nil
}
