CREATE TABLE application_infos (
   id UUID NOT NULL PRIMARY KEY,
   grade DOUBLE PRECISION NOT NULL,
   expected TEXT NOT NULL,
   why_cnc TEXT NOT NULL,
   mbti TEXT NOT NULL,
   clubs TEXT NOT NULL,
   tools TEXT NOT NULL,
   projects TEXT NOT NULL,
   interests TEXT NOT NULL,
   hobbies  TEXT NOT NULL,
   nisit_year_participated INTEGER NOT NULL,
   transcript_url  TEXT NOT NULL,
   created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
   updated_at TIMESTAMPTZ NOT NULL
);
