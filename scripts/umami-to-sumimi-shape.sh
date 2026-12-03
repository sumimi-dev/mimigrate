#!/usr/bin/env bash
#
# **Umami's Parquet → Sumimi's shape**, in two variants.
#
# The second half of the migration: read the Parquet that
# `umami-to-parquet.sh` wrote and put the rows into Sumimi's own shape — the
# one the v0.7.0 schema has.
#
# **Two variants, and the difference between them is the ids.**
#
# | | the ids |
# |---|---|
# | **the shape** | Umami's own: `event_id` and `visit_id` are random v4 uuids, `session_id` is a random uuid |
# | **the rewrite** | Sumimi's own: `event_id` and `visit_id` are v8 uuids (the instance's half + a dense counter), `session_id` is eight bytes |
#
# The rest of the reshaping is the same in both: Umami keeps the visitor's
# browser, device and geography in its `session` table, Sumimi keeps them on
# the event row ⇒ ⇒ the rows are joined and the dimensions are filled in.
#
# **The geography is carried over as it is**: Umami's `country` is Sumimi's
# `region` (the two-letter code), and Umami's `region` is Sumimi's
# `subdivision` (the ISO 3166-2 code) ⇒ ⇒ no value is translated.
#
# **Why the rewrite can be cheap.** Sumimi's event id is not a random uuid: it
# is the instance's random half plus a counter that only ever grows. The
# random half is the same in every row (⇒ a dictionary), and the counter is
# dense (⇒ it compresses). Measured on 100 000 rows: 0.26 B/row in DuckDB,
# 0.64 B/row in Parquet — against 16 B/row for a random uuid.
#
# **Usage**:
#
# ```bash
# scripts/umami-to-sumimi-shape.sh
# ```

set -euo pipefail

IN="${IN:-/tmp/umami-parquet}"
OUT="${OUT:-$IN}"
DUCKDB="${DUCKDB:-dudb}"

# The instance's half — the random bits that are the same in every id this
# instance mints. It is drawn once per instance and remembered; here it is
# drawn once per run, so the ids are not reproducible between runs.
INSTANCE_HEX=$(python3 - <<'PY'
import secrets
instance = secrets.randbits(74)
version, variant = 8, 0b10
b = bytearray(16)
low = (instance & ((1 << 48) - 1)).to_bytes(8, "big")
b[0:6] = low[2:8]
b[6] = ((version & 0x0f) << 4) | ((instance >> 48) & 0x0f)
b[7] = (instance >> 52) & 0xff
b[8] = variant | ((instance >> 60) & 0x3f)
b[9] = (instance >> 66) & 0xff
print(b[0:10].hex())
PY
)

echo "the instance's half: $INSTANCE_HEX"

