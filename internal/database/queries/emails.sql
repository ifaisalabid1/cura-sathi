-- name: CreateEmail :exec
INSERT INTO emails (enquiry_id, recipient, subject, body)
VALUES (@enquiry_id, @recipient, @subject, @body);

-- Takes one email and books its next attempt before it is sent. If the server
-- stops halfway, the email is simply tried again later. The waits add up to
-- about a day.

-- name: ClaimDueEmail :one
UPDATE emails
SET attempts = attempts + 1,
    next_attempt_at = now() + (ARRAY[
        '1 minute', '5 minutes', '15 minutes', '1 hour', '3 hours', '6 hours', '12 hours'
    ]::interval[])[least(attempts + 1, 7)]
WHERE id = (
    SELECT e.id FROM emails e
    WHERE e.sent_at IS NULL AND e.failed_at IS NULL AND e.next_attempt_at <= now()
    ORDER BY e.next_attempt_at, e.id
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: MarkEmailSent :exec
UPDATE emails
SET sent_at = now(), last_error = ''
WHERE id = @id;

-- name: MarkEmailAttemptFailed :exec
UPDATE emails
SET last_error = @last_error,
    failed_at = CASE WHEN @is_final::boolean THEN now() END
WHERE id = @id;

-- name: DeleteEnquiryEmails :exec
DELETE FROM emails
WHERE enquiry_id = @enquiry_id;

-- name: DeleteOldEmails :execrows
DELETE FROM emails
WHERE sent_at <= now() - interval '30 days'
   OR failed_at <= now() - interval '30 days';
