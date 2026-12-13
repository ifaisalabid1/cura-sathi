-- name: CreateImage :one
INSERT INTO images (key, alt, content_type, width, height, size_bytes)
VALUES (@key, @alt, @content_type, @width, @height, @size_bytes)
RETURNING *;

-- name: UpdateImageAlt :one
UPDATE images
SET alt = @alt
WHERE id = @id
RETURNING *;

-- name: DeleteImage :execrows
DELETE FROM images
WHERE id = @id;

-- name: GetImage :one
SELECT * FROM images
WHERE id = @id;

-- name: ListImages :many
SELECT sqlc.embed(images), count(*) OVER () AS total
FROM images
ORDER BY created_at DESC, id DESC
LIMIT @page_size OFFSET @page_offset;

-- Images inside page text have no foreign key, so a delete checks every place
-- that can hold one.

-- name: IsImageInText :one
SELECT EXISTS (
    SELECT 1 FROM specialties WHERE strpos(body_html, @key) > 0
    UNION ALL SELECT 1 FROM treatments WHERE strpos(body_html, @key) > 0
    UNION ALL SELECT 1 FROM hospitals WHERE strpos(body_html, @key) > 0
    UNION ALL SELECT 1 FROM doctors WHERE strpos(body_html, @key) > 0
    UNION ALL SELECT 1 FROM articles WHERE strpos(body_html, @key) > 0
    UNION ALL SELECT 1 FROM pages WHERE strpos(body_html, @key) > 0
    UNION ALL SELECT 1 FROM faqs WHERE strpos(answer_html, @key) > 0
) AS in_text;