# **The shape** — Sumimi's columns, Umami's ids.
"$DUCKDB" sql "
SET TimeZone = 'UTC';
COPY (
    WITH events AS (
        SELECT
            e.event_id,
            -- **The types are ours**: the website id is a uuid, the
            -- visitor's id is a byte string (Umami's own visitor id is
            -- sixteen bytes; ours is eight), and the moments are timestamps
            -- (the timezone is UTC — the one Umami's database runs in).
            e.website_id AS website_id,
            e.visit_id,
            CAST(e.session_id AS BLOB) AS session_id,
            CAST(e.created_at AS TIMESTAMP) AS created_at,
            e.url_path,
            e.url_query,
            e.page_title,
            e.referrer_domain,
            e.referrer_path,
            e.referrer_query,
            e.hostname,
            e.utm_source,
            e.utm_medium,
            e.utm_campaign,
            e.utm_content,
            e.utm_term,
            e.gclid,
            e.fbclid,
            e.msclkid,
            e.ttclid,
            e.li_fat_id,
            e.twclid,
            CASE e.event_type WHEN 1 THEN 'pageview' WHEN 2 THEN 'event' ELSE 'pageview' END AS event_type,
            e.event_name,
            e.tag,
            -- **The visitor's dimensions**, from Umami's session table.
            s.browser,
            s.os,
            s.device,
            s.screen,
            s.language,
            s.distinct_id,
            -- **Umami's country is our region** (the two-letter code), and
            -- Umami's region is our subdivision (the ISO 3166-2 code)
            -- ⇒ ⇒ the values are carried over as they are.
            s.country AS region,
            s.region AS subdivision,
            s.city,
            -- **The session's start** — the first event of that visit.
            CAST(min(e.created_at) OVER (PARTITION BY e.visit_id) AS TIMESTAMP) AS session_start
        FROM read_parquet('$IN/website_event.parquet') e
        LEFT JOIN read_parquet('$IN/session.parquet') s ON s.session_id = e.session_id
    )
    SELECT
        event_id,
        website_id,
        visit_id,
        session_id,
        session_start,
        -- **Umami does not keep the address** — so ours is empty, and empty
        -- is what our schema's default is (the column may not be null).
        '' AS ip,
        '' AS ip_prefix,
        '' AS user_agent,
        distinct_id,
        created_at,
        url_path,
        url_query,
        page_title,
        referrer_domain,
        referrer_path,
        referrer_query,
        NULL::VARCHAR AS referrer_name,
        hostname,
        NULL::VARCHAR AS channel,
        browser,
        NULL::VARCHAR AS browser_version,
        os,
        NULL::VARCHAR AS os_version,
        device,
        screen,
        language,
        region,
        subdivision,
        city,
        NULL::DOUBLE AS latitude,
        NULL::DOUBLE AS longitude,
        utm_source,
        utm_medium,
        utm_campaign,
        utm_content,
        utm_term,
        gclid,
        fbclid,
        msclkid,
        ttclid,
        li_fat_id,
        twclid,
        NULL::DOUBLE AS lcp,
        NULL::DOUBLE AS inp,
        NULL::DOUBLE AS cls,
        NULL::DOUBLE AS fcp,
        NULL::DOUBLE AS ttfb,
        event_type,
        event_name,
        tag,
        NULL::VARCHAR AS ver,
        -- **The maps keep their value's type** — the same three maps our
        -- schema has (text · number · date).
        NULL::MAP(VARCHAR, VARCHAR) AS props_string,
        NULL::MAP(VARCHAR, DOUBLE) AS props_number,
        NULL::MAP(VARCHAR, TIMESTAMP) AS props_date,
        -- **The flag is the level the properties are at** (0 none · 1 event ·
        -- 2 session · 3 visit) — and **the mask** is the site's own
        -- acceleration bits. Umami's properties are not carried over here, so
        -- both are empty.
        0 AS has_props,
        0 AS props_mask
    FROM events
) TO '$OUT/website_event-shape.parquet' (FORMAT PARQUET, COMPRESSION zstd)"

echo "the shape: $(du -h "$OUT/website_event-shape.parquet" | cut -f1)"

# **The rewrite** — the same rows, with Sumimi's ids.
#
# * `event_id` — the instance's half + a counter that only grows;
# * `visit_id` — the same, in its own counter space (the visits are numbered
#   by their first event, so the counter is dense);
# * `session_id` — eight bytes: the first eight of the md5 of Umami's uuid.
"$DUCKDB" sql "
COPY (
    WITH numbered AS (
        SELECT
            *,
            row_number() OVER (ORDER BY created_at, event_id) AS event_counter
        FROM read_parquet('$OUT/website_event-shape.parquet')
    ),
    visits AS (
        SELECT
            visit_id,
            row_number() OVER (ORDER BY first_seen, visit_id) AS visit_counter
        FROM (
            SELECT visit_id, min(created_at) AS first_seen
            FROM read_parquet('$OUT/website_event-shape.parquet')
            GROUP BY visit_id
        )
    )
    SELECT
        CAST(unhex('$INSTANCE_HEX' || lpad(hex(n.event_counter), 12, '0')) AS UUID) AS event_id,
        website_id,
        CAST(unhex('$INSTANCE_HEX' || lpad(hex(v.visit_counter), 12, '0')) AS UUID) AS visit_id,
        unhex(substr(md5(session_id::VARCHAR), 1, 16)) AS session_id,
        session_start,
        ip, ip_prefix, user_agent, distinct_id, created_at, url_path, url_query, page_title,
        referrer_domain, referrer_path, referrer_query, referrer_name, hostname, channel,
        browser, browser_version, os, os_version, device, screen, language, region, subdivision, city,
        latitude, longitude,
        utm_source, utm_medium, utm_campaign, utm_content, utm_term,
        gclid, fbclid, msclkid, ttclid, li_fat_id, twclid,
        lcp, inp, cls, fcp, ttfb,
        event_type, event_name, tag, ver,
        props_string, props_number, props_date, has_props, props_mask
    FROM numbered n
    JOIN visits v ON v.visit_id = n.visit_id
) TO '$OUT/website_event-rewrite.parquet' (FORMAT PARQUET, COMPRESSION zstd)"

echo "the rewrite: $(du -h "$OUT/website_event-rewrite.parquet" | cut -f1)"
