-- name: CreateArticle :one
INSERT INTO articles (
    slug, name, summary, body_html, seo_title, seo_description, reviewer_id, reviewed_on, image_id
)
VALUES (
    @slug, @name, @summary, @body_html, @seo_title, @seo_description, @reviewer_id, @reviewed_on, @image_id
)
RETURNING *;

-- name: UpdateArticle :one
UPDATE articles
SET slug = @slug,
    name = @name,
    summary = @summary,
    body_html = @body_html,
    seo_title = @seo_title,
    seo_description = @seo_description,
    reviewer_id = @reviewer_id,
    reviewed_on = @reviewed_on,
    image_id = @image_id
WHERE id = @id
RETURNING *;

-- name: PublishArticle :one
UPDATE articles
SET published_at = coalesce(published_at, now())
WHERE id = @id
RETURNING *;

-- name: UnpublishArticle :one
UPDATE articles
SET published_at = NULL
WHERE id = @id
RETURNING *;

-- name: DeleteArticle :execrows
DELETE FROM articles
WHERE id = @id;

-- name: GetArticle :one
SELECT * FROM articles
WHERE id = @id;

-- name: ListArticles :many
SELECT a.id, a.slug, a.name, a.published_at, a.updated_at, d.name AS reviewer_name
FROM articles a
LEFT JOIN doctors d ON d.id = a.reviewer_id
ORDER BY a.created_at DESC, a.id DESC;

-- The reviewer is returned only while their own page is public, so the
-- reviewer columns are NULL when there is nobody to show.

-- name: GetPublishedArticleBySlug :one
SELECT
    sqlc.embed(a),
    d.slug AS reviewer_slug,
    d.name AS reviewer_name,
    d.job_title AS reviewer_job_title,
    d.qualifications AS reviewer_qualifications,
    img.key AS image_key, img.alt AS image_alt, img.width AS image_width, img.height AS image_height
FROM public_slugs ps
JOIN articles a ON a.id = ps.record_id
LEFT JOIN images img ON img.id = a.image_id
LEFT JOIN doctors d
    ON d.id = a.reviewer_id
    AND d.published_at IS NOT NULL
    AND EXISTS (
        SELECT 1
        FROM specialties s
        WHERE s.id = d.specialty_id AND s.published_at IS NOT NULL
    )
WHERE ps.kind = 'articles' AND ps.slug = @slug
  AND a.published_at IS NOT NULL;

-- name: ListPublishedArticles :many
SELECT
    a.id, a.slug, a.name, a.summary, a.published_at::timestamptz AS published_at, a.updated_at,
    img.key AS image_key, img.alt AS image_alt, img.width AS image_width, img.height AS image_height
FROM articles a
LEFT JOIN images img ON img.id = a.image_id
WHERE a.published_at IS NOT NULL
  AND (sqlc.narg(treatment_id)::bigint IS NULL OR EXISTS (
        SELECT 1
        FROM article_treatments link
        WHERE link.article_id = a.id AND link.treatment_id = sqlc.narg(treatment_id)
  ))
ORDER BY a.published_at DESC, a.id DESC;

-- name: ListArticleTreatments :many
SELECT t.id, t.slug, t.name
FROM article_treatments link
JOIN treatments t ON t.id = link.treatment_id
JOIN specialties s ON s.id = t.specialty_id
WHERE link.article_id = @article_id
  AND (@include_drafts::boolean OR (t.published_at IS NOT NULL AND s.published_at IS NOT NULL))
ORDER BY t.name;

-- name: ClearArticleTreatments :exec
DELETE FROM article_treatments
WHERE article_id = @article_id;

-- name: AddArticleTreatments :exec
INSERT INTO article_treatments (article_id, treatment_id)
SELECT DISTINCT @article_id::bigint, unnest(@treatment_ids::bigint[]);
