CREATE TABLE IF NOT EXISTS check_ins (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ NULL,
    name VARCHAR(255) NOT NULL,
    note TEXT NULL,
    reservation_duration INT NOT NULL,
    user_id UUID NOT NULL,
    room_id UUID NOT NULL,
    payment_id UUID NOT NULL,
    CONSTRAINT fk_check_ins_users
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    CONSTRAINT fk_check_ins_rooms
        FOREIGN KEY (room_id)
        REFERENCES rooms (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    CONSTRAINT fk_check_ins_payments
        FOREIGN KEY (payment_id)
        REFERENCES payments (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_check_ins_user_id ON check_ins (user_id);
CREATE INDEX IF NOT EXISTS idx_check_ins_room_id ON check_ins (room_id);
CREATE INDEX IF NOT EXISTS idx_check_ins_payment_id ON check_ins (payment_id);