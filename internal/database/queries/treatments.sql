-- name: CreateTreatment :one
INSERT INTO treatments (specialty_id, slug, name, summary, body_html, seo_title, seo_description, image_id)
VALUES (@specialty_id, @slug, @name, @summary, @body_html, @seo_title, @seo_description, @image_id)
RETURNING *;

-- name: UpdateTreatment :one
UPDATE treatments
SET specialty_id = @specialty_id,
    slug = @slug,
    name = @name,
    summary = @summary,
    body_html = @body_html,
    seo_title = @seo_title,
    seo_description = @seo_description,
    image_id = @image_id
WHERE id = @id
RETURNING *;

-- name: PublishTreatment :one
UPDATE treatments
SET published_at = coalesce(published_at, now())
WHERE id = @id
RETURNING *;

-- name: UnpublishTreatment :one
UPDATE treatments
SET published_at = NULL
WHERE id = @id
RETURNING *;

-- name: DeleteTreatment :execrows
DELETE FROM treatments
WHERE id = @id;

-- name: GetTreatment :one
SELECT * FROM treatments
WHERE id = @id;

-- name: ListTreatments :many
SELECT
    t.id, t.slug, t.name, t.published_at, t.updated_at,
    s.name AS specialty_name, s.published_at AS specialty_published_at
FROM treatments t
JOIN specialties s ON s.id = t.specialty_id
WHERE sqlc.narg(specialty_id)::bigint IS NULL OR t.specialty_id = sqlc.narg(specialty_id)
ORDER BY t.name;

-- A treatment is public only while its specialty is public too. One without a
-- photo of its own shows its specialty's.

-- name: GetPublishedTreatmentBySlug :one
SELECT
    sqlc.embed(t),
    s.slug AS specialty_slug, s.name AS specialty_name,
    img.key AS image_key, img.alt AS image_alt, img.width AS image_width, img.height AS image_height
FROM public_slugs ps
JOIN treatments t ON t.id = ps.record_id
JOIN specialties s ON s.id = t.specialty_id
LEFT JOIN images img ON img.id = coalesce(t.image_id, s.image_id)
WHERE ps.kind = 'treatments' AND ps.slug = @slug
  AND t.published_at IS NOT NULL
  AND s.published_at IS NOT NULL;

-- name: ListPublishedTreatments :many
SELECT
    t.id, t.slug, t.name, t.summary, t.updated_at,
    s.slug AS specialty_slug, s.name AS specialty_name,
    img.key AS image_key, img.alt AS image_alt, img.width AS image_width, img.height AS image_height
FROM treatments t
JOIN specialties s ON s.id = t.specialty_id
LEFT JOIN images img ON img.id = t.image_id
WHERE t.published_at IS NOT NULL
  AND s.published_at IS NOT NULL
  AND (sqlc.narg(specialty_id)::bigint IS NULL OR t.specialty_id = sqlc.narg(specialty_id))
ORDER BY t.name;
