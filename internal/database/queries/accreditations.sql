-- name: CreateAccreditation :one
INSERT INTO accreditations (slug, name, full_name)
VALUES (@slug, @name, @full_name)
RETURNING *;

-- name: UpdateAccreditation :one
UPDATE accreditations
SET slug = @slug, name = @name, full_name = @full_name
WHERE id = @id
RETURNING *;

-- name: DeleteAccreditation :execrows
DELETE FROM accreditations
WHERE id = @id;

-- name: ListAccreditations :many
SELECT * FROM accreditations
ORDER BY name;

-- name: GetAccreditation :one
SELECT * FROM accreditations
WHERE id = @id;
