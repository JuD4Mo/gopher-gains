-- Write your migrate up statements here

-- A unilateral exercise is logged per side: each set says left or right.
ALTER TABLE exercise ADD COLUMN unilateral BOOLEAN NOT NULL DEFAULT FALSE;

-- A member's own choice for a catalog exercise. It wins over the catalog's
-- value, for that member only.
CREATE TABLE exercise_preference (
    user_id INT NOT NULL REFERENCES "user"(id) ON DELETE CASCADE,
    exercise_id INT NOT NULL REFERENCES exercise(id) ON DELETE CASCADE,
    unilateral BOOLEAN NOT NULL,
    PRIMARY KEY (user_id, exercise_id)
);

-- NULL: not by side, which is every set logged before this.
ALTER TABLE exercise_set ADD COLUMN side TEXT CHECK (side IN ('left', 'right'));

-- The catalog is data, not a migration: run this again after loading the
-- catalog into a new database (see the README).
UPDATE exercise SET unilateral = TRUE
WHERE owner_id IS NULL
  AND name ~* '\m(one|single)[- ](arm|leg|hand)\M|unilateral|\mpistol\M';

---- create above / drop below ----

ALTER TABLE exercise_set DROP COLUMN IF EXISTS side;
DROP TABLE IF EXISTS exercise_preference;
ALTER TABLE exercise DROP COLUMN IF EXISTS unilateral;
