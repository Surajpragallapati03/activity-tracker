-- BRD v1.0 BR-01: normalize existing Info statuses to the canonical enum
-- (invite / preinvite / reinfo). Data-only migration — no schema change.
--
-- Preserves any row already holding a valid manual override (one of the
-- three canonical values). For NULL, blank or unsupported legacy free-text
-- status, backfills from the saved Response mapping:
--   A, AB  -> invite
--   B      -> preinvite
--   BC, C  -> reinfo
-- Never alters response and never deletes rows.

-- Preflight: surface anything unexpected before mutating data.
DO $$
DECLARE
    affected_count   bigint;
    invalid_response bigint;
BEGIN
    SELECT COUNT(*) INTO affected_count
    FROM infos
    WHERE status IS NULL OR status NOT IN ('invite', 'preinvite', 'reinfo');

    SELECT COUNT(*) INTO invalid_response
    FROM infos
    WHERE response NOT IN ('A', 'AB', 'B', 'BC', 'C');

    RAISE NOTICE 'info status backfill: % row(s) to normalize, % row(s) with an unexpected response', affected_count, invalid_response;
END $$;

UPDATE infos
SET status = CASE
    WHEN response IN ('A', 'AB') THEN 'invite'
    WHEN response = 'B' THEN 'preinvite'
    WHEN response IN ('BC', 'C') THEN 'reinfo'
    ELSE status
END
WHERE status IS NULL OR status NOT IN ('invite', 'preinvite', 'reinfo');
