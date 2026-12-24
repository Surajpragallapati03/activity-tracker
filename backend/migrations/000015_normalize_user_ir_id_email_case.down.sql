-- Drops the functional unique indexes only. The case-folding applied by the
-- up migration is not reversed: original mixed-case ir_id/email values are
-- not recoverable here (same limitation as prior destructive migrations) —
-- recovery depends on an operational backup, not an application feature.
DROP INDEX IF EXISTS idx_users_ir_id_ci;
DROP INDEX IF EXISTS idx_users_email_ci;
