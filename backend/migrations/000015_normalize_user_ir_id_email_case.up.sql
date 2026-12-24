-- BRD v1.1: IR ID (business identifier, not UUID) is normalized uppercase,
-- email normalized lowercase, both trimmed. Lookups/uniqueness become
-- case-insensitive. UUIDs and foreign keys are untouched by this migration.
--
-- Preflight: abort before mutating data if normalizing would collide two
-- existing rows (e.g. 'ABC' and 'abc' both present as ir_id).
DO $$
DECLARE
    ir_id_collisions   text;
    email_collisions   text;
BEGIN
    SELECT string_agg(DISTINCT folded, ', ') INTO ir_id_collisions
    FROM (
        SELECT UPPER(TRIM(ir_id)) AS folded
        FROM users
        GROUP BY UPPER(TRIM(ir_id))
        HAVING COUNT(*) > 1
    ) dup;

    IF ir_id_collisions IS NOT NULL THEN
        RAISE EXCEPTION 'ir_id case-insensitive collision(s) found, aborting: %', ir_id_collisions;
    END IF;

    SELECT string_agg(DISTINCT folded, ', ') INTO email_collisions
    FROM (
        SELECT LOWER(TRIM(email)) AS folded
        FROM users
        GROUP BY LOWER(TRIM(email))
        HAVING COUNT(*) > 1
    ) dup;

    IF email_collisions IS NOT NULL THEN
        RAISE EXCEPTION 'email case-insensitive collision(s) found, aborting: %', email_collisions;
    END IF;

    RAISE NOTICE 'ir_id/email case-collision preflight passed, normalizing %', (SELECT COUNT(*) FROM users);
END $$;

UPDATE users SET ir_id = UPPER(TRIM(ir_id));
UPDATE users SET email = LOWER(TRIM(email));

-- Backstop independent of application code: existing plain UNIQUE(ir_id)/
-- UNIQUE(email) constraints remain and now enforce case-insensitive
-- uniqueness in effect (values are always normalized going forward), and
-- these functional indexes additionally guarantee it at the DB level even
-- if a future write path ever bypassed normalization.
CREATE UNIQUE INDEX idx_users_ir_id_ci ON users (UPPER(ir_id));
CREATE UNIQUE INDEX idx_users_email_ci ON users (LOWER(email));
