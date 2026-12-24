-- Drops the uppercase CHECK constraints only. The case-folding applied by
-- the up migration is not reversed: original mixed-case ir_id values on
-- infos/invites/plans are not recoverable here (same limitation as prior
-- destructive migrations) — recovery depends on an operational backup, not
-- an application feature.
ALTER TABLE infos DROP CONSTRAINT IF EXISTS infos_ir_id_uppercase;
ALTER TABLE invites DROP CONSTRAINT IF EXISTS invites_ir_id_uppercase;
ALTER TABLE plans DROP CONSTRAINT IF EXISTS plans_ir_id_uppercase;
