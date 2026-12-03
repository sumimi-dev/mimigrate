// Package umami describes Umami's database — the tables the migration reads
// and the columns they have.
//
// **The columns are written out, not sniffed.** A sniffer reads a sample and
// guesses: on Umami's `session` table it misses the quoted `language` column
// (`"zh-CN,zh,en,en-GB,en-US"`) and then tries to read `en-US"` as a
// timestamp. The types are therefore part of the tool, and the tool is where
// the mapping to Sumimi's shape is written down.
package umami

import "github.com/sumimi-dev/mimigrate/internal/table"

// One table of Umami's database.
type Table struct {
	Name    string
	Columns []table.Column
}

// The tables the migration reads.
//
// **The events and the sessions are the ones that matter** — the rest are
// small and are carried over so the customer keeps them.
var Tables = []Table{
	{
		Name: "website_event",
		Columns: []table.Column{
			{Name: "event_id", Type: "UUID"},
			{Name: "website_id", Type: "UUID"},
			{Name: "session_id", Type: "UUID"},
			{Name: "created_at", Type: "TIMESTAMPTZ"},
			{Name: "url_path", Type: "VARCHAR"},
			{Name: "url_query", Type: "VARCHAR"},
			{Name: "referrer_path", Type: "VARCHAR"},
			{Name: "referrer_query", Type: "VARCHAR"},
			{Name: "referrer_domain", Type: "VARCHAR"},
			{Name: "page_title", Type: "VARCHAR"},
			{Name: "event_type", Type: "INTEGER"},
			{Name: "event_name", Type: "VARCHAR"},
			{Name: "visit_id", Type: "UUID"},
			{Name: "tag", Type: "VARCHAR"},
			{Name: "fbclid", Type: "VARCHAR"},
			{Name: "gclid", Type: "VARCHAR"},
			{Name: "li_fat_id", Type: "VARCHAR"},
			{Name: "msclkid", Type: "VARCHAR"},
			{Name: "ttclid", Type: "VARCHAR"},
			{Name: "twclid", Type: "VARCHAR"},
			{Name: "utm_campaign", Type: "VARCHAR"},
			{Name: "utm_content", Type: "VARCHAR"},
			{Name: "utm_medium", Type: "VARCHAR"},
			{Name: "utm_source", Type: "VARCHAR"},
			{Name: "utm_term", Type: "VARCHAR"},
			{Name: "hostname", Type: "VARCHAR"},
		},
	},
	{
		Name: "session",
		Columns: []table.Column{
			{Name: "session_id", Type: "UUID"},
			{Name: "website_id", Type: "UUID"},
			{Name: "browser", Type: "VARCHAR"},
			{Name: "os", Type: "VARCHAR"},
			{Name: "device", Type: "VARCHAR"},
			{Name: "screen", Type: "VARCHAR"},
			{Name: "language", Type: "VARCHAR"},
			{Name: "country", Type: "VARCHAR"},
			{Name: "region", Type: "VARCHAR"},
			{Name: "city", Type: "VARCHAR"},
			{Name: "created_at", Type: "TIMESTAMPTZ"},
			{Name: "distinct_id", Type: "VARCHAR"},
		},
	},
	{
		Name: "website",
		Columns: []table.Column{
			{Name: "website_id", Type: "UUID"},
			{Name: "name", Type: "VARCHAR"},
			{Name: "domain", Type: "VARCHAR"},
			{Name: "share_id", Type: "VARCHAR"},
			{Name: "reset_at", Type: "TIMESTAMPTZ"},
			{Name: "user_id", Type: "UUID"},
			{Name: "created_at", Type: "TIMESTAMPTZ"},
			{Name: "updated_at", Type: "TIMESTAMPTZ"},
			{Name: "deleted_at", Type: "TIMESTAMPTZ"},
			{Name: "created_by", Type: "UUID"},
			{Name: "team_id", Type: "UUID"},
		},
	},
	{
		Name: "event_data",
		Columns: []table.Column{
			{Name: "event_data_id", Type: "UUID"},
			{Name: "website_id", Type: "UUID"},
			{Name: "website_event_id", Type: "UUID"},
			{Name: "data_key", Type: "VARCHAR"},
			{Name: "string_value", Type: "VARCHAR"},
			{Name: "number_value", Type: "DOUBLE"},
			{Name: "date_value", Type: "TIMESTAMPTZ"},
			{Name: "data_type", Type: "INTEGER"},
			{Name: "created_at", Type: "TIMESTAMPTZ"},
		},
	},
	{
		Name: "session_data",
		Columns: []table.Column{
			{Name: "session_data_id", Type: "UUID"},
			{Name: "website_id", Type: "UUID"},
			{Name: "session_id", Type: "UUID"},
			{Name: "data_key", Type: "VARCHAR"},
			{Name: "string_value", Type: "VARCHAR"},
			{Name: "number_value", Type: "DOUBLE"},
			{Name: "date_value", Type: "TIMESTAMPTZ"},
			{Name: "data_type", Type: "INTEGER"},
			{Name: "created_at", Type: "TIMESTAMPTZ"},
			{Name: "distinct_id", Type: "VARCHAR"},
		},
	},
	{
		Name: "revenue",
		Columns: []table.Column{
			{Name: "revenue_id", Type: "UUID"},
			{Name: "website_id", Type: "UUID"},
			{Name: "session_id", Type: "UUID"},
			{Name: "event_id", Type: "UUID"},
			{Name: "event_name", Type: "VARCHAR"},
			{Name: "currency", Type: "VARCHAR"},
			{Name: "revenue", Type: "DOUBLE"},
			{Name: "created_at", Type: "TIMESTAMPTZ"},
		},
	},
	{
		Name: "user",
		Columns: []table.Column{
			{Name: "user_id", Type: "UUID"},
			{Name: "username", Type: "VARCHAR"},
			{Name: "password", Type: "VARCHAR"},
			{Name: "role", Type: "VARCHAR"},
			{Name: "created_at", Type: "TIMESTAMPTZ"},
			{Name: "updated_at", Type: "TIMESTAMPTZ"},
			{Name: "deleted_at", Type: "TIMESTAMPTZ"},
			{Name: "display_name", Type: "VARCHAR"},
			{Name: "logo_url", Type: "VARCHAR"},
		},
	},
	{
		Name: "team",
		Columns: []table.Column{
			{Name: "team_id", Type: "UUID"},
			{Name: "name", Type: "VARCHAR"},
			{Name: "access_code", Type: "VARCHAR"},
			{Name: "created_at", Type: "TIMESTAMPTZ"},
			{Name: "updated_at", Type: "TIMESTAMPTZ"},
			{Name: "deleted_at", Type: "TIMESTAMPTZ"},
			{Name: "logo_url", Type: "VARCHAR"},
		},
	},
	{
		Name: "team_user",
		Columns: []table.Column{
			{Name: "team_user_id", Type: "UUID"},
			{Name: "team_id", Type: "UUID"},
			{Name: "user_id", Type: "UUID"},
			{Name: "role", Type: "VARCHAR"},
			{Name: "created_at", Type: "TIMESTAMPTZ"},
		},
	},
	{
		Name: "segment",
		Columns: []table.Column{
			{Name: "segment_id", Type: "UUID"},
			{Name: "website_id", Type: "UUID"},
			{Name: "type", Type: "VARCHAR"},
			{Name: "name", Type: "VARCHAR"},
			{Name: "parameters", Type: "VARCHAR"},
			{Name: "created_at", Type: "TIMESTAMPTZ"},
		},
	},
	{
		Name: "report",
		Columns: []table.Column{
			{Name: "report_id", Type: "UUID"},
			{Name: "user_id", Type: "UUID"},
			{Name: "website_id", Type: "UUID"},
			{Name: "type", Type: "VARCHAR"},
			{Name: "name", Type: "VARCHAR"},
			{Name: "description", Type: "VARCHAR"},
			{Name: "parameters", Type: "VARCHAR"},
			{Name: "created_at", Type: "TIMESTAMPTZ"},
		},
	},
}

// The columns of one table, by its name.
func Columns(name string) []table.Column {
	for _, t := range Tables {
		if t.Name == name {
			return t.Columns
		}
	}
	return nil
}
