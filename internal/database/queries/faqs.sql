-- name: CreateFAQ :one
INSERT INTO faqs (specialty_id, treatment_id, hospital_id, question, answer_html, position)
SELECT
    sqlc.narg(specialty_id)::bigint,
    sqlc.narg(treatment_id)::bigint,
    sqlc.narg(hospital_id)::bigint,
    @question,
    @answer_html,
    coalesce(max(f.position), 0) + 1
FROM faqs f
WHERE f.specialty_id IS NOT DISTINCT FROM sqlc.narg(specialty_id)
  AND f.treatment_id IS NOT DISTINCT FROM sqlc.narg(treatment_id)
  AND f.hospital_id IS NOT DISTINCT FROM sqlc.narg(hospital_id)
RETURNING *;

-- name: UpdateFAQ :one
UPDATE faqs
SET question = @question, answer_html = @answer_html
WHERE id = @id
RETURNING *;

-- name: PublishFAQ :one
UPDATE faqs
SET published_at = coalesce(published_at, now())
WHERE id = @id
RETURNING *;

-- name: UnpublishFAQ :one
UPDATE faqs
SET published_at = NULL
WHERE id = @id
RETURNING *;

-- name: DeleteFAQ :execrows
DELETE FROM faqs
WHERE id = @id;

-- name: GetFAQ :one
SELECT * FROM faqs
WHERE id = @id;

-- name: ListFAQs :many
SELECT * FROM faqs
WHERE specialty_id IS NOT DISTINCT FROM sqlc.narg(specialty_id)
  AND treatment_id IS NOT DISTINCT FROM sqlc.narg(treatment_id)
  AND hospital_id IS NOT DISTINCT FROM sqlc.narg(hospital_id)
  AND (@include_drafts::boolean OR published_at IS NOT NULL)
ORDER BY position, id;

-- name: ReorderFAQs :exec
UPDATE faqs
SET position = array_position(@ids::bigint[], id)
WHERE id = ANY(@ids::bigint[])
  AND specialty_id IS NOT DISTINCT FROM sqlc.narg(specialty_id)
  AND treatment_id IS NOT DISTINCT FROM sqlc.narg(treatment_id)
  AND hospital_id IS NOT DISTINCT FROM sqlc.narg(hospital_id);
