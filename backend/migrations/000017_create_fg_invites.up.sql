-- FG Invites v1.0: reintroduce FG Invites as a direct 1:1 child of plans
-- (previously plans -> closings -> fg_invites; closings no longer exists).
-- No closing_id, status, remarks, or duplicated ir_id.
CREATE TABLE fg_invites (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id UUID NOT NULL UNIQUE REFERENCES plans(id) ON DELETE CASCADE,
    meeting_date DATE NOT NULL,
    meeting_time TIME,
    mode VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_fg_invites_meeting_date ON fg_invites(meeting_date);
