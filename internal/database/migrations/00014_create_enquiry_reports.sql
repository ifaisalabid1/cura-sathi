-- +goose Up

ALTER TYPE enquiry_event_kind ADD VALUE IF NOT EXISTS 'report_opened';
ALTER TYPE enquiry_event_kind ADD VALUE IF NOT EXISTS 'report_deleted';

-- Medical reports a patient attached to an enquiry. The files are in the
-- private bucket. Rows are deleted only together with their file, so nothing
-- cascades here.
CREATE TABLE enquiry_reports (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    enquiry_id   bigint NOT NULL REFERENCES enquiries (id) ON DELETE RESTRICT,
    key          text NOT NULL UNIQUE CHECK (key <> ''),
    name         text NOT NULL CHECK (name <> ''), -- The patient's file name, which may be personal.
    content_type text NOT NULL CHECK (content_type IN ('application/pdf', 'image/jpeg', 'image/png')),
    size_bytes   integer NOT NULL CHECK (size_bytes > 0),
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX enquiry_reports_enquiry_id_idx ON enquiry_reports (enquiry_id);

-- +goose Down

-- PostgreSQL cannot remove enum values. The two added above stay, unused.
DROP TABLE enquiry_reports;
