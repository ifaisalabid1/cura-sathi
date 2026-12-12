-- +goose Up

CREATE TABLE doctors (
    id                  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    specialty_id        bigint NOT NULL REFERENCES specialties (id) ON DELETE RESTRICT,
    slug                text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name                text NOT NULL CHECK (name <> ''),
    summary             text NOT NULL,
    body_html           text NOT NULL,
    seo_title           text NOT NULL,
    seo_description     text NOT NULL,
    job_title           text NOT NULL,
    qualifications      text NOT NULL,
    languages           text[] NOT NULL,
    practising_since    integer CHECK (practising_since BETWEEN 1940 AND 2100),
    registration_number text NOT NULL,
    published_at        timestamptz,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT doctors_publishable CHECK (
        published_at IS NULL OR (summary <> '' AND body_html <> '')
    )
);

COMMENT ON COLUMN doctors.registration_number IS 'Staff only. Never select this in a public query.';

CREATE INDEX doctors_specialty_id_idx ON doctors (specialty_id);

CREATE TRIGGER doctors_set_updated_at
    BEFORE UPDATE ON doctors
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE doctor_hospitals (
    doctor_id   bigint NOT NULL REFERENCES doctors (id) ON DELETE CASCADE,
    hospital_id bigint NOT NULL REFERENCES hospitals (id) ON DELETE RESTRICT,
    PRIMARY KEY (doctor_id, hospital_id)
);

CREATE INDEX doctor_hospitals_hospital_id_idx ON doctor_hospitals (hospital_id);

CREATE TABLE doctor_treatments (
    doctor_id    bigint NOT NULL REFERENCES doctors (id) ON DELETE CASCADE,
    treatment_id bigint NOT NULL REFERENCES treatments (id) ON DELETE RESTRICT,
    PRIMARY KEY (doctor_id, treatment_id)
);

CREATE INDEX doctor_treatments_treatment_id_idx ON doctor_treatments (treatment_id);

-- +goose Down

DROP TABLE doctor_treatments;
DROP TABLE doctor_hospitals;
DROP TABLE doctors;
