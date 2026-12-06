CREATE TABLE IF NOT EXISTS rooms (
    id uuid PRIMARY KEY,
    created_at timestamp NOT NULL,
    updated_at timestamp NOT NULL,
    deleted_at timestamp NULL,
    room_number int NOT NULL,
    description text NOT NULL,
    thumbnail_url text NOT NULL,
    room_status varchar(100) NOT NULL,
    price_per_day int NOT NULL,
    categories_id uuid NOT NULL,
    CONSTRAINT fk_rooms_categories
        FOREIGN KEY (categories_id)
        REFERENCES categories (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_rooms_categories_id ON rooms (categories_id);