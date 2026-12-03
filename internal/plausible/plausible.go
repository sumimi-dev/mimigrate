// Package plausible describes Plausible's data — the events that live in
// ClickHouse and the sites that live in PostgreSQL.
//
// **The two live in different databases**, and that is the shape of the
// migration: the events are asked for over ClickHouse's HTTP interface, the
// sites over psql, and the two are joined by the site's number.
package plausible

import "github.com/sumimi-dev/mimigrate/internal/table"

// The events, as they come out of ClickHouse.
//
// **The columns are written out, not sniffed** — the same rule as Umami's.
var Events = []table.Column{
	{Name: "created_at", Type: "BIGINT"},
	{Name: "name", Type: "VARCHAR"},
	{Name: "site_id", Type: "UBIGINT"},
	{Name: "user_id", Type: "UBIGINT"},
	{Name: "session_id", Type: "UBIGINT"},
	{Name: "hostname", Type: "VARCHAR"},
	{Name: "pathname", Type: "VARCHAR"},
	{Name: "referrer", Type: "VARCHAR"},
	{Name: "referrer_source", Type: "VARCHAR"},
	{Name: "country_code", Type: "VARCHAR"},
	{Name: "subdivision1_code", Type: "VARCHAR"},
	{Name: "city", Type: "VARCHAR"},
	{Name: "screen_size", Type: "VARCHAR"},
	{Name: "operating_system", Type: "VARCHAR"},
	{Name: "operating_system_version", Type: "VARCHAR"},
	{Name: "browser", Type: "VARCHAR"},
	{Name: "browser_version", Type: "VARCHAR"},
	{Name: "utm_medium", Type: "VARCHAR"},
	{Name: "utm_source", Type: "VARCHAR"},
	{Name: "utm_campaign", Type: "VARCHAR"},
	{Name: "utm_content", Type: "VARCHAR"},
	{Name: "utm_term", Type: "VARCHAR"},
	{Name: "prop_keys", Type: "VARCHAR"},
	{Name: "prop_values", Type: "VARCHAR"},
	{Name: "revenue_amount", Type: "DOUBLE"},
	{Name: "revenue_currency", Type: "VARCHAR"},
}

// The sites, as they come out of PostgreSQL.
var Sites = []table.Column{
	{Name: "id", Type: "BIGINT"},
	{Name: "domain", Type: "VARCHAR"},
}

// The query that asks ClickHouse for the events.
//
// **The moment comes out as an epoch**, so the wall-clock it becomes does not
// depend on the server's timezone — the migration is the same wherever the
// two databases are.
//
// **The properties come out as two strings** (the keys and the values, joined
// by a separator that cannot occur in a key) ⇒ ⇒ the map is built by DuckDB,
// which knows how to read them.
//
// **The city is its name**, which Plausible keeps in a dictionary beside the
// events. A server whose dictionary cannot be read still has the events ⇒ ⇒
// the name falls back to the number (see [`EventsQuery`]).
func EventsQuery(database string, city string) string {
	return `SELECT
    toUnixTimestamp(timestamp) AS created_at,
    name,
    site_id,
    user_id,
    session_id,
    hostname,
    pathname,
    referrer,
    referrer_source,
    country_code,
    subdivision1_code,
    ` + city + ` AS city,
    screen_size,
    operating_system,
    operating_system_version,
    browser,
    browser_version,
    utm_medium,
    utm_source,
    utm_campaign,
    utm_content,
    utm_term,
    arrayStringConcat(meta.key, '\x1F') AS prop_keys,
    arrayStringConcat(meta.value, '\x1F') AS prop_values,
    revenue_reporting_amount AS revenue_amount,
    revenue_reporting_currency AS revenue_currency
FROM ` + database + `.events_v2
FORMAT CSV`
}

// The city's name — what Plausible's own dashboard shows.
const CityName = "city_name"

// The city's number — what is left when the dictionary cannot be read.
const CityID = "if(city_geoname_id = 0, '', city_geoname_id::VARCHAR)"

// The query that asks PostgreSQL for the sites.
const SitesQuery = `COPY (SELECT id, domain FROM sites) TO STDOUT WITH (FORMAT csv, NULL '\N')`
