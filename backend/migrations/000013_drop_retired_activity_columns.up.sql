-- BRD v1.0 BR-03: Invites no longer carry a status or remarks.
-- BRD v1.0 BR-05: Plans no longer carry a generic status.
-- plans.pipeline_status and plans.remarks are deliberately retained.
-- DESTRUCTIVE: the values in these three columns are permanently deleted.
ALTER TABLE invites DROP COLUMN IF EXISTS status;
ALTER TABLE invites DROP COLUMN IF EXISTS remarks;
ALTER TABLE plans DROP COLUMN IF EXISTS status;
