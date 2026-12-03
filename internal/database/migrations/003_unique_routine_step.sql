-- Write your migrate up statements here

-- Renumber only the routines that already have repeated steps.
WITH renumbered AS (
  SELECT routine_id, exercise_id,
    ROW_NUMBER() OVER (PARTITION BY routine_id ORDER BY step_number, assigned_at, exercise_id) AS new_step
  FROM routine_exercise
  WHERE routine_id IN (
    SELECT routine_id FROM routine_exercise
    GROUP BY routine_id, step_number HAVING COUNT(*) > 1
  )
)
UPDATE routine_exercise re SET step_number = r.new_step
FROM renumbered r
WHERE re.routine_id = r.routine_id AND re.exercise_id = r.exercise_id;

ALTER TABLE routine_exercise
  ADD CONSTRAINT routine_exercise_routine_id_step_number_key UNIQUE (routine_id, step_number);

---- create above / drop below ----

ALTER TABLE routine_exercise DROP CONSTRAINT IF EXISTS routine_exercise_routine_id_step_number_key;
