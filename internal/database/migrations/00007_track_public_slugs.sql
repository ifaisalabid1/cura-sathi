-- +goose Up

-- Every slug a record has ever been public under, including its current one.
-- Old links are resolved here, and a slug is never handed to another record.
CREATE TABLE public_slugs (
    kind      text NOT NULL, -- The table the record is in.
    slug      text NOT NULL,
    record_id bigint NOT NULL,
    PRIMARY KEY (kind, slug)
);

CREATE INDEX public_slugs_kind_record_id_idx ON public_slugs (kind, record_id);

-- +goose StatementBegin
CREATE FUNCTION track_public_slug() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        DELETE FROM public_slugs
        WHERE kind = TG_TABLE_NAME AND record_id = OLD.id;

        RETURN NULL;
    END IF;

    IF EXISTS (
        SELECT 1 FROM public_slugs
        WHERE kind = TG_TABLE_NAME AND slug = NEW.slug AND record_id <> NEW.id
    ) THEN
        RAISE EXCEPTION 'slug "%" belongs to another record', NEW.slug
            USING ERRCODE = 'unique_violation', CONSTRAINT = 'public_slugs_slug_key';
    END IF;

    IF NEW.published_at IS NOT NULL THEN
        INSERT INTO public_slugs (kind, slug, record_id)
        VALUES (TG_TABLE_NAME, NEW.slug, NEW.id)
        ON CONFLICT DO NOTHING;
    END IF;

    RETURN NULL;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER specialties_track_public_slug
    AFTER INSERT OR DELETE OR UPDATE OF slug, published_at ON specialties
    FOR EACH ROW EXECUTE FUNCTION track_public_slug();

CREATE TRIGGER treatments_track_public_slug
    AFTER INSERT OR DELETE OR UPDATE OF slug, published_at ON treatments
    FOR EACH ROW EXECUTE FUNCTION track_public_slug();

CREATE TRIGGER hospitals_track_public_slug
    AFTER INSERT OR DELETE OR UPDATE OF slug, published_at ON hospitals
    FOR EACH ROW EXECUTE FUNCTION track_public_slug();

CREATE TRIGGER doctors_track_public_slug
    AFTER INSERT OR DELETE OR UPDATE OF slug, published_at ON doctors
    FOR EACH ROW EXECUTE FUNCTION track_public_slug();

CREATE TRIGGER articles_track_public_slug
    AFTER INSERT OR DELETE OR UPDATE OF slug, published_at ON articles
    FOR EACH ROW EXECUTE FUNCTION track_public_slug();

CREATE TRIGGER pages_track_public_slug
    AFTER INSERT OR DELETE OR UPDATE OF slug, published_at ON pages
    FOR EACH ROW EXECUTE FUNCTION track_public_slug();

-- Record the slugs that are public already.
INSERT INTO public_slugs (kind, slug, record_id)
SELECT 'specialties', slug, id FROM specialties WHERE published_at IS NOT NULL
UNION ALL
SELECT 'treatments', slug, id FROM treatments WHERE published_at IS NOT NULL
UNION ALL
SELECT 'hospitals', slug, id FROM hospitals WHERE published_at IS NOT NULL
UNION ALL
SELECT 'doctors', slug, id FROM doctors WHERE published_at IS NOT NULL
UNION ALL
SELECT 'articles', slug, id FROM articles WHERE published_at IS NOT NULL
UNION ALL
SELECT 'pages', slug, id FROM pages WHERE published_at IS NOT NULL;

-- +goose Down

DROP TRIGGER pages_track_public_slug ON pages;
DROP TRIGGER articles_track_public_slug ON articles;
DROP TRIGGER doctors_track_public_slug ON doctors;
DROP TRIGGER hospitals_track_public_slug ON hospitals;
DROP TRIGGER treatments_track_public_slug ON treatments;
DROP TRIGGER specialties_track_public_slug ON specialties;
DROP FUNCTION track_public_slug();
DROP TABLE public_slugs;
