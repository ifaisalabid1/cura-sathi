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
SELECT *, count(*) OVER () AS total
FROM images
ORDER BY created_at DESC, id DESC
LIMIT @page_size OFFSET @page_offset;
