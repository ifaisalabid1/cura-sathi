-- name: CreateEnquiryReport :exec
INSERT INTO enquiry_reports (enquiry_id, key, name, content_type, size_bytes)
VALUES (@enquiry_id, @key, @name, @content_type, @size_bytes);

-- name: ListEnquiryReports :many
SELECT id, name, content_type, size_bytes, created_at
FROM enquiry_reports
WHERE enquiry_id = @enquiry_id
ORDER BY id;

-- name: GetEnquiryReportKey :one
SELECT key
FROM enquiry_reports
WHERE id = @id AND enquiry_id = @enquiry_id;

-- name: DeleteEnquiryReport :one
DELETE FROM enquiry_reports
WHERE id = @id AND enquiry_id = @enquiry_id
RETURNING key;

-- name: DeleteEnquiryReports :many
DELETE FROM enquiry_reports
WHERE enquiry_id = @enquiry_id
RETURNING key;

-- A finished enquiry keeps its reports until its last status change, to
-- completed or closed, is older than the cutoff.

-- name: ListExpiredReports :many
SELECT r.id, r.enquiry_id, r.key
FROM enquiry_reports r
JOIN enquiries e ON e.id = r.enquiry_id
WHERE e.status IN ('completed', 'closed')
  AND NOT EXISTS (
        SELECT 1
        FROM enquiry_events ev
        WHERE ev.enquiry_id = e.id
          AND ev.kind = 'status_changed'
          AND ev.created_at > @cutoff
  )
ORDER BY r.id
LIMIT 100;
