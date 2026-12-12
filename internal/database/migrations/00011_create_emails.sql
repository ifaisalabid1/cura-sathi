-- +goose Up

-- Emails waiting to be sent, and a record of those that were.
CREATE TABLE emails (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    enquiry_id      bigint REFERENCES enquiries (id) ON DELETE CASCADE,
    recipient       text NOT NULL CHECK (recipient <> ''),
    subject         text NOT NULL CHECK (subject <> ''),
    body            text NOT NULL CHECK (body <> ''),
    attempts        integer NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    last_error      text NOT NULL DEFAULT '',
    sent_at         timestamptz,
    failed_at       timestamptz, -- Set when there are no attempts left.
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX emails_due_idx ON emails (next_attempt_at) WHERE sent_at IS NULL AND failed_at IS NULL;
CREATE INDEX emails_enquiry_id_idx ON emails (enquiry_id);

-- +goose Down

DROP TABLE emails;
