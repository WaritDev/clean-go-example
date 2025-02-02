CREATE TABLE interviews_particpants (
    id UUID NOT NULL PRIMARY KEY,
    user_id UUID NOT NULL,
    interview_id UUID NOT NULL,
    participant_role roles NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_interviews_particpants_user_id FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_interviews_particpants_interview_id FOREIGN KEY (interview_id) REFERENCES interviews(id) 
);