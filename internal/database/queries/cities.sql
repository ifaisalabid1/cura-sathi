-- name: CreateCity :one
INSERT INTO cities (slug, name, state)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetCityBySlug :one
SELECT * FROM cities
WHERE slug = $1;

-- name: ListCities :many
SELECT * FROM cities
ORDER BY name, state;

-- name: UpdateCity :one
UPDATE cities
SET slug = $2, name = $3, state = $4
WHERE id = $1
RETURNING *;

-- name: DeleteCity :execrows
DELETE FROM cities
WHERE id = $1;

-- name: GetCity :one
SELECT * FROM cities
WHERE id = $1;
