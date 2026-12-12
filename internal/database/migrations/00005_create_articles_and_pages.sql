-- +goose Up

CREATE TABLE articles (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug            text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name            text NOT NULL CHECK (name <> ''),
    summary         text NOT NULL,
    body_html       text NOT NULL,
    seo_title       text NOT NULL,
    seo_description text NOT NULL,
    reviewer_id     bigint REFERENCES doctors (id) ON DELETE RESTRICT,
    reviewed_on     date,
    published_at    timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT articles_review_complete CHECK (
        (reviewer_id IS NULL) = (reviewed_on IS NULL)
    ),
    CONSTRAINT articles_publishable CHECK (
        published_at IS NULL OR (summary <> '' AND body_html <> '')
    )
);

CREATE INDEX articles_reviewer_id_idx ON articles (reviewer_id);
CREATE INDEX articles_published_at_idx ON articles (published_at DESC) WHERE published_at IS NOT NULL;

CREATE TRIGGER articles_set_updated_at
    BEFORE UPDATE ON articles
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE article_treatments (
    article_id   bigint NOT NULL REFERENCES articles (id) ON DELETE CASCADE,
    treatment_id bigint NOT NULL REFERENCES treatments (id) ON DELETE RESTRICT,
    PRIMARY KEY (article_id, treatment_id)
);

CREATE INDEX article_treatments_treatment_id_idx ON article_treatments (treatment_id);

CREATE TABLE pages (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug            text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name            text NOT NULL CHECK (name <> ''),
    summary         text NOT NULL,
    body_html       text NOT NULL,
    seo_title       text NOT NULL,
    seo_description text NOT NULL,
    published_at    timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT pages_publishable CHECK (
        published_at IS NULL OR (summary <> '' AND body_html <> '')
    )
);

CREATE TRIGGER pages_set_updated_at
    BEFORE UPDATE ON pages
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down

DROP TABLE pages;
DROP TABLE article_treatments;
DROP TABLE articles;
