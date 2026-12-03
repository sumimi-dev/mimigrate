// Package scripts holds the SQL the migration runs.
//
// **The SQL is the tool.** The mapping from one system's shape to the
// other's is a set of statements, and statements are read by people — the
// operator who has to change a column, and the one who has to see what the
// migration did.
package scripts

import _ "embed"

// The CSV becomes a Parquet file.
//
//go:embed convert.sql
var Convert string

// Umami's Parquet becomes Sumimi's shape.
//
//go:embed shape.sql
var Shape string

// Plausible's Parquet becomes Sumimi's shape.
//
//go:embed plausible.sql
var Plausible string
