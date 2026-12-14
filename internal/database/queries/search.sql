-- Searching matches any of the words, not all of them, so a question such as
-- "best hospital for knee surgery in mumbai" still finds what it mentions.
-- Records that contain more of the words come first; among those, words in a
-- title count more than words in a summary or page text. A name that looks like
-- the query, such as "kalindy" for Kalindi, matches too. Only public records
-- are searched.
--
-- Each part repeats its document's expression from the migration that indexes
-- it, so PostgreSQL can use the index. A change to one needs the same change
-- to the other.

-- name: SearchPublished :many
WITH q AS (
    SELECT replace(plainto_tsquery('english', @query::text)::text, ' & ', ' | ')::tsquery AS words,
           tsvector_to_array(to_tsvector('english', @query::text)) AS terms,
           @query::text AS raw
),
found AS (
    SELECT 'specialty'::text AS kind, s.slug, s.name, s.summary,
           search_document(s.name, s.summary, s.body_html) AS doc
    FROM specialties s, q
    WHERE s.published_at IS NOT NULL
      AND (search_document(s.name, s.summary, s.body_html) @@ q.words OR q.raw <% s.name)

    UNION ALL

    SELECT 'treatment', t.slug, t.name, t.summary,
           search_document(t.name, t.summary, t.body_html)
    FROM treatments t
    JOIN specialties s ON s.id = t.specialty_id, q
    WHERE t.published_at IS NOT NULL AND s.published_at IS NOT NULL
      AND (search_document(t.name, t.summary, t.body_html) @@ q.words OR q.raw <% t.name)

    UNION ALL

    -- A hospital matches the name of its city as well.
    SELECT 'hospital', h.slug, h.name, h.summary,
           search_document(h.name, h.summary || ' ' || h.address, h.body_html)
               || setweight(to_tsvector('english', c.name), 'B')
    FROM hospitals h
    JOIN cities c ON c.id = h.city_id, q
    WHERE h.published_at IS NOT NULL
      AND (search_document(h.name, h.summary || ' ' || h.address, h.body_html) @@ q.words
           OR to_tsvector('english', c.name) @@ q.words
           OR q.raw <% h.name)

    UNION ALL

    SELECT 'doctor', d.slug, d.name, d.summary,
           search_document(d.name, d.job_title || ' ' || d.qualifications || ' ' || d.summary, d.body_html)
    FROM doctors d
    JOIN specialties s ON s.id = d.specialty_id, q
    WHERE d.published_at IS NOT NULL AND s.published_at IS NOT NULL
      AND (search_document(d.name, d.job_title || ' ' || d.qualifications || ' ' || d.summary, d.body_html) @@ q.words
           OR q.raw <% d.name)

    UNION ALL

    SELECT 'guide', a.slug, a.name, a.summary,
           search_document(a.name, a.summary, a.body_html)
    FROM articles a, q
    WHERE a.published_at IS NOT NULL
      AND (search_document(a.name, a.summary, a.body_html) @@ q.words OR q.raw <% a.name)
)
SELECT found.kind, found.slug, found.name, found.summary
FROM found, q
ORDER BY
    -- How many of the search's words the record contains.
    (SELECT count(*) FROM unnest(q.terms) AS term WHERE found.doc @@ plainto_tsquery('simple', term)) DESC,
    ts_rank(found.doc, q.words) + word_similarity(q.raw, found.name) DESC,
    found.name
LIMIT @max_results;
