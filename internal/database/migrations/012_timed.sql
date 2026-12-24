-- Write your migrate up statements here

-- A timed exercise is logged in seconds, such as a plank.
ALTER TABLE exercise ADD COLUMN timed BOOLEAN NOT NULL DEFAULT FALSE;

-- A member's own choice for a catalog exercise, as with unilateral. NULL: no
-- choice, so the catalog's value counts. Each choice stands on its own.
ALTER TABLE exercise_preference ADD COLUMN timed BOOLEAN;
ALTER TABLE exercise_preference ALTER COLUMN unilateral DROP NOT NULL;

-- What repetitions counts. It stays with the set, so changing the exercise
-- later does not turn old repetitions into seconds.
ALTER TABLE exercise_set ADD COLUMN unit TEXT NOT NULL DEFAULT 'reps' CHECK (unit IN ('reps', 'seconds'));

-- The catalog is data, not a migration: run this again after loading the
-- catalog into a new database (see the README).
UPDATE exercise SET timed = TRUE
WHERE owner_id IS NULL
  AND lower(name) IN ('back lever', 'bodyweight incline side plank', 'front lever', 'handstand',
    'isometric chest squeeze', 'l-sit on floor', 'power point plank', 'weighted front plank');

---- create above / drop below ----

ALTER TABLE exercise_set DROP COLUMN IF EXISTS unit;
DELETE FROM exercise_preference WHERE unilateral IS NULL;
ALTER TABLE exercise_preference ALTER COLUMN unilateral SET NOT NULL;
ALTER TABLE exercise_preference DROP COLUMN IF EXISTS timed;
ALTER TABLE exercise DROP COLUMN IF EXISTS timed;
