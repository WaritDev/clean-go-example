CREATE ENUM interview_participant_status AS ('incomplete', 'completed');
ALTER TABLE interviews_participants
ADD COLUMN status interview_participant_status NOT NULL DEFAULT 'incomplete';