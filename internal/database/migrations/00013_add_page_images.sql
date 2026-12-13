-- +goose Up

-- An optional cover image for every kind of page, also shown when the page is
-- shared. An image cannot be deleted while a page uses it.
ALTER TABLE specialties ADD COLUMN image_id bigint REFERENCES images (id) ON DELETE RESTRICT;
ALTER TABLE treatments ADD COLUMN image_id bigint REFERENCES images (id) ON DELETE RESTRICT;
ALTER TABLE hospitals ADD COLUMN image_id bigint REFERENCES images (id) ON DELETE RESTRICT;
ALTER TABLE doctors ADD COLUMN image_id bigint REFERENCES images (id) ON DELETE RESTRICT;
ALTER TABLE articles ADD COLUMN image_id bigint REFERENCES images (id) ON DELETE RESTRICT;
ALTER TABLE pages ADD COLUMN image_id bigint REFERENCES images (id) ON DELETE RESTRICT;

CREATE INDEX specialties_image_id_idx ON specialties (image_id);
CREATE INDEX treatments_image_id_idx ON treatments (image_id);
CREATE INDEX hospitals_image_id_idx ON hospitals (image_id);
CREATE INDEX doctors_image_id_idx ON doctors (image_id);
CREATE INDEX articles_image_id_idx ON articles (image_id);
CREATE INDEX pages_image_id_idx ON pages (image_id);

-- +goose Down

ALTER TABLE pages DROP COLUMN image_id;
ALTER TABLE articles DROP COLUMN image_id;
ALTER TABLE doctors DROP COLUMN image_id;
ALTER TABLE hospitals DROP COLUMN image_id;
ALTER TABLE treatments DROP COLUMN image_id;
ALTER TABLE specialties DROP COLUMN image_id;
