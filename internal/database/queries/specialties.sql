-- name: CreateSpecialty :one
INSERT INTO specialties (slug, name, summary, body_html, seo_title, seo_description)
VALUES (@slug, @name, @summary, @body_html, @seo_title, @seo_description)
RETURNING *;

-- name: UpdateSpecialty :one
UPDATE specialties
SET slug = @slug,
    name = @name,
    summary = @summary,
    body_html = @body_html,
    seo_title = @seo_title,
    seo_description = @seo_description
WHERE id = @id
RETURNING *;

-- name: PublishSpecialty :one
UPDATE specialties
SET published_at = coalesce(published_at, now())
WHERE id = @id
RETURNING *;

-- name: UnpublishSpecialty :one
UPDATE specialties
SET published_at = NULL
WHERE id = @id
RETURNING *;

-- name: DeleteSpecialty :execrows
DELETE FROM specialties
WHERE id = @id;

-- name: GetSpecialty :one
SELECT * FROM specialties
WHERE id = @id;

-- name: ListSpecialties :many
SELECT id, slug, name, published_at, updated_at
FROM specialties
ORDER BY name;

-- name: GetPublishedSpecialtyBySlug :one
SELECT s.*
FROM public_slugs ps
JOIN specialties s ON s.id = ps.record_id
WHERE ps.kind = 'specialties' AND ps.slug = @slug
  AND s.published_at IS NOT NULL;

-- name: ListPublishedSpecialties :many
SELECT id, slug, name, summary, updated_at
FROM specialties
WHERE published_at IS NOT NULL
ORDER BY name;
