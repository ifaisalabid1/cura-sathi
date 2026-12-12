-- +goose Up

CREATE TABLE accreditations (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug       text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name       text NOT NULL UNIQUE CHECK (name <> ''),
    full_name  text NOT NULL CHECK (full_name <> ''),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER accreditations_set_updated_at
    BEFORE UPDATE ON accreditations
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE hospitals (
    id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    city_id          bigint NOT NULL REFERENCES cities (id) ON DELETE RESTRICT,
    slug             text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name             text NOT NULL CHECK (name <> ''),
    summary          text NOT NULL,
    body_html        text NOT NULL,
    seo_title        text NOT NULL,
    seo_description  text NOT NULL,
    address          text NOT NULL,
    established_year integer CHECK (established_year BETWEEN 1600 AND 2100),
    bed_count        integer CHECK (bed_count > 0),
    published_at     timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (city_id, name),
    CONSTRAINT hospitals_publishable CHECK (
        published_at IS NULL OR (summary <> '' AND body_html <> '')
    )
);

CREATE TRIGGER hospitals_set_updated_at
    BEFORE UPDATE ON hospitals
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE hospital_accreditations (
    hospital_id      bigint NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    accreditation_id bigint NOT NULL REFERENCES accreditations (id) ON DELETE RESTRICT,
    PRIMARY KEY (hospital_id, accreditation_id)
);

CREATE INDEX hospital_accreditations_accreditation_id_idx ON hospital_accreditations (accreditation_id);

CREATE TABLE hospital_treatments (
    hospital_id  bigint NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    treatment_id bigint NOT NULL REFERENCES treatments (id) ON DELETE RESTRICT,
    PRIMARY KEY (hospital_id, treatment_id)
);

CREATE INDEX hospital_treatments_treatment_id_idx ON hospital_treatments (treatment_id);

-- +goose Down

DROP TABLE hospital_treatments;
DROP TABLE hospital_accreditations;
DROP TABLE hospitals;
DROP TABLE accreditations;
