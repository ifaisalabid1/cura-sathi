-- name: CreatePage :one
INSERT INTO pages (slug, name, summary, body_html, seo_title, seo_description, image_id)
VALUES (@slug, @name, @summary, @body_html, @seo_title, @seo_description, @image_id)
RETURNING *;

-- name: UpdatePage :one
UPDATE pages
SET slug = @slug,
    name = @name,
    summary = @summary,
    body_html = @body_html,
    seo_title = @seo_title,
    seo_description = @seo_description,
    image_id = @image_id
WHERE id = @id
RETURNING *;

-- name: PublishPage :one
UPDATE pages
SET published_at = coalesce(published_at, now())
WHERE id = @id
RETURNING *;

-- name: UnpublishPage :one
UPDATE pages
SET published_at = NULL
WHERE id = @id
RETURNING *;

-- name: DeletePage :execrows
DELETE FROM pages
WHERE id = @id;

-- name: GetPage :one
SELECT * FROM pages
WHERE id = @id;

-- name: ListPages :many
SELECT id, slug, name, published_at, updated_at
FROM pages
ORDER BY name;

-- name: GetPublishedPageBySlug :one
SELECT
    sqlc.embed(p),
    img.key AS image_key, img.alt AS image_alt, img.width AS image_width, img.height AS image_height
FROM public_slugs ps
JOIN pages p ON p.id = ps.record_id
LEFT JOIN images img ON img.id = p.image_id
WHERE ps.kind = 'pages' AND ps.slug = @slug
  AND p.published_at IS NOT NULL;

-- name: ListPublishedPages :many
SELECT id, slug, name, updated_at
FROM pages
WHERE published_at IS NOT NULL
ORDER BY name;
