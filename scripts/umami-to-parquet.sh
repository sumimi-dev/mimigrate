#!/usr/bin/env bash
#
# **Umami's PostgreSQL → Parquet.**
#
# The first half of the migration: take the tables out of an Umami database and
# write them as Parquet, so the second half can read them with DuckDB and put
# them into a Sumimi instance.
#
# **Why Parquet and not a direct copy.** The two databases disagree about the
# shape — Umami keeps the visitor's browser and country in a `session` table,
# Sumimi keeps them on the event row — so the rows have to be reshaped on the
# way in. Parquet is the shape both sides can read (DuckDB reads it natively;
# so does every warehouse), it keeps the column types, and it is the format
# Sumimi's own cold tier already writes.
#
# **The path is three steps**, and the middle one is disposable:
#
# ```text
#   PostgreSQL ──COPY──▶ CSV ──DuckDB──▶ Parquet ──DuckDB──▶ Sumimi
# ```
#
# The CSV is only a pipe: PostgreSQL cannot write Parquet, and DuckDB reads
# CSV faster than any hand-written reader would. It is deleted afterwards.
#
# **The columns are written out, not sniffed.** A CSV sniffer reads a sample
# and guesses: on Umami's `session` table it misses the quoted `language`
# column (`"zh-CN,zh,en,en-GB,en-US"`) and then tries to read `en-US"` as a
# timestamp. The types are therefore part of the tool, and the tool is where
# the mapping to Sumimi's shape is written down.
#
# **Usage**:
#
# ```bash
# scripts/umami-to-parquet.sh                       # the local instance
# COMPOSE_DIR=~/umami-local OUT=~/out scripts/umami-to-parquet.sh
# KEEP_CSV=1 scripts/umami-to-parquet.sh            # keep the pipe
# FORCE=1 scripts/umami-to-parquet.sh               # re-export the CSV too
# ```

set -euo pipefail

COMPOSE_DIR="${COMPOSE_DIR:-$HOME/umami-local}"
OUT="${OUT:-/tmp/umami-parquet}"
WORK="${WORK:-$OUT/.csv}"
DUCKDB="${DUCKDB:-dudb}"
PG_USER="${PG_USER:-umami}"
PG_DB="${PG_DB:-umami}"
KEEP_CSV="${KEEP_CSV:-0}"
FORCE="${FORCE:-0}"

