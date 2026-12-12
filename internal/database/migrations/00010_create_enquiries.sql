-- +goose Up

CREATE TYPE enquiry_status AS ENUM (
    'new', 'contacted', 'options_sent', 'confirmed', 'completed', 'closed'
);

CREATE TYPE enquiry_event_kind AS ENUM (
    'created', 'viewed', 'status_changed', 'assigned', 'note_added', 'erased'
);

CREATE TABLE enquiries (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    reference    text NOT NULL UNIQUE,
    status       enquiry_status NOT NULL DEFAULT 'new',
    close_reason text NOT NULL DEFAULT '',
    assigned_to  bigint REFERENCES users (id) ON DELETE RESTRICT,

    -- Personal details. Erasing an enquiry empties all but the country.
    name         text NOT NULL,
    phone        text NOT NULL,
    email        text NOT NULL,
    country      text NOT NULL, -- ISO 3166 code, or empty.
    message      text NOT NULL,

    treatment_id bigint REFERENCES treatments (id) ON DELETE RESTRICT,
    hospital_id  bigint REFERENCES hospitals (id) ON DELETE RESTRICT,
    doctor_id    bigint REFERENCES doctors (id) ON DELETE RESTRICT,
    source_path  text NOT NULL, -- The page the form was on.

    consent_text text NOT NULL CHECK (consent_text <> ''),
    consented_at timestamptz NOT NULL DEFAULT now(),
    erased_at    timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT enquiries_complete CHECK (
        erased_at IS NOT NULL OR (name <> '' AND phone <> '' AND message <> '')
    ),
    CONSTRAINT enquiries_close_reason CHECK (
        (status = 'closed') = (close_reason <> '')
    )
);

CREATE INDEX enquiries_created_at_idx ON enquiries (created_at DESC);
CREATE INDEX enquiries_status_created_at_idx ON enquiries (status, created_at DESC);
CREATE INDEX enquiries_assigned_to_idx ON enquiries (assigned_to);
CREATE INDEX enquiries_treatment_id_idx ON enquiries (treatment_id);
CREATE INDEX enquiries_hospital_id_idx ON enquiries (hospital_id);
CREATE INDEX enquiries_doctor_id_idx ON enquiries (doctor_id);

CREATE TRIGGER enquiries_set_updated_at
    BEFORE UPDATE ON enquiries
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE enquiry_notes (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    enquiry_id bigint NOT NULL REFERENCES enquiries (id) ON DELETE CASCADE,
    author_id  bigint NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    body       text NOT NULL CHECK (body <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX enquiry_notes_enquiry_id_idx ON enquiry_notes (enquiry_id);

-- The history survives erasure, so detail must never hold patient details.
CREATE TABLE enquiry_events (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    enquiry_id bigint NOT NULL REFERENCES enquiries (id) ON DELETE CASCADE,
    actor_id   bigint REFERENCES users (id) ON DELETE RESTRICT, -- NULL for the patient.
    kind       enquiry_event_kind NOT NULL,
    detail     text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX enquiry_events_enquiry_id_idx ON enquiry_events (enquiry_id);

-- +goose Down

DROP TABLE enquiry_events;
DROP TABLE enquiry_notes;
DROP TABLE enquiries;
DROP TYPE enquiry_event_kind;
DROP TYPE enquiry_status;
