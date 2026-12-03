-- **Plausible's Parquet becomes Sumimi's shape.**
--
-- Two files come out: the events and the revenue. Plausible keeps the
-- revenue beside the event it belongs to ⇒ ⇒ the rows are split on the way
-- out.
--
-- **The ids are ours**: the event ids and the visit ids are v8/v9 uuids (the
-- instance's half + a dense counter), and the visitor's id is the eight
-- bytes of Plausible's own hash — the same pair, hashed the same way.
--
-- **The geography is carried over as it is**: Plausible's `country_code` is
-- our `region` (the two-letter code), and its `subdivision1_code` is our
-- `subdivision`.
--
-- **What Plausible does not keep, we do not invent**: the address, the
-- agent, the page title, the coordinates and the click ids are all empty.

SET TimeZone = 'UTC';

-- **The rows, with our shape.** The table is temporary: it holds the ids,
-- and both files are cut out of it.
CREATE TEMP TABLE shaped AS
WITH base AS (
    SELECT
        -- **The moment is the epoch**, so the wall-clock it becomes does not
        -- depend on the server's timezone.
        make_timestamp(e.created_at * 1000000) AS created_at,
        e.name,
        e.site_id,
        -- **A site that is not in PostgreSQL** (a database that was moved,
        -- say) keeps its number as its name ⇒ ⇒ the rows are not lost.
        COALESCE(s.domain, 'site-' || e.site_id::VARCHAR) AS website_id,
        e.user_id,
        e.session_id,
        e.hostname,
        e.pathname,
        e.referrer,
        e.referrer_source,
        e.country_code,
        e.subdivision1_code,
        e.city,
        e.screen_size,
        e.operating_system,
        e.operating_system_version,
        e.browser,
        e.browser_version,
        e.utm_medium,
        e.utm_source,
        e.utm_campaign,
        e.utm_content,
        e.utm_term,
        e.prop_keys,
        e.prop_values,
        e.revenue_amount,
        e.revenue_currency
    FROM read_parquet({{events}}) e
    LEFT JOIN read_parquet({{sites}}) s ON s.id = e.site_id
),
numbered AS (
    SELECT
        *,
        row_number() OVER (ORDER BY created_at, site_id, session_id, name, pathname) AS event_counter
    FROM base
),
-- **The visits** — Plausible's session is our visit.
visits AS (
    SELECT site_id, session_id, min(created_at) AS first_seen
    FROM base
    GROUP BY site_id, session_id
),
visit_numbered AS (
    SELECT
        site_id,
        session_id,
        first_seen,
        row_number() OVER (ORDER BY first_seen, site_id, session_id) AS visit_counter
    FROM visits
)
SELECT
    n.*,
    CAST(unhex('{{event_hex}}' || lpad(hex(n.event_counter), 12, '0')) AS UUID) AS event_id,
    CAST(unhex('{{visit_hex}}' || lpad(hex(v.visit_counter), 12, '0')) AS UUID) AS visit_id,
    v.first_seen AS session_start
FROM numbered n
JOIN visit_numbered v ON v.site_id = n.site_id AND v.session_id = n.session_id;

-- **The events.**
COPY (
    SELECT
        event_id,
        website_id,
        visit_id,
        -- **The visitor** — Plausible's hash, as eight bytes.
        unhex(lpad(hex(user_id), 16, '0')) AS session_id,
        session_start,
        '' AS ip,
        '' AS ip_prefix,
        '' AS user_agent,
        NULL::VARCHAR AS distinct_id,
        created_at,
        pathname AS url_path,
        '' AS url_query,
        '' AS page_title,
        -- **The referrer's host** — Plausible keeps the whole address.
        regexp_extract(referrer, '^https?://([^/:?#]+)', 1) AS referrer_domain,
        '' AS referrer_path,
        '' AS referrer_query,
        NULL::VARCHAR AS referrer_name,
        hostname,
        NULL::VARCHAR AS channel,
        lower(browser) AS browser,
        lower(browser_version) AS browser_version,
        lower(operating_system) AS os,
        lower(operating_system_version) AS os_version,
        '' AS device,
        screen_size AS screen,
        '' AS language,
        country_code AS region,
        subdivision1_code AS subdivision,
        city,
        NULL::DOUBLE AS latitude,
        NULL::DOUBLE AS longitude,
        utm_source,
        utm_medium,
        utm_campaign,
        utm_content,
        utm_term,
        NULL::VARCHAR AS gclid,
        NULL::VARCHAR AS fbclid,
        NULL::VARCHAR AS msclkid,
        NULL::VARCHAR AS ttclid,
        NULL::VARCHAR AS li_fat_id,
        NULL::VARCHAR AS twclid,
        NULL::DOUBLE AS lcp,
        NULL::DOUBLE AS inp,
        NULL::DOUBLE AS cls,
        NULL::DOUBLE AS fcp,
        NULL::DOUBLE AS ttfb,
        CASE WHEN name = 'pageview' THEN 'pageview' ELSE 'event' END AS event_type,
        CASE WHEN name = 'pageview' THEN NULL ELSE name END AS event_name,
        NULL::VARCHAR AS tag,
        NULL::VARCHAR AS ver,
        -- **The properties** — Plausible's keys and values, side by side ⇒ ⇒
        -- a map. Their values are all text, so the map of numbers and the
        -- map of dates stay empty.
        CASE WHEN prop_keys = '' THEN NULL::MAP(VARCHAR, VARCHAR)
             ELSE map(str_split(prop_keys, chr(31)), str_split(prop_values, chr(31)))
        END AS props_string,
        NULL::MAP(VARCHAR, DOUBLE) AS props_number,
        NULL::MAP(VARCHAR, TIMESTAMP) AS props_date,
        -- **The flag** — the properties are on the event, so the level is 1
        -- when there are any.
        CASE WHEN prop_keys = '' THEN 0 ELSE 1 END AS has_props,
        0 AS props_mask
    FROM shaped
) TO {{events_out}} (FORMAT PARQUET, COMPRESSION zstd);

-- **The revenue** — the events that carry one.
COPY (
    SELECT
        row_number() OVER (ORDER BY created_at, event_id) AS id,
        website_id,
        visit_id,
        event_id,
        CASE WHEN name = 'pageview' THEN NULL ELSE name END AS event_name,
        revenue_currency AS currency,
        revenue_amount AS revenue,
        created_at
    FROM shaped
    WHERE revenue_amount IS NOT NULL
) TO {{revenue_out}} (FORMAT PARQUET, COMPRESSION zstd);
