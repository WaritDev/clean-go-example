CREATE TYPE department AS ENUM('normal', 'special');
CREATE TABLE nisit_infos (
    id UUID         NOT NULL PRIMARY KEY,
    user_id         UUID,
    nisit_id        VARCHAR(10) NOT NULL,
    name            TEXT NOT NULL,
    lastname        TEXT NOT NULL,
    nickname        TEXT NOT NULL,
    type_of_dpm     department NOT NULL,
    social_contact  TEXT NOT NULL,
    phone_number    VARCHAR(10) NOT NULL,
    current_living  TEXT NOT NULL,
    image_url       TEXT NOT NULL,
    app_info_id     UUID NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMPTZ,
    CONSTRAINT app_info_id
    FOREIGN KEY(app_info_id)
    REFERENCES application_infos(id)
    ON DELETE NO ACTION
)