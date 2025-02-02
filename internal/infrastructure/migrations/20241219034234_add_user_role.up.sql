CREATE TYPE roles AS ENUM('candidate', 'admin');

ALTER TABLE users ADD COLUMN role roles DEFAULT 'candidate';

UPDATE users SET role = 'candidate';
