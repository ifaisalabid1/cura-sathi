-- name: CreateHospital :one
INSERT INTO hospitals (
    city_id, slug, name, summary, body_html, seo_title, seo_description,
    address, established_year, bed_count, image_id
)
VALUES (
    @city_id, @slug, @name, @summary, @body_html, @seo_title, @seo_description,
    @address, @established_year, @bed_count, @image_id
)
RETURNING *;

-- name: UpdateHospital :one
UPDATE hospitals
SET city_id = @city_id,
    slug = @slug,
    name = @name,
    summary = @summary,
    body_html = @body_html,
    seo_title = @seo_title,
    seo_description = @seo_description,
    address = @address,
    established_year = @established_year,
    bed_count = @bed_count,
    image_id = @image_id
WHERE id = @id
RETURNING *;

-- name: PublishHospital :one
UPDATE hospitals
SET published_at = coalesce(published_at, now())
WHERE id = @id
RETURNING *;

-- name: UnpublishHospital :one
UPDATE hospitals
SET published_at = NULL
WHERE id = @id
RETURNING *;

-- name: DeleteHospital :execrows
DELETE FROM hospitals
WHERE id = @id;

-- name: GetHospital :one
SELECT sqlc.embed(h), sqlc.embed(c)
FROM hospitals h
JOIN cities c ON c.id = h.city_id
WHERE h.id = @id;

-- name: ListHospitals :many
SELECT h.id, h.slug, h.name, h.published_at, h.updated_at, c.name AS city_name
FROM hospitals h
JOIN cities c ON c.id = h.city_id
ORDER BY h.name, c.name;

-- name: GetPublishedHospitalBySlug :one
SELECT
    sqlc.embed(h), sqlc.embed(c),
    img.key AS image_key, img.alt AS image_alt, img.width AS image_width, img.height AS image_height
FROM public_slugs ps
JOIN hospitals h ON h.id = ps.record_id
JOIN cities c ON c.id = h.city_id
LEFT JOIN images img ON img.id = h.image_id
WHERE ps.kind = 'hospitals' AND ps.slug = @slug
  AND h.published_at IS NOT NULL;

-- name: ListPublishedHospitals :many
SELECT
    h.id, h.slug, h.name, h.summary, h.established_year, h.bed_count, h.updated_at,
    c.slug AS city_slug,
    c.name AS city_name,
    ARRAY(
        SELECT a.name
        FROM hospital_accreditations ha
        JOIN accreditations a ON a.id = ha.accreditation_id
        WHERE ha.hospital_id = h.id
        ORDER BY a.name
    )::text[] AS accreditations,
    img.key AS image_key, img.alt AS image_alt, img.width AS image_width, img.height AS image_height
FROM hospitals h
JOIN cities c ON c.id = h.city_id
LEFT JOIN images img ON img.id = h.image_id
WHERE h.published_at IS NOT NULL
  AND (sqlc.narg(city_id)::bigint IS NULL OR h.city_id = sqlc.narg(city_id))
  AND (sqlc.narg(treatment_id)::bigint IS NULL OR EXISTS (
        SELECT 1
        FROM hospital_treatments ht
        WHERE ht.hospital_id = h.id AND ht.treatment_id = sqlc.narg(treatment_id)
  ))
  AND (sqlc.narg(specialty_id)::bigint IS NULL OR EXISTS (
        SELECT 1
        FROM hospital_treatments ht
        JOIN treatments t ON t.id = ht.treatment_id
        WHERE ht.hospital_id = h.id
        AND t.specialty_id = sqlc.narg(specialty_id)
        AND t.published_at IS NOT NULL
  ))
ORDER BY h.name, c.name;

-- name: ListHospitalAccreditations :many
SELECT a.*
FROM hospital_accreditations ha
JOIN accreditations a ON a.id = ha.accreditation_id
WHERE ha.hospital_id = @hospital_id
ORDER BY a.name;

-- name: ClearHospitalAccreditations :exec
DELETE FROM hospital_accreditations
WHERE hospital_id = @hospital_id;

-- name: AddHospitalAccreditations :exec
INSERT INTO hospital_accreditations (hospital_id, accreditation_id)
SELECT DISTINCT @hospital_id::bigint, unnest(@accreditation_ids::bigint[]);

-- name: ListHospitalTreatments :many
SELECT t.id, t.slug, t.name, t.summary, s.slug AS specialty_slug, s.name AS specialty_name
FROM hospital_treatments ht
JOIN treatments t ON t.id = ht.treatment_id
JOIN specialties s ON s.id = t.specialty_id
WHERE ht.hospital_id = @hospital_id
  AND (@include_drafts::boolean OR (t.published_at IS NOT NULL AND s.published_at IS NOT NULL))
ORDER BY s.name, t.name;

-- name: ClearHospitalTreatments :exec
DELETE FROM hospital_treatments
WHERE hospital_id = @hospital_id;

-- name: AddHospitalTreatments :exec
INSERT INTO hospital_treatments (hospital_id, treatment_id)
SELECT DISTINCT @hospital_id::bigint, unnest(@treatment_ids::bigint[]);
