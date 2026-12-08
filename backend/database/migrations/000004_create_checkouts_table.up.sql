CREATE TABLE IF NOT EXISTS check_outs (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ NULL,
    note TEXT NULL,
    rooms_id UUID NOT NULL,
    days_late INT DEFAULT 0 NOT NULL,
    CONSTRAINT fk_check_outs_rooms
        FOREIGN KEY (rooms_id)
        REFERENCES rooms (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_check_outs_rooms_id ON check_outs (rooms_id);