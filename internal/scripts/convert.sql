-- **The CSV becomes a Parquet file.**
--
-- The columns are written out, not sniffed: a sniffer reads a sample and
-- guesses, and on Umami's `session` table it misses the quoted `language`
-- column and then tries to read `en-US"` as a timestamp.
--
-- The source is written by the caller: either the CSV itself, or the empty
-- table (a table with no rows has no CSV to read, so its columns are
-- declared instead).

COPY (
    SELECT * FROM {{source}}
) TO {{parquet}} (FORMAT PARQUET, COMPRESSION zstd)
