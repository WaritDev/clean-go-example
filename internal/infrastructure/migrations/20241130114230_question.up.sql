DROP TYPE IF EXISTS question_type_enum CASCADE;
DROP TYPE IF EXISTS question_difficulty_enum CASCADE;
CREATE TYPE question_type_enum AS ENUM ('improvise', 'attitude', 'knowledge');
CREATE TYPE question_difficulty_enum AS ENUM ('easy', 'normal', 'hard');

CREATE TABLE questions  (
    id VARCHAR(36) UNIQUE NOT NULL PRIMARY KEY,
    question TEXT,
    question_type question_type_enum,
    expected_ans TEXT,
    question_difficulty question_difficulty_enum DEFAULT 'easy',
    number_of_usage INT DEFAULT 0 
);