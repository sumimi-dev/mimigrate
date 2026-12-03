// mimigrate — the migration between Umami, Plausible and Sumimi.
//
// The exchange format is **Parquet**: one system's shape becomes a file, and
// the other system reads it. Nothing of one system is written into the
// other's database — the file is the boundary, and the customer keeps it.
//
// The tool asks for the tools it needs: `psql` for the database (the one
// that comes with it, inside the container) and DuckDB for the reshaping.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sumimi-dev/mimigrate/internal/duckdb"
	"github.com/sumimi-dev/mimigrate/internal/psql"
	"github.com/sumimi-dev/mimigrate/internal/scripts"
	"github.com/sumimi-dev/mimigrate/internal/shape"
	"github.com/sumimi-dev/mimigrate/internal/umami"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "umami":
		umamiCommand(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `mimigrate — the migration between Umami, Plausible and Sumimi.

Usage:
  mimigrate umami [flags]     Umami's PostgreSQL becomes Sumimi's shape

Run "mimigrate umami -h" for the flags.
`)
}

// The Umami command: its PostgreSQL becomes Sumimi's shape, in Parquet.
func umamiCommand(args []string) {
	flags := flag.NewFlagSet("umami", flag.ExitOnError)
	compose := flags.String("compose", "", "the compose project Umami runs in (its database is read from inside the container)")
	pgURL := flags.String("pg-url", "", "the database's URL, for a database that is reachable directly")
	psqlBin := flags.String("psql", "psql", "the psql that asks the database (for the URL case)")
	out := flags.String("out", "/tmp/umami-parquet", "where the Parquet files go")
	duckdbCmd := flags.String("duckdb", "duckdb -c", "the DuckDB command (the script is the last argument)")
	keepCSV := flags.Bool("keep-csv", false, "keep the CSV pipe instead of deleting it")
	force := flags.Bool("force", false, "read the database again, even if the Parquet is there")
	verbose := flags.Bool("verbose", false, "say what DuckDB said")
	flags.Parse(args)

	if err := runUmami(*compose, *pgURL, *psqlBin, *out, *duckdbCmd, *keepCSV, *force, *verbose); err != nil {
		fmt.Fprintf(os.Stderr, "mimigrate: %v\n", err)
		os.Exit(1)
	}
}

func runUmami(compose, pgURL, psqlBin, out, duckdbCmd string, keepCSV, force, verbose bool) error {
	source := psql.Source{
		ComposeDir: compose,
		URL:        pgURL,
		Psql:       psqlBin,
		Database:   "umami",
		User:       "umami",
	}
	engine := duckdb.Command{Args: strings.Fields(duckdbCmd)}
	if len(engine.Args) == 0 {
		return fmt.Errorf("there is no DuckDB command to run")
	}

	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	work := filepath.Join(out, ".csv")
	if err := os.MkdirAll(work, 0o755); err != nil {
		return err
	}

	// **The tables** — Umami's own shape, one Parquet each.
	for _, table := range umami.Tables {
		parquet := filepath.Join(out, table.Name+".parquet")
		if !force {
			if _, err := os.Stat(parquet); err == nil {
				fmt.Printf("── %s\n   parquet: %s (kept)\n", table.Name, human(size(parquet)))
				continue
			}
		}
		csv := filepath.Join(work, table.Name+".csv")
		fmt.Printf("── %s\n", table.Name)
		if err := source.Export(table.Name, csv); err != nil {
			return err
		}
		fmt.Printf("   csv: %s\n", human(size(csv)))

		// **The CSV becomes the Parquet.** An empty table has no CSV to
		// read, so its columns are declared instead.
		source := fmt.Sprintf(
			"read_csv('%s', header = false, nullstr = '\\N', quote = '\"', escape = '\"', columns = {%s})",
			strings.ReplaceAll(csv, "'", "''"),
			table.Spec(),
		)
		if size(csv) == 0 {
			source = table.Empty()
		}
		script := strings.ReplaceAll(scripts.Convert, "{{source}}", source)
		script = strings.ReplaceAll(script, "{{parquet}}", "'"+strings.ReplaceAll(parquet, "'", "''")+"'")
		output, err := engine.Run(script)
		if err != nil {
			return err
		}
		if verbose {
			fmt.Print(output)
		}
		fmt.Printf("   parquet: %s\n", human(size(parquet)))
	}

	if !keepCSV {
		os.RemoveAll(work)
	}

	// **The shape** — Sumimi's columns, in two id variants.
	halves, err := shape.NewHalves()
	if err != nil {
		return err
	}
	fmt.Printf("\nthe instance's half: %s (events) · %s (visits)\n", halves.Events, halves.Visits)
	files := shape.Files{
		Umami:   filepath.Join(out, "website_event.parquet"),
		Session: filepath.Join(out, "session.parquet"),
		Shape:   filepath.Join(out, "website_event-shape.parquet"),
		Rewrite: filepath.Join(out, "website_event-rewrite.parquet"),
	}
	output, err := engine.Run(shape.Script(files, halves))
	if err != nil {
		return err
	}
	if verbose {
		fmt.Print(output)
	}
	fmt.Printf("the shape: %s\n", human(size(files.Shape)))
	fmt.Printf("the rewrite: %s\n", human(size(files.Rewrite)))

	fmt.Printf("\nthe parquet files are in %s\n", out)
	return nil
}

// The size of a file, in bytes.
func size(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}

// A size, the way a person reads it.
func human(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGT"[exp])
}
