-- Write your migrate up statements here

-- The scale the effort was written in. rir stays the RIR value either way
-- (RPE = 10 - RIR), so sets can be compared; this only keeps how it was felt:
-- counted repetitions (rir) or an estimate (rpe).
ALTER TABLE exercise_set ADD COLUMN effort_scale TEXT NOT NULL DEFAULT 'rir' CHECK (effort_scale IN ('rir', 'rpe'));

---- create above / drop below ----

ALTER TABLE exercise_set DROP COLUMN IF EXISTS effort_scale;
