CREATE TYPE interview_status_enum AS ENUM('unreserved', 'reserved', 'completed');

CREATE TABLE interviews (
    id UUID NOT NULL PRIMARY KEY,
    label VARCHAR(255) NOT NULL,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    status interview_status_enum NOT NULL default 'unreserved',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);