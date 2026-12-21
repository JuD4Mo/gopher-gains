-- Write your migrate up statements here

-- A note on each exercise trained in a session, by exercise id:
-- {"12": "my shoulder hurt"}. It travels with the session when syncing.
ALTER TABLE workout_session ADD COLUMN exercise_notes JSONB NOT NULL DEFAULT '{}';

---- create above / drop below ----

ALTER TABLE workout_session DROP COLUMN IF EXISTS exercise_notes;
