CREATE TABLE IF NOT EXISTS check_ins (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ NULL,
    name VARCHAR(255) NOT NULL,
    note TEXT NULL,
    reservation_duration INT NOT NULL,
    users_id UUID NOT NULL,
    rooms_id UUID NOT NULL,
    payments_id UUID NOT NULL,
    CONSTRAINT fk_check_ins_users
        FOREIGN KEY (users_id)
        REFERENCES users (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    CONSTRAINT fk_check_ins_rooms
        FOREIGN KEY (rooms_id)
        REFERENCES rooms (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    CONSTRAINT fk_check_ins_payments
        FOREIGN KEY (payments_id)
        REFERENCES payments (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_check_ins_users_id ON check_ins (users_id);
CREATE INDEX IF NOT EXISTS idx_check_ins_rooms_id ON check_ins (rooms_id);
CREATE INDEX IF NOT EXISTS idx_check_ins_payments_id ON check_ins (payments_id);