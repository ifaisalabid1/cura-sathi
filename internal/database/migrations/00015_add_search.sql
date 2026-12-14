-- +goose Up

-- pg_trgm matches parts of words and misspellings, such as "cardio" or
-- "kalindy", which full-text search alone would miss. It is a trusted
-- extension, so the database owner may create it.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- search_document weighs a record's words for full-text search: its title
-- most, then its summary, then its page text. The text parser skips HTML tags,
-- so stored HTML can be passed as it is.
CREATE FUNCTION search_document(title text, summary text, body text) RETURNS tsvector
LANGUAGE sql IMMUTABLE PARALLEL SAFE
RETURN setweight(to_tsvector('english', title), 'A')
    || setweight(to_tsvector('english', summary), 'B')
    || setweight(to_tsvector('english', body), 'C');

-- The indexes repeat the expressions the search query uses, so PostgreSQL can
-- use them. A change to one needs the same change to the other.
CREATE INDEX specialties_search_idx ON specialties
    USING gin (search_document(name, summary, body_html));
CREATE INDEX treatments_search_idx ON treatments
    USING gin (search_document(name, summary, body_html));
CREATE INDEX hospitals_search_idx ON hospitals
    USING gin (search_document(name, summary || ' ' || address, body_html));
CREATE INDEX doctors_search_idx ON doctors
    USING gin (search_document(name, job_title || ' ' || qualifications || ' ' || summary, body_html));
CREATE INDEX articles_search_idx ON articles
    USING gin (search_document(name, summary, body_html));

CREATE INDEX specialties_name_trgm_idx ON specialties USING gin (name gin_trgm_ops);
CREATE INDEX treatments_name_trgm_idx ON treatments USING gin (name gin_trgm_ops);
CREATE INDEX hospitals_name_trgm_idx ON hospitals USING gin (name gin_trgm_ops);
CREATE INDEX doctors_name_trgm_idx ON doctors USING gin (name gin_trgm_ops);
CREATE INDEX articles_name_trgm_idx ON articles USING gin (name gin_trgm_ops);

-- +goose Down

DROP INDEX articles_name_trgm_idx;
DROP INDEX doctors_name_trgm_idx;
DROP INDEX hospitals_name_trgm_idx;
DROP INDEX treatments_name_trgm_idx;
DROP INDEX specialties_name_trgm_idx;
DROP INDEX articles_search_idx;
DROP INDEX doctors_search_idx;
DROP INDEX hospitals_search_idx;
DROP INDEX treatments_search_idx;
DROP INDEX specialties_search_idx;
DROP FUNCTION search_document(text, text, text);
DROP EXTENSION IF EXISTS pg_trgm;
