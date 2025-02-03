CREATE TABLE IF NOT EXISTS nisit_questions (
    id UUID PRIMARY KEY,
    score INT DEFAULT 0,
    comment TEXT NOT NULL DEFAULT '',
    nisit_id UUID NOT NULL,
    question_id UUID NOT NULL,
    answer TEXT NOT NULL DEFAULT '',
    CONSTRAINT nisit_id_fk
        FOREIGN KEY (nisit_id)
        REFERENCES nisit_infos (id),
    CONSTRAINT question_id_fk
        FOREIGN KEY (question_id)
        REFERENCES questions (id)
);
