-- Write your migrate up statements here

-- Failure is its own fact: RIR 0 only means that no repetition was left.
ALTER TABLE exercise_set ADD COLUMN to_failure BOOLEAN NOT NULL DEFAULT FALSE;

-- RPE is 10 - RIR and is used with half points, such as 8.5.
ALTER TABLE exercise_set ALTER COLUMN rir TYPE NUMERIC(3, 1);

---- create above / drop below ----

ALTER TABLE exercise_set ALTER COLUMN rir TYPE INT USING round(rir)::int;
ALTER TABLE exercise_set DROP COLUMN IF EXISTS to_failure;
