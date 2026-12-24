-- Restores the schema of the three retired activity tables as it stood after
-- migration 000011 (status nullable). Created parent-to-child so each foreign
-- key target exists first.
-- NOTE: this recreates empty tables. The rows dropped by 000012 cannot be
-- recovered here; restore them from an operational backup if required.
CREATE TABLE closings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id UUID NOT NULL UNIQUE,
    ir_id VARCHAR(50) NOT NULL,
    closing_date DATE NOT NULL,
    status VARCHAR(20),
    remarks TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_plan_id FOREIGN KEY (plan_id) REFERENCES plans(id) ON DELETE CASCADE
);

CREATE INDEX idx_closings_ir_id ON closings(ir_id);
CREATE INDEX idx_closings_created_at ON closings(created_at);

CREATE TABLE fg_invites (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    closing_id UUID NOT NULL UNIQUE,
    ir_id VARCHAR(50) NOT NULL,
    meeting_date DATE,
    meeting_time TIME,
    mode VARCHAR(20),
    status VARCHAR(255),
    remarks TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_closing_id FOREIGN KEY (closing_id) REFERENCES closings(id) ON DELETE CASCADE
);

CREATE INDEX idx_fg_invites_ir_id ON fg_invites(ir_id);
CREATE INDEX idx_fg_invites_created_at ON fg_invites(created_at);

CREATE TABLE feel_goods (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    fg_invite_id UUID NOT NULL UNIQUE,
    ir_id VARCHAR(50) NOT NULL,
    ul1 VARCHAR(255) NOT NULL,
    ul2 VARCHAR(255) NOT NULL,
    status VARCHAR(255),
    remarks TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_fg_invite_id FOREIGN KEY (fg_invite_id) REFERENCES fg_invites(id) ON DELETE CASCADE
);

CREATE INDEX idx_feel_goods_ir_id ON feel_goods(ir_id);
CREATE INDEX idx_feel_goods_created_at ON feel_goods(created_at);
