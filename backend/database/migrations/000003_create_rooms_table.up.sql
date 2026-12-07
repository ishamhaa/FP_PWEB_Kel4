CREATE TABLE IF NOT EXISTS rooms (
    id uuid PRIMARY KEY,
    created_at timestamp NOT NULL,
    updated_at timestamp NOT NULL,
    deleted_at timestamp NULL,
    room_number int NOT NULL,
    description text NOT NULL,
    thumbnail_url text NULL,
    room_status varchar(100) NOT NULL,
    price_per_day int NOT NULL,
    category_id uuid NOT NULL,
    CONSTRAINT fk_rooms_categories
        FOREIGN KEY (category_id)
        REFERENCES categories (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_rooms_category_id ON rooms (category_id);