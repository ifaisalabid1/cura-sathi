-- +goose Up

CREATE TABLE specialties (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug            text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name            text NOT NULL UNIQUE CHECK (name <> ''),
    summary         text NOT NULL,
    body_html       text NOT NULL,
    seo_title       text NOT NULL,
    seo_description text NOT NULL,
    published_at    timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT specialties_publishable CHECK (
        published_at IS NULL OR (summary <> '' AND body_html <> '')
    )
);

CREATE TRIGGER specialties_set_updated_at
    BEFORE UPDATE ON specialties
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE treatments (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    specialty_id    bigint NOT NULL REFERENCES specialties (id) ON DELETE RESTRICT,
    slug            text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name            text NOT NULL UNIQUE CHECK (name <> ''),
    summary         text NOT NULL,
    body_html       text NOT NULL,
    seo_title       text NOT NULL,
    seo_description text NOT NULL,
    published_at    timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT treatments_publishable CHECK (
        published_at IS NULL OR (summary <> '' AND body_html <> '')
    )
);

CREATE INDEX treatments_specialty_id_idx ON treatments (specialty_id);

CREATE TRIGGER treatments_set_updated_at
    BEFORE UPDATE ON treatments
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down

DROP TABLE treatments;
DROP TABLE specialties;