# The columns of one table, in DuckDB's spelling.
#
# **This is where the shape of Umami is written down** — the second half of the
# migration maps these onto Sumimi's columns.
spec_of() {
  case "$1" in
    website_event)
      echo "'event_id': 'UUID', 'website_id': 'UUID', 'session_id': 'UUID', 'created_at': 'TIMESTAMPTZ', 'url_path': 'VARCHAR', 'url_query': 'VARCHAR', 'referrer_path': 'VARCHAR', 'referrer_query': 'VARCHAR', 'referrer_domain': 'VARCHAR', 'page_title': 'VARCHAR', 'event_type': 'INTEGER', 'event_name': 'VARCHAR', 'visit_id': 'UUID', 'tag': 'VARCHAR', 'fbclid': 'VARCHAR', 'gclid': 'VARCHAR', 'li_fat_id': 'VARCHAR', 'msclkid': 'VARCHAR', 'ttclid': 'VARCHAR', 'twclid': 'VARCHAR', 'utm_campaign': 'VARCHAR', 'utm_content': 'VARCHAR', 'utm_medium': 'VARCHAR', 'utm_source': 'VARCHAR', 'utm_term': 'VARCHAR', 'hostname': 'VARCHAR'" ;;
    session)
      echo "'session_id': 'UUID', 'website_id': 'UUID', 'browser': 'VARCHAR', 'os': 'VARCHAR', 'device': 'VARCHAR', 'screen': 'VARCHAR', 'language': 'VARCHAR', 'country': 'VARCHAR', 'region': 'VARCHAR', 'city': 'VARCHAR', 'created_at': 'TIMESTAMPTZ', 'distinct_id': 'VARCHAR'" ;;
    website)
      echo "'website_id': 'UUID', 'name': 'VARCHAR', 'domain': 'VARCHAR', 'share_id': 'VARCHAR', 'reset_at': 'TIMESTAMPTZ', 'user_id': 'UUID', 'created_at': 'TIMESTAMPTZ', 'updated_at': 'TIMESTAMPTZ', 'deleted_at': 'TIMESTAMPTZ', 'created_by': 'UUID', 'team_id': 'UUID'" ;;
    event_data)
      echo "'event_data_id': 'UUID', 'website_id': 'UUID', 'website_event_id': 'UUID', 'data_key': 'VARCHAR', 'string_value': 'VARCHAR', 'number_value': 'DOUBLE', 'date_value': 'TIMESTAMPTZ', 'data_type': 'INTEGER', 'created_at': 'TIMESTAMPTZ'" ;;
    session_data)
      echo "'session_data_id': 'UUID', 'website_id': 'UUID', 'session_id': 'UUID', 'data_key': 'VARCHAR', 'string_value': 'VARCHAR', 'number_value': 'DOUBLE', 'date_value': 'TIMESTAMPTZ', 'data_type': 'INTEGER', 'created_at': 'TIMESTAMPTZ', 'distinct_id': 'VARCHAR'" ;;
    revenue)
      echo "'revenue_id': 'UUID', 'website_id': 'UUID', 'session_id': 'UUID', 'event_id': 'UUID', 'event_name': 'VARCHAR', 'currency': 'VARCHAR', 'revenue': 'DOUBLE', 'created_at': 'TIMESTAMPTZ'" ;;
    user)
      echo "'user_id': 'UUID', 'username': 'VARCHAR', 'password': 'VARCHAR', 'role': 'VARCHAR', 'created_at': 'TIMESTAMPTZ', 'updated_at': 'TIMESTAMPTZ', 'deleted_at': 'TIMESTAMPTZ', 'display_name': 'VARCHAR', 'logo_url': 'VARCHAR'" ;;
    team)
      echo "'team_id': 'UUID', 'name': 'VARCHAR', 'access_code': 'VARCHAR', 'created_at': 'TIMESTAMPTZ', 'updated_at': 'TIMESTAMPTZ', 'deleted_at': 'TIMESTAMPTZ', 'logo_url': 'VARCHAR'" ;;
    team_user)
      echo "'team_user_id': 'UUID', 'team_id': 'UUID', 'user_id': 'UUID', 'role': 'VARCHAR', 'created_at': 'TIMESTAMPTZ'" ;;
    segment)
      echo "'segment_id': 'UUID', 'website_id': 'UUID', 'type': 'VARCHAR', 'name': 'VARCHAR', 'parameters': 'VARCHAR', 'created_at': 'TIMESTAMPTZ', 'updated_at': 'TIMESTAMPTZ'" ;;
    report)
      echo "'report_id': 'UUID', 'user_id': 'UUID', 'website_id': 'UUID', 'type': 'VARCHAR', 'name': 'VARCHAR', 'description': 'VARCHAR', 'parameters': 'VARCHAR', 'created_at': 'TIMESTAMPTZ', 'updated_at': 'TIMESTAMPTZ'" ;;
    *)
      echo "" ;;
  esac
}

TABLES=(
  website_event
  session
  website
  event_data
  session_data
  revenue
  user
  team
  team_user
  segment
  report
)

mkdir -p "$OUT" "$WORK"

for table in "${TABLES[@]}"; do
  csv="$WORK/$table.csv"
  parquet="$OUT/$table.parquet"
  spec=$(spec_of "$table")

  echo "── $table"
  if [[ "$FORCE" == "1" || ! -s "$csv" ]]; then
    (cd "$COMPOSE_DIR" && docker compose exec -T db psql \
        -U "$PG_USER" -d "$PG_DB" -v ON_ERROR_STOP=1 -c \
        "COPY (SELECT * FROM \"$table\") TO STDOUT WITH (FORMAT csv, NULL '\\N')") \
      > "$csv"
    echo "   csv: $(du -h "$csv" | cut -f1)"
  else
    echo "   csv: $(du -h "$csv" | cut -f1) (kept)"
  fi

  # The CSV has no header and writes NULL as `\N`, so the reader is told both:
  # an empty field is an empty string, and `\N` is the absent value. The quote
  # and escape are told too — Umami's `language` column is a quoted list.
  if [[ ! -s "$csv" ]]; then
    # **An empty table** — the sniffer has nothing to work with, so the schema
    # is written out instead of guessed.
    cols=$(python3 - "$spec" <<'PY'
import re, sys
print(", ".join(f"CAST(NULL AS {t}) AS {n}"
                for n, t in re.findall(r"'([a-z_]+)': '([^']+)'", sys.argv[1])))
PY
)
    "$DUCKDB" sql "COPY (SELECT * FROM (SELECT $cols) WHERE false) TO '$parquet' (FORMAT PARQUET, COMPRESSION zstd)" > /dev/null
  else
    "$DUCKDB" sql "COPY (
        SELECT * FROM read_csv('$csv', header = false, nullstr = '\N', quote = '\"', escape = '\"', columns = {$spec})
    ) TO '$parquet' (FORMAT PARQUET, COMPRESSION zstd)" > /dev/null
  fi

  echo "   parquet: $(du -h "$parquet" | cut -f1)"
done

if [[ "$KEEP_CSV" != "1" ]]; then
  rm -rf "$WORK"
fi

echo
echo "the parquet files are in $OUT"
