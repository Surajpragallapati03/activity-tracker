-- Corrective follow-up to 000015: that migration normalized users.ir_id to
-- uppercase, but infos.ir_id / invites.ir_id / plans.ir_id (denormalized
-- owner-ID copies, not foreign keys) were never touched. This causes silent
-- LEFT JOIN mismatches against the now-uppercase users.ir_id, silent
-- plans_shown/drs_hit counter-update failures, and case-sensitive compares
-- misfiring in application code. UUIDs and all foreign keys
-- (infos.created_by, invites.info_id, plans.invite_id) are untouched.
--
-- Preflight: report (do not abort on, and do not attempt to fix) any
-- activity ir_id that, once case-folded, does not match any known user's
-- ir_id. These are pre-existing data-integrity issues (orphaned owner
-- references) independent of casing; folding the case of an orphaned value
-- is still safe since ir_id here is not a foreign key, but silently
-- inventing a different owner for it would not be. Surfaced via RAISE
-- NOTICE so it appears in migration/server-startup logs for manual
-- follow-up.
DO $$
DECLARE
    orphan_row RECORD;
    orphan_count integer := 0;
BEGIN
    FOR orphan_row IN
        SELECT 'infos' AS table_name, UPPER(TRIM(ir_id)) AS folded_ir_id, COUNT(*) AS row_count
        FROM infos
        WHERE UPPER(TRIM(ir_id)) NOT IN (SELECT UPPER(ir_id) FROM users)
        GROUP BY UPPER(TRIM(ir_id))
        UNION ALL
        SELECT 'invites', UPPER(TRIM(ir_id)), COUNT(*)
        FROM invites
        WHERE UPPER(TRIM(ir_id)) NOT IN (SELECT UPPER(ir_id) FROM users)
        GROUP BY UPPER(TRIM(ir_id))
        UNION ALL
        SELECT 'plans', UPPER(TRIM(ir_id)), COUNT(*)
        FROM plans
        WHERE UPPER(TRIM(ir_id)) NOT IN (SELECT UPPER(ir_id) FROM users)
        GROUP BY UPPER(TRIM(ir_id))
    LOOP
        RAISE NOTICE 'orphaned activity owner: table=% ir_id=% rows=% (no matching user; ownership NOT modified)',
            orphan_row.table_name, orphan_row.folded_ir_id, orphan_row.row_count;
        orphan_count := orphan_count + 1;
    END LOOP;

    IF orphan_count = 0 THEN
        RAISE NOTICE 'no orphaned activity owners found; all infos/invites/plans.ir_id values match a known user';
    ELSE
        RAISE NOTICE '% distinct orphaned owner value(s) found across infos/invites/plans; case was still normalized, ownership was not changed', orphan_count;
    END IF;
END $$;

UPDATE infos SET ir_id = UPPER(TRIM(ir_id));
UPDATE invites SET ir_id = UPPER(TRIM(ir_id));
UPDATE plans SET ir_id = UPPER(TRIM(ir_id));

-- Backstop independent of application code, mirroring 000015's functional
-- unique indexes on users: a future write path that forgets to normalize
-- gets a hard DB error instead of silently reintroducing mixed-case data.
ALTER TABLE infos ADD CONSTRAINT infos_ir_id_uppercase CHECK (ir_id = UPPER(ir_id));
ALTER TABLE invites ADD CONSTRAINT invites_ir_id_uppercase CHECK (ir_id = UPPER(ir_id));
ALTER TABLE plans ADD CONSTRAINT plans_ir_id_uppercase CHECK (ir_id = UPPER(ir_id));
