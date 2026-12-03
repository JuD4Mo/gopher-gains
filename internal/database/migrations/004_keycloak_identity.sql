-- Write your migrate up statements here

-- Keycloak keeps the passwords now. keycloak_id is the "sub" of its tokens; it is
-- NULL until that person signs in for the first time.
ALTER TABLE "user" ADD COLUMN keycloak_id UUID UNIQUE;
ALTER TABLE "user" ALTER COLUMN email TYPE VARCHAR(255);
ALTER TABLE "user" DROP COLUMN password;
ALTER TABLE "user" DROP COLUMN used_passwords;

-- Who created a routine. Default routines belong to everyone.
ALTER TABLE routine ADD COLUMN owner_id INT REFERENCES "user"(id) ON DELETE CASCADE;
CREATE INDEX routine_owner_id_idx ON routine (owner_id);
CREATE INDEX workout_session_user_id_idx ON workout_session (user_id);
CREATE INDEX exercise_set_wsession_id_idx ON exercise_set (wsession_id);

---- create above / drop below ----

DROP INDEX IF EXISTS exercise_set_wsession_id_idx;
DROP INDEX IF EXISTS workout_session_user_id_idx;
ALTER TABLE routine DROP COLUMN IF EXISTS owner_id;
ALTER TABLE "user" ADD COLUMN password VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE "user" ADD COLUMN used_passwords VARCHAR(255)[];
ALTER TABLE "user" DROP COLUMN IF EXISTS keycloak_id;
