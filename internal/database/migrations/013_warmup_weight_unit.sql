-- Write your migrate up statements here

-- A warm-up set leads to the effective ones. It is kept, but does not count
-- for progress, 1RM or volume.
ALTER TABLE exercise_set ADD COLUMN warmup BOOLEAN NOT NULL DEFAULT FALSE;

-- The unit the weight was written in. weight is always kilos, so sets can be
-- compared and added up; this only keeps how to show it.
ALTER TABLE exercise_set ADD COLUMN weight_unit TEXT NOT NULL DEFAULT 'kg' CHECK (weight_unit IN ('kg', 'lb'));

---- create above / drop below ----

ALTER TABLE exercise_set DROP COLUMN IF EXISTS weight_unit;
ALTER TABLE exercise_set DROP COLUMN IF EXISTS warmup;
