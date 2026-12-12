-- +goose Up

-- A question belongs to one record, or to none when it is a general question.
CREATE TABLE faqs (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    specialty_id bigint REFERENCES specialties (id) ON DELETE CASCADE,
    treatment_id bigint REFERENCES treatments (id) ON DELETE CASCADE,
    hospital_id  bigint REFERENCES hospitals (id) ON DELETE CASCADE,
    question     text NOT NULL CHECK (question <> ''),
    answer_html  text NOT NULL CHECK (answer_html <> ''),
    position     integer NOT NULL,
    published_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT faqs_single_owner CHECK (
        num_nonnulls(specialty_id, treatment_id, hospital_id) <= 1
    )
);

CREATE INDEX faqs_specialty_id_idx ON faqs (specialty_id);
CREATE INDEX faqs_treatment_id_idx ON faqs (treatment_id);
CREATE INDEX faqs_hospital_id_idx ON faqs (hospital_id);

CREATE TRIGGER faqs_set_updated_at
    BEFORE UPDATE ON faqs
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down

DROP TABLE faqs;
