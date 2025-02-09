CREATE TYPE schedule_status_enum AS ENUM('scheduled', 'ongoing', 'complete');

CREATE TABLE schedules (
    id SERIAL NOT NULL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    time TIMESTAMPTZ NOT NULL,
    status schedule_status_enum DEFAULT 'scheduled',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);