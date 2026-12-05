-- Write your migrate up statements here

-- Offline sync. A device creates sessions and sets without internet and sends
-- them later, so each row gets an id the device can make up (client_id).
-- Every insert, update and delete takes the next number of sync_seq, and a
-- device asks for "everything after the number I saw last".

CREATE SEQUENCE sync_seq;

ALTER TABLE workout_session
    ADD COLUMN client_id UUID NOT NULL DEFAULT gen_random_uuid(),
    ADD COLUMN updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ADD COLUMN sync_seq BIGINT NOT NULL DEFAULT nextval('sync_seq');
ALTER TABLE workout_session ADD CONSTRAINT workout_session_client_id_key UNIQUE (client_id);
CREATE INDEX workout_session_user_sync_idx ON workout_session (user_id, sync_seq);

ALTER TABLE exercise_set
    ADD COLUMN client_id UUID NOT NULL DEFAULT gen_random_uuid(),
    ADD COLUMN updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ADD COLUMN sync_seq BIGINT NOT NULL DEFAULT nextval('sync_seq');
ALTER TABLE exercise_set ADD CONSTRAINT exercise_set_client_id_key UNIQUE (client_id);
CREATE INDEX exercise_set_sync_idx ON exercise_set (sync_seq);

-- What was deleted, so other devices delete it too.
CREATE TABLE sync_tombstone (
    seq BIGINT PRIMARY KEY DEFAULT nextval('sync_seq'),
    kind TEXT NOT NULL CHECK (kind IN ('session', 'set')),
    client_id UUID NOT NULL,
    user_id INT NOT NULL,
    deleted_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX sync_tombstone_user_seq_idx ON sync_tombstone (user_id, seq);
CREATE INDEX sync_tombstone_client_idx ON sync_tombstone (client_id);

-- A changed row gets a new number. updated_at moves to now unless the
-- statement set it, as sync does with the time of the change on the device.
CREATE FUNCTION sync_touch() RETURNS trigger AS $$
BEGIN
    NEW.sync_seq := nextval('sync_seq');
    IF NEW.updated_at IS NOT DISTINCT FROM OLD.updated_at THEN
        NEW.updated_at := CURRENT_TIMESTAMP;
    END IF;
    RETURN NEW;
END
$$ LANGUAGE plpgsql;

CREATE TRIGGER workout_session_sync_touch BEFORE UPDATE ON workout_session FOR EACH ROW EXECUTE FUNCTION sync_touch();
CREATE TRIGGER exercise_set_sync_touch BEFORE UPDATE ON exercise_set FOR EACH ROW EXECUTE FUNCTION sync_touch();

CREATE FUNCTION sync_session_deleted() RETURNS trigger AS $$
BEGIN
    INSERT INTO sync_tombstone (kind, client_id, user_id) VALUES ('session', OLD.client_id, OLD.user_id);
    RETURN OLD;
END
$$ LANGUAGE plpgsql;

-- When a whole session goes, its row is gone before its sets: the session's
-- tombstone covers them, and devices drop the sets of a deleted session.
CREATE FUNCTION sync_set_deleted() RETURNS trigger AS $$
DECLARE
    owner INT;
BEGIN
    SELECT user_id INTO owner FROM workout_session WHERE id = OLD.wsession_id;
    IF owner IS NOT NULL THEN
        INSERT INTO sync_tombstone (kind, client_id, user_id) VALUES ('set', OLD.client_id, owner);
    END IF;
    RETURN OLD;
END
$$ LANGUAGE plpgsql;

CREATE TRIGGER workout_session_sync_deleted AFTER DELETE ON workout_session FOR EACH ROW EXECUTE FUNCTION sync_session_deleted();
CREATE TRIGGER exercise_set_sync_deleted AFTER DELETE ON exercise_set FOR EACH ROW EXECUTE FUNCTION sync_set_deleted();

---- create above / drop below ----

DROP TRIGGER IF EXISTS exercise_set_sync_deleted ON exercise_set;
DROP TRIGGER IF EXISTS workout_session_sync_deleted ON workout_session;
DROP TRIGGER IF EXISTS exercise_set_sync_touch ON exercise_set;
DROP TRIGGER IF EXISTS workout_session_sync_touch ON workout_session;
DROP FUNCTION IF EXISTS sync_set_deleted();
DROP FUNCTION IF EXISTS sync_session_deleted();
DROP FUNCTION IF EXISTS sync_touch();
DROP TABLE IF EXISTS sync_tombstone;
ALTER TABLE exercise_set DROP COLUMN IF EXISTS sync_seq, DROP COLUMN IF EXISTS updated_at, DROP COLUMN IF EXISTS client_id;
ALTER TABLE workout_session DROP COLUMN IF EXISTS sync_seq, DROP COLUMN IF EXISTS updated_at, DROP COLUMN IF EXISTS client_id;
DROP SEQUENCE IF EXISTS sync_seq;
