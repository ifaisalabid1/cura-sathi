-- The linked records are looked up, not trusted: if one was deleted while the
-- form was open, the link is dropped and the enquiry is still saved.

-- name: CreateEnquiry :one
INSERT INTO enquiries (
    reference, name, phone, email, country, message,
    treatment_id, hospital_id, doctor_id, source_path, consent_text
)
VALUES (
    @reference, @name, @phone, @email, @country, @message,
    (SELECT t.id FROM treatments t WHERE t.id = sqlc.narg(treatment_id)::bigint),
    (SELECT h.id FROM hospitals h WHERE h.id = sqlc.narg(hospital_id)::bigint),
    (SELECT d.id FROM doctors d WHERE d.id = sqlc.narg(doctor_id)::bigint),
    @source_path, @consent_text
)
ON CONFLICT (reference) DO NOTHING
RETURNING *;

-- name: GetEnquiry :one
SELECT
    sqlc.embed(e),
    t.name AS treatment_name,
    h.name AS hospital_name,
    d.name AS doctor_name,
    u.name AS assignee_name
FROM enquiries e
LEFT JOIN treatments t ON t.id = e.treatment_id
LEFT JOIN hospitals h ON h.id = e.hospital_id
LEFT JOIN doctors d ON d.id = e.doctor_id
LEFT JOIN users u ON u.id = e.assigned_to
WHERE e.id = @id;

-- name: LockEnquiry :one
SELECT * FROM enquiries
WHERE id = @id
FOR UPDATE;

-- name: ListEnquiries :many
SELECT
    e.id, e.reference, e.status, e.name, e.country, e.erased_at, e.created_at,
    t.name AS treatment_name,
    h.name AS hospital_name,
    d.name AS doctor_name,
    u.name AS assignee_name,
    count(*) OVER () AS total
FROM enquiries e
LEFT JOIN treatments t ON t.id = e.treatment_id
LEFT JOIN hospitals h ON h.id = e.hospital_id
LEFT JOIN doctors d ON d.id = e.doctor_id
LEFT JOIN users u ON u.id = e.assigned_to
WHERE (sqlc.narg(status)::enquiry_status IS NULL OR e.status = sqlc.narg(status))
  AND (sqlc.narg(assigned_to)::bigint IS NULL OR e.assigned_to = sqlc.narg(assigned_to))
  AND (NOT @unassigned_only::boolean OR e.assigned_to IS NULL)
  AND (
        @search::text = ''
        OR strpos(lower(e.name), lower(@search)) > 0
        OR strpos(lower(e.email), lower(@search)) > 0
        OR strpos(lower(e.reference), lower(@search)) > 0
        OR (@phone_search::text <> '' AND strpos(e.phone, @phone_search) > 0)
  )
ORDER BY e.created_at DESC, e.id DESC
LIMIT @page_size OFFSET @page_offset;

-- name: CountEnquiriesByStatus :many
SELECT status, count(*) AS total
FROM enquiries
GROUP BY status;

-- name: SetEnquiryStatus :exec
UPDATE enquiries
SET status = @status, close_reason = @close_reason
WHERE id = @id;

-- name: AssignEnquiry :exec
UPDATE enquiries
SET assigned_to = @assigned_to
WHERE id = @id;

-- name: EraseEnquiry :exec
UPDATE enquiries
SET name = '', phone = '', email = '', message = '',
    status = @status, close_reason = @close_reason,
    erased_at = now()
WHERE id = @id;

-- name: CreateEnquiryNote :one
INSERT INTO enquiry_notes (enquiry_id, author_id, body)
VALUES (@enquiry_id, @author_id, @body)
RETURNING *;

-- name: ListEnquiryNotes :many
SELECT n.id, n.body, n.created_at, u.name AS author_name
FROM enquiry_notes n
JOIN users u ON u.id = n.author_id
WHERE n.enquiry_id = @enquiry_id
ORDER BY n.created_at, n.id;

-- name: DeleteEnquiryNotes :exec
DELETE FROM enquiry_notes
WHERE enquiry_id = @enquiry_id;

-- name: CreateEnquiryEvent :exec
INSERT INTO enquiry_events (enquiry_id, actor_id, kind, detail)
VALUES (@enquiry_id, @actor_id, @kind, @detail);

-- Reloading a page is not a new view, so one is kept per user and half hour.

-- name: RecordEnquiryView :exec
INSERT INTO enquiry_events (enquiry_id, actor_id, kind, detail)
SELECT @enquiry_id, @actor_id::bigint, 'viewed', ''
WHERE NOT EXISTS (
    SELECT 1 FROM enquiry_events e
    WHERE e.enquiry_id = @enquiry_id
      AND e.actor_id = @actor_id::bigint
      AND e.kind = 'viewed'
      AND e.created_at > now() - interval '30 minutes'
);

-- name: ListEnquiryEvents :many
SELECT e.id, e.kind, e.detail, e.created_at, u.name AS actor_name
FROM enquiry_events e
LEFT JOIN users u ON u.id = e.actor_id
WHERE e.enquiry_id = @enquiry_id
ORDER BY e.created_at, e.id;

-- The activity log: what staff and patients did to every enquiry, newest
-- first. Events hold no personal details, so erased enquiries keep theirs.

-- name: ListActivity :many
SELECT
    ev.id, ev.kind, ev.detail, ev.created_at, ev.enquiry_id,
    enq.reference, enq.erased_at,
    u.name AS actor_name,
    count(*) OVER () AS total
FROM enquiry_events ev
JOIN enquiries enq ON enq.id = ev.enquiry_id
LEFT JOIN users u ON u.id = ev.actor_id
WHERE (sqlc.narg(actor_id)::bigint IS NULL OR ev.actor_id = sqlc.narg(actor_id))
  AND (sqlc.narg(kind)::enquiry_event_kind IS NULL OR ev.kind = sqlc.narg(kind))
ORDER BY ev.created_at DESC, ev.id DESC
LIMIT @page_size OFFSET @page_offset;
