// Package psql reads Umami's PostgreSQL database.
//
// **The database is asked through psql**, the one that comes with it: the
// tool does not carry a PostgreSQL client of its own, and the database does
// not have to be reachable from the machine the tool runs on.
package psql

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Where the database is, and how to ask it for a table.
type Source struct {
	// The compose project the database runs in. **The database is read from
	// inside the container**, so nothing has to be published to the host —
	// which is how Umami is usually installed.
	ComposeDir string

	// Or a URL, for a database that is reachable directly. Then `psql` on
	// this machine is the one that asks.
	URL string

	// The binary that asks, for the URL case.
	Psql string

	// The database and the user inside it.
	Database string
	User     string
}

// The CSV of one table, written to the file.
func (s Source) Export(table string, path string) error {
	return s.ExportQuery(
		fmt.Sprintf(
			`COPY (SELECT * FROM "%s") TO STDOUT WITH (FORMAT csv, NULL '\N')`,
			table,
		),
		path,
	)
}

// The CSV of a statement, written to the file.
//
// **The CSV is a pipe.** PostgreSQL cannot write Parquet, and the CSV is
// deleted once the Parquet is there — it is only the way between the two.
func (s Source) ExportQuery(statement string, path string) error {
	var command *exec.Cmd
	switch {
	case s.ComposeDir != "":
		// **Inside the container** — the database is not published.
		command = exec.Command(
			"docker", "compose", "exec", "-T", "db",
			"psql",
			"-U", s.User,
			"-d", s.Database,
			"-v", "ON_ERROR_STOP=1",
			"-c", statement,
		)
		command.Dir = s.ComposeDir
	case s.URL != "":
		binary := s.Psql
		if binary == "" {
			binary = "psql"
		}
		command = exec.Command(
			binary,
			s.URL,
			"-v", "ON_ERROR_STOP=1",
			"-c", statement,
		)
	default:
		return fmt.Errorf("there is no database to read: give --compose or --pg-url")
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	command.Stdout = file
	var stderr strings.Builder
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf(
			"reading the table: %w\n%s",
			err,
			strings.TrimSpace(stderr.String()),
		)
	}
	return nil
}
