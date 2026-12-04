-- Write your migrate up statements here

-- The routine a session follows. NULL when it follows none, or when it was deleted.
ALTER TABLE workout_session ADD COLUMN routine_id INT REFERENCES routine(id) ON DELETE SET NULL;

---- create above / drop below ----

ALTER TABLE workout_session DROP COLUMN IF EXISTS routine_id;
