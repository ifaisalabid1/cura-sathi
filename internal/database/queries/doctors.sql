-- name: CreateDoctor :one
INSERT INTO doctors (
    specialty_id, slug, name, summary, body_html, seo_title, seo_description,
    job_title, qualifications, languages, practising_since, registration_number, image_id
)
VALUES (
    @specialty_id, @slug, @name, @summary, @body_html, @seo_title, @seo_description,
    @job_title, @qualifications, @languages, @practising_since, @registration_number, @image_id
)
RETURNING *;

-- name: UpdateDoctor :one
UPDATE doctors
SET specialty_id = @specialty_id,
    slug = @slug,
    name = @name,
    summary = @summary,
    body_html = @body_html,
    seo_title = @seo_title,
    seo_description = @seo_description,
    job_title = @job_title,
    qualifications = @qualifications,
    languages = @languages,
    practising_since = @practising_since,
    registration_number = @registration_number,
    image_id = @image_id
WHERE id = @id
RETURNING *;

-- name: PublishDoctor :one
UPDATE doctors
SET published_at = coalesce(published_at, now())
WHERE id = @id
RETURNING *;

-- name: UnpublishDoctor :one
UPDATE doctors
SET published_at = NULL
WHERE id = @id
RETURNING *;

-- name: DeleteDoctor :execrows
DELETE FROM doctors
WHERE id = @id;

-- name: GetDoctor :one
SELECT * FROM doctors
WHERE id = @id;

-- name: ListDoctors :many
SELECT
    d.id, d.slug, d.name, d.published_at, d.updated_at,
    s.name AS specialty_name, s.published_at AS specialty_published_at
FROM doctors d
JOIN specialties s ON s.id = d.specialty_id
ORDER BY d.name;

-- A doctor is public only while their specialty is public too. The public
-- queries list their columns so that registration_number cannot leak.

-- name: GetPublishedDoctorBySlug :one
SELECT
    d.id, d.slug, d.name, d.summary, d.body_html, d.seo_title, d.seo_description,
    d.job_title, d.qualifications, d.languages, d.practising_since, d.updated_at,
    s.slug AS specialty_slug,
    s.name AS specialty_name,
    img.key AS image_key, img.alt AS image_alt, img.width AS image_width, img.height AS image_height
FROM public_slugs ps
JOIN doctors d ON d.id = ps.record_id
JOIN specialties s ON s.id = d.specialty_id
LEFT JOIN images img ON img.id = d.image_id
WHERE ps.kind = 'doctors' AND ps.slug = @slug
  AND d.published_at IS NOT NULL
  AND s.published_at IS NOT NULL;

-- name: ListPublishedDoctors :many
SELECT
    d.id, d.slug, d.name, d.summary, d.job_title, d.qualifications,
    d.languages, d.practising_since, d.updated_at,
    s.slug AS specialty_slug,
    s.name AS specialty_name,
    ARRAY(
        SELECT h.name
        FROM doctor_hospitals dh
        JOIN hospitals h ON h.id = dh.hospital_id
        WHERE dh.doctor_id = d.id AND h.published_at IS NOT NULL
        ORDER BY h.name
    )::text[] AS hospitals,
    img.key AS image_key, img.alt AS image_alt, img.width AS image_width, img.height AS image_height
FROM doctors d
JOIN specialties s ON s.id = d.specialty_id
LEFT JOIN images img ON img.id = d.image_id
WHERE d.published_at IS NOT NULL
  AND s.published_at IS NOT NULL
  AND (sqlc.narg(specialty_id)::bigint IS NULL OR d.specialty_id = sqlc.narg(specialty_id))
  AND (sqlc.narg(hospital_id)::bigint IS NULL OR EXISTS (
        SELECT 1
        FROM doctor_hospitals dh
        WHERE dh.doctor_id = d.id AND dh.hospital_id = sqlc.narg(hospital_id)
  ))
  AND (sqlc.narg(treatment_id)::bigint IS NULL OR EXISTS (
        SELECT 1
        FROM doctor_treatments dt
        WHERE dt.doctor_id = d.id AND dt.treatment_id = sqlc.narg(treatment_id)
  ))
ORDER BY d.name;

-- name: ListDoctorHospitals :many
SELECT h.id, h.slug, h.name, c.slug AS city_slug, c.name AS city_name
FROM doctor_hospitals dh
JOIN hospitals h ON h.id = dh.hospital_id
JOIN cities c ON c.id = h.city_id
WHERE dh.doctor_id = @doctor_id
  AND (@include_drafts::boolean OR h.published_at IS NOT NULL)
ORDER BY h.name, c.name;

-- name: ClearDoctorHospitals :exec
DELETE FROM doctor_hospitals
WHERE doctor_id = @doctor_id;

-- name: AddDoctorHospitals :exec
INSERT INTO doctor_hospitals (doctor_id, hospital_id)
SELECT DISTINCT @doctor_id::bigint, unnest(@hospital_ids::bigint[]);

-- name: ListDoctorTreatments :many
SELECT t.id, t.slug, t.name
FROM doctor_treatments dt
JOIN treatments t ON t.id = dt.treatment_id
JOIN specialties s ON s.id = t.specialty_id
WHERE dt.doctor_id = @doctor_id
  AND (@include_drafts::boolean OR (t.published_at IS NOT NULL AND s.published_at IS NOT NULL))
ORDER BY t.name;

-- name: ClearDoctorTreatments :exec
DELETE FROM doctor_treatments
WHERE doctor_id = @doctor_id;

-- name: AddDoctorTreatments :exec
INSERT INTO doctor_treatments (doctor_id, treatment_id)
SELECT DISTINCT @doctor_id::bigint, unnest(@treatment_ids::bigint[]);
