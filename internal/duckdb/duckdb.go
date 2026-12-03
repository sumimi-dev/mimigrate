// Package duckdb runs DuckDB — the engine that reads the CSV and writes the
// Parquet.
//
// **The tool does not embed DuckDB.** It asks for it: the customer's machine
// has one DuckDB, and the migration is not the place to keep a second copy
// of it.
package duckdb

import (
	"fmt"
	"os/exec"
	"strings"
)

// The command that runs DuckDB — the binary and the arguments that come
// before the script.
//
// **The script is the last argument.** The official CLI takes it with `-c`
// (`duckdb -c "…"`), and our own takes it as the query
// (`dudb sql "…"`), so the command is a prefix and the script is appended.
type Command struct {
	// The binary and its arguments, e.g. []string{"duckdb", "-c"}.
	Args []string
}

// The default command — the official CLI.
func Default() Command {
	return Command{Args: []string{"duckdb", "-c"}}
}

// Run a script.
//
// **The output is the report**: DuckDB says how many rows it wrote, and that
// is worth seeing. It is returned rather than printed, so the caller can
// decide what to do with it.
//
// **The script starts with a newline.** A script that begins with a comment
// looks like an option to the command that takes it (`--` is how options
// start) ⇒ ⇒ the newline keeps it out of that.
func (c Command) Run(script string) (string, error) {
	if len(c.Args) == 0 {
		return "", fmt.Errorf("there is no DuckDB command to run")
	}
	args := append(append([]string{}, c.Args...), "\n"+script)
	command := exec.Command(args[0], args[1:]...)
	output, err := command.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf(
			"%s: %w\n%s",
			strings.Join(args[:len(args)-1], " "),
			err,
			strings.TrimSpace(string(output)),
		)
	}
	return string(output), nil
}
