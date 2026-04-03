package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tingfengyinyue/db2doc/internal/mysql"
	"github.com/tingfengyinyue/db2doc/internal/render"
)

var (
	host     string
	port     int
	user     string
	password string
	dbName   string
	dsn      string
	tables   string
	output   string
	noER     bool
)

var rootCmd = &cobra.Command{
	Use:   "db2doc",
	Short: "Export MySQL database schema to Markdown documentation",
	Long:  `db2doc connects to a MySQL database and exports the schema (tables, columns, indexes, foreign keys, DDL) as a well-formatted Markdown document with optional Mermaid ER diagrams.`,
	RunE:  run,
}

func init() {
	rootCmd.Flags().StringVarP(&host, "host", "H", "127.0.0.1", "MySQL host")
	rootCmd.Flags().IntVarP(&port, "port", "P", 3306, "MySQL port")
	rootCmd.Flags().StringVarP(&user, "user", "u", "root", "MySQL user")
	rootCmd.Flags().StringVarP(&password, "password", "p", "", "MySQL password")
	rootCmd.Flags().StringVarP(&dbName, "db", "d", "", "Database name (required)")
	rootCmd.Flags().StringVar(&dsn, "dsn", "", "MySQL DSN (overrides host/port/user/password)")
	rootCmd.Flags().StringVarP(&tables, "tables", "t", "", "Comma-separated table names (default: all)")
	rootCmd.Flags().StringVarP(&output, "output", "o", "", "Output file path (default: stdout)")
	rootCmd.Flags().BoolVar(&noER, "no-er", false, "Skip Mermaid ER diagram generation")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func buildDSN() (string, error) {
	if dsn != "" {
		return dsn, nil
	}
	if dbName == "" {
		return "", fmt.Errorf("database name is required (use --db or --dsn)")
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true",
		user, password, host, port, dbName), nil
}

func run(cmd *cobra.Command, args []string) error {
	connDSN, err := buildDSN()
	if err != nil {
		return err
	}

	// If DSN is provided without --db, extract db name from DSN
	if dbName == "" && dsn != "" {
		dbName = extractDBFromDSN(dsn)
		if dbName == "" {
			return fmt.Errorf("could not extract database name from DSN, please also specify --db")
		}
	}

	var tableList []string
	if tables != "" {
		tableList = strings.Split(tables, ",")
		for i := range tableList {
			tableList[i] = strings.TrimSpace(tableList[i])
		}
	}

	inspector, err := mysql.NewInspector(connDSN)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer inspector.Close()

	db, err := inspector.Inspect(dbName, tableList)
	if err != nil {
		return fmt.Errorf("failed to inspect database: %w", err)
	}

	md := render.RenderMarkdown(db, !noER)

	if output != "" {
		if err := os.WriteFile(output, []byte(md), 0644); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Documentation written to %s\n", output)
	} else {
		fmt.Print(md)
	}

	return nil
}

func extractDBFromDSN(dsn string) string {
	// DSN format: user:pass@tcp(host:port)/dbname?params
	idx := strings.LastIndex(dsn, "/")
	if idx == -1 {
		return ""
	}
	rest := dsn[idx+1:]
	if qIdx := strings.Index(rest, "?"); qIdx != -1 {
		rest = rest[:qIdx]
	}
	return rest
}
