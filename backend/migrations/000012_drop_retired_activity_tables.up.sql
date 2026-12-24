-- BRD v1.0: remove the Closing, FG Invite and FeelGood stages.
-- Target activity chain is Info -> Invite -> Plan.
-- Dropped child-to-parent so dependent foreign keys go first.
-- DESTRUCTIVE: all rows in these tables are permanently deleted. There is no
-- archival requirement; the down migration restores schema only, never data.
DROP TABLE IF EXISTS feel_goods;
DROP TABLE IF EXISTS fg_invites;
DROP TABLE IF EXISTS closings;
