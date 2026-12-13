-- name: CreateSpecialty :one
INSERT INTO specialties (slug, name, summary, body_html, seo_title, seo_description, image_id)
VALUES (@slug, @name, @summary, @body_html, @seo_title, @seo_description, @image_id)
RETURNING *;

-- name: UpdateSpecialty :one
UPDATE specialties
SET slug = @slug,
    name = @name,
    summary = @summary,
    body_html = @body_html,
    seo_title = @seo_title,
    seo_description = @seo_description,
    image_id = @image_id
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

-- The image columns are NULL when a page has no cover image.

-- name: GetPublishedSpecialtyBySlug :one
SELECT
    sqlc.embed(s),
    img.key AS image_key, img.alt AS image_alt, img.width AS image_width, img.height AS image_height
FROM public_slugs ps
JOIN specialties s ON s.id = ps.record_id
LEFT JOIN images img ON img.id = s.image_id
WHERE ps.kind = 'specialties' AND ps.slug = @slug
  AND s.published_at IS NOT NULL;

-- name: ListPublishedSpecialties :many
SELECT
    s.id, s.slug, s.name, s.summary, s.updated_at,
    img.key AS image_key, img.alt AS image_alt, img.width AS image_width, img.height AS image_height
FROM specialties s
LEFT JOIN images img ON img.id = s.image_id
WHERE s.published_at IS NOT NULL
ORDER BY s.name;
