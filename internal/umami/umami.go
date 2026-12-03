// Package umami describes Umami's database — the tables the migration reads
// and the columns they have.
//
// **The columns are written out, not sniffed.** A sniffer reads a sample and
// guesses: on Umami's `session` table it misses the quoted `language` column
// (`"zh-CN,zh,en,en-GB,en-US"`) and then tries to read `en-US"` as a
// timestamp. The types are therefore part of the tool, and the tool is where
// the mapping to Sumimi's shape is written down.
package umami

import "strings"

// One column of one table, in DuckDB's spelling.
type Column struct {
	Name string
	Type string
}

// One table of Umami's database.
type Table struct {
	Name    string
	Columns []Column
}

// The tables the migration reads.
//
// **The events and the sessions are the ones that matter** — the rest are
// small and are carried over so the customer keeps them.
var Tables = []Table{
	{
		Name: "website_event",
		Columns: []Column{
			{"event_id", "UUID"},
			{"website_id", "UUID"},
			{"session_id", "UUID"},
			{"created_at", "TIMESTAMPTZ"},
			{"url_path", "VARCHAR"},
			{"url_query", "VARCHAR"},
			{"referrer_path", "VARCHAR"},
			{"referrer_query", "VARCHAR"},
			{"referrer_domain", "VARCHAR"},
			{"page_title", "VARCHAR"},
			{"event_type", "INTEGER"},
			{"event_name", "VARCHAR"},
			{"visit_id", "UUID"},
			{"tag", "VARCHAR"},
			{"fbclid", "VARCHAR"},
			{"gclid", "VARCHAR"},
			{"li_fat_id", "VARCHAR"},
			{"msclkid", "VARCHAR"},
			{"ttclid", "VARCHAR"},
			{"twclid", "VARCHAR"},
			{"utm_campaign", "VARCHAR"},
			{"utm_content", "VARCHAR"},
			{"utm_medium", "VARCHAR"},
			{"utm_source", "VARCHAR"},
			{"utm_term", "VARCHAR"},
			{"hostname", "VARCHAR"},
		},
	},
	{
		Name: "session",
		Columns: []Column{
			{"session_id", "UUID"},
			{"website_id", "UUID"},
			{"browser", "VARCHAR"},
			{"os", "VARCHAR"},
			{"device", "VARCHAR"},
			{"screen", "VARCHAR"},
			{"language", "VARCHAR"},
			{"country", "VARCHAR"},
			{"region", "VARCHAR"},
			{"city", "VARCHAR"},
			{"created_at", "TIMESTAMPTZ"},
			{"distinct_id", "VARCHAR"},
		},
	},
	{
		Name: "website",
		Columns: []Column{
			{"website_id", "UUID"},
			{"name", "VARCHAR"},
			{"domain", "VARCHAR"},
			{"share_id", "VARCHAR"},
			{"reset_at", "TIMESTAMPTZ"},
			{"user_id", "UUID"},
			{"created_at", "TIMESTAMPTZ"},
			{"updated_at", "TIMESTAMPTZ"},
			{"deleted_at", "TIMESTAMPTZ"},
			{"created_by", "UUID"},
			{"team_id", "UUID"},
		},
	},
	{
		Name: "event_data",
		Columns: []Column{
			{"event_data_id", "UUID"},
			{"website_id", "UUID"},
			{"website_event_id", "UUID"},
			{"data_key", "VARCHAR"},
			{"string_value", "VARCHAR"},
			{"number_value", "DOUBLE"},
			{"date_value", "TIMESTAMPTZ"},
			{"data_type", "INTEGER"},
			{"created_at", "TIMESTAMPTZ"},
		},
	},
	{
		Name: "session_data",
		Columns: []Column{
			{"session_data_id", "UUID"},
			{"website_id", "UUID"},
			{"session_id", "UUID"},
			{"data_key", "VARCHAR"},
			{"string_value", "VARCHAR"},
			{"number_value", "DOUBLE"},
			{"date_value", "TIMESTAMPTZ"},
			{"data_type", "INTEGER"},
			{"created_at", "TIMESTAMPTZ"},
			{"distinct_id", "VARCHAR"},
		},
	},
	{
		Name: "revenue",
		Columns: []Column{
			{"revenue_id", "UUID"},
			{"website_id", "UUID"},
			{"session_id", "UUID"},
			{"event_id", "UUID"},
			{"event_name", "VARCHAR"},
			{"currency", "VARCHAR"},
			{"revenue", "DOUBLE"},
			{"created_at", "TIMESTAMPTZ"},
		},
	},
	{
		Name: "user",
		Columns: []Column{
			{"user_id", "UUID"},
			{"username", "VARCHAR"},
			{"password", "VARCHAR"},
			{"role", "VARCHAR"},
			{"created_at", "TIMESTAMPTZ"},
			{"updated_at", "TIMESTAMPTZ"},
			{"deleted_at", "TIMESTAMPTZ"},
			{"display_name", "VARCHAR"},
			{"logo_url", "VARCHAR"},
		},
	},
	{
		Name: "team",
		Columns: []Column{
			{"team_id", "UUID"},
			{"name", "VARCHAR"},
			{"access_code", "VARCHAR"},
			{"created_at", "TIMESTAMPTZ"},
			{"updated_at", "TIMESTAMPTZ"},
			{"deleted_at", "TIMESTAMPTZ"},
			{"logo_url", "VARCHAR"},
		},
	},
	{
		Name: "team_user",
		Columns: []Column{
			{"team_user_id", "UUID"},
			{"team_id", "UUID"},
			{"user_id", "UUID"},
			{"role", "VARCHAR"},
			{"created_at", "TIMESTAMPTZ"},
		},
	},
	{
		Name: "segment",
		Columns: []Column{
			{"segment_id", "UUID"},
			{"website_id", "UUID"},
			{"type", "VARCHAR"},
			{"name", "VARCHAR"},
			{"parameters", "VARCHAR"},
			{"created_at", "TIMESTAMPTZ"},
		},
	},
	{
		Name: "report",
		Columns: []Column{
			{"report_id", "UUID"},
			{"user_id", "UUID"},
			{"website_id", "UUID"},
			{"type", "VARCHAR"},
			{"name", "VARCHAR"},
			{"description", "VARCHAR"},
			{"parameters", "VARCHAR"},
			{"created_at", "TIMESTAMPTZ"},
		},
	},
}

// The columns as DuckDB's `columns = {…}` map — the reading of a CSV.
func (t Table) Spec() string {
	parts := make([]string, 0, len(t.Columns))
	for _, column := range t.Columns {
		parts = append(parts, "'"+column.Name+"': '"+column.Type+"'")
	}
	return strings.Join(parts, ", ")
}

// The columns as an empty table — for a table with no rows, where there is
// no CSV to read and the columns have to be declared instead.
//
// **It is a subquery**, so it carries its own parentheses.
func (t Table) Empty() string {
	parts := make([]string, 0, len(t.Columns))
	for _, column := range t.Columns {
		parts = append(parts, "CAST(NULL AS "+column.Type+") AS "+column.Name)
	}
	return "(SELECT " + strings.Join(parts, ", ") + " WHERE false)"
}
