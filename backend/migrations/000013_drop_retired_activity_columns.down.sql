-- Restores the three dropped columns with the nullability they had after
-- migration 000011 (all nullable).
-- NOTE: the columns come back empty. The values dropped by 000013 cannot be
-- recovered here; restore them from an operational backup if required.
ALTER TABLE invites ADD COLUMN IF NOT EXISTS status VARCHAR(255);
ALTER TABLE invites ADD COLUMN IF NOT EXISTS remarks TEXT;
ALTER TABLE plans ADD COLUMN IF NOT EXISTS status VARCHAR(255);
