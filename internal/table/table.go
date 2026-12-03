// Package table is one table's columns, and how to say them to DuckDB.
package table

import "strings"

// One column, in DuckDB's spelling.
type Column struct {
	Name string
	Type string
}

// Spec is the columns as DuckDB's `columns = {…}` map — the reading of a
// CSV.
func Spec(columns []Column) string {
	parts := make([]string, 0, len(columns))
	for _, column := range columns {
		parts = append(parts, "'"+column.Name+"': '"+column.Type+"'")
	}
	return strings.Join(parts, ", ")
}

// Empty is the columns as an empty table — for a table with no rows, where
// there is no CSV to read and the columns have to be declared instead.
//
// **It is a subquery**, so it carries its own parentheses.
func Empty(columns []Column) string {
	parts := make([]string, 0, len(columns))
	for _, column := range columns {
		parts = append(parts, "CAST(NULL AS "+column.Type+") AS "+column.Name)
	}
	return "(SELECT " + strings.Join(parts, ", ") + " WHERE false)"
}
